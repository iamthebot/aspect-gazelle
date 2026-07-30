package plugin

import (
	"sort"

	"github.com/bazelbuild/bazel-gazelle/rule"
	bzl "github.com/bazelbuild/buildtools/build"
)

var _ rule.BzlExprValue = (*CallExpression)(nil)
var _ rule.BzlExprValue = (*ConcatExpression)(nil)
var _ rule.Merger = (*CallExpression)(nil)
var _ rule.Merger = (*ConcatExpression)(nil)

func (c CallExpression) BzlExpr() bzl.Expr {
	args := make([]bzl.Expr, 0, len(c.Args)+len(c.Kwargs))
	for _, arg := range c.Args {
		args = append(args, expressionFromValue(arg))
	}

	kwargNames := make([]string, 0, len(c.Kwargs))
	for name := range c.Kwargs {
		kwargNames = append(kwargNames, name)
	}
	sort.Strings(kwargNames)

	for _, name := range kwargNames {
		args = append(args, &bzl.AssignExpr{
			LHS: &bzl.Ident{Name: name},
			Op:  "=",
			RHS: expressionFromValue(c.Kwargs[name]),
		})
	}

	return &bzl.CallExpr{
		X:    &bzl.Ident{Name: c.Function},
		List: args,
	}
}

func (c CallExpression) Merge(bzl.Expr) bzl.Expr {
	return c.BzlExpr()
}

func (c ConcatExpression) BzlExpr() bzl.Expr {
	if len(c.Values) == 0 {
		return &bzl.ListExpr{}
	}

	expr := expressionFromValue(c.Values[0])
	for _, value := range c.Values[1:] {
		expr = &bzl.BinaryExpr{
			X:  expr,
			Op: "+",
			Y:  expressionFromValue(value),
		}
	}
	return expr
}

func (c ConcatExpression) Merge(bzl.Expr) bzl.Expr {
	return c.BzlExpr()
}

func expressionFromValue(value any) bzl.Expr {
	switch value := value.(type) {
	case nil:
		return &bzl.Ident{Name: "None"}
	case []any:
		items := make([]bzl.Expr, 0, len(value))
		for _, item := range value {
			items = append(items, expressionFromValue(item))
		}
		return &bzl.ListExpr{List: items}
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		items := make([]*bzl.KeyValueExpr, 0, len(value))
		for _, key := range keys {
			items = append(items, &bzl.KeyValueExpr{
				Key:   &bzl.StringExpr{Value: key},
				Value: expressionFromValue(value[key]),
			})
		}
		return &bzl.DictExpr{List: items}
	default:
		return rule.ExprFromValue(value)
	}
}
