package symbolic

import "fmt"

type ArrayVariable struct {
	Name string
	sort Sort
}

func NewArrayVariable(name string, sort Sort) *ArrayVariable {
	if sort.Type() != ArrayType {
		panic("expected array sort")
	}

	return &ArrayVariable{
		Name: name,
		sort: sort,
	}
}

func (av *ArrayVariable) Type() ExpressionType {
	return ArrayType
}

func (av *ArrayVariable) Sort() Sort {
	return av.sort
}

func (av *ArrayVariable) String() string {
	return av.Name
}

func (av *ArrayVariable) Accept(visitor Visitor) interface{} {
	return visitor.VisitArrayVariable(av)
}

// constant array
type ConstantArray struct {
	Value SymbolicExpression
	sort  Sort
}

func NewConstantArray(
	indexType ExpressionType,
	value SymbolicExpression,
) *ConstantArray {
	return &ConstantArray{
		Value: value,
		sort: NewArraySort(
			indexType,
			SortOf(value),
		),
	}
}

func (ca *ConstantArray) Type() ExpressionType {
	return ArrayType
}

func (ca *ConstantArray) Sort() Sort {
	return ca.sort
}

func (ca *ConstantArray) String() string {
	return fmt.Sprintf(
		"const_array(%s, %s)",
		ca.sort.IndexType(),
		ca.Value,
	)
}

func (ca *ConstantArray) Accept(visitor Visitor) interface{} {
	return visitor.VisitConstantArray(ca)
}

// array select
type ArraySelect struct {
	Array SymbolicExpression
	Index SymbolicExpression
	sort  Sort
}

func NewArraySelect(
	array SymbolicExpression,
	index SymbolicExpression,
) *ArraySelect {
	arraySort := SortOf(array)

	if arraySort.Type() != ArrayType {
		panic("select requires an array")
	}

	if index == nil ||
		index.Type() != arraySort.IndexType() {

		panic("invalid array index type")
	}

	return &ArraySelect{
		Array: array,
		Index: index,
		sort:  arraySort.ElementSort(),
	}
}

func (as *ArraySelect) Type() ExpressionType {
	return as.sort.Type()
}

func (as *ArraySelect) Sort() Sort {
	return as.sort
}

func (as *ArraySelect) String() string {
	return fmt.Sprintf(
		"select(%s, %s)",
		as.Array,
		as.Index,
	)
}

func (as *ArraySelect) Accept(visitor Visitor) interface{} {
	return visitor.VisitArraySelect(as)
}

// array store
type ArrayStore struct {
	Array SymbolicExpression
	Index SymbolicExpression
	Value SymbolicExpression
	sort  Sort
}

func NewArrayStore(
	array SymbolicExpression,
	index SymbolicExpression,
	value SymbolicExpression,
) *ArrayStore {
	arraySort := SortOf(array)

	if arraySort.Type() != ArrayType {
		panic("store requires an array")
	}

	if index == nil ||
		index.Type() != arraySort.IndexType() {

		panic("invalid array index type")
	}

	if !arraySort.ElementSort().Equal(SortOf(value)) {
		panic("invalid array element sort")
	}

	return &ArrayStore{
		Array: array,
		Index: index,
		Value: value,
		sort:  arraySort,
	}
}

func (as *ArrayStore) Type() ExpressionType {
	return ArrayType
}

func (as *ArrayStore) Sort() Sort {
	return as.sort
}

func (as *ArrayStore) String() string {
	return fmt.Sprintf(
		"store(%s, %s, %s)",
		as.Array,
		as.Index,
		as.Value,
	)
}

func (as *ArrayStore) Accept(visitor Visitor) interface{} {
	return visitor.VisitArrayStore(as)
}
