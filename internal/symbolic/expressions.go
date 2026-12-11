// Package symbolic содержит конкретные реализации символьных выражений
package symbolic

import (
	"fmt"
	"strings"
)

// SymbolicExpression - базовый интерфейс для всех символьных выражений
type SymbolicExpression interface {
	// Type возвращает тип выражения
	Type() ExpressionType

	// String возвращает строковое представление выражения
	String() string

	// Accept принимает visitor для обхода дерева выражений
	Accept(visitor Visitor) interface{}
}

// SymbolicVariable представляет символьную переменную
type SymbolicVariable struct {
	Name     string
	ExprType ExpressionType
}

// NewSymbolicVariable создаёт новую символьную переменную
func NewSymbolicVariable(name string, exprType ExpressionType) *SymbolicVariable {
	return &SymbolicVariable{
		Name:     name,
		ExprType: exprType,
	}
}

// Type возвращает тип переменной
func (sv *SymbolicVariable) Type() ExpressionType {
	return sv.ExprType
}

// String возвращает строковое представление переменной
func (sv *SymbolicVariable) String() string {
	return sv.Name
}

// Accept реализует Visitor pattern
func (sv *SymbolicVariable) Accept(visitor Visitor) interface{} {
	return visitor.VisitVariable(sv)
}

// IntConstant представляет целочисленную константу
type IntConstant struct {
	Bits     uint64
	exprType ExpressionType
}

// NewIntConstant создаёт новую целочисленную константу
func NewIntConstant(value int64) *IntConstant {
	return NewMachineIntConstant(
		uint64(value),
		IntType,
	)
}

// Type возвращает тип константы
func (ic *IntConstant) Type() ExpressionType {
	return ic.exprType
}

// String возвращает строковое представление константы
func (ic *IntConstant) String() string {
	_, signed, _ := ic.exprType.IntegerInfo()

	if signed {
		return fmt.Sprintf("%d", ic.SignedValue())
	}

	return fmt.Sprintf("%d", ic.Bits)
}

// Accept реализует Visitor pattern
func (ic *IntConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitIntConstant(ic)
}

func NewMachineIntConstant(value uint64, exprType ExpressionType) *IntConstant {

	bits, _, ok := exprType.IntegerInfo()

	if !ok {
		panic("expected integer expression type")
	}

	// Keep only the bits belonging to the target type.
	if bits < 64 {
		mask := (uint64(1) << bits) - 1
		value &= mask
	}

	return &IntConstant{
		Bits:     value,
		exprType: exprType,
	}
}

func (ic *IntConstant) SignedValue() int64 {
	bits, _, ok := ic.exprType.IntegerInfo()

	if !ok {
		panic("expected integer expression type")
	}

	shift := uint(64 - bits)

	return int64(ic.Bits<<shift) >> shift
}

// BoolConstant представляет булеву константу
type BoolConstant struct {
	Value bool
}

// NewBoolConstant создаёт новую булеву константу
func NewBoolConstant(value bool) *BoolConstant {
	return &BoolConstant{Value: value}
}

// Type возвращает тип константы
func (bc *BoolConstant) Type() ExpressionType {
	return BoolType
}

// String возвращает строковое представление константы
func (bc *BoolConstant) String() string {
	return fmt.Sprintf("%t", bc.Value)
}

// Accept реализует Visitor pattern
func (bc *BoolConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitBoolConstant(bc)
}

// BinaryOperation представляет бинарную операцию
type BinaryOperation struct {
	Left     SymbolicExpression
	Right    SymbolicExpression
	Operator BinaryOperator
}

// TODO: Реализуйте следующие методы в рамках домашнего задания

// NewBinaryOperation создаёт новую бинарную операцию
func NewBinaryOperation(left, right SymbolicExpression, op BinaryOperator) *BinaryOperation {
	if left == nil || right == nil {
		panic("binary operation operands cannot be nil")
	}
	leftType := left.Type()
	rightType := right.Type()
	switch op {

	// Integer arithmetic, comparison and bitwise operations.
	case ADD, SUB, MUL, DIV, MOD,
		EQ, NE, LT, LE, GT, GE,
		BITAND, BITOR, BITXOR, BITANDNOT:

		if !leftType.IsInteger() ||
			leftType != rightType {

			panic(fmt.Sprintf(
				"operator %s requires matching integer types, got %s and %s",
				op,
				leftType,
				rightType,
			))
		}

	// Shift operands may have different integer types.
	case SHL, SHR:

		if !leftType.IsInteger() ||
			!rightType.IsInteger() {

			panic(fmt.Sprintf(
				"operator %s requires integer operands",
				op,
			))
		}

	default:
		panic(fmt.Sprintf(
			"unsupported binary operator: %s",
			op,
		))
	}

	return &BinaryOperation{
		Left:     left,
		Right:    right,
		Operator: op,
	}
}

