package memory

import (
	"fmt"

	"symbolic-execution-course/internal/symbolic"
)

func zeroValue(tpe symbolic.ExpressionType) symbolic.SymbolicExpression {
	if tpe.IsInteger() {
		return symbolic.NewMachineIntConstant(0, tpe)
	}

	if tpe.IsFloat() {
		return symbolic.NewFloatConstant(0, tpe)
	}

	switch tpe {
	case symbolic.BoolType:
		return symbolic.NewBoolConstant(false)

	case symbolic.StringType:
		return symbolic.NewStringConstant("")

	case symbolic.RefType:
		return symbolic.NewNullRef()

	default:
		panic(fmt.Sprintf("unsupported zero value type: %s", tpe))
	}
}
