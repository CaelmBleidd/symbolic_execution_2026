// Package symbolic определяет базовые типы символьных выражений
package symbolic

// ExpressionType представляет тип символьного выражения
type ExpressionType int

const (
	IntType ExpressionType = iota
	BoolType
	ArrayType

	// signed integers
	Int8Type
	Int16Type
	Int32Type
	Int64Type

	// unsigned integers
	UintType
	Uint8Type
	Uint16Type
	Uint32Type
	Uint64Type
	UintptrType

	Float32Type
	Float64Type
	StringType

	RefType
)

const MachineWordBits = 64
const RefBits = 64

// String возвращает строковое представление типа
func (et ExpressionType) String() string {
	switch et {
	case IntType:
		return "int"
	case BoolType:
		return "bool"
	case ArrayType:
		return "array"
	case Int8Type:
		return "int8"
	case Int16Type:
		return "int16"
	case Int32Type:
		return "int32"
	case Int64Type:
		return "int64"
	case UintType:
		return "uint"
	case Uint8Type:
		return "uint8"
	case Uint16Type:
		return "uint16"
	case Uint32Type:
		return "uint32"
	case Uint64Type:
		return "uint64"
	case UintptrType:
		return "uintptr"
	case Float32Type:
		return "float32"
	case Float64Type:
		return "float64"
	case StringType:
		return "string"
	case RefType:
		return "ref"
	default:
		return "unknown"
	}
}

func (et ExpressionType) IntegerInfo() (
	bits int,
	signed bool,
	ok bool,
) {
	switch et {
	case IntType:
		return MachineWordBits, true, true

	case UintType, UintptrType:
		return MachineWordBits, false, true

	case Int8Type:
		return 8, true, true

	case Int16Type:
		return 16, true, true

	case Int32Type:
		return 32, true, true

	case Int64Type:
		return 64, true, true

	case Uint8Type:
		return 8, false, true

	case Uint16Type:
		return 16, false, true

	case Uint32Type:
		return 32, false, true

	case Uint64Type:
		return 64, false, true

	default:
		return 0, false, false
	}
}

func (et ExpressionType) IsInteger() bool {
	_, _, ok := et.IntegerInfo()

	return ok
}

func (et ExpressionType) FloatInfo() (
	ebits int,
	sbits int,
	ok bool,
) {
	switch et {
	case Float32Type:
		return 8, 24, true

	case Float64Type:
		return 11, 53, true

	default:
		return 0, 0, false
	}
}

func (et ExpressionType) IsFloat() bool {
	_, _, ok := et.FloatInfo()
	return ok
}

func (et ExpressionType) IsNumeric() bool {
	return et.IsInteger() || et.IsFloat()
}
