package main

import (
	"fmt"
	"os"

	"symbolic-execution-course/internal"
)

func main() {
	source := `
package main
func testFunction() int {
	sum := 0

	for i := 0; i < 3; i++ {
		sum += i
	}

	return sum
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

		fmt.Printf("Local memory: %v\n", frame.LocalMemory)
		fmt.Printf("Return value: %v\n", frame.ReturnValue)

		if state.Reason != "" {
			fmt.Printf("Reason: %s\n", state.Reason)
		}
	}
}
