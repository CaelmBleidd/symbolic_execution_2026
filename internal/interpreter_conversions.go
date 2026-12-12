package internal

import (
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) interpretConvert(instr *ssa.Convert) []Interpreter {

	operand := interpreter.resolveExpression(instr.X)

	if operand == nil {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve conversion operand",
		)
	}

	targetType, ok := resolveType(instr.Type())

	if !ok ||
		!operand.Type().IsNumeric() ||
		!targetType.IsNumeric() {

		return interpreter.stop(
			StatusUnsupported,
			"unsupported type conversion",
		)
	}

	if operand.Type().IsFloat() &&
		targetType.IsInteger() {

		return interpreter.interpretFloatToIntConversion(
			instr,
			operand,
			targetType,
		)
	}

	result := symbolic.NewConversion(
		operand,
		targetType,
	)

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = result

	interpreter.advance()

	return []Interpreter{*interpreter}
}

func (interpreter *Interpreter) interpretFloatToIntConversion(
	instr *ssa.Convert,
	operand symbolic.SymbolicExpression,
	targetType symbolic.ExpressionType,
) []Interpreter {

	validCondition := symbolic.NewFloatToIntCheck(
		operand,
		targetType,
	)

	invalidCondition := symbolic.NewLogicalOperation(
		[]symbolic.SymbolicExpression{
			validCondition,
		},
		symbolic.NOT,
	)

	states := make([]Interpreter, 0, 2)

	normalState, keepNormal := interpreter.forkWithCondition(validCondition)

	if keepNormal {

		if normalState.Status == StatusActive {

			result := symbolic.NewConversion(
				operand,
				targetType,
			)

			frame := normalState.currentFrame()
			frame.LocalMemory[instr.Name()] = result

			normalState.advance()
		}

		states = append(states, normalState)
	}

	unsupportedState, keepUnsupported := interpreter.forkWithCondition(invalidCondition)

	if keepUnsupported {

		if unsupportedState.Status == StatusActive {

			unsupportedState.Status = StatusUnsupported
			unsupportedState.Reason =
				"implementation-dependent float-to-integer conversion"
		}

		states = append(states, unsupportedState)
	}

	return states
}

func (interpreter *Interpreter) interpretChangeType(instr *ssa.ChangeType) []Interpreter {

	operand := interpreter.resolveExpression(instr.X)

	if operand == nil {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve change-type operand",
		)
	}

	targetType, ok := resolveType(instr.Type())

	if !ok || targetType != operand.Type() {

		return interpreter.stop(
			StatusUnsupported,
			"unsupported change-type operation",
		)
	}

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = operand

	interpreter.advance()

	return []Interpreter{*interpreter}
}
