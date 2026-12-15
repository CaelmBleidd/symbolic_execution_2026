package internal

import (
	"fmt"
	"go/constant"
	"go/types"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) resolveExpression(
	value ssa.Value,
) symbolic.SymbolicExpression {

	frame := interpreter.currentFrame()

	switch v := value.(type) {

	case *ssa.Const:
		return resolveConstant(v)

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

func resolveConstant(value *ssa.Const) symbolic.SymbolicExpression {
	if value.Value == nil {
		return nil
	}

	exprType, ok := resolveType(value.Type())

	if !ok {
		return nil
	}

	// converting numeric constants to float if they are float
	if exprType.IsFloat() {

		switch value.Value.Kind() {
		case constant.Int, constant.Float:
		default:
			return nil
		}

		if exprType == symbolic.Float32Type {

			n, _ := constant.Float32Val(value.Value)

			return symbolic.NewFloatConstant(
				float64(n),
				exprType,
			)
		}

		n, _ := constant.Float64Val(value.Value)

		return symbolic.NewFloatConstant(
			n,
			exprType,
		)
	}

	switch value.Value.Kind() {

	case constant.Int:

		_, signed, ok := exprType.IntegerInfo()

		if !ok {
			return nil
		}

		if signed {

			n, fits := constant.Int64Val(value.Value)

			if !fits {
				return nil
			}

			return symbolic.NewMachineIntConstant(
				uint64(n),
				exprType,
			)
		}

		n, fits := constant.Uint64Val(value.Value)

		if !fits {
			return nil
		}

		return symbolic.NewMachineIntConstant(
			n,
			exprType,
		)

	case constant.Bool:
		return symbolic.NewBoolConstant(
			constant.BoolVal(value.Value),
		)

	case constant.String:
		return symbolic.NewStringConstant(
			constant.StringVal(value.Value),
		)

	default:
		return nil
	}
}

func resolveType(t types.Type) (symbolic.ExpressionType, bool) {
	return symbolic.ResolveType(t)
}

// utils functions
func parameterKey(index int) string {
	return fmt.Sprintf("param:%d", index)
}
