package translator

import (
	"fmt"
	"math/big"
	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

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

func (zt *Z3Translator) translateIntegerBinaryOperation(
	expr *symbolic.BinaryOperation,
	left, right z3.BV,
) interface{} {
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
