package symbolic

// Visitor интерфейс для обхода символьных выражений (Visitor Pattern)
type Visitor interface {
	VisitVariable(expr *SymbolicVariable) interface{}
	VisitIntConstant(expr *IntConstant) interface{}
	VisitBoolConstant(expr *BoolConstant) interface{}
	VisitBinaryOperation(expr *BinaryOperation) interface{}
	VisitLogicalOperation(expr *LogicalOperation) interface{}

	// floating point
	VisitFloatConstant(expr *FloatConstant) interface{}
	VisitFloatNegation(expr *FloatNegation) interface{}

	// conversions
	VisitConversion(expr *Conversion) interface{}
	VisitFloatToIntCheck(expr *FloatToIntCheck) interface{}

	// strings
	VisitStringConstant(expr *StringConstant) interface{}

	// refs
	VisitRef(expr *Ref) interface{}

	// arrays
	VisitArrayVariable(expr *ArrayVariable) interface{}
	VisitConstantArray(expr *ConstantArray) interface{}
	VisitArraySelect(expr *ArraySelect) interface{}
	VisitArrayStore(expr *ArrayStore) interface{}
	VisitRefAddress(expr *RefAddress) interface{}
}
