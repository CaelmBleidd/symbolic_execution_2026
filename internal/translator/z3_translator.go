// Package translator содержит реализацию транслятора в Z3
package translator

import (
	"fmt"
	"math/big"
	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

// Z3Translator транслирует символьные выражения в Z3 формулы
type Z3Translator struct {
	ctx    *z3.Context
	config *z3.Config
	vars   map[string]z3.Value // Кэш переменных
}

const defaultSolverTimeoutMs = 5000

// NewZ3Translator создаёт новый экземпляр Z3 транслятора
func NewZ3Translator() *Z3Translator {
	config := z3.NewContextConfig()
	config.SetUint("timeout", defaultSolverTimeoutMs)

	ctx := z3.NewContext(config)
	ctx.SetRoundingMode(z3.RoundToNearestEven)

	return &Z3Translator{
		ctx:    ctx,
		config: config,
		vars:   make(map[string]z3.Value),
	}
}

// GetContext возвращает Z3 контекст
func (zt *Z3Translator) GetContext() interface{} {
	return zt.ctx
}

// Reset сбрасывает состояние транслятора
func (zt *Z3Translator) Reset() {
	zt.vars = make(map[string]z3.Value)
}

func (zt *Z3Translator) SetTimeout(timeoutMs uint) {
	zt.ctx.Config().SetUint("timeout", timeoutMs)
}

// Close освобождает ресурсы
func (zt *Z3Translator) Close() {
	// Z3 контекст закрывается автоматически
}

// TranslateExpression транслирует символьное выражение в Z3
func (zt *Z3Translator) TranslateExpression(expr symbolic.SymbolicExpression) (interface{}, error) {

	if expr == nil {
		return nil, fmt.Errorf("nil symbolic expression")
	}

	result := expr.Accept(zt)

	if err, ok := result.(error); ok {
		return nil, err
	}

	return result, nil
}

// TODO: Реализуйте следующие методы в рамках домашнего задания

// VisitVariable транслирует символьную переменную в Z3
func (zt *Z3Translator) VisitVariable(expr *symbolic.SymbolicVariable) interface{} {
	if value, exists := zt.vars[expr.Name]; exists {
		return value
	}

	value := zt.createZ3Variable(expr.Name, expr.Type())

	zt.vars[expr.Name] = value

	return value
	// Подсказки:
	// - Используйте zt.ctx.IntConst(name) для int переменных
	// - Используйте zt.ctx.BoolConst(name) для bool переменных
	// - Храните переменные в zt.vars для повторного использования
}

// VisitIntConstant транслирует целочисленную константу в Z3
func (zt *Z3Translator) VisitIntConstant(expr *symbolic.IntConstant) interface{} {
	bits, _, ok := expr.Type().IntegerInfo()

	if !ok {
		panic("expected integer expression type")
	}

	sort := zt.ctx.BVSort(bits)

	value := new(big.Int).SetUint64(expr.Bits)

	return zt.ctx.FromBigInt(
		value,
		sort,
	).(z3.BV)
}

// VisitBoolConstant транслирует булеву константу в Z3
func (zt *Z3Translator) VisitBoolConstant(expr *symbolic.BoolConstant) interface{} {
	return zt.ctx.FromBool(expr.Value)
}

// VisitBinaryOperation транслирует бинарную операцию в Z3
func (zt *Z3Translator) VisitBinaryOperation(
	expr *symbolic.BinaryOperation,
) interface{} {

	leftValue := expr.Left.Accept(zt)
	rightValue := expr.Right.Accept(zt)

	if expr.Left.Type().IsFloat() {
		return zt.translateFloatBinaryOperation(
			expr,
			leftValue.(z3.Float),
			rightValue.(z3.Float),
		)
	}

	left := leftValue.(z3.BV)
	right := rightValue.(z3.BV)

	_, signed, ok := expr.Left.Type().IntegerInfo()

	if !ok {
		panic("expected integer operands")
	}

	switch expr.Operator {

	// arithmetic ops
	case symbolic.ADD:
		return left.Add(right)

	case symbolic.SUB:
		return left.Sub(right)

	case symbolic.MUL:
		return left.Mul(right)

	case symbolic.DIV:
		if signed {
			return left.SDiv(right)
		}

		return left.UDiv(right)

	case symbolic.MOD:
		if signed {
			return left.SRem(right)
		}

		return left.URem(right)

	// equality
	case symbolic.EQ:
		return left.Eq(right)

	case symbolic.NE:
		return left.NE(right)

	// comparisons
	case symbolic.LT:
		if signed {
			return left.SLT(right)
		}

		return left.ULT(right)

	case symbolic.LE:
		if signed {
			return left.SLE(right)
		}

		return left.ULE(right)

	case symbolic.GT:
		if signed {
			return left.SGT(right)
		}

		return left.UGT(right)

	case symbolic.GE:
		if signed {
			return left.SGE(right)
		}

		return left.UGE(right)

	// bitwise ops
	case symbolic.BITAND:
		return left.And(right)

	case symbolic.BITOR:
		return left.Or(right)

	case symbolic.BITXOR:
		return left.Xor(right)

	case symbolic.BITANDNOT:
		return left.And(right.Not())

	// shift operations
	case symbolic.SHL, symbolic.SHR:
		return zt.translateShift(
			expr,
			left,
			right,
		)

	default:
		panic(fmt.Sprintf(
			"unsupported binary operator: %s",
			expr.Operator,
		))
	}

	// Подсказки по операциям в Z3:
	// - Арифметические: left.Add(right), left.Sub(right), left.Mul(right), left.Div(right)
	// - Сравнения: left.Eq(right), left.LT(right), left.LE(right), etc.
	// - Приводите типы: left.(z3.Int), right.(z3.Int) для int операций
}

func equality[T interface {
	Eq(T) z3.Bool
	NE(T) z3.Bool
}](
	left, right T,
	notEqual bool,
) z3.Bool {
	if notEqual {
		return left.NE(right)
	}
	return left.Eq(right)
}

// VisitLogicalOperation транслирует логическую операцию в Z3
func (zt *Z3Translator) VisitLogicalOperation(expr *symbolic.LogicalOperation) interface{} {
	operands := make([]z3.Bool, len(expr.Operands))

	for i, operand := range expr.Operands {
		value := operand.Accept(zt)

		boolValue, ok := value.(z3.Bool)
		if !ok {
			panic(fmt.Sprintf(
				"logical operand %d is not bool",
				i,
			))
		}

		operands[i] = boolValue
	}

	switch expr.Operator {
	case symbolic.AND:
		return operands[0].And(operands[1:]...)

	case symbolic.OR:
		return operands[0].Or(operands[1:]...)

	case symbolic.NOT:
		return operands[0].Not()

	case symbolic.IMPLIES:
		return operands[0].Implies(operands[1])

	default:
		panic(fmt.Sprintf(
			"unsupported logical operator: %s",
			expr.Operator,
		))
	}

	// Подсказки:
	// - AND: zt.ctx.And(operands...)
	// - OR: zt.ctx.Or(operands...)
	// - NOT: operand.Not() (для единственного операнда)
	// - IMPLIES: antecedent.Implies(consequent)
}

// Вспомогательные методы

// createZ3Variable создаёт Z3 переменную соответствующего типа
func (zt *Z3Translator) createZ3Variable(name string, exprType symbolic.ExpressionType) z3.Value {

	if bits, _, ok := exprType.IntegerInfo(); ok {
		return zt.ctx.BVConst(name, bits)
	}

	if exprType.IsFloat() {
		return zt.ctx.Const(
			name,
			zt.floatSort(exprType),
		).(z3.Float)
	}

	switch exprType {

	case symbolic.BoolType:
		return zt.ctx.BoolConst(name)

	default:
		panic(fmt.Sprintf(
			"unsupported symbolic type: %s",
			exprType,
		))
	}
}

// castToZ3Type приводит значение к нужному Z3 типу
func (zt *Z3Translator) castToZ3Type(
	value interface{},
	targetType symbolic.ExpressionType,
) (z3.Value, error) {

	if bits, _, ok := targetType.IntegerInfo(); ok {

		v, ok := value.(z3.BV)

		if !ok {
			return nil, fmt.Errorf(
				"expected z3.BV, got %T",
				value,
			)
		}

		if v.Sort().BVSize() != bits {
			return nil, fmt.Errorf(
				"expected %d-bit vector",
				bits,
			)
		}

		return v, nil
	}

	switch targetType {

	case symbolic.BoolType:

		v, ok := value.(z3.Bool)

		if !ok {
			return nil, fmt.Errorf(
				"expected z3.Bool, got %T",
				value,
			)
		}

		return v, nil

	default:
		return nil, fmt.Errorf(
			"unsupported symbolic type: %s",
			targetType,
		)
	}
}

// shift translation
func (zt *Z3Translator) translateShift(expr *symbolic.BinaryOperation, left, right z3.BV) z3.BV {
	leftBits, signed, _ := expr.Left.Type().IntegerInfo()

	rightBits, _, _ := expr.Right.Type().IntegerInfo()

	width := max(leftBits, rightBits)

	// extend left operand to the common width
	if leftBits < width {

		if expr.Operator == symbolic.SHR && signed {
			left = left.SignExtend(width - leftBits)
		} else {
			left = left.ZeroExtend(width - leftBits)
		}
	}

	// extend the not negative shift count
	if rightBits < width {
		right = right.ZeroExtend(width - rightBits)
	}

	var result z3.BV

	switch expr.Operator {

	case symbolic.SHL:
		result = left.Lsh(right)

	case symbolic.SHR:

		if signed {
			result = left.SRsh(right)
		} else {
			result = left.URsh(right)
		}

	default:
		panic("unsupported shift operator")
	}

	// restore the width of the left operand
	if width > leftBits {
		result = result.Extract(leftBits-1, 0)
	}

	return result
}
