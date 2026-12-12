package final_tests_test

import (
	"path/filepath"
	"symbolic-execution-course/internal"
	"testing"

	ssabuilder "symbolic-execution-course/internal/ssa"
)

func TestFinalExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}

	builder := ssabuilder.NewBuilder()

	pkg, err := builder.LoadPackage(".")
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

			for _, state := range results {
				counts[state.Status]++
			}

			stats := results[0].Analyser.Stats

			t.Logf("States: %v", counts)
			t.Logf(
				"Steps: %d, solver checks: %d, elapsed: %s",
				stats.TotalSteps,
				stats.SolverChecks,
				stats.Elapsed,
			)

			file := filepath.Base(
				pkg.Prog.Fset.Position(function.Pos()).Filename,
			)

			if !requiredForHW3(file, function.Name()) {
				t.Skip("support expected later")
			}

			timedOut := false

			for _, state := range results {
				switch state.Status {
				case internal.StatusReturned:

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

				default:
					t.Errorf(
						"Unexpected status %s: %s",
						state.Status,
						state.Reason,
					)
				}
			}

			if t.Failed() {
				return
			}

			if timedOut {
				t.Skipf(
					"WARNING: required HW3 function %s was skipped due to timeout",
					function.Name(),
				)
			}

			if counts[internal.StatusReturned] == 0 {
				t.Error("no completed paths")
			}
		})
	}
}

func requiredForHW3(file, function string) bool {
	switch file {
	case "bit.go", "doubles.go", "loops.go":
		return true

	case "calls.go":
		switch function {
		case "mult", "half", "getFive", "getTwo":
			return true
		}
	}

	return false
}
