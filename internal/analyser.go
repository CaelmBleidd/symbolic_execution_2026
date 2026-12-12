package internal

import (
	"container/heap"
	"errors"
	"fmt"
	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"
	"time"

	ssabuilder "symbolic-execution-course/internal/ssa"

	"github.com/ebukreev/go-z3/z3"
	"golang.org/x/tools/go/ssa"
)

type Analyser struct {
	Package      *ssa.Package
	StatesQueue  PriorityQueue
	PathSelector PathSelector
	Results      []Interpreter
	Z3Translator *translator.Z3Translator
	Config       AnalysisConfig
	Stats        AnalysisStats

	deadline time.Time
}

var errAnalysisTimeout = errors.New("analysis timeout reached")

func Analyse(source string, functionName string) []Interpreter {
	return AnalyseWithConfig(
		source,
		functionName,
		DefaultAnalysisConfig(),
	)
}

func AnalyseWithConfig(source string, functionName string, config AnalysisConfig) []Interpreter {

	builder := ssabuilder.NewBuilder()

	function, err := builder.ParseAndBuildSSA(
		source,
		functionName,
	)

	if err != nil {
		panic(fmt.Errorf("failed to build SSA: %w", err))
	}

	return AnalyseFunction(function, config)
}

func AnalyseFunction(function *ssa.Function, config AnalysisConfig) []Interpreter {

	if config.MaxTotalSteps <= 0 {
		panic("MaxTotalSteps must be positive")
	}

	if config.SolverTimeoutMs == 0 {
		config.SolverTimeoutMs = DefaultAnalysisConfig().SolverTimeoutMs
	}

	if config.AnalysisTimeout == 0 {
		config.AnalysisTimeout = DefaultAnalysisConfig().AnalysisTimeout
	}

	if config.AnalysisTimeout < 0 {
		panic("AnalysisTimeout must be positive")
	}

	startedAt := time.Now()

	analyser := &Analyser{
		Package:      function.Pkg,
		StatesQueue:  make(PriorityQueue, 0),
		PathSelector: &BfsPathSelector{},
		Results:      make([]Interpreter, 0),
		Z3Translator: translator.NewZ3Translator(),
		Config:       config,
		deadline:     startedAt.Add(config.AnalysisTimeout),
	}

	analyser.Z3Translator.SetTimeout(config.SolverTimeoutMs)

	heap.Init(&analyser.StatesQueue)

	initialState := newInterpreter(analyser, function)

	analyser.addState(initialState)
	analyser.run()

	analyser.Stats.Elapsed = time.Since(startedAt)

	return analyser.Results
}

func (analyser *Analyser) run() {
	for analyser.StatesQueue.Len() > 0 &&
		analyser.Stats.TotalSteps < analyser.Config.MaxTotalSteps &&
		time.Now().Before(analyser.deadline) {

		item := heap.Pop(&analyser.StatesQueue).(*Item)
		state := item.value

		instruction := state.nextInstruction()

		if instruction == nil {
			state.Status = StatusUnsupported
			state.Reason = "invalid execution position"

			analyser.addState(state)
			continue
		}

		printInstruction(analyser.Stats.TotalSteps, instruction)

		newStates := state.interpretDynamically(instruction)

		analyser.Stats.TotalSteps++

		for _, newState := range newStates {
			analyser.addState(newState)
		}
	}

	reason := "execution limit reached"

	if !time.Now().Before(analyser.deadline) {
		reason = errAnalysisTimeout.Error()
	}

	// Saving unexplored states when budged is reached its limit
	for analyser.StatesQueue.Len() > 0 {
		item := heap.Pop(&analyser.StatesQueue).(*Item)

		state := item.value
		state.Status = StatusCutoff
		state.Reason = reason
		analyser.Results = append(analyser.Results, state)
	}
}

func (analyser *Analyser) addState(state Interpreter) {
	if state.Status != StatusActive {
		analyser.Results = append(analyser.Results, state)
		return
	}

	priority := analyser.PathSelector.CalculatePriority(state)

	heap.Push(
		&analyser.StatesQueue,
		&Item{
			value:    state,
			priority: priority,
		},
	)
}

func (analyser *Analyser) isSAT(condition symbolic.SymbolicExpression) (bool, error) {

	if condition == nil || condition.Type() != symbolic.BoolType {
		return false, fmt.Errorf("invalid path condition")
	}

	if time.Until(analyser.deadline) <= 0 {
		return false, errAnalysisTimeout
	}

	// fmt.Printf(
	// 	"[Step %d] Translating path condition...\n",
	// 	analyser.Stats.TotalSteps,
	// )

	value, err := analyser.Z3Translator.TranslateExpression(condition)

	if err != nil {
		return false, err
	}

	// fmt.Printf("Translation completed: %s\n", time.Since(start))

	constraint, ok := value.(z3.Bool)
	if !ok {
		return false, fmt.Errorf("expected z3.Bool, got %T", value)
	}

	remaining := time.Until(analyser.deadline)
	if remaining <= 0 {
		return false, errAnalysisTimeout
	}

	timeoutMs := min(
		analyser.Config.SolverTimeoutMs,
		uint(max(1, remaining.Milliseconds())),
	)

	ctx := analyser.Z3Translator.GetContext().(*z3.Context)

	// fmt.Println("Creating solver...")

	analyser.Z3Translator.SetTimeout(timeoutMs)
	defer analyser.Z3Translator.SetTimeout(analyser.Config.SolverTimeoutMs)

	// TODO: push, pop ctx
	solver := z3.NewSolver(ctx)

	solver.Assert(constraint)

	analyser.Stats.SolverChecks++

	// fmt.Printf(
	// 	"Solver check #%d started...\n",
	// 	analyser.Stats.SolverChecks,
	// )

	// fmt.Printf(
	// 	"Solver request: %s\n",
	// 	solver.String(),
	// )
	// fmt.Println("(check-sat)")

	sat, err := solver.Check()

	if err != nil && err.Error() == "timeout" &&
		time.Until(analyser.deadline) <= 0 {
		return false, errAnalysisTimeout
	}

	// fmt.Printf(
	// 	"Solver check completed: sat=%v, err=%v, elapsed=%s\n",
	// 	sat,
	// 	err,
	// 	time.Since(start),
	// )

	return sat, err
}

// debug funcitons
func printInstruction(step int, instruction ssa.Instruction) {
	fmt.Printf("[Step %d] Block %d: ",
		step, instruction.Block().Index)

	if value, ok := instruction.(ssa.Value); ok {
		fmt.Printf("%s = %s\n", value.Name(), instruction)
	} else {
		fmt.Println(instruction)
	}
}
