package memory

import (
	"go/types"
	"maps"
	"slices"

	"symbolic-execution-course/internal/symbolic"
)

const firstAllocatedID uint64 = 1 << 63

type Memory interface {
	Allocate(tpe types.Type) *symbolic.Ref

	AssignField(
		ref *symbolic.Ref,
		objectType types.Type,
		fieldIdx int,
		value symbolic.SymbolicExpression,
	)

	GetFieldValue(
		ref *symbolic.Ref,
		objectType types.Type,
		fieldIdx int,
	) symbolic.SymbolicExpression

	NewInputRef(name string) *symbolic.Ref

	Constraints() []symbolic.SymbolicExpression

	// arrays
	AllocateArray(elementType types.Type, length symbolic.SymbolicExpression) *symbolic.Ref

	AssignToArray(ref *symbolic.Ref, elementType types.Type, index, value symbolic.SymbolicExpression)

	GetFromArray(ref *symbolic.Ref, elementType types.Type, index symbolic.SymbolicExpression) symbolic.SymbolicExpression

	GetArrayLength(ref *symbolic.Ref) symbolic.SymbolicExpression

	// branching
	Clone() Memory
}

type SymbolicMemory struct {
	regions     map[RegionKey]region
	registry    *typeRegistry
	nextID      uint64
	constraints []symbolic.SymbolicExpression
}

var _ Memory = (*SymbolicMemory)(nil)

func NewSymbolicMemory() *SymbolicMemory {
	return &SymbolicMemory{
		regions:  make(map[RegionKey]region),
		registry: &typeRegistry{},
		nextID:   firstAllocatedID,
	}
}

func (mem *SymbolicMemory) allocateRef() *symbolic.Ref {
	if mem.nextID < firstAllocatedID {
		panic("reference space exhausted")
	}

	ref := symbolic.NewConcreteRef(mem.nextID)

	mem.nextID++

	return ref
}

// zero init object
func (mem *SymbolicMemory) Allocate(tpe types.Type) *symbolic.Ref {
	fieldCount := 1

	if arr, ok := tpe.Underlying().(*types.Array); ok {
		return mem.AllocateArray(
			arr.Elem(),
			symbolic.NewIntConstant(arr.Len()),
		)
	}

	if st, ok := tpe.Underlying().(*types.Struct); ok {
		fieldCount = st.NumFields()
	}

	if fieldCount == 0 {
		panic("zero size objects are not supported")
	}

	values := make(
		[]symbolic.SymbolicExpression,
		fieldCount,
	)

	for i := 0; i < fieldCount; i++ {
		values[i] = zeroValue(fieldType(tpe, i))
	}

	ref := mem.allocateRef()

	for i, value := range values {
		mem.AssignField(ref, tpe, i, value)
	}

	return ref
}

func (mem *SymbolicMemory) AssignField(
	ref *symbolic.Ref,
	objectType types.Type,
	fieldIdx int,
	value symbolic.SymbolicExpression,
) {
	if ref == nil {
		panic("reference expression cannot be nil")
	}

	key, r := mem.fieldRegion(objectType, fieldIdx)

	r.current = symbolic.NewArrayStore(
		r.current,
		ref,
		value,
	)

	mem.regions[key] = r
}

func (mem *SymbolicMemory) GetFieldValue(
	ref *symbolic.Ref,
	objectType types.Type,
	fieldIdx int,
) symbolic.SymbolicExpression {
	if ref == nil {
		panic("reference expression cannot be nil")
	}

	_, r := mem.fieldRegion(objectType, fieldIdx)

	value := symbolic.NewArraySelect(
		r.current,
		ref,
	)

	if value.Type() == symbolic.RefType {
		initialValue := symbolic.NewArraySelect(
			r.initial,
			ref,
		)

		mem.addInputRefConstraint(initialValue)

		return symbolic.NewRef(value)
	}

	return value
}

func (mem *SymbolicMemory) NewInputRef(name string) *symbolic.Ref {
	ref := symbolic.NewSymbolicRef(name)

	mem.addInputRefConstraint(ref)

	return ref
}

func (mem *SymbolicMemory) addInputRefConstraint(ref symbolic.SymbolicExpression) {
	condition := symbolic.NewBinaryOperation(
		symbolic.NewRefAddress(ref),
		symbolic.NewMachineIntConstant(
			firstAllocatedID,
			symbolic.Uint64Type,
		),
		symbolic.LT,
	)

	mem.constraints = append(
		mem.constraints,
		condition,
	)
}

func (mem *SymbolicMemory) Constraints() []symbolic.SymbolicExpression {
	return slices.Clone(mem.constraints)
}

func (mem *SymbolicMemory) Clone() Memory {
	return &SymbolicMemory{
		regions:     maps.Clone(mem.regions),
		registry:    mem.registry,
		nextID:      mem.nextID,
		constraints: slices.Clone(mem.constraints),
	}
}
