// Package fsm provides a generic, thread-safe finite state machine.
package fsm

import (
	"errors"
	"sync"
)

// ErrNoTransition is returned when no transition is defined for the current state and event.
var ErrNoTransition = errors.New("no transition defined for current state and event")

// ErrGuardFailed is returned when a transition exists but its guard returns false.
var ErrGuardFailed = errors.New("transition guard returned false")

// Transition defines a state change: from state S, on event E, go to state S.
type Transition[S, E comparable] struct {
	From  S
	Event E
	To    S
	// Guard is an optional predicate. If non-nil, transition only fires if Guard returns true.
	Guard func() bool
	// Action is an optional side effect called when this transition fires.
	Action func(from, to S, event E)
}

// FSM is a finite state machine.
// S = state type (comparable), E = event type (comparable).
type FSM[S, E comparable] struct {
	mu           sync.RWMutex
	initial      S
	current      S
	transitions  map[S]map[E]Transition[S, E]
	onEnter      map[S][]func(from, to S, event E)
	onExit       map[S][]func(from, to S, event E)
	onAny        []func(from, to S, event E)
}

// New creates an FSM starting in initialState.
func New[S, E comparable](initialState S) *FSM[S, E] {
	return &FSM[S, E]{
		initial:     initialState,
		current:     initialState,
		transitions: make(map[S]map[E]Transition[S, E]),
		onEnter:     make(map[S][]func(from, to S, event E)),
		onExit:      make(map[S][]func(from, to S, event E)),
	}
}

// AddTransition registers a transition.
func (f *FSM[S, E]) AddTransition(t Transition[S, E]) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.transitions[t.From] == nil {
		f.transitions[t.From] = make(map[E]Transition[S, E])
	}
	f.transitions[t.From][t.Event] = t
}

// AddTransitions registers multiple transitions.
func (f *FSM[S, E]) AddTransitions(ts []Transition[S, E]) {
	for _, t := range ts {
		f.AddTransition(t)
	}
}

// OnEnter registers a callback called whenever the FSM enters state s.
func (f *FSM[S, E]) OnEnter(s S, fn func(from, to S, event E)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onEnter[s] = append(f.onEnter[s], fn)
}

// OnExit registers a callback called whenever the FSM leaves state s.
func (f *FSM[S, E]) OnExit(s S, fn func(from, to S, event E)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onExit[s] = append(f.onExit[s], fn)
}

// OnAny registers a callback called on any transition.
func (f *FSM[S, E]) OnAny(fn func(from, to S, event E)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onAny = append(f.onAny, fn)
}

// Current returns the current state.
func (f *FSM[S, E]) Current() S {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.current
}

// Is reports whether the FSM is in the given state.
func (f *FSM[S, E]) Is(s S) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.current == s
}

// Can reports whether event e can fire from the current state
// (i.e., a matching transition exists and its Guard, if any, returns true).
func (f *FSM[S, E]) Can(e E) bool {
	f.mu.RLock()
	cur := f.current
	events, ok := f.transitions[cur]
	f.mu.RUnlock()
	if !ok {
		return false
	}
	t, ok := events[e]
	if !ok {
		return false
	}
	if t.Guard != nil && !t.Guard() {
		return false
	}
	return true
}

// Send fires event e. Returns ErrNoTransition if no valid transition exists,
// ErrGuardFailed if a transition exists but its guard returns false.
// On success, fires callbacks in order: OnExit(from), Action, OnEnter(to), OnAny.
func (f *FSM[S, E]) Send(e E) error {
	f.mu.Lock()
	cur := f.current
	events, ok := f.transitions[cur]
	if !ok {
		f.mu.Unlock()
		return ErrNoTransition
	}
	t, ok := events[e]
	if !ok {
		f.mu.Unlock()
		return ErrNoTransition
	}
	if t.Guard != nil && !t.Guard() {
		f.mu.Unlock()
		return ErrGuardFailed
	}

	from := cur
	to := t.To
	action := t.Action

	// Capture callbacks under lock before updating state.
	type cb = func(S, S, E)
	exitCbs := append([]cb(nil), f.onExit[from]...)
	enterCbs := append([]cb(nil), f.onEnter[to]...)
	anyCbs := append([]cb(nil), f.onAny...)

	f.current = to
	f.mu.Unlock()

	// Fire callbacks outside the lock to avoid deadlock if callbacks call FSM methods.
	for _, cb := range exitCbs {
		cb(from, to, e)
	}
	if action != nil {
		action(from, to, e)
	}
	for _, cb := range enterCbs {
		cb(from, to, e)
	}
	for _, cb := range anyCbs {
		cb(from, to, e)
	}

	return nil
}

// Reset resets the FSM to initialState.
func (f *FSM[S, E]) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.current = f.initial
}

// States returns all registered states (from + to of all transitions).
func (f *FSM[S, E]) States() []S {
	f.mu.RLock()
	defer f.mu.RUnlock()
	seen := make(map[S]struct{})
	for from, events := range f.transitions {
		seen[from] = struct{}{}
		for _, t := range events {
			seen[t.To] = struct{}{}
		}
	}
	result := make([]S, 0, len(seen))
	for s := range seen {
		result = append(result, s)
	}
	return result
}

// Events returns all registered event types.
func (f *FSM[S, E]) Events() []E {
	f.mu.RLock()
	defer f.mu.RUnlock()
	seen := make(map[E]struct{})
	for _, events := range f.transitions {
		for e := range events {
			seen[e] = struct{}{}
		}
	}
	result := make([]E, 0, len(seen))
	for e := range seen {
		result = append(result, e)
	}
	return result
}
