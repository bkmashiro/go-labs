package pipeline_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bkmashiro/go-labs/pipeline"
)

// helpers

func intToString(ctx context.Context, in int) (string, error) {
	return fmt.Sprintf("%d", in), nil
}

func stringLen(ctx context.Context, in string) (int, error) {
	return len(in), nil
}

func addOne(ctx context.Context, in int) (int, error) {
	return in + 1, nil
}

// 1. TestNewPipeline_RunSlice — single stage, transform ints to strings
func TestNewPipeline_RunSlice(t *testing.T) {
	p := pipeline.NewPipeline(intToString)
	inputs := []int{1, 2, 3, 4, 5}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(inputs) {
		t.Fatalf("expected %d results, got %d", len(inputs), len(results))
	}
	// Sort and compare
	sort.Strings(results)
	expected := []string{"1", "2", "3", "4", "5"}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("expected %q at index %d, got %q", expected[i], i, v)
		}
	}
}

// 2. TestNewPipeline_RunOne — single input
func TestNewPipeline_RunOne(t *testing.T) {
	p := pipeline.NewPipeline(intToString)
	result, err := p.RunOne(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "42" {
		t.Errorf("expected \"42\", got %q", result)
	}
}

// 3. TestThen_TwoStages — int → string → len(string)
func TestThen_TwoStages(t *testing.T) {
	p1 := pipeline.NewPipeline(intToString)
	p2 := pipeline.Then(p1, stringLen)
	inputs := []int{1, 22, 333, 4444, 55555}
	results, err := p2.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(inputs) {
		t.Fatalf("expected %d results, got %d", len(inputs), len(results))
	}
	sort.Ints(results)
	expected := []int{1, 2, 3, 4, 5}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("expected %d at index %d, got %d", expected[i], i, v)
		}
	}
}

// 4. TestThen_ThreeStages — three chained transforms: int → string → len → string again
func TestThen_ThreeStages(t *testing.T) {
	p1 := pipeline.NewPipeline(intToString)
	p2 := pipeline.Then(p1, stringLen)
	p3 := pipeline.Then(p2, intToString)
	inputs := []int{1, 22, 333}
	results, err := p3.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	sort.Strings(results)
	expected := []string{"1", "2", "3"}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("expected %q at index %d, got %q", expected[i], i, v)
		}
	}
}

// 5. TestRun_Channel — verify channel receives results
func TestRun_Channel(t *testing.T) {
	p := pipeline.NewPipeline(intToString)
	ctx := context.Background()
	ch := p.Run(ctx, []int{10, 20, 30})
	var got []string
	for r := range ch {
		if r.Err != nil {
			t.Fatalf("unexpected error: %v", r.Err)
		}
		got = append(got, r.Value)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 results, got %d", len(got))
	}
	sort.Strings(got)
	expected := []string{"10", "20", "30"}
	for i, v := range got {
		if v != expected[i] {
			t.Errorf("index %d: expected %q got %q", i, expected[i], v)
		}
	}
}

// 6. TestWithWorkers — multiple workers, all inputs processed
func TestWithWorkers(t *testing.T) {
	p := pipeline.NewPipeline(intToString, pipeline.WithWorkers(4))
	inputs := make([]int, 20)
	for i := range inputs {
		inputs[i] = i
	}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(inputs) {
		t.Fatalf("expected %d results, got %d", len(inputs), len(results))
	}
}

// 7. TestWithBufferSize — no hang with custom buffer
func TestWithBufferSize(t *testing.T) {
	p := pipeline.NewPipeline(intToString, pipeline.WithBufferSize(10))
	inputs := make([]int, 10)
	for i := range inputs {
		inputs[i] = i
	}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(inputs) {
		t.Fatalf("expected %d results, got %d", len(inputs), len(results))
	}
}

// 8. TestPipeline_OrderIrrelevant — results may arrive out of order (sorted set equality)
func TestPipeline_OrderIrrelevant(t *testing.T) {
	slow := func(ctx context.Context, in int) (int, error) {
		// vary processing time to induce ordering differences
		if in%2 == 0 {
			time.Sleep(time.Millisecond)
		}
		return in * 2, nil
	}
	p := pipeline.NewPipeline(slow, pipeline.WithWorkers(4))
	inputs := []int{1, 2, 3, 4, 5}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sort.Ints(results)
	expected := []int{2, 4, 6, 8, 10}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("index %d: expected %d got %d", i, expected[i], v)
		}
	}
}

