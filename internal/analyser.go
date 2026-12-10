package internal

import (
	"container/heap"
	"fmt"
	"symbolic-execution-course/internal/translator"

	ssabuilder "symbolic-execution-course/internal/ssa"

	"golang.org/x/tools/go/ssa"
)

const MaxTotalSteps = 1000

type Analyser struct {
	Package      *ssa.Package
	StatesQueue  PriorityQueue
	PathSelector PathSelector
	Results      []Interpreter
	Z3Translator *translator.Z3Translator
}

func Analyse(source string, functionName string) []Interpreter {
	builder := ssabuilder.NewBuilder()

	function, err := builder.ParseAndBuildSSA(source, functionName)
	if err != nil {
		panic(fmt.Errorf("failed to build SSA: %w", err))
	}

	analyser := &Analyser{
		Package:      function.Pkg,
		StatesQueue:  make(PriorityQueue, 0),
		PathSelector: &BfsPathSelector{},
		Results:      make([]Interpreter, 0),
	}
	heap.Init(&analyser.StatesQueue)

	initialState := newInterpreter(analyser, function)
	analyser.addState(initialState)

	analyser.run(MaxTotalSteps)

	return analyser.Results
}

func (analyser *Analyser) run(maxSteps int) {
	totalSteps := 0

	for analyser.StatesQueue.Len() > 0 &&
		totalSteps < maxSteps {
		item := heap.Pop(&analyser.StatesQueue).(*Item)
		state := item.value

		instruction := state.nextInstruction()

		if instruction == nil {
			state.Status = StatusUnsupported
			state.Reason = "invalid execution position"

			analyser.addState(state)
			continue
		}

		printInstruction(totalSteps, instruction)

		newStates := state.interpretDynamically(instruction)

		totalSteps++

		for _, newState := range newStates {
			analyser.addState(newState)
		}
	}

	// Saving unexplored states when budged is reached its limit
	for analyser.StatesQueue.Len() > 0 {
		item := heap.Pop(&analyser.StatesQueue).(*Item)

		state := item.value
		state.Status = StatusCutoff
		state.Reason = "execution limit reached"
		analyser.Results = append(analyser.Results, state)
	}
}

func (analyser *Analyser) addState(state Interpreter) {
	if state.Status != StatusActive {
		analyser.Results = append(analyser.Results, state)
		return
	}

	priority := analyser.PathSelector.CalculatePriority(state)

	heap.Push(&analyser.StatesQueue, &Item{
		value:    state,
		priority: priority,
	})
}

func printInstruction(step int, instruction ssa.Instruction) {
	fmt.Printf("[Step %d] Block %d: ",
		step, instruction.Block().Index)

	if value, ok := instruction.(ssa.Value); ok {
		fmt.Printf("%s = %s\n", value.Name(), instruction)
	} else {
		fmt.Println(instruction)
	}
}
