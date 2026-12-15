package symbolic

type Ref struct {
	address SymbolicExpression
}

var _ SymbolicExpression = (*Ref)(nil)

func NewRef(address SymbolicExpression) *Ref {
	if address == nil {
		panic("reference address cannot be nil")
	}

	if address.Type() != Uint64Type &&
		address.Type() != RefType {
		panic("invalid reference address type")
	}

	return &Ref{
		address: address,
	}
}

func NewConcreteRef(id uint64) *Ref {
	return NewRef(
		NewMachineIntConstant(id, Uint64Type),
	)
}

func NewSymbolicRef(name string) *Ref {
	return NewRef(
		NewSymbolicVariable(name, RefType),
	)
}

func NewNullRef() *Ref {
	return NewConcreteRef(0)
}

func (ref *Ref) Address() SymbolicExpression {
	return ref.address
}

func (ref *Ref) Type() ExpressionType {
	return RefType
}

func (ref *Ref) String() string {
	if value, ok := ref.address.(*IntConstant); ok {
		if value.Bits == 0 {
			return "nil"
		}
	}

	return "ref(" + ref.address.String() + ")"
}
func (ref *Ref) Accept(visitor Visitor) interface{} {
	return visitor.VisitRef(ref)
}

// numeric address value
type RefAddress struct {
	Reference SymbolicExpression
}

func NewRefAddress(ref SymbolicExpression) *RefAddress {
	if ref == nil || ref.Type() != RefType {
		panic("expected reference expression")
	}

	return &RefAddress{
		Reference: ref,
	}
}

func (ra *RefAddress) Type() ExpressionType {
	return Uint64Type
}

func (ra *RefAddress) String() string {
	return "addr(" + ra.Reference.String() + ")"
}

func (ra *RefAddress) Accept(visitor Visitor) interface{} {
	return visitor.VisitRefAddress(ra)
}
