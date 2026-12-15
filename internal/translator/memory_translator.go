package translator

import (
	"fmt"
	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func (zt *Z3Translator) VisitRef(expr *symbolic.Ref) interface{} {
	return expr.Address().Accept(zt)
}

func (zt *Z3Translator) VisitArrayVariable(expr *symbolic.ArrayVariable) interface{} {
	return zt.ctx.Const(
		expr.Name,
		zt.translateSort(expr.Sort()),
	).(z3.Array)
}

func (zt *Z3Translator) VisitConstantArray(expr *symbolic.ConstantArray) interface{} {
	domain := zt.translateSort(
		symbolic.ScalarSort(expr.Sort().IndexType()),
	)

	value := expr.Value.Accept(zt).(z3.Value)

	return zt.ctx.ConstArray(domain, value)
}

func (zt *Z3Translator) VisitArraySelect(expr *symbolic.ArraySelect) interface{} {
	array := expr.Array.Accept(zt).(z3.Array)
	index := expr.Index.Accept(zt).(z3.Value)

	return array.Select(index)
}

func (zt *Z3Translator) VisitArrayStore(expr *symbolic.ArrayStore) interface{} {
	array := expr.Array.Accept(zt).(z3.Array)
	index := expr.Index.Accept(zt).(z3.Value)
	value := expr.Value.Accept(zt).(z3.Value)

	return array.Store(index, value)
}

func (zt *Z3Translator) VisitRefAddress(expr *symbolic.RefAddress) interface{} {
	return expr.Reference.Accept(zt)
}

func (zt *Z3Translator) translateSort(sort symbolic.Sort) z3.Sort {
	exprType := sort.Type()

	if exprType == symbolic.ArrayType {
		domain := zt.translateSort(
			symbolic.ScalarSort(sort.IndexType()),
		)

		rangeSort := zt.translateSort(
			sort.ElementSort(),
		)

		return zt.ctx.ArraySort(domain, rangeSort)
	}

	if bits, _, ok := exprType.IntegerInfo(); ok {
		return zt.ctx.BVSort(bits)
	}

	if exprType.IsFloat() {
		return zt.floatSort(exprType)
	}

	switch exprType {
	case symbolic.BoolType:
		return zt.ctx.BoolSort()

	case symbolic.RefType:
		return zt.ctx.BVSort(symbolic.RefBits)

	case symbolic.StringType:
		return zt.ctx.BVSort(64)

	default:
		panic(fmt.Sprintf(
			"unsupported sort: %s",
			sort,
		))
	}
}
