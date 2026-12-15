package symbolic

import (
	"fmt"
	"strconv"
)

type FloatConstant struct {
	Value    float64
	ExprType ExpressionType
}

func NewFloatConstant(value float64, exprType ExpressionType) *FloatConstant {
	if !exprType.IsFloat() {
		panic("expected floating point type")
	}

	if exprType == Float32Type {
		value = float64(float32(value))
	}

	return &FloatConstant{
		Value:    value,
		ExprType: exprType,
	}
}

func (fc *FloatConstant) Type() ExpressionType {
	return fc.ExprType
}

func (fc *FloatConstant) String() string {
	bits := 64

	if fc.ExprType == Float32Type {
		bits = 32
	}

	return strconv.FormatFloat(
		fc.Value,
		'g',
		-1,
		bits,
	)
}

func (fc *FloatConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitFloatConstant(fc)
}

// float negation
type FloatNegation struct {
	Operand SymbolicExpression
}

func NewFloatNegation(op SymbolicExpression) *FloatNegation {

	if op == nil || !op.Type().IsFloat() {
		panic("expected floating-point operand")
	}

	return &FloatNegation{
		Operand: op,
	}
}

func (fn *FloatNegation) Type() ExpressionType {
	return fn.Operand.Type()
}

func (fn *FloatNegation) String() string {
	return fmt.Sprintf("(-%s)", fn.Operand)
}

func (fn *FloatNegation) Accept(visitor Visitor) interface{} {
	return visitor.VisitFloatNegation(fn)
}

// symbolic conversion type
type Conversion struct {
	Operand    SymbolicExpression
	TargetType ExpressionType
}

func NewConversion(
	operand SymbolicExpression,
	targetType ExpressionType,
) *Conversion {
	if operand == nil ||
		!operand.Type().IsNumeric() ||
		!targetType.IsNumeric() {

		panic(fmt.Sprintf("expected numeric conversion, got operand %s, targetType %s", operand.Type(), targetType))
	}

	return &Conversion{
		Operand:    operand,
		TargetType: targetType,
	}
}

func (c *Conversion) Type() ExpressionType {
	return c.TargetType
}

func (c *Conversion) String() string {
	return fmt.Sprintf(
		"%s(%s)",
		c.TargetType,
		c.Operand,
	)
}

func (c *Conversion) Accept(visitor Visitor) interface{} {
	return visitor.VisitConversion(c)
}

// check float -> int conversion
type FloatToIntCheck struct {
	Operand    SymbolicExpression
	TargetType ExpressionType
}

func NewFloatToIntCheck(
	operand SymbolicExpression,
	targetType ExpressionType,
) *FloatToIntCheck {

	if operand == nil ||
		!operand.Type().IsFloat() ||
		!targetType.IsInteger() {

		panic("expected float-to-integer conversion")
	}

	return &FloatToIntCheck{
		Operand:    operand,
		TargetType: targetType,
	}
}

func (c *FloatToIntCheck) Type() ExpressionType {
	return BoolType
}

func (c *FloatToIntCheck) String() string {
	return fmt.Sprintf(
		"fits(%s, %s)",
		c.Operand,
		c.TargetType,
	)
}

func (c *FloatToIntCheck) Accept(visitor Visitor) interface{} {
	return visitor.VisitFloatToIntCheck(c)
}
