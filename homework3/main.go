package main

import (
	"fmt"
	"os"

	"symbolic-execution-course/internal"
)

func main() {
	source := `
package main
func testFunction(shift int64) int {
	if shift < 40 {
		return 1
	}

	if (0x77777777 << shift) == 0x77777770 {
		return 2
	}

	return 3
}
`
	results := internal.Analyse(source, "testFunction")

	if len(results) > 0 {
		fmt.Println("=== SSA ===")
		results[0].CallStack[0].Function.WriteTo(os.Stdout)
	}

	fmt.Printf("Total states: %d\n", len(results))

	for i, state := range results {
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
}
