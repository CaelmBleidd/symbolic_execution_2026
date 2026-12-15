package memory

import (
	"fmt"
	"go/types"

	"symbolic-execution-course/internal/symbolic"
)

type RegionKind int

const (
	FieldRegion RegionKind = iota
	ArrayDataRegion
	ArrayLengthRegion
)

type RegionKey struct {
	Kind       RegionKind
	TypeID     int
	FieldIndex int
}

type region struct {
	initial *symbolic.ArrayVariable
	current symbolic.SymbolicExpression
}

type typeRegistry struct {
	objectTypes []types.Type
}

func (r *typeRegistry) id(tpe types.Type) int {
	for i, existing := range r.objectTypes {
		if types.Identical(existing, tpe) {
			return i
		}
	}

	id := len(r.objectTypes)
	r.objectTypes = append(r.objectTypes, tpe)

	return id
}

func scalarType(tpe types.Type) symbolic.ExpressionType {
	if _, ok := tpe.Underlying().(*types.Pointer); ok {
		return symbolic.RefType
	}

	if result, ok := symbolic.ResolveType(tpe); ok {
		return result
	}

	panic(fmt.Sprintf("unsupported memory value type: %s", tpe))
}

func fieldType(objectType types.Type, fieldIdx int) symbolic.ExpressionType {
	if st, ok := objectType.Underlying().(*types.Struct); ok {
		if fieldIdx < 0 || fieldIdx >= st.NumFields() {
			panic("invalid struct field index")
		}

		return scalarType(st.Field(fieldIdx).Type())
	}

	if fieldIdx != 0 {
		panic("invalid primitive field index")
	}

	return scalarType(objectType)
}

func (mem *SymbolicMemory) getRegion(key RegionKey, sort symbolic.Sort) region {
	if existing, ok := mem.regions[key]; ok {
		if !existing.initial.Sort().Equal(sort) {
			panic("region sort mismatch")
		}

		return existing
	}

	name := fmt.Sprintf(
		"heap_%d_%d_%d",
		key.Kind,
		key.TypeID,
		key.FieldIndex,
	)

	initial := symbolic.NewArrayVariable(name, sort)

	result := region{
		initial: initial,
		current: initial,
	}

	mem.regions[key] = result

	return result
}

func (mem *SymbolicMemory) fieldRegion(objectType types.Type, fieldIdx int) (RegionKey, region) {
	tpe := fieldType(objectType, fieldIdx)

	key := RegionKey{
		Kind:       FieldRegion,
		TypeID:     mem.registry.id(objectType),
		FieldIndex: fieldIdx,
	}

	sort := symbolic.NewArraySort(
		symbolic.RefType,
		symbolic.ScalarSort(tpe),
	)

	return key, mem.getRegion(key, sort)
}

func (mem *SymbolicMemory) arrayDataRegion(elementType types.Type) (RegionKey, region) {
	key := RegionKey{
		Kind:   ArrayDataRegion,
		TypeID: mem.registry.id(elementType),
	}

	rowSort := symbolic.NewArraySort(
		symbolic.IntType,
		symbolic.ScalarSort(scalarType(elementType)),
	)

	sort := symbolic.NewArraySort(symbolic.RefType, rowSort)

	return key, mem.getRegion(key, sort)
}

func (mem *SymbolicMemory) arrayLengthRegion() (RegionKey, region) {
	key := RegionKey{Kind: ArrayLengthRegion}

	sort := symbolic.NewArraySort(
		symbolic.RefType,
		symbolic.ScalarSort(symbolic.IntType),
	)

	return key, mem.getRegion(key, sort)
}
