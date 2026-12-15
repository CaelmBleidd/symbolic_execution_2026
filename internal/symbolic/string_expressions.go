package symbolic

import "strconv"

type StringConstant struct {
	Value string
}

func NewStringConstant(value string) *StringConstant {
	return &StringConstant{
		Value: value,
	}
}

func (sc *StringConstant) Type() ExpressionType {
	return StringType
}

func (sc *StringConstant) String() string {
	return strconv.Quote(sc.Value)
}

func (sc *StringConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitStringConstant(sc)
}