// 9. TestRunSlice_Error — stage returns error, RunSlice returns it
func TestRunSlice_Error(t *testing.T) {
	errStage := func(ctx context.Context, in int) (int, error) {
		return 0, errors.New("stage error")
	}
	p := pipeline.NewPipeline(errStage)
	_, err := p.RunSlice(context.Background(), []int{1})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// 10. TestRunSlice_EmptyInput — zero inputs → empty output
func TestRunSlice_EmptyInput(t *testing.T) {
	p := pipeline.NewPipeline(intToString)
	results, err := p.RunSlice(context.Background(), []int{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected empty results, got %d items", len(results))
	}
}

// 11. TestRunOne_Error — error propagated
func TestRunOne_Error(t *testing.T) {
	errStage := func(ctx context.Context, in string) (int, error) {
		return 0, errors.New("parse error")
	}
	p := pipeline.NewPipeline(errStage)
	_, err := p.RunOne(context.Background(), "bad")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// 12. TestCtxCancellation — cancelled ctx stops processing
func TestCtxCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	slow := func(ctx context.Context, in int) (int, error) {
		select {
		case <-time.After(10 * time.Second):
			return in, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	p := pipeline.NewPipeline(slow, pipeline.WithWorkers(2))
	inputs := make([]int, 100)
	for i := range inputs {
		inputs[i] = i
	}
	ch := p.Run(ctx, inputs)
	// Cancel after a short time
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()
	// Drain the channel — should complete (not hang)
	done := make(chan struct{})
	go func() {
		for range ch {
		}
		close(done)
	}()
	select {
	case <-done:
		// success
	case <-time.After(2 * time.Second):
		t.Fatal("pipeline did not stop after context cancellation")
	}
}

// 13. TestPipeline_LargeInput — 1000 inputs processed correctly
func TestPipeline_LargeInput(t *testing.T) {
	p := pipeline.NewPipeline(addOne, pipeline.WithWorkers(8))
	inputs := make([]int, 1000)
	for i := range inputs {
		inputs[i] = i
	}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1000 {
		t.Fatalf("expected 1000 results, got %d", len(results))
	}
	sort.Ints(results)
	for i, v := range results {
		if v != i+1 {
			t.Errorf("index %d: expected %d got %d", i, i+1, v)
		}
	}
}

// 14. TestPipeline_FilterLike — stage returns error for some items (simulate filter)
func TestPipeline_FilterLike(t *testing.T) {
	errSentinel := errors.New("filtered")
	filterEven := func(ctx context.Context, in int) (int, error) {
		if in%2 == 0 {
			return 0, errSentinel
		}
		return in, nil
	}
	p := pipeline.NewPipeline(filterEven)
	inputs := []int{1, 2, 3, 4, 5, 6}
	results, err := p.RunSlice(context.Background(), inputs)
	// err should be non-nil (some items errored)
	if err == nil {
		t.Fatal("expected error from filtered items")
	}
	// results should only contain odd numbers
	sort.Ints(results)
	expected := []int{1, 3, 5}
	if len(results) != len(expected) {
		t.Fatalf("expected %d results, got %d: %v", len(expected), len(results), results)
	}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("index %d: expected %d got %d", i, expected[i], v)
		}
	}
}

// 15. TestPipeline_Concurrent — verify goroutine safety with race detector
func TestPipeline_Concurrent(t *testing.T) {
	var counter atomic.Int64
	stage := func(ctx context.Context, in int) (int, error) {
		counter.Add(1)
		return in * 2, nil
	}
	p := pipeline.NewPipeline(stage, pipeline.WithWorkers(8))
	inputs := make([]int, 200)
	for i := range inputs {
		inputs[i] = i
	}
	results, err := p.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 200 {
		t.Fatalf("expected 200 results, got %d", len(results))
	}
	if counter.Load() != 200 {
		t.Errorf("expected counter=200, got %d", counter.Load())
	}
}

// 16. TestThen_Preserves_Options — workers option applied to correct stage
func TestThen_Preserves_Options(t *testing.T) {
	var stage1Count atomic.Int64
	var stage2Count atomic.Int64

	s1 := func(ctx context.Context, in int) (string, error) {
		stage1Count.Add(1)
		return fmt.Sprintf("%d", in), nil
	}
	s2 := func(ctx context.Context, in string) (int, error) {
		stage2Count.Add(1)
		return len(in), nil
	}

	p1 := pipeline.NewPipeline(s1, pipeline.WithWorkers(3))
	p2 := pipeline.Then(p1, s2, pipeline.WithWorkers(2))

	inputs := make([]int, 30)
	for i := range inputs {
		inputs[i] = i
	}
	results, err := p2.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 30 {
		t.Fatalf("expected 30 results, got %d", len(results))
	}
	if stage1Count.Load() != 30 {
		t.Errorf("stage1 expected 30 calls, got %d", stage1Count.Load())
	}
	if stage2Count.Load() != 30 {
		t.Errorf("stage2 expected 30 calls, got %d", stage2Count.Load())
	}
}

// 17. TestRunSlice_Partial_Error — returns as many results as possible + error
func TestRunSlice_Partial_Error(t *testing.T) {
	errOn3 := func(ctx context.Context, in int) (int, error) {
		if in == 3 {
			return 0, errors.New("bad input 3")
		}
		return in * 10, nil
	}
	p := pipeline.NewPipeline(errOn3)
	inputs := []int{1, 2, 3, 4, 5}
	results, err := p.RunSlice(context.Background(), inputs)
	if err == nil {
		t.Fatal("expected an error")
	}
	// Should have 4 successful results
	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d: %v", len(results), results)
	}
	sort.Ints(results)
	expected := []int{10, 20, 40, 50}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("index %d: expected %d got %d", i, expected[i], v)
		}
	}
}

// 18. TestPipeline_Chain_5 — 5 stages chained, each adds 1
func TestPipeline_Chain_5(t *testing.T) {
	p1 := pipeline.NewPipeline(addOne)
	p2 := pipeline.Then(p1, addOne)
	p3 := pipeline.Then(p2, addOne)
	p4 := pipeline.Then(p3, addOne)
	p5 := pipeline.Then(p4, addOne)

	inputs := []int{0, 5, 10}
	results, err := p5.RunSlice(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	sort.Ints(results)
	expected := []int{5, 10, 15}
	for i, v := range results {
		if v != expected[i] {
			t.Errorf("index %d: expected %d got %d", i, expected[i], v)
		}
	}
}
