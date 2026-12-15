package symbolic

import "fmt"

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
