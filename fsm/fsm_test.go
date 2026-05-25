package fsm_test

import (
	"sync"
	"testing"

	"github.com/bkmashiro/go-labs/fsm"
)

// trafficLight builds a red→green→yellow→red traffic light FSM.
func trafficLight() *fsm.FSM[string, string] {
	f := fsm.New[string, string]("red")
	f.AddTransitions([]fsm.Transition[string, string]{
		{From: "red", Event: "next", To: "green"},
		{From: "green", Event: "next", To: "yellow"},
		{From: "yellow", Event: "next", To: "red"},
	})
	return f
}

// 1. TestNew_InitialState — starts in correct state
func TestNew_InitialState(t *testing.T) {
	f := fsm.New[string, string]("red")
	if f.Current() != "red" {
		t.Fatalf("expected initial state 'red', got %q", f.Current())
	}
}

// 2. TestIs — state check
func TestIs(t *testing.T) {
	f := trafficLight()
	if !f.Is("red") {
		t.Fatal("expected Is('red') == true")
	}
	if f.Is("green") {
		t.Fatal("expected Is('green') == false")
	}
}

// 3. TestSend_ValidTransition — red→green on "next"
func TestSend_ValidTransition(t *testing.T) {
	f := trafficLight()
	if err := f.Send("next"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.Current() != "green" {
		t.Fatalf("expected state 'green', got %q", f.Current())
	}
}

// 4. TestSend_Chain — red→green→yellow→red
func TestSend_Chain(t *testing.T) {
	f := trafficLight()
	steps := []string{"green", "yellow", "red"}
	for _, want := range steps {
		if err := f.Send("next"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.Current() != want {
			t.Fatalf("expected state %q, got %q", want, f.Current())
		}
	}
}

// 5. TestSend_NoTransition — returns ErrNoTransition
func TestSend_NoTransition(t *testing.T) {
	f := trafficLight()
	err := f.Send("unknown_event")
	if err != fsm.ErrNoTransition {
		t.Fatalf("expected ErrNoTransition, got %v", err)
	}
}

// 6. TestSend_Guard_Pass — guard returning true allows transition
func TestSend_Guard_Pass(t *testing.T) {
	f := fsm.New[string, string]("red")
	f.AddTransition(fsm.Transition[string, string]{
		From:  "red",
		Event: "next",
		To:    "green",
		Guard: func() bool { return true },
	})
	if err := f.Send("next"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.Current() != "green" {
		t.Fatalf("expected 'green', got %q", f.Current())
	}
}

// 7. TestSend_Guard_Fail — guard returning false returns ErrGuardFailed
func TestSend_Guard_Fail(t *testing.T) {
	f := fsm.New[string, string]("red")
	f.AddTransition(fsm.Transition[string, string]{
		From:  "red",
		Event: "next",
		To:    "green",
		Guard: func() bool { return false },
	})
	err := f.Send("next")
	if err != fsm.ErrGuardFailed {
		t.Fatalf("expected ErrGuardFailed, got %v", err)
	}
	// State should not have changed.
	if f.Current() != "red" {
		t.Fatalf("expected state to remain 'red', got %q", f.Current())
	}
}

// 8. TestCan_True — valid event available
func TestCan_True(t *testing.T) {
	f := trafficLight()
	if !f.Can("next") {
		t.Fatal("expected Can('next') == true")
	}
}

// 9. TestCan_False — no valid transition
func TestCan_False(t *testing.T) {
	f := trafficLight()
	if f.Can("unknown") {
		t.Fatal("expected Can('unknown') == false")
	}
}

// 10. TestCan_GuardBlocks — Can returns false when guard is false
func TestCan_GuardBlocks(t *testing.T) {
	f := fsm.New[string, string]("red")
	f.AddTransition(fsm.Transition[string, string]{
		From:  "red",
		Event: "next",
		To:    "green",
		Guard: func() bool { return false },
	})
	if f.Can("next") {
		t.Fatal("expected Can('next') == false when guard blocks")
	}
}

// 11. TestOnEnter_Callback — callback fired when entering state
func TestOnEnter_Callback(t *testing.T) {
	f := trafficLight()
	entered := false
	f.OnEnter("green", func(from, to, event string) {
		entered = true
		if from != "red" || to != "green" || event != "next" {
			t.Errorf("unexpected args: from=%q to=%q event=%q", from, to, event)
		}
	})
	_ = f.Send("next")
	if !entered {
		t.Fatal("OnEnter callback was not called")
	}
}

// 12. TestOnExit_Callback — callback fired when exiting state
func TestOnExit_Callback(t *testing.T) {
	f := trafficLight()
	exited := false
	f.OnExit("red", func(from, to, event string) {
		exited = true
		if from != "red" || to != "green" || event != "next" {
			t.Errorf("unexpected args: from=%q to=%q event=%q", from, to, event)
		}
	})
	_ = f.Send("next")
	if !exited {
		t.Fatal("OnExit callback was not called")
	}
}

// 13. TestAction_Fired — transition action called with correct args
func TestAction_Fired(t *testing.T) {
	f := fsm.New[string, string]("red")
	actionCalled := false
	f.AddTransition(fsm.Transition[string, string]{
		From:  "red",
		Event: "next",
		To:    "green",
		Action: func(from, to, event string) {
			actionCalled = true
			if from != "red" || to != "green" || event != "next" {
				t.Errorf("action args wrong: from=%q to=%q event=%q", from, to, event)
			}
		},
	})
	_ = f.Send("next")
	if !actionCalled {
		t.Fatal("Action was not called")
	}
}

// 14. TestOnAny_Callback — fires on every transition
func TestOnAny_Callback(t *testing.T) {
	f := trafficLight()
	count := 0
	f.OnAny(func(from, to, event string) { count++ })
	_ = f.Send("next") // red→green
	_ = f.Send("next") // green→yellow
	_ = f.Send("next") // yellow→red
	if count != 3 {
		t.Fatalf("expected OnAny to fire 3 times, got %d", count)
	}
}

// 15. TestCallbackOrder — OnExit then Action then OnEnter then OnAny
func TestCallbackOrder(t *testing.T) {
	f := fsm.New[string, string]("red")
	order := []string{}
	f.AddTransition(fsm.Transition[string, string]{
		From:  "red",
		Event: "next",
		To:    "green",
		Action: func(from, to, event string) {
			order = append(order, "action")
		},
	})
	f.OnExit("red", func(from, to, event string) {
		order = append(order, "exit")
	})
	f.OnEnter("green", func(from, to, event string) {
		order = append(order, "enter")
	})
	f.OnAny(func(from, to, event string) {
		order = append(order, "any")
	})
	_ = f.Send("next")
	want := []string{"exit", "action", "enter", "any"}
	if len(order) != len(want) {
		t.Fatalf("callback order: got %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("callback order[%d]: got %q, want %q (full: %v)", i, order[i], want[i], order)
		}
	}
}

// 16. TestReset — returns to initial state
func TestReset(t *testing.T) {
	f := trafficLight()
	_ = f.Send("next") // red→green
	_ = f.Send("next") // green→yellow
	f.Reset()
	if f.Current() != "red" {
		t.Fatalf("after Reset, expected 'red', got %q", f.Current())
	}
}

// 17. TestMultipleOnEnter — multiple callbacks for same state all fire
func TestMultipleOnEnter(t *testing.T) {
	f := trafficLight()
	count := 0
	f.OnEnter("green", func(from, to, event string) { count++ })
	f.OnEnter("green", func(from, to, event string) { count++ })
	f.OnEnter("green", func(from, to, event string) { count++ })
	_ = f.Send("next")
	if count != 3 {
		t.Fatalf("expected 3 OnEnter callbacks, got %d", count)
	}
}

// 18. TestStates — returns all unique states
func TestStates(t *testing.T) {
	f := trafficLight()
	states := f.States()
	wantSet := map[string]bool{"red": true, "green": true, "yellow": true}
	if len(states) != len(wantSet) {
		t.Fatalf("expected %d states, got %d: %v", len(wantSet), len(states), states)
	}
	for _, s := range states {
		if !wantSet[s] {
			t.Fatalf("unexpected state %q in States()", s)
		}
	}
}

// 19. TestEvents — returns all unique events
func TestEvents(t *testing.T) {
	f := trafficLight()
	events := f.Events()
	if len(events) != 1 || events[0] != "next" {
		t.Fatalf("expected [\"next\"], got %v", events)
	}
}

// 20. TestConcurrent_Safe — multiple goroutines send events concurrently (race detector)
func TestConcurrent_Safe(t *testing.T) {
	f := trafficLight()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Ignore errors — we just want to confirm no data races.
			_ = f.Send("next")
			_ = f.Current()
			_ = f.Can("next")
			_ = f.Is("red")
		}()
	}
	wg.Wait()
}
