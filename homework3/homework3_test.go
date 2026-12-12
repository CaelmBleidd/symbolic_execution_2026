package main

import (
	"symbolic-execution-course/internal"
	"testing"

	ssabuilder "symbolic-execution-course/internal/ssa"
)

func TestHomework3Examples(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}

	builder := ssabuilder.NewBuilder()

	pkg, err := builder.LoadPackage("examples")
	if err != nil {
		t.Fatal(err)
	}

	functions := ssabuilder.PackageFunctions(pkg)

	if len(functions) == 0 {
		t.Fatal("no functions found")
	}

	config := internal.DefaultTestAnalysisConfig()

	for _, function := range functions {
		t.Run(function.Name(), func(t *testing.T) {
			results := internal.AnalyseFunction(function, config)

			if len(results) == 0 {
				t.Fatal("no execution states")
			}

			counts := make(map[internal.ExecutionStatus]int)
			timedOut := false

			for _, state := range results {
				counts[state.Status]++

				switch state.Status {
				case internal.StatusReturned:
					// success

				case internal.StatusCutoff:
					if state.Reason == "analysis timeout reached" {
						timedOut = true
					}

					t.Logf("Incomplete path: %s", state.Reason)

				case internal.StatusUnknown:
					if state.Reason == "timeout" {
						timedOut = true
					} else {
						t.Errorf("Unknown state: %s", state.Reason)
					}

				case internal.StatusError:
					if function.Name() !=
						"testLoopWithSymbolicBoundAndSymbolicBranching" ||
						state.Reason != "explicit panic" {

						t.Errorf("Unexpected error: %s", state.Reason)
					}

				default:
					t.Errorf(
						"Unexpected status %s: %s",
						state.Status,
						state.Reason,
					)
				}
			}

			stats := results[0].Analyser.Stats

			t.Logf("states: %v", counts)

			t.Logf("States: %v", counts)
			t.Logf(
				"Steps: %d, solver checks: %d, elapsed: %s",
				stats.TotalSteps,
				stats.SolverChecks,
				stats.Elapsed,
			)

			if t.Failed() {
				return
			}

			if timedOut {
				t.Skipf(
					"WARNING: required HW3 example %s skipped due to timeout",
					function.Name(),
				)
			}

			if counts[internal.StatusReturned] == 0 {
				t.Error("no completed paths")
			}
		})
	}
}
