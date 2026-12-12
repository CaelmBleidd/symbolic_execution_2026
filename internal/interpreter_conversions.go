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

	return interpreter.complete(instr, result)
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

	result := symbolic.NewConversion(operand, targetType)

	return interpreter.completeChecked(
		instr,
		result,
		validCondition,
		StatusUnsupported,
		"implementation dependent float to integer conversion",
	)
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

	return interpreter.complete(instr, operand)
}
