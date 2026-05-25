package pipeline

import (
	"context"
	"sync"
)

// Stage transforms input of type I to output of type O.
type Stage[I, O any] func(ctx context.Context, in I) (O, error)

// config holds pipeline/stage configuration.
type config struct {
	workers    int
	bufferSize int
}

func defaultConfig() config {
	return config{
		workers:    1,
		bufferSize: 0,
	}
}

// Option configures a pipeline or stage.
type Option func(*config)

// WithWorkers sets the number of concurrent workers for a stage.
func WithWorkers(n int) Option {
	return func(c *config) {
		if n < 1 {
			n = 1
		}
		c.workers = n
	}
}

// WithBufferSize sets the channel buffer size between stages.
func WithBufferSize(n int) Option {
	return func(c *config) {
		if n < 0 {
			n = 0
		}
		c.bufferSize = n
	}
}

// Result carries one output value or an error.
type Result[O any] struct {
	Value O
	Err   error
}

// stageRunner is an internal function that reads from an input channel of any,
// applies some transform, and writes Results to an output channel.
type stageRunner struct {
	run func(ctx context.Context, in <-chan any, out chan<- any)
	cfg config
}

// Pipeline connects stages into a processing chain.
type Pipeline[I, O any] struct {
	stages []stageRunner
	cfg    config // cfg of the overall pipeline (used for input channel)
}

// NewPipeline creates a single-stage pipeline.
func NewPipeline[I, O any](stage Stage[I, O], opts ...Option) *Pipeline[I, O] {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}
	sr := makeStageRunner(stage, cfg)
	return &Pipeline[I, O]{
		stages: []stageRunner{sr},
		cfg:    cfg,
	}
}

// makeStageRunner wraps a typed Stage into an internal stageRunner.
// The input channel carries values of type I (as any).
// The output channel carries Result[any] where Value is of type O.
func makeStageRunner[I, O any](stage Stage[I, O], cfg config) stageRunner {
	run := func(ctx context.Context, in <-chan any, out chan<- any) {
		var wg sync.WaitGroup
		for i := 0; i < cfg.workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-ctx.Done():
						return
					case val, ok := <-in:
						if !ok {
							return
						}
						input := val.(I)
						output, err := stage(ctx, input)
						var r Result[any]
						if err != nil {
							r = Result[any]{Err: err}
						} else {
							r = Result[any]{Value: output}
						}
						select {
						case out <- r:
						case <-ctx.Done():
							return
						}
					}
				}
			}()
		}
		wg.Wait()
	}
	return stageRunner{run: run, cfg: cfg}
}

// Then chains a new stage after an existing pipeline, returning a new Pipeline[I, O].
// This is a free function because Go generics don't support method-level new type params.
func Then[I, M, O any](p *Pipeline[I, M], stage Stage[M, O], opts ...Option) *Pipeline[I, O] {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}

	// The new stage reads Result[M] from previous stage's output channel.
	// We need to unwrap Result[any] -> M, apply stage, re-wrap as Result[any].
	midStage := func(ctx context.Context, in <-chan any, out chan<- any) {
		var wg sync.WaitGroup
		for i := 0; i < cfg.workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-ctx.Done():
						return
					case val, ok := <-in:
						if !ok {
							return
						}
						// val is a Result[any] from previous stage
						prev := val.(Result[any])
						var r Result[any]
						if prev.Err != nil {
							// Propagate error, skip processing
							r = Result[any]{Err: prev.Err}
						} else {
							input := prev.Value.(M)
							output, err := stage(ctx, input)
							if err != nil {
								r = Result[any]{Err: err}
							} else {
								r = Result[any]{Value: output}
							}
						}
						select {
						case out <- r:
						case <-ctx.Done():
							return
						}
					}
				}
			}()
		}
		wg.Wait()
	}

	newSR := stageRunner{run: midStage, cfg: cfg}

	// Copy existing stages and append the new one
	newStages := make([]stageRunner, len(p.stages)+1)
	copy(newStages, p.stages)
	newStages[len(p.stages)] = newSR

	return &Pipeline[I, O]{
		stages: newStages,
		cfg:    p.cfg,
	}
}

// Run feeds all inputs through the pipeline concurrently.
// Returns a channel of Results. The channel is closed when all inputs are processed.
// ctx cancellation stops processing.
func (p *Pipeline[I, O]) Run(ctx context.Context, inputs []I) <-chan Result[O] {
	// We'll build a chain of channels.
	// Channel 0: input channel (type I as any)
	// Channel 1..n: intermediate channels (type Result[any])
	// Last channel: final Result[any] -> converted to Result[O]

	numStages := len(p.stages)

	// Build channels between stages.
	// channels[0] feeds stage 0 (raw input)
	// channels[i] is the output of stage i-1 and input of stage i
	// channels[numStages] is the final output
	channels := make([]chan any, numStages+1)
	for i := range channels {
		bufSize := 0
		if i < numStages {
			bufSize = p.stages[i].cfg.bufferSize
		}
		channels[i] = make(chan any, bufSize)
	}

	// Feed inputs into the first channel
	go func() {
		defer close(channels[0])
		for _, input := range inputs {
			select {
			case channels[0] <- any(input):
			case <-ctx.Done():
				return
			}
		}
	}()

	// Wire up the first stage specially: it reads raw I values (not Result[any])
	// The first stage runner takes raw values from channels[0] and writes Result[any] to channels[1]
	go func() {
		p.stages[0].run(ctx, channels[0], channels[1])
		close(channels[1])
	}()

	// Wire up subsequent stages: they read Result[any] from channels[i] and write Result[any] to channels[i+1]
	for i := 1; i < numStages; i++ {
		i := i
		go func() {
			p.stages[i].run(ctx, channels[i], channels[i+1])
			close(channels[i+1])
		}()
	}

	// Read from the final channel and convert Result[any] to Result[O]
	out := make(chan Result[O], cap(channels[numStages]))
	go func() {
		defer close(out)
		for val := range channels[numStages] {
			r := val.(Result[any])
			var result Result[O]
			if r.Err != nil {
				result = Result[O]{Err: r.Err}
			} else {
				result = Result[O]{Value: r.Value.(O)}
			}
			select {
			case out <- result:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

// RunSlice runs all inputs and collects results into a slice (blocks until done).
// Returns the slice of successful results and the first error encountered.
func (p *Pipeline[I, O]) RunSlice(ctx context.Context, inputs []I) ([]O, error) {
	ch := p.Run(ctx, inputs)
	var results []O
	var firstErr error
	for r := range ch {
		if r.Err != nil {
			if firstErr == nil {
				firstErr = r.Err
			}
		} else {
			results = append(results, r.Value)
		}
	}
	return results, firstErr
}

// RunOne processes a single input.
func (p *Pipeline[I, O]) RunOne(ctx context.Context, input I) (O, error) {
	ch := p.Run(ctx, []I{input})
	r := <-ch
	return r.Value, r.Err
}
