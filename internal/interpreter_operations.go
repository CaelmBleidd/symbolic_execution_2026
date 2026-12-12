package internal

import (
	"fmt"
	"go/token"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) interpretBinaryOperation(instr *ssa.BinOp) []Interpreter {

	left := interpreter.resolveExpression(instr.X)
	right := interpreter.resolveExpression(instr.Y)

	if left == nil || right == nil {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve binary operands",
		)
	}

	if left.Type() == symbolic.BoolType &&
		right.Type() == symbolic.BoolType {

		return interpreter.interpretBooleanBinaryOperation(
			instr,
			left,
			right,
		)
	}

	if left.Type() == symbolic.StringType &&
		right.Type() == symbolic.StringType {

		return interpreter.interpretStringBinaryOperation(
			instr,
			left,
			right,
		)
	}

	if !left.Type().IsNumeric() ||
		!right.Type().IsNumeric() {

		return interpreter.stop(
			StatusUnsupported,
			"unsupported binary operand types",
		)
	}

	op, ok := resolveBinaryOperator(instr.Op)

	if !ok {
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf(
				"unsupported binary operator: %s",
				instr.Op,
			),
		)
	}

	// integer shifts
	if op == symbolic.SHL || op == symbolic.SHR {

		if !left.Type().IsInteger() ||
			!right.Type().IsInteger() {

			return interpreter.stop(
				StatusUnsupported,
				"shift requires integer operands",
			)
		}

		return interpreter.interpretShift(
			instr,
			left,
			right,
			op,
		)
	}

	if left.Type() != right.Type() {
		return interpreter.stop(
			StatusUnsupported,
			"incompatible numeric operand types",
		)
	}

	// float arithmetic
	if left.Type().IsFloat() {

		switch op {
		case symbolic.ADD, symbolic.SUB,
			symbolic.MUL, symbolic.DIV,
			symbolic.EQ, symbolic.NE,
			symbolic.LT, symbolic.LE,
			symbolic.GT, symbolic.GE:

		default:
			return interpreter.stop(
				StatusUnsupported,
				"unsupported float operator",
			)
		}

	} else if op == symbolic.DIV || op == symbolic.MOD {

		return interpreter.interpretDivision(
			instr,
			left,
			right,
			op,
		)
	}

	result := symbolic.NewBinaryOperation(
		left,
		right,
		op,
	)

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = result

	interpreter.advance()

	return []Interpreter{*interpreter}
}

func resolveBinaryOperator(
	op token.Token,
) (symbolic.BinaryOperator, bool) {

	switch op {

	case token.ADD:
		return symbolic.ADD, true

	case token.SUB:
		return symbolic.SUB, true

	case token.MUL:
		return symbolic.MUL, true

	case token.QUO:
		return symbolic.DIV, true

	case token.REM:
		return symbolic.MOD, true

	case token.EQL:
		return symbolic.EQ, true

	case token.NEQ:
		return symbolic.NE, true

	case token.LSS:
		return symbolic.LT, true

	case token.LEQ:
		return symbolic.LE, true

	case token.GTR:
		return symbolic.GT, true

	case token.GEQ:
		return symbolic.GE, true

	case token.AND:
		return symbolic.BITAND, true

	case token.OR:
		return symbolic.BITOR, true

	case token.XOR:
		return symbolic.BITXOR, true

	case token.AND_NOT:
		return symbolic.BITANDNOT, true

	case token.SHL:
		return symbolic.SHL, true

	case token.SHR:
		return symbolic.SHR, true

	default:
		return 0, false
	}
}

func (interpreter *Interpreter) interpretBooleanBinaryOperation(instr *ssa.BinOp,
	left symbolic.SymbolicExpression,
	right symbolic.SymbolicExpression,
) []Interpreter {
	var result symbolic.SymbolicExpression

	switch instr.Op {

	case token.EQL, token.NEQ:
		leftImpliesRight := symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{left, right},
			symbolic.IMPLIES,
		)

		rightImpliesLeft := symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{right, left},
			symbolic.IMPLIES,
		)

		result = symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{
				leftImpliesRight,
				rightImpliesLeft,
			},
			symbolic.AND,
		)

		if instr.Op == token.NEQ {
			result = symbolic.NewLogicalOperation(
				[]symbolic.SymbolicExpression{result},
				symbolic.NOT,
			)
		}

	default:
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf(
				"unsupported boolean operator: %s",
				instr.Op,
			),
		)
	}

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = result

	interpreter.advance()

	return []Interpreter{*interpreter}

}

