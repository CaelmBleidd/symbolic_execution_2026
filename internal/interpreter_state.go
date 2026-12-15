package internal

import (
	"fmt"
	"maps"
	"slices"
	"symbolic-execution-course/internal/memory"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

type ExecutionStatus string

const (
	StatusActive      ExecutionStatus = "active"
	StatusReturned    ExecutionStatus = "returned"
	StatusCutoff      ExecutionStatus = "cutoff"
	StatusUnsupported ExecutionStatus = "unsupported"
	StatusUnknown     ExecutionStatus = "unknown"
	StatusError       ExecutionStatus = "error"
)

// describe a single execution state
type Interpreter struct {
	CallStack     []CallStackFrame
	Analyser      *Analyser
	PathCondition symbolic.SymbolicExpression
	Heap          memory.Memory

	Status ExecutionStatus
	Reason string
	Steps  int
}

// describe execution context of a function
type CallStackFrame struct {
	Function    *ssa.Function
	LocalMemory map[string]symbolic.SymbolicExpression
	ReturnValue symbolic.SymbolicExpression

	Block      *ssa.BasicBlock
	PrevBlock  *ssa.BasicBlock
	InstrIndex int

	pendingPhi map[string]symbolic.SymbolicExpression
}

func newInterpreter(
	analyser *Analyser,
	function *ssa.Function,
) Interpreter {
	state := Interpreter{
		Analyser:      analyser,
		PathCondition: symbolic.NewBoolConstant(true),
		Status:        StatusActive,

		CallStack: []CallStackFrame{
			{
				Function: function,
				LocalMemory: make(
					map[string]symbolic.SymbolicExpression,
				),
			},
		},
	}

	if len(function.Blocks) == 0 {
		state.Status = StatusUnsupported
		state.Reason = "function has no body"
		return state
	}

	frame := state.currentFrame()

	frame.Block = function.Blocks[0]
	frame.InstrIndex = 0

	// initialize symbolic function parametesr
	for i, param := range function.Params {
		exprType, ok := resolveType(param.Type())

		if !ok || exprType == symbolic.StringType {
			state.Status = StatusUnsupported
			state.Reason = fmt.Sprintf("unsupported parameter type: %s", param.Type())

			return state
		}

		frame.LocalMemory[parameterKey(i)] = symbolic.NewSymbolicVariable(fmt.Sprintf("arg%d", i), exprType)

	}

	return state
}

// current(last) function frame
func (interpreter *Interpreter) currentFrame() *CallStackFrame {
	return &interpreter.CallStack[len(interpreter.CallStack)-1]
}

// nextInstruction returns next ssa instruction.
func (interpreter *Interpreter) nextInstruction() ssa.Instruction {
	frame := interpreter.currentFrame()

	if frame.Block == nil ||
		frame.InstrIndex < 0 ||
		frame.InstrIndex >= len(frame.Block.Instrs) {
		return nil
	}

	return frame.Block.Instrs[frame.InstrIndex]
}

// moves execution to the next instruction
func (interpreter *Interpreter) advance() {
	interpreter.currentFrame().InstrIndex++
}

// stop
func (interpreter *Interpreter) stop(
	status ExecutionStatus,
	reason string,
) []Interpreter {
	interpreter.Status = status
	interpreter.Reason = reason

	return []Interpreter{*interpreter}
}

// fork
func (interpreter *Interpreter) fork() Interpreter {
	result := *interpreter

	result.CallStack = slices.Clone(interpreter.CallStack)

	for i := range result.CallStack {
		result.CallStack[i].LocalMemory = maps.Clone(interpreter.CallStack[i].LocalMemory)
		result.CallStack[i].pendingPhi = maps.Clone(interpreter.CallStack[i].pendingPhi)
	}

	return result
}

func (interpreter *Interpreter) complete(instr ssa.Value, result symbolic.SymbolicExpression) []Interpreter {
	interpreter.currentFrame().LocalMemory[instr.Name()] = result
	interpreter.advance()

	return []Interpreter{*interpreter}
}
