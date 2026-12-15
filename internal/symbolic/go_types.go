package symbolic

import (
	"go/types"
)

// maps Go type to symbolic types
func ResolveType(t types.Type) (ExpressionType, bool) {

	if t == nil {
		return 0, false
	}

	basic, ok := t.Underlying().(*types.Basic)

	if !ok {
		return 0, false
	}

	switch basic.Kind() {
	case types.Int, types.UntypedInt:
		return IntType, true

	case types.Int8:
		return Int8Type, true

	case types.Int16:
		return Int16Type, true

	case types.Int32, types.UntypedRune:
		return Int32Type, true

	case types.Int64:
		return Int64Type, true

	case types.Uint:
		return UintType, true

	case types.Uint8:
		return Uint8Type, true

	case types.Uint16:
		return Uint16Type, true

	case types.Uint32:
		return Uint32Type, true

	case types.Uint64:
		return Uint64Type, true

	case types.Uintptr:
		return UintptrType, true

	case types.Bool, types.UntypedBool:
		return BoolType, true

	case types.Float32:
		return Float32Type, true

	case types.Float64, types.UntypedFloat:
		return Float64Type, true

	case types.String, types.UntypedString:
		return StringType, true

	default:
		return 0, false
	}
}
