package internal

import (
	"symbolic-execution-course/internal/symbolic"
	"testing"
	"time"
)

func TestAnalysisCutoff(t *testing.T) {
	source := `
package main

func foo() {
	for {
	}
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 10},
	)

	if len(results) != 1 {
		t.Fatalf("expected 1 state, got %d", len(results))
	}

	state := results[0]

	if state.Status != StatusCutoff {
		t.Fatalf("expected cutoff, got %s", state.Status)
	}

	if state.Steps != 10 {
		t.Errorf("expected 10 steps, got %d", state.Steps)
	}

	if state.Analyser.Stats.TotalSteps != 10 {
		t.Error("unexpected total step count")
	}
}

func TestAnalysisCompleted(t *testing.T) {
	source := `
package main

func foo() int {
	return 42
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 1},
	)

	if len(results) != 1 {
		t.Fatalf("expected 1 state, got %d", len(results))
	}

	if results[0].Status != StatusReturned {
		t.Fatalf("expected returned, got %s", results[0].Status)
	}
}

func TestAnalysisPendingStates(t *testing.T) {
	source := `
package main

func foo(x int) int {
	if x > 0 {
		return x + 1
	}

	return x - 1
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 3},
	)

	if len(results) != 2 {
		t.Fatalf("expected 2 states, got %d", len(results))
	}

	for _, state := range results {
		if state.Status != StatusCutoff {
			t.Errorf("expected cutoff, got %s", state.Status)
		}
	}
}

func TestAnalysisTimeout(t *testing.T) {
	analyser := &Analyser{
		deadline: time.Now().Add(-time.Second),
	}

	state := Interpreter{
		Analyser:      analyser,
		Status:        StatusActive,
		PathCondition: symbolic.NewBoolConstant(true),
	}

	result, keep := state.forkWithCondition(
		symbolic.NewBoolConstant(true),
	)

	if !keep {
		t.Fatal("unfinished state must be preserved")
	}

	if result.Status != StatusCutoff {
		t.Fatalf("expected cutoff, got %s", result.Status)
	}

	if result.Reason != "analysis timeout reached" {
		t.Errorf("unexpected reason: %s", result.Reason)
	}

	if analyser.Stats.SolverChecks != 0 {
		t.Error("solver must not run after analysis timeout")
	}
}