// Type возвращает результирующий тип операции
func (bo *BinaryOperation) Type() ExpressionType {
	switch bo.Operator {

	case ADD, SUB, MUL, DIV, MOD,
		BITAND, BITOR, BITXOR, BITANDNOT,
		SHL, SHR:

		return bo.Left.Type()

	case EQ, NE, LT, LE, GT, GE:

		return BoolType

	default:
		panic(fmt.Sprintf(
			"unknown binary operator: %s",
			bo.Operator,
		))
	}
}

// String возвращает строковое представление операции
func (bo *BinaryOperation) String() string {
	return fmt.Sprintf(
		"(%s %s %s)",
		bo.Left.String(),
		bo.Operator.String(),
		bo.Right.String(),
	)
}

// Accept реализует Visitor pattern
func (bo *BinaryOperation) Accept(visitor Visitor) interface{} {
	return visitor.VisitBinaryOperation(bo)
}

// LogicalOperation представляет логическую операцию
type LogicalOperation struct {
	Operands []SymbolicExpression
	Operator LogicalOperator
}

// NewLogicalOperation создаёт новую логическую операцию
func NewLogicalOperation(operands []SymbolicExpression, op LogicalOperator) *LogicalOperation {
	switch op {
	case NOT:
		if len(operands) != 1 {
			panic("\"NOT\" operand requires only one operand!")
		}

	case IMPLIES:
		if len(operands) != 2 {
			panic("\"IMPLES\", \"AND\", \"OR\" requires exactly two operands")
		}

	case AND, OR:
		if len(operands) < 2 {
			panic(fmt.Sprintf("%s requires at least two operands", op.String()))
		}

	// TODO: ternary operator
	default:
		panic(fmt.Sprintf("Unknown operator: %s", op.String()))
	}

	for _, operand := range operands {
		if operand == nil {
			panic("LogicalExpression operand cannot be nil!")
		}

		if operand.Type() != BoolType {
			panic(fmt.Sprintf("LogicalExpression operand requires BoolType operands, got %s", operand.Type()))
		}
	}

	return &LogicalOperation{
		Operands: append([]SymbolicExpression(nil), operands...),
		Operator: op,
	}
}

// Type возвращает тип логической операции (всегда bool)
func (lo *LogicalOperation) Type() ExpressionType {
	return BoolType
}

// String возвращает строковое представление логической операции
func (lo *LogicalOperation) String() string {
	switch lo.Operator {
	case NOT:
		return "!" + lo.Operands[0].String()

	case AND, OR, IMPLIES:
		parts := make([]string, len(lo.Operands))

		for i, operand := range lo.Operands {
			parts[i] = operand.String()
		}

		separator := " " + lo.Operator.String() + " "

		return "(" + strings.Join(parts, separator) + ")"

	default:
		panic(fmt.Sprintf("Unlnown logical operator: %d", lo.Operator))
	}
}

// Accept реализует Visitor pattern
func (lo *LogicalOperation) Accept(visitor Visitor) interface{} {
	return visitor.VisitLogicalOperation(lo)
}

// Операторы для бинарных выражений
type BinaryOperator int

const (
	// Арифметические операторы
	ADD BinaryOperator = iota
	SUB
	MUL
	DIV
	MOD

	// Операторы сравнения
	EQ // равно
	NE // не равно
	LT // меньше
	LE // меньше или равно
	GT // больше
	GE // больше или равно

	// bitwise ops
	BITAND
	BITOR
	BITXOR
	BITANDNOT

	// shift operators
	SHL
	SHR
)

// String возвращает строковое представление оператора
func (op BinaryOperator) String() string {
	switch op {
	case ADD:
		return "+"
	case SUB:
		return "-"
	case MUL:
		return "*"
	case DIV:
		return "/"
	case MOD:
		return "%"
	case EQ:
		return "=="
	case NE:
		return "!="
	case LT:
		return "<"
	case LE:
		return "<="
	case GT:
		return ">"
	case GE:
		return ">="
	case BITAND:
		return "&"
	case BITOR:
		return "|"
	case BITXOR:
		return "^"
	case BITANDNOT:
		return "&^"
	case SHL:
		return "<<"
	case SHR:
		return ">>"
	default:
		return "unknown"
	}
}

// Логические операторы
type LogicalOperator int

const (
	AND LogicalOperator = iota
	OR
	NOT
	IMPLIES
)

// String возвращает строковое представление логического оператора
func (op LogicalOperator) String() string {
	switch op {
	case AND:
		return "&&"
	case OR:
		return "||"
	case NOT:
		return "!"
	case IMPLIES:
		return "=>"
	default:
		return "unknown"
	}
}

type Ref struct {
	// TODO: Выбрать и написать внутреннее представление символьной ссылки
}

func (ref *Ref) Type() ExpressionType {
	panic("не реализовано")
}

func (ref *Ref) String() string {
	panic("не реализовано")
}

func (ref *Ref) Accept(visitor Visitor) interface{} {
	panic("не реализовано")
}

// TODO: Добавьте дополнительные типы выражений по необходимости:
// - UnaryOperation (унарные операции: -x, !x)
// - ArrayAccess (доступ к элементам массива: arr[index])
// - FunctionCall (вызовы функций: f(x, y))
// - ConditionalExpression (тернарный оператор: condition ? true_expr : false_expr)
