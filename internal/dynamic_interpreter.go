package internal

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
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

// jump to another block
func (interpreter *Interpreter) jump(block *ssa.BasicBlock) {
	frame := interpreter.currentFrame()

	frame.PrevBlock = frame.Block
	frame.Block = block
	frame.InstrIndex = 0
	frame.pendingPhi = nil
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

func (interpreter *Interpreter) interpretDynamically(element ssa.Instruction) []Interpreter {
	interpreter.Steps++

	switch instr := element.(type) {

	case *ssa.BinOp:
		return interpreter.interpretBinaryOperation(instr)

	case *ssa.UnOp:
		return interpreter.interpretUnaryOperation(instr)

	case *ssa.If:
		return interpreter.interptretIf(instr)

	case *ssa.Jump:
		interpreter.jump(instr.Block().Succs[0])

		return []Interpreter{*interpreter}

	case *ssa.Phi:
		return interpreter.interpretPhi(instr)

	case *ssa.Return:
		return interpreter.interpretReturn(instr)

	case *ssa.Convert:
		return interpreter.interpretConvert(instr)

	case *ssa.ChangeType:
		return interpreter.interpretChangeType(instr)

	case *ssa.MakeInterface:
		return interpreter.interpretMakeInterface(instr)

	case *ssa.Panic:
		return interpreter.stop(StatusError, "explicit panic")

	default:
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf("unsupported instruction: %T", instr),
		)
	}
}

func (interpreter *Interpreter) resolveExpression(
	value ssa.Value,
) symbolic.SymbolicExpression {

	frame := interpreter.currentFrame()

	switch v := value.(type) {

	case *ssa.Const:
		if v.Value == nil {
			return nil
		}

		exprType, ok := resolveType(v.Type())

		if !ok {
			return nil
		}

		// converting numeric constants to float if they are float
		if exprType.IsFloat() {

			switch v.Value.Kind() {
			case constant.Int, constant.Float:
			default:
				return nil
			}

			if exprType == symbolic.Float32Type {

				n, _ := constant.Float32Val(v.Value)

				return symbolic.NewFloatConstant(
					float64(n),
					exprType,
				)
			}

			n, _ := constant.Float64Val(v.Value)

			return symbolic.NewFloatConstant(
				n,
				exprType,
			)
		}

		switch v.Value.Kind() {

		case constant.Int:

			_, signed, ok := exprType.IntegerInfo()

			if !ok {
				return nil
			}

			if signed {

				n, fits := constant.Int64Val(v.Value)

				if !fits {
					return nil
				}

				return symbolic.NewMachineIntConstant(
					uint64(n),
					exprType,
				)
			}

			n, fits := constant.Uint64Val(v.Value)

			if !fits {
				return nil
			}

			return symbolic.NewMachineIntConstant(
				n,
				exprType,
			)

		case constant.Bool:
			return symbolic.NewBoolConstant(
				constant.BoolVal(v.Value),
			)

		case constant.String:
			return symbolic.NewStringConstant(
				constant.StringVal(v.Value),
			)

		default:
			return nil
		}

	case *ssa.Parameter:
		for i, param := range frame.Function.Params {
			if param == v {
				return frame.LocalMemory[parameterKey(i)]
			}
		}

		return nil

	case ssa.Instruction:
		return frame.LocalMemory[value.Name()]

	default:
		return nil
	}
}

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
		trueState.jump(instr.Block().Succs[0])

		states = append(states, trueState)
	}

	// false branch
	falseState, keepFalse := interpreter.forkWithCondition(
		negatedCond,
	)

	if keepFalse {
		falseState.jump(instr.Block().Succs[1])

		states = append(states, falseState)
	}

	return states
}

// maps Go type to symbolic types
func resolveType(t types.Type) (
	symbolic.ExpressionType,
	bool,
) {

	basic, ok := t.Underlying().(*types.Basic)

	if !ok {
		return 0, false
	}

	switch basic.Kind() {
	case types.Int, types.UntypedInt:
		return symbolic.IntType, true

	case types.Int8:
		return symbolic.Int8Type, true

	case types.Int16:
		return symbolic.Int16Type, true

	case types.Int32, types.UntypedRune:
		return symbolic.Int32Type, true

	case types.Int64:
		return symbolic.Int64Type, true

	case types.Uint:
		return symbolic.UintType, true

	case types.Uint8:
		return symbolic.Uint8Type, true

	case types.Uint16:
		return symbolic.Uint16Type, true

	case types.Uint32:
		return symbolic.Uint32Type, true

	case types.Uint64:
		return symbolic.Uint64Type, true

	case types.Uintptr:
		return symbolic.UintptrType, true

	case types.Bool, types.UntypedBool:
		return symbolic.BoolType, true

	case types.Float32:
		return symbolic.Float32Type, true

	case types.Float64, types.UntypedFloat:
		return symbolic.Float64Type, true

	case types.String, types.UntypedString:
		return symbolic.StringType, true

	default:
		return 0, false
	}
}

func (interpreter *Interpreter) fork() Interpreter {
	result := *interpreter

	result.CallStack = slices.Clone(interpreter.CallStack)

	for i := range result.CallStack {
		result.CallStack[i].LocalMemory = maps.Clone(interpreter.CallStack[i].LocalMemory)
		result.CallStack[i].pendingPhi = maps.Clone(interpreter.CallStack[i].pendingPhi)
	}

	return result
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

// utils functions
func parameterKey(index int) string {
	return fmt.Sprintf("param:%d", index)
}