func (interpreter *Interpreter) interpretUnaryOperation(
	instr *ssa.UnOp,
) []Interpreter {

	operand := interpreter.resolveExpression(instr.X)

	if operand == nil {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve unary operand",
		)
	}

	var result symbolic.SymbolicExpression

	switch instr.Op {

	// -x
	case token.SUB:
		if operand.Type().IsFloat() {

			result = symbolic.NewFloatNegation(operand)

		} else if operand.Type().IsInteger() {

			zero := symbolic.NewMachineIntConstant(
				0,
				operand.Type(),
			)

			result = symbolic.NewBinaryOperation(
				zero,
				operand,
				symbolic.SUB,
			)
		} else {
			return interpreter.stop(
				StatusUnsupported,
				"arithmetic negation requires numeric operand",
			)
		}

	// !x
	case token.NOT:

		if operand.Type() != symbolic.BoolType {
			return interpreter.stop(
				StatusUnsupported,
				"logical negation requires bool operand",
			)
		}

		result = symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{operand},
			symbolic.NOT,
		)

	// ^x
	case token.XOR:

		if !operand.Type().IsInteger() {
			return interpreter.stop(
				StatusUnsupported,
				"bitwise complement requires integer operand",
			)
		}

		allOnes := symbolic.NewMachineIntConstant(
			^uint64(0),
			operand.Type(),
		)

		result = symbolic.NewBinaryOperation(
			allOnes,
			operand,
			symbolic.SUB,
		)

	default:
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf(
				"unsupported unary operator: %s",
				instr.Op,
			),
		)
	}

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = result

	interpreter.advance()

	return []Interpreter{*interpreter}
}

// division interpretation
func (interpreter *Interpreter) interpretDivision(
	instr *ssa.BinOp,
	left symbolic.SymbolicExpression,
	right symbolic.SymbolicExpression,
	op symbolic.BinaryOperator,
) []Interpreter {
	zero := symbolic.NewMachineIntConstant(
		0,
		right.Type(),
	)

	zeroCondition := symbolic.NewBinaryOperation(
		right,
		zero,
		symbolic.EQ,
	)

	nonZeroCondition := symbolic.NewBinaryOperation(
		right,
		zero,
		symbolic.NE,
	)

	states := make([]Interpreter, 0, 2)

	normalState, keepNormal := interpreter.forkWithCondition(
		nonZeroCondition,
	)

	// ok
	if keepNormal {
		if normalState.Status == StatusActive {
			result := symbolic.NewBinaryOperation(left, right, op)

			frame := normalState.currentFrame()
			frame.LocalMemory[instr.Name()] = result

			normalState.advance()
		}

		states = append(states, normalState)
	}

	// error: division by 0
	errorState, keepError := interpreter.forkWithCondition(zeroCondition)

	if keepError {
		if errorState.Status == StatusActive {
			errorState.Status = StatusError
			errorState.Reason = "integer divided by zero"
		}

		states = append(states, errorState)
	}

	return states
}

// shift handling
func (interpreter *Interpreter) interpretShift(
	instr *ssa.BinOp,
	left symbolic.SymbolicExpression,
	right symbolic.SymbolicExpression,
	op symbolic.BinaryOperator,
) []Interpreter {

	_, signed, _ := right.Type().IntegerInfo()

	completeShift := func(state *Interpreter) {

		result := symbolic.NewBinaryOperation(
			left,
			right,
			op,
		)

		frame := state.currentFrame()
		frame.LocalMemory[instr.Name()] = result

		state.advance()
	}

	if !signed {
		completeShift(interpreter)

		return []Interpreter{*interpreter}
	}

	zero := symbolic.NewMachineIntConstant(
		0,
		right.Type(),
	)

	normalCondition := symbolic.NewBinaryOperation(
		right,
		zero,
		symbolic.GE,
	)

	errorCondition := symbolic.NewBinaryOperation(
		right,
		zero,
		symbolic.LT,
	)

	states := make([]Interpreter, 0, 2)

	normalState, keepNormal := interpreter.forkWithCondition(normalCondition)

	if keepNormal {
		if normalState.Status == StatusActive {
			completeShift(&normalState)
		}

		states = append(states, normalState)
	}

	errorState, keepError := interpreter.forkWithCondition(errorCondition)

	if keepError {
		if errorState.Status == StatusActive {
			errorState.Status = StatusError
			errorState.Reason = "negative shift count"
		}

		states = append(states, errorState)
	}

	return states
}

func (interpreter *Interpreter) interpretStringBinaryOperation(
	instr *ssa.BinOp,
	left, right symbolic.SymbolicExpression,
) []Interpreter {

	l, leftOK := left.(*symbolic.StringConstant)
	r, rightOK := right.(*symbolic.StringConstant)

	if !leftOK || !rightOK {
		return interpreter.stop(
			StatusUnsupported,
			"symbolic strings are not supported",
		)
	}

	var result symbolic.SymbolicExpression

	switch instr.Op {

	case token.ADD:
		result = symbolic.NewStringConstant(l.Value + r.Value)

	case token.EQL:
		result = symbolic.NewBoolConstant(l.Value == r.Value)

	case token.NEQ:
		result = symbolic.NewBoolConstant(l.Value != r.Value)

	case token.LSS:
		result = symbolic.NewBoolConstant(l.Value < r.Value)

	case token.LEQ:
		result = symbolic.NewBoolConstant(l.Value <= r.Value)

	case token.GTR:
		result = symbolic.NewBoolConstant(l.Value > r.Value)

	case token.GEQ:
		result = symbolic.NewBoolConstant(l.Value >= r.Value)

	default:
		return interpreter.stop(
			StatusUnsupported,
			"unsupported string operator",
		)
	}

	frame := interpreter.currentFrame()
	frame.LocalMemory[instr.Name()] = result

	interpreter.advance()

	return []Interpreter{*interpreter}
}
