package internal

import (
	"fmt"
	"slices"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

// jump to another block
func (interpreter *Interpreter) jump(block *ssa.BasicBlock) {
	frame := interpreter.currentFrame()

	frame.PrevBlock = frame.Block
	frame.Block = block
	frame.InstrIndex = 0
	frame.pendingPhi = nil
}

func (interpreter *Interpreter) interpretReturn(
	instr *ssa.Return,
) []Interpreter {
	frame := interpreter.currentFrame()

	switch len(instr.Results) {

	case 0:
		// no return value

	case 1:
		frame.ReturnValue = interpreter.resolveExpression(instr.Results[0])

		if frame.ReturnValue == nil {
			return interpreter.stop(
				StatusUnsupported,
				"cannot resolve return value",
			)
		}

	default:
		return interpreter.stop(
			StatusUnsupported,
			"multiple return values are not supported",
		)
	}

	return interpreter.stop(StatusReturned, "")
}

// if interpretation
func (interpreter *Interpreter) interptretIf(instr *ssa.If) []Interpreter {
	condition := interpreter.resolveExpression(instr.Cond)

	if condition == nil ||
		condition.Type() != symbolic.BoolType {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve branch condition",
		)
	}

	negatedCond := symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{condition}, symbolic.NOT)

	states := make([]Interpreter, 0, 2)

	// true branch
	trueState, keepTrue := interpreter.forkWithCondition(condition)

	if keepTrue {
		if trueState.Status == StatusActive {
			trueState.jump(instr.Block().Succs[0])
		}

		states = append(states, trueState)
	}

	// false branch
	falseState, keepFalse := interpreter.forkWithCondition(
		negatedCond,
	)

	if keepFalse {
		if falseState.Status == StatusActive {
			falseState.jump(instr.Block().Succs[1])
		}

		states = append(states, falseState)
	}

	return states
}

func (interpreter *Interpreter) forkWithCondition(condition symbolic.SymbolicExpression) (Interpreter, bool) {

	state := interpreter.fork()

	state.PathCondition = symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{
		interpreter.PathCondition,
		condition,
	},
		symbolic.AND,
	)

	sat, err := state.Analyser.isSAT(state.PathCondition)

	if err != nil {
		if err == errAnalysisTimeout {
			state.Status = StatusCutoff
		} else {
			state.Status = StatusUnknown
		}

		state.Reason = err.Error()

		return state, true
	}

	return state, sat
}

// phi handling
func (interpreter *Interpreter) preparePhiValues() error {
	frame := interpreter.currentFrame()

	predIndex := slices.Index(
		frame.Block.Preds,
		frame.PrevBlock,
	)

	if predIndex == -1 {
		return fmt.Errorf(
			"cannot find predecessor for block %d",
			frame.Block.Index,
		)
	}

	values := make(map[string]symbolic.SymbolicExpression)

	for _, elem := range frame.Block.Instrs {
		phi, ok := elem.(*ssa.Phi)

		// All 'phi's instruction at the start of the block.
		// So when we see another block then break. No more 'phi's instructions
		if !ok {
			break
		}

		if predIndex >= len(phi.Edges) {
			return fmt.Errorf(
				"invalid predecessor index for phi %s",
				phi.Name(),
			)
		}

		operand := phi.Edges[predIndex]

		value := interpreter.resolveExpression(operand)

		if value == nil {
			return fmt.Errorf(
				"cannot resolve operand for phi %s",
				phi.Name(),
			)
		}

		values[phi.Name()] = value
	}

	frame.pendingPhi = values

	return nil
}

func (interpreter *Interpreter) interpretPhi(
	instr *ssa.Phi,
) []Interpreter {

	frame := interpreter.currentFrame()

	if frame.InstrIndex == 0 {
		if err := interpreter.preparePhiValues(); err != nil {
			return interpreter.stop(
				StatusUnsupported,
				err.Error(),
			)
		}
	}

	if _, exists := frame.pendingPhi[instr.Name()]; !exists {
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf(
				"missing prepared value for phi %s",
				instr.Name(),
			),
		)
	}

	interpreter.advance()

	if _, ok := interpreter.nextInstruction().(*ssa.Phi); !ok {

		for name, value := range frame.pendingPhi {
			frame.LocalMemory[name] = value
		}

		frame.pendingPhi = nil
	}

	return []Interpreter{*interpreter}
}

func (interpreter *Interpreter) interpretMakeInterface(instr *ssa.MakeInterface) []Interpreter {

	for _, ref := range *instr.Referrers() {
		if _, ok := ref.(*ssa.Panic); !ok {
			return interpreter.stop(
				StatusUnsupported,
				"unsupported interface usage",
			)
		}
	}

	interpreter.advance()

	return []Interpreter{*interpreter}
}

func (interpreter *Interpreter) completeChecked(
	instr ssa.Value,
	result symbolic.SymbolicExpression,
	validCondition symbolic.SymbolicExpression,
	failureStatus ExecutionStatus,
	reason string,
) []Interpreter {
	states := make([]Interpreter, 0, 2)

	normalState, keepNormal := interpreter.forkWithCondition(validCondition)

	if keepNormal {
		if normalState.Status == StatusActive {
			states = append(
				states,
				normalState.complete(instr, result)...,
			)
		} else {
			states = append(states, normalState)
		}
	}

	invalidCondition := symbolic.NewLogicalOperation(
		[]symbolic.SymbolicExpression{validCondition},
		symbolic.NOT,
	)

	failureState, keepFailure :=
		interpreter.forkWithCondition(invalidCondition)

	if keepFailure {
		if failureState.Status == StatusActive {
			failureState.Status = failureStatus
			failureState.Reason = reason
		}

		states = append(states, failureState)
	}

	return states
}
