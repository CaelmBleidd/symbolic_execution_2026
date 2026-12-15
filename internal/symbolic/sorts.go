package symbolic

import "fmt"

type Sort struct {
	kind      ExpressionType
	indexType ExpressionType
	element   *Sort
}

func ScalarSort(t ExpressionType) Sort {
	if !t.IsNumeric() &&
		t != BoolType &&
		t != RefType &&
		t != StringType {

		panic(fmt.Sprintf("unsupported scalar sort: %s", t))
	}

	return Sort{
		kind: t,
	}
}

func NewArraySort(indexType ExpressionType, element Sort) Sort {
	// Validate the index type.
	ScalarSort(indexType)

	return Sort{
		kind:      ArrayType,
		indexType: indexType,
		element:   &element,
	}
}

func (s Sort) Type() ExpressionType {
	return s.kind
}

func (s Sort) IndexType() ExpressionType {
	if s.kind != ArrayType {
		panic("expected array sort")
	}

	return s.indexType
}

func (s Sort) ElementSort() Sort {
	if s.kind != ArrayType {
		panic("expected array sort")
	}

	return *s.element
}

func (s Sort) Equal(other Sort) bool {
	if s.kind != other.kind {
		return false
	}

	if s.kind != ArrayType {
		return true
	}

	return s.indexType == other.indexType &&
		s.element.Equal(*other.element)
}

func (s Sort) String() string {
	if s.kind != ArrayType {
		return s.kind.String()
	}

	return fmt.Sprintf(
		"Array(%s, %s)",
		s.indexType,
		s.element,
	)
}

func SortOf(expr SymbolicExpression) Sort {
	if expr == nil {
		panic("expression cannot be nil")
	}

	if typed, ok := expr.(interface{ Sort() Sort }); ok {
		return typed.Sort()
	}

	return ScalarSort(expr.Type())
}
