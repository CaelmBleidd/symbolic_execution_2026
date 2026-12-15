package translator

import "symbolic-execution-course/internal/symbolic"

type StringInterner struct {
	ids    map[string]uint64
	values []string
}

func NewStringInterner() *StringInterner {
	return &StringInterner{
		ids: map[string]uint64{
			"": 0,
		},
		values: []string{""},
	}
}

func (si *StringInterner) Intern(value string) uint64 {
	if id, ok := si.ids[value]; ok {
		return id
	}

	id := uint64(len(si.values))

	si.ids[value] = id
	si.values = append(si.values, value)

	return id
}

func (si *StringInterner) Lookup(id uint64) (string, bool) {
	if id >= uint64(len(si.values)) {
		return "", false
	}

	return si.values[id], true
}

func (zt *Z3Translator) VisitStringConstant(expr *symbolic.StringConstant) interface{} {
	id := zt.strings.Intern(expr.Value)

	return zt.VisitIntConstant(
		symbolic.NewMachineIntConstant(
			id,
			symbolic.Uint64Type,
		),
	)
}
