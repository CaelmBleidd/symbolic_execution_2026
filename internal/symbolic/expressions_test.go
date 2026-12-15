package symbolic

import "testing"

func TestVariableAndConstants(t *testing.T) {
	tests := []struct {
		name       string
		expr       SymbolicExpression
		wantType   ExpressionType
		wantString string
	}{
		{"int variable", NewSymbolicVariable("x", IntType), IntType, "x"},
		{"bool variable", NewSymbolicVariable("flag", BoolType), BoolType, "flag"},
		{"positive integer", NewIntConstant(42), IntType, "42"},
		{"zero", NewIntConstant(0), IntType, "0"},
		{"negative integer", NewIntConstant(-17), IntType, "-17"},
		{"true", NewBoolConstant(true), BoolType, "true"},
		{"false", NewBoolConstant(false), BoolType, "false"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.expr.Type(); got != tc.wantType {
				t.Errorf("Type() = %v, want %v", got, tc.wantType)
			}
			if got := tc.expr.String(); got != tc.wantString {
				t.Errorf("String() = %q, want %q", got, tc.wantString)
			}
		})
	}
}

func TestBinaryOperationTypesAndStrings(t *testing.T) {
	x := NewSymbolicVariable("x", IntType)
	y := NewSymbolicVariable("y", IntType)
	tests := []struct {
		op         BinaryOperator
		wantType   ExpressionType
		wantString string
	}{
		{ADD, IntType, "(x + y)"},
		{SUB, IntType, "(x - y)"},
		{MUL, IntType, "(x * y)"},
		{DIV, IntType, "(x / y)"},
		{MOD, IntType, "(x % y)"},
		{EQ, BoolType, "(x == y)"},
		{NE, BoolType, "(x != y)"},
		{LT, BoolType, "(x < y)"},
		{LE, BoolType, "(x <= y)"},
		{GT, BoolType, "(x > y)"},
		{GE, BoolType, "(x >= y)"},
	}
	for _, tc := range tests {
		t.Run(tc.op.String(), func(t *testing.T) {
			expr := NewBinaryOperation(x, y, tc.op)
			if expr.Left != x || expr.Right != y || expr.Operator != tc.op {
				t.Fatal("binary operation did not preserve its operands or operator")
			}
			if got := expr.Type(); got != tc.wantType {
				t.Errorf("Type() = %v, want %v", got, tc.wantType)
			}
			if got := expr.String(); got != tc.wantString {
				t.Errorf("String() = %q, want %q", got, tc.wantString)
			}
		})
	}
}

func TestLogicalOperationTypesAndStrings(t *testing.T) {
	a := NewSymbolicVariable("a", BoolType)
	b := NewSymbolicVariable("b", BoolType)
	c := NewSymbolicVariable("c", BoolType)
	tests := []struct {
		op       LogicalOperator
		operands []SymbolicExpression
		want     string
	}{
		{AND, []SymbolicExpression{a, b, c}, "(a && b && c)"},
		{OR, []SymbolicExpression{a, b, c}, "(a || b || c)"},
		{NOT, []SymbolicExpression{a}, "!a"},
		{IMPLIES, []SymbolicExpression{a, b}, "(a => b)"},
	}
	for _, tc := range tests {
		t.Run(tc.op.String(), func(t *testing.T) {
			expr := NewLogicalOperation(tc.operands, tc.op)
			if expr.Type() != BoolType {
				t.Errorf("Type() = %v, want bool", expr.Type())
			}
			if got := expr.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
			if expr.Operator != tc.op || len(expr.Operands) != len(tc.operands) {
				t.Fatal("logical operation did not preserve its operator or operand count")
			}
			for i, operand := range tc.operands {
				if expr.Operands[i] != operand {
					t.Errorf("operand %d was not preserved", i)
				}
			}
		})
	}

	operands := []SymbolicExpression{a, b}
	expr := NewLogicalOperation(operands, AND)
	operands[0] = c
	if expr.Operands[0] != a {
		t.Error("changing the input slice changed the expression")
	}

	x := NewSymbolicVariable("x", IntType)
	sum := NewBinaryOperation(x, NewIntConstant(1), ADD)
	comparison := NewBinaryOperation(sum, NewIntConstant(5), GT)
	nested := NewLogicalOperation([]SymbolicExpression{comparison, a}, AND)
	if got := nested.String(); got != "(((x + 1) > 5) && a)" {
		t.Errorf("nested String() = %q", got)
	}
}

func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic, got none")
		}
	}()
	f()
}

