package main

import (
	"fmt"
	"os"

	"symbolic-execution-course/internal"
)

func main() {
	source := `
package main

func testFunction(n int, condition bool) int {
	if n > 10 {
		panic("Assumption violated: n should be less than or equal to 10")
	}

	result := 0
	for i := 0; i < n; i++ {
		if condition && i%2 == 0 {
			result += i
		}
	}
	return result
}
`
	results := internal.Analyse(source, "testFunction")

	fmt.Println("=== SSA ===")
	results[0].CallStack[0].Function.WriteTo(os.Stdout)

	fmt.Printf("Total states: %d\n", len(results))

	counts := make(map[internal.ExecutionStatus]int)
	for i, state := range results {
		counts[state.Status]++

		fmt.Printf("\n=== State %d ===\n", i+1)

		fmt.Printf("Status: %s\n", state.Status)
		fmt.Printf("Steps: %d\n", state.Steps)
		fmt.Printf("Path condition: %v\n", state.PathCondition)

		frame := state.CallStack[len(state.CallStack)-1]

		fmt.Println("Local memory:")

		for name, expression := range frame.LocalMemory {
			fmt.Printf("    %-12s = %v\n", name, expression)
		}
		fmt.Printf("Return value: %v\n", frame.ReturnValue)

		if state.Reason != "" {
			fmt.Printf("Reason: %s\n", state.Reason)
		}
	}

	if len(results) > 0 {
		stats := results[0].Analyser.Stats

		fmt.Println("\n=== Analysis statistics ===")

		fmt.Printf("Total steps:   %d\n", stats.TotalSteps)
		fmt.Printf("Solver checks: %d\n", stats.SolverChecks)
		fmt.Printf("Elapsed:       %s\n", stats.Elapsed)

		fmt.Println("\n=== States statistics ===")
		fmt.Printf("Returned:    %d\n", counts[internal.StatusReturned])
		fmt.Printf("Error:       %d\n", counts[internal.StatusError])
		fmt.Printf("Cutoff:      %d\n", counts[internal.StatusCutoff])
		fmt.Printf("Unknown:     %d\n", counts[internal.StatusUnknown])
		fmt.Printf("Unsupported: %d\n", counts[internal.StatusUnsupported])
	}

}
