package translator

import (
	"fmt"
	"math"
	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func (zt *Z3Translator) VisitFloatConstant(expr *symbolic.FloatConstant) interface{} {
	sort := zt.floatSort(expr.Type())
	value := expr.Value

	switch {
	case math.IsNaN(value):
		return zt.ctx.FloatNaN(sort)

	case math.IsInf(value, 0):
		return zt.ctx.FloatInf(sort, math.Signbit(value))

	case value == 0:
		return zt.ctx.FloatZero(sort, math.Signbit(value))
	}

	if expr.Type() == symbolic.Float32Type {
		return zt.ctx.FromFloat32(
			float32(value),
			sort,
		)
	}

	return zt.ctx.FromFloat64(
		float64(value),
		sort,
	)
}

func (zt *Z3Translator) VisitFloatNegation(expr *symbolic.FloatNegation) interface{} {

	operand := expr.Operand.Accept(zt).(z3.Float)

	return operand.Neg()
}

func (zt *Z3Translator) VisitConversion(expr *symbolic.Conversion) interface{} {
	sourceType := expr.Operand.Type()
	targetType := expr.TargetType

	value := expr.Operand.Accept(zt)

	switch {
	// integer -> integer
	case sourceType.IsInteger() &&
		targetType.IsInteger():
		return zt.convertInteger(
			value.(z3.BV),
			sourceType,
			targetType,
		)

	// integer -> float
	case sourceType.IsInteger() &&
		targetType.IsFloat():

		integer := value.(z3.BV)

		_, signed, _ := sourceType.IntegerInfo()

		sort := zt.floatSort(targetType)

		if signed {
			return integer.SToFloat(sort)
		}

		return integer.UToFloat(sort)

	// float -> float
	case sourceType.IsFloat() &&
		targetType.IsFloat():

		return value.(z3.Float).ToFloat(
			zt.floatSort(targetType),
		)

	// float -> integer
	case sourceType.IsFloat() &&
		targetType.IsInteger():

		return zt.convertFloatToInteger(
			value.(z3.Float),
			targetType,
		)

	default:
		panic(fmt.Sprintf(
			"unsupported conversion: %s -> %s",
			sourceType,
			targetType,
		))
	}
}

func (zt *Z3Translator) VisitFloatToIntCheck(expr *symbolic.FloatToIntCheck) interface{} {

	value := expr.Operand.Accept(zt).(z3.Float)

	bits, signed, _ := expr.TargetType.IntegerInfo()

	truncated := value.Round(z3.RoundToZero)

	var lower, upper float64

	if signed {
		upper = math.Ldexp(1, bits-1)
		lower = -upper
	} else {
		lower = 0
		upper = math.Ldexp(1, bits)
	}

	sourceType := expr.Operand.Type()

	minValue := zt.VisitFloatConstant(
		symbolic.NewFloatConstant(lower, sourceType),
	).(z3.Float)

	maxValue := zt.VisitFloatConstant(
		symbolic.NewFloatConstant(upper, sourceType),
	).(z3.Float)

	return truncated.GE(minValue).And(
		truncated.LT(maxValue),
	)
}

func (zt *Z3Translator) VisitStringConstant(expr *symbolic.StringConstant) interface{} {

	return fmt.Errorf(
		"SMT translation of strings is not supported",
	)
}

func (zt *Z3Translator) floatSort(
	exprType symbolic.ExpressionType,
) z3.Sort {

	ebits, sbits, ok := exprType.FloatInfo()

	if !ok {
		panic("expected floating-point type")
	}

	return zt.ctx.FloatSort(ebits, sbits)
}

func (zt *Z3Translator) translateFloatBinaryOperation(
	expr *symbolic.BinaryOperation,
	left, right z3.Float,
) interface{} {

	switch expr.Operator {

	case symbolic.ADD:
		return left.Add(right)

	case symbolic.SUB:
		return left.Sub(right)

	case symbolic.MUL:
		return left.Mul(right)

	case symbolic.DIV:
		return left.Div(right)

	case symbolic.EQ:
		return left.IEEEEq(right)

	case symbolic.NE:
		return left.IEEEEq(right).Not()

	case symbolic.LT:
		return left.LT(right)

	case symbolic.LE:
		return left.LE(right)

	case symbolic.GT:
		return left.GT(right)

	case symbolic.GE:
		return left.GE(right)

	default:
		panic(fmt.Sprintf("unsupported floating-point operator: %s", expr.Operator))
	}
}

// integer -> integer
func (zt *Z3Translator) convertInteger(
	value z3.BV,
	sourceType symbolic.ExpressionType,
	targetType symbolic.ExpressionType,
) z3.BV {

	sourceBits, signed, _ :=
		sourceType.IntegerInfo()

	targetBits, _, _ :=
		targetType.IntegerInfo()

	switch {

	case targetBits > sourceBits:

		extraBits := targetBits - sourceBits

		if signed {
			return value.SignExtend(extraBits)
		}

		return value.ZeroExtend(extraBits)

	case targetBits < sourceBits:

		return value.Extract(
			targetBits-1,
			0,
		)

	default:
		return value
	}
}

func (zt *Z3Translator) convertFloatToInteger(
	value z3.Float,
	targetType symbolic.ExpressionType,
) z3.BV {

	bits, signed, _ := targetType.IntegerInfo()

	oldMode := zt.ctx.SetRoundingMode(
		z3.RoundToZero,
	)

	defer zt.ctx.SetRoundingMode(oldMode)

	if signed {
		return value.ToSBV(bits)
	}

	return value.ToUBV(bits)
}