func TestBinaryOperationRejectsInvalidOperands(t *testing.T) {
	x := NewIntConstant(1)
	b := NewBoolConstant(true)
	tests := []struct {
		name        string
		left, right SymbolicExpression
		op          BinaryOperator
	}{
		{"nil left", nil, x, ADD},
		{"nil right", x, nil, SUB},
		{"bool arithmetic", b, b, MUL},
		{"mixed arithmetic", x, b, ADD},
		{"bool ordering", b, b, LT},
		{"mixed equality", x, b, EQ},
		{"mixed inequality", b, x, NE},
		{"unknown operator", x, x, BinaryOperator(999)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustPanic(t, func() { NewBinaryOperation(tc.left, tc.right, tc.op) })
		})
	}
}

func TestLogicalOperationRejectsInvalidOperands(t *testing.T) {
	b := NewBoolConstant(true)
	x := NewIntConstant(1)
	tests := []struct {
		name     string
		operands []SymbolicExpression
		op       LogicalOperator
	}{
		{"empty AND", nil, AND},
		{"single OR operand", []SymbolicExpression{b}, OR},
		{"empty NOT", nil, NOT},
		{"two NOT operands", []SymbolicExpression{b, b}, NOT},
		{"single IMPLIES operand", []SymbolicExpression{b}, IMPLIES},
		{"three IMPLIES operands", []SymbolicExpression{b, b, b}, IMPLIES},
		{"integer operand", []SymbolicExpression{b, x}, AND},
		{"nil operand", []SymbolicExpression{nil}, NOT},
		{"unknown operator", []SymbolicExpression{b, b}, LogicalOperator(999)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustPanic(t, func() { NewLogicalOperation(tc.operands, tc.op) })
		})
	}
}

type dispatchVisitor struct{ method string }

func (v *dispatchVisitor) VisitVariable(e *SymbolicVariable) interface{} {
	v.method = "variable"
	return e
}
func (v *dispatchVisitor) VisitIntConstant(e *IntConstant) interface{} {
	v.method = "int"
	return e
}
func (v *dispatchVisitor) VisitBoolConstant(e *BoolConstant) interface{} {
	v.method = "bool"
	return e
}
func (v *dispatchVisitor) VisitBinaryOperation(e *BinaryOperation) interface{} {
	v.method = "binary"
	return e
}
func (v *dispatchVisitor) VisitLogicalOperation(e *LogicalOperation) interface{} {
	v.method = "logical"
	return e
}

func (v *dispatchVisitor) VisitFloatConstant(expr *FloatConstant) interface{} {
	return "float_constant"
}

func (v *dispatchVisitor) VisitFloatNegation(expr *FloatNegation) interface{} {
	return "float_negation"
}

func (v *dispatchVisitor) VisitConversion(expr *Conversion) interface{} {
	return "conversion"
}

func (v *dispatchVisitor) VisitFloatToIntCheck(expr *FloatToIntCheck) interface{} {
	return "float_to_int_check"
}

func (v *dispatchVisitor) VisitStringConstant(expr *StringConstant) interface{} {
	return "string_constant"
}

func (v *dispatchVisitor) VisitRef(expr *Ref) interface{} {
	v.method = "ref"
	return expr
}

func (v *dispatchVisitor) VisitArrayVariable(e *ArrayVariable) interface{} {
	v.method = "array_variable"
	return e
}

func (v *dispatchVisitor) VisitConstantArray(e *ConstantArray) interface{} {
	v.method = "constant_array"
	return e
}

func (v *dispatchVisitor) VisitArraySelect(e *ArraySelect) interface{} {
	v.method = "array_select"
	return e
}

func (v *dispatchVisitor) VisitArrayStore(e *ArrayStore) interface{} {
	v.method = "array_store"
	return e
}

func (v *dispatchVisitor) VisitRefAddress(expr *RefAddress) interface{} {
	v.method = "ref_address"
	return expr
}

func TestAcceptDispatch(t *testing.T) {
	x := NewSymbolicVariable("x", IntType)
	one := NewIntConstant(1)
	b := NewBoolConstant(true)
	array := NewArrayVariable(
		"A",
		NewArraySort(IntType, ScalarSort(IntType)),
	)
	tests := []struct {
		method string
		expr   SymbolicExpression
	}{
		{"variable", x},
		{"int", one},
		{"bool", b},
		{"binary", NewBinaryOperation(x, one, ADD)},
		{"logical", NewLogicalOperation([]SymbolicExpression{b}, NOT)},
		{"ref", NewConcreteRef(42)},
		{"array_variable", array},
		{"constant_array", NewConstantArray(IntType, one)},
		{"array_select", NewArraySelect(array, one)},
		{"array_store", NewArrayStore(array, one, one)},
		{"ref_address", NewRefAddress(NewConcreteRef(42))},
	}
	for _, tc := range tests {
		t.Run(tc.method, func(t *testing.T) {
			v := &dispatchVisitor{}
			got := tc.expr.Accept(v)
			if v.method != tc.method {
				t.Errorf("visitor method = %q, want %q", v.method, tc.method)
			}
			if got != tc.expr {
				t.Errorf("Accept() = %v, want original expression", got)
			}
		})
	}
}
