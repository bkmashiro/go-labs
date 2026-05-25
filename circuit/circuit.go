package circuit

import (
	"errors"
	"sync"
	"time"
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed   State = iota
	StateOpen
	StateHalfOpen
)

// String returns a human-readable name for the state.
func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// ErrOpen is returned when a request is rejected because the circuit is open.
var ErrOpen = errors.New("circuit breaker is open")

// Config configures a CircuitBreaker.
type Config struct {
	// MaxFailures is how many consecutive failures before opening.
	MaxFailures int
	// OpenTimeout is how long to stay open before moving to half-open.
	OpenTimeout time.Duration
	// OnStateChange is called when state transitions (optional).
	OnStateChange func(from, to State)
}

// CircuitBreaker protects a resource.
type CircuitBreaker struct {
	mu          sync.Mutex
	state       State
	failures    int
	lastFailure time.Time
	openTime    time.Time
	cfg         Config
}

// New creates a CircuitBreaker with the given config.
// Defaults: MaxFailures=5, OpenTimeout=30s.
func New(cfg Config) *CircuitBreaker {
	if cfg.MaxFailures <= 0 {
		cfg.MaxFailures = 5
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = 30 * time.Second
	}
	return &CircuitBreaker{
		cfg: cfg,
	}
}

// setState transitions to the new state and fires the callback if set.
// Must be called with mu held.
func (cb *CircuitBreaker) setState(to State) {
	from := cb.state
	cb.state = to
	if cb.cfg.OnStateChange != nil && from != to {
		// Release lock while calling callback to avoid deadlock.
		cb.mu.Unlock()
		cb.cfg.OnStateChange(from, to)
		cb.mu.Lock()
	}
}

// Do executes fn if the circuit allows it.
// Returns ErrOpen if the circuit is open.
// If fn returns an error, it counts as a failure.
// If fn returns nil, the circuit records a success.
func (cb *CircuitBreaker) Do(fn func() error) error {
	cb.mu.Lock()

	switch cb.state {
	case StateOpen:
		if time.Since(cb.openTime) < cb.cfg.OpenTimeout {
			cb.mu.Unlock()
			return ErrOpen
		}
		// Timeout elapsed — transition to half-open.
		cb.setState(StateHalfOpen)
		fallthrough

	case StateHalfOpen:
		cb.mu.Unlock()
		err := fn()
		cb.mu.Lock()
		if err != nil {
			cb.openTime = time.Now()
			cb.setState(StateOpen)
			cb.mu.Unlock()
			return err
		}
		cb.failures = 0
		cb.setState(StateClosed)
		cb.mu.Unlock()
		return nil

	default: // StateClosed
		cb.mu.Unlock()
		err := fn()
		cb.mu.Lock()
		if err != nil {
			cb.failures++
			cb.lastFailure = time.Now()
			if cb.failures >= cb.cfg.MaxFailures {
				cb.openTime = time.Now()
				cb.setState(StateOpen)
			}
			cb.mu.Unlock()
			return err
		}
		cb.failures = 0
		cb.mu.Unlock()
		return nil
	}
}

// DoVal executes fn and returns the value. Wraps Do.
func DoVal[T any](cb *CircuitBreaker, fn func() (T, error)) (T, error) {
	var result T
	err := cb.Do(func() error {
		var e error
		result, e = fn()
		return e
	})
	return result, err
}

// State returns the current state.
func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// Failures returns the current consecutive failure count.
func (cb *CircuitBreaker) Failures() int {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.failures
}

// Reset manually resets the circuit to closed with zero failures.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	prev := cb.state
	cb.failures = 0
	cb.state = StateClosed
	cb.mu.Unlock()
	if cb.cfg.OnStateChange != nil && prev != StateClosed {
		cb.cfg.OnStateChange(prev, StateClosed)
	}
}

// Trip manually opens the circuit.
func (cb *CircuitBreaker) Trip() {
	cb.mu.Lock()
	prev := cb.state
	cb.openTime = time.Now()
	cb.state = StateOpen
	cb.mu.Unlock()
	if cb.cfg.OnStateChange != nil && prev != StateOpen {
		cb.cfg.OnStateChange(prev, StateOpen)
	}
}
