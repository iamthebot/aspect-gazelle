package plugin

import (
	"fmt"

	"go.starlark.net/starlark"
)

// CallExpression represents a function call written into a generated BUILD attribute.
type CallExpression struct {
	Function string
	Args     []any
	Kwargs   map[string]any
}

var _ starlark.Value = (*CallExpression)(nil)

func (c CallExpression) String() string {
	return fmt.Sprintf("Call(%q)", c.Function)
}

func (CallExpression) Type() string {
	return "Call"
}

func (CallExpression) Freeze() {}

func (CallExpression) Truth() starlark.Bool {
	return starlark.True
}

func (CallExpression) Hash() (uint32, error) {
	return 0, fmt.Errorf("unhashable: Call")
}

// ConcatExpression represents values joined with + in a generated BUILD attribute.
type ConcatExpression struct {
	Values []any
}

var _ starlark.Value = (*ConcatExpression)(nil)

func (c ConcatExpression) String() string {
	return fmt.Sprintf("Concat(%d)", len(c.Values))
}

func (ConcatExpression) Type() string {
	return "Concat"
}

func (ConcatExpression) Freeze() {}

func (ConcatExpression) Truth() starlark.Bool {
	return starlark.True
}

func (ConcatExpression) Hash() (uint32, error) {
	return 0, fmt.Errorf("unhashable: Concat")
}
