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

// utils functions
func parameterKey(index int) string {
	return fmt.Sprintf("param:%d", index)
}
