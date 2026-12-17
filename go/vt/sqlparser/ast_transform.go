// Copyright 2026 Dolthub, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sqlparser

import "fmt"

// TransformableSQLNode represents a SQLNode whose child SQLNodes can be inspected
// and replaced to produce a new copy of the node without mutating the original.
type TransformableSQLNode interface {
	SQLNode
	// Children returns the child SQLNodes of this node. Absent optional children are nil.
	Children() []SQLNode
	// WithChildren returns a copy of this node with the given children replacing
	// the existing ones in the same order returned by Children.
	WithChildren(children ...SQLNode) (SQLNode, error)
}

func ptrNodeOrNil[P interface {
	~*T
	SQLNode
}, T any](p P) SQLNode {
	if p == nil {
		return nil
	}

	return p
}

func childAs[T any](c SQLNode) (T, error) {
	var zero T
	if c == nil {
		return zero, nil
	}

	v, ok := c.(T)
	if !ok {
		return zero, fmt.Errorf("expected child of type %T, got %T", zero, c)
	}

	return v, nil
}

func checkChildrenLen(node SQLNode, expected, got int) error {
	if expected != got {
		return fmt.Errorf("%T: expected %d children, got %d", node, expected, got)
	}

	return nil
}

// Statements

func (node *Select) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.SelectExprs,
		node.From,
		ptrNodeOrNil(node.Where),
		node.GroupBy,
		ptrNodeOrNil(node.Having),
		node.Window,
		node.OrderBy,
		ptrNodeOrNil(node.Limit),
		ptrNodeOrNil(node.Into),
	}
}

func (node *Select) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 10, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.SelectExprs, err = childAs[SelectExprs](children[1]); err != nil {
		return nil, err
	}
	if cp.From, err = childAs[TableExprs](children[2]); err != nil {
		return nil, err
	}
	if cp.Where, err = childAs[*Where](children[3]); err != nil {
		return nil, err
	}
	if cp.GroupBy, err = childAs[GroupBy](children[4]); err != nil {
		return nil, err
	}
	if cp.Having, err = childAs[*Where](children[5]); err != nil {
		return nil, err
	}
	if cp.Window, err = childAs[Window](children[6]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[7]); err != nil {
		return nil, err
	}
	if cp.Limit, err = childAs[*Limit](children[8]); err != nil {
		return nil, err
	}
	if cp.Into, err = childAs[*Into](children[9]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *ParenSelect) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.Select,
		node.OrderBy,
		ptrNodeOrNil(node.Limit),
	}
}

func (node *ParenSelect) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 4, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.Select, err = childAs[SelectStatement](children[1]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[2]); err != nil {
		return nil, err
	}
	if cp.Limit, err = childAs[*Limit](children[3]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (s *ValuesStatement) Children() []SQLNode {
	return []SQLNode{s.Rows}
}

func (s *ValuesStatement) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(s, 1, len(children)); err != nil {
		return nil, err
	}

	rows, err := childAs[Values](children[0])
	if err != nil {
		return nil, err
	}

	cp := *s
	cp.Rows = rows
	return &cp, nil
}

func (node *SetOp) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.Left,
		node.Right,
		node.OrderBy,
		ptrNodeOrNil(node.Limit),
		ptrNodeOrNil(node.Into),
	}
}

func (node *SetOp) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 6, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.Left, err = childAs[SelectStatement](children[1]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[SelectStatement](children[2]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[3]); err != nil {
		return nil, err
	}
	if cp.Limit, err = childAs[*Limit](children[4]); err != nil {
		return nil, err
	}
	if cp.Into, err = childAs[*Into](children[5]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Insert) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.Rows,
		node.OnDup,
		node.OnDupWhere,
		node.Returning,
	}
}

func (node *Insert) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 5, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.Rows, err = childAs[InsertRows](children[1]); err != nil {
		return nil, err
	}
	if cp.OnDup, err = childAs[OnDup](children[2]); err != nil {
		return nil, err
	}
	if cp.OnDupWhere, err = childAs[Expr](children[3]); err != nil {
		return nil, err
	}
	if cp.Returning, err = childAs[SelectExprs](children[4]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Update) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.TableExprs,
		node.Exprs,
		ptrNodeOrNil(node.Where),
		node.OrderBy,
		ptrNodeOrNil(node.Limit),
		node.Returning,
	}
}

func (node *Update) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 7, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.TableExprs, err = childAs[TableExprs](children[1]); err != nil {
		return nil, err
	}
	if cp.Exprs, err = childAs[AssignmentExprs](children[2]); err != nil {
		return nil, err
	}
	if cp.Where, err = childAs[*Where](children[3]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[4]); err != nil {
		return nil, err
	}
	if cp.Limit, err = childAs[*Limit](children[5]); err != nil {
		return nil, err
	}
	if cp.Returning, err = childAs[SelectExprs](children[6]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Delete) Children() []SQLNode {
	return []SQLNode{
		ptrNodeOrNil(node.With),
		node.TableExprs,
		ptrNodeOrNil(node.Where),
		node.OrderBy,
		ptrNodeOrNil(node.Limit),
		node.Returning,
	}
}

func (node *Delete) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 6, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.With, err = childAs[*With](children[0]); err != nil {
		return nil, err
	}
	if cp.TableExprs, err = childAs[TableExprs](children[1]); err != nil {
		return nil, err
	}
	if cp.Where, err = childAs[*Where](children[2]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[3]); err != nil {
		return nil, err
	}
	if cp.Limit, err = childAs[*Limit](children[4]); err != nil {
		return nil, err
	}
	if cp.Returning, err = childAs[SelectExprs](children[5]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Set) Children() []SQLNode {
	return []SQLNode{node.Exprs}
}

func (node *Set) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	exprs, err := childAs[SetVarExprs](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Exprs = exprs
	return &cp, nil
}

func (c *Call) Children() []SQLNode {
	children := make([]SQLNode, 1+len(c.Params))
	children[0] = c.AsOf
	for i, p := range c.Params {
		children[i+1] = p
	}

	return children
}

func (c *Call) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) < 1 {
		return nil, fmt.Errorf("%T: expected at least 1 child, got %d", c, len(children))
	}

	asOf, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *c
	cp.AsOf = asOf
	if len(children) > 1 {
		params := make([]Expr, len(children)-1)
		for i, ch := range children[1:] {
			if params[i], err = childAs[Expr](ch); err != nil {
				return nil, err
			}
		}
		cp.Params = params
	} else {
		cp.Params = nil
	}

	return &cp, nil
}

func (r *Return) Children() []SQLNode {
	return []SQLNode{r.Expr}
}

func (r *Return) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(r, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *r
	cp.Expr = expr
	return &cp, nil
}

// Slice container nodes

func (node SelectExprs) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = e
	}

	return children
}

func (node SelectExprs) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return SelectExprs(nil), nil
	}

	out := make(SelectExprs, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[SelectExpr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node TableExprs) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = e
	}

	return children
}

func (node TableExprs) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return TableExprs(nil), nil
	}

	out := make(TableExprs, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[TableExpr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node Exprs) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = e
	}

	return children
}

func (node Exprs) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return Exprs(nil), nil
	}

	out := make(Exprs, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[Expr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node GroupBy) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = e
	}

	return children
}

func (node GroupBy) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return GroupBy(nil), nil
	}

	out := make(GroupBy, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[Expr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node OrderBy) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, o := range node {
		children[i] = ptrNodeOrNil(o)
	}

	return children
}

func (node OrderBy) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return OrderBy(nil), nil
	}

	out := make(OrderBy, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[*Order](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node Window) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, w := range node {
		children[i] = ptrNodeOrNil(w)
	}

	return children
}

func (node Window) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return Window(nil), nil
	}

	out := make(Window, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[*WindowDef](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node ValTuple) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = e
	}

	return children
}

func (node ValTuple) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return ValTuple(nil), nil
	}

	out := make(ValTuple, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[Expr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node Values) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, v := range node {
		children[i] = v
	}

	return children
}

func (node Values) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return Values(nil), nil
	}

	out := make(Values, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[ValTuple](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node *AliasedValues) Children() []SQLNode {
	return []SQLNode{node.Values}
}

func (node *AliasedValues) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	vals, err := childAs[Values](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Values = vals
	return &cp, nil
}

func (node AssignmentExprs) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = ptrNodeOrNil(e)
	}

	return children
}

func (node AssignmentExprs) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return AssignmentExprs(nil), nil
	}

	out := make(AssignmentExprs, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[*AssignmentExpr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node OnDup) Children() []SQLNode {
	return AssignmentExprs(node).Children()
}

func (node OnDup) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return OnDup(nil), nil
	}

	out := make(OnDup, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[*AssignmentExpr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (node SetVarExprs) Children() []SQLNode {
	if len(node) == 0 {
		return nil
	}

	children := make([]SQLNode, len(node))
	for i, e := range node {
		children[i] = ptrNodeOrNil(e)
	}

	return children
}

func (node SetVarExprs) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) == 0 {
		return SetVarExprs(nil), nil
	}

	out := make(SetVarExprs, len(children))
	for i, c := range children {
		var err error
		if out[i], err = childAs[*SetVarExpr](c); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// Clause and table nodes

func (node *AliasedExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *AliasedExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *AliasedTableExpr) Children() []SQLNode {
	return []SQLNode{node.Expr, ptrNodeOrNil(node.AsOf)}
}

func (node *AliasedTableExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Expr, err = childAs[SimpleTableExpr](children[0]); err != nil {
		return nil, err
	}
	if cp.AsOf, err = childAs[*AsOf](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *AsOf) Children() []SQLNode {
	return []SQLNode{node.Time, node.Start, node.End}
}

func (node *AsOf) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Time, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Start, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}
	if cp.End, err = childAs[Expr](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (w *With) Children() []SQLNode {
	if len(w.Ctes) == 0 {
		return nil
	}

	children := make([]SQLNode, len(w.Ctes))
	for i, cte := range w.Ctes {
		children[i] = ptrNodeOrNil(cte)
	}

	return children
}

func (w *With) WithChildren(children ...SQLNode) (SQLNode, error) {
	var ctes []*CommonTableExpr
	if len(children) > 0 {
		ctes = make([]*CommonTableExpr, len(children))
		for i, c := range children {
			var err error
			if ctes[i], err = childAs[*CommonTableExpr](c); err != nil {
				return nil, err
			}
		}
	}

	cp := *w
	cp.Ctes = ctes
	return &cp, nil
}

func (e *CommonTableExpr) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(e.AliasedTableExpr)}
}

func (e *CommonTableExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(e, 1, len(children)); err != nil {
		return nil, err
	}

	ate, err := childAs[*AliasedTableExpr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *e
	cp.AliasedTableExpr = ate
	return &cp, nil
}

func (node *ParenTableExpr) Children() []SQLNode {
	return []SQLNode{node.Exprs}
}

func (node *ParenTableExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	exprs, err := childAs[TableExprs](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Exprs = exprs
	return &cp, nil
}

func (node JoinCondition) Children() []SQLNode {
	return []SQLNode{node.On}
}

func (node JoinCondition) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	on, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := node
	cp.On = on
	return cp, nil
}

func (node *JoinTableExpr) Children() []SQLNode {
	return []SQLNode{node.LeftExpr, node.RightExpr, node.Condition}
}

func (node *JoinTableExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.LeftExpr, err = childAs[TableExpr](children[0]); err != nil {
		return nil, err
	}
	if cp.RightExpr, err = childAs[TableExpr](children[1]); err != nil {
		return nil, err
	}
	if cp.Condition, err = childAs[JoinCondition](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Where) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *Where) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *Order) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *Order) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *Limit) Children() []SQLNode {
	return []SQLNode{node.Offset, node.Rowcount}
}

func (node *Limit) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Offset, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Rowcount, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Subquery) Children() []SQLNode {
	return []SQLNode{node.Select}
}

func (node *Subquery) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	sel, err := childAs[SelectStatement](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Select = sel
	return &cp, nil
}

func (node *AssignmentExpr) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Name), node.Expr}
}

func (node *AssignmentExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Name, err = childAs[*ColName](children[0]); err != nil {
		return nil, err
	}
	if cp.Expr, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *SetVarExpr) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Name), node.Expr}
}

func (node *SetVarExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Name, err = childAs[*ColName](children[0]); err != nil {
		return nil, err
	}
	if cp.Expr, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *WindowDef) Children() []SQLNode {
	return []SQLNode{node.PartitionBy, node.OrderBy, ptrNodeOrNil(node.Frame)}
}

func (node *WindowDef) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.PartitionBy, err = childAs[Exprs](children[0]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[1]); err != nil {
		return nil, err
	}
	if cp.Frame, err = childAs[*Frame](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *Over) Children() []SQLNode {
	return (*WindowDef)(node).Children()
}

func (node *Over) WithChildren(children ...SQLNode) (SQLNode, error) {
	res, err := (*WindowDef)(node).WithChildren(children...)
	if err != nil {
		return nil, err
	}

	return (*Over)(res.(*WindowDef)), nil
}

func (node *Frame) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Extent)}
}

func (node *Frame) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	ext, err := childAs[*FrameExtent](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Extent = ext
	return &cp, nil
}

func (node *FrameExtent) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Start), ptrNodeOrNil(node.End)}
}

func (node *FrameExtent) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Start, err = childAs[*FrameBound](children[0]); err != nil {
		return nil, err
	}
	if cp.End, err = childAs[*FrameBound](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *FrameBound) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *FrameBound) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (jte *JSONTableExpr) Children() []SQLNode {
	return []SQLNode{jte.Data}
}

func (jte *JSONTableExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(jte, 1, len(children)); err != nil {
		return nil, err
	}

	data, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *jte
	cp.Data = data
	return &cp, nil
}

// Expression nodes

func (node *AndExpr) Children() []SQLNode {
	return []SQLNode{node.Left, node.Right}
}

func (node *AndExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *OrExpr) Children() []SQLNode {
	return []SQLNode{node.Left, node.Right}
}

func (node *OrExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *XorExpr) Children() []SQLNode {
	return []SQLNode{node.Left, node.Right}
}

func (node *XorExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *NotExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *NotExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *ParenExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *ParenExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *ComparisonExpr) Children() []SQLNode {
	return []SQLNode{node.Left, node.Right, node.Escape}
}

func (node *ComparisonExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}
	if cp.Escape, err = childAs[Expr](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *RangeCond) Children() []SQLNode {
	return []SQLNode{node.Left, node.From, node.To}
}

func (node *RangeCond) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.From, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}
	if cp.To, err = childAs[Expr](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *IsExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *IsExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *ExistsExpr) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Subquery)}
}

func (node *ExistsExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	sub, err := childAs[*Subquery](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Subquery = sub
	return &cp, nil
}

func (node *BinaryExpr) Children() []SQLNode {
	return []SQLNode{node.Left, node.Right}
}

func (node *BinaryExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Left, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Right, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *UnaryExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *UnaryExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *IntervalExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *IntervalExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *ExtractFuncExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *ExtractFuncExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *TimestampFuncExpr) Children() []SQLNode {
	return []SQLNode{node.Expr1, node.Expr2}
}

func (node *TimestampFuncExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Expr1, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Expr2, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *CollateExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *CollateExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *FuncExpr) Children() []SQLNode {
	return []SQLNode{node.Exprs, node.Filter, ptrNodeOrNil(node.Over)}
}

func (node *FuncExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Exprs, err = childAs[SelectExprs](children[0]); err != nil {
		return nil, err
	}
	if cp.Filter, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}
	if cp.Over, err = childAs[*Over](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *TableFuncExpr) Children() []SQLNode {
	return []SQLNode{node.Exprs}
}

func (node *TableFuncExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	exprs, err := childAs[SelectExprs](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Exprs = exprs
	return &cp, nil
}

func (node *GroupConcatExpr) Children() []SQLNode {
	return []SQLNode{node.Exprs, node.OrderBy, node.Filter}
}

func (node *GroupConcatExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 3, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Exprs, err = childAs[SelectExprs](children[0]); err != nil {
		return nil, err
	}
	if cp.OrderBy, err = childAs[OrderBy](children[1]); err != nil {
		return nil, err
	}
	if cp.Filter, err = childAs[Expr](children[2]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *SubstrExpr) Children() []SQLNode {
	return []SQLNode{ptrNodeOrNil(node.Name), ptrNodeOrNil(node.StrVal), node.From, node.To}
}

func (node *SubstrExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 4, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Name, err = childAs[*ColName](children[0]); err != nil {
		return nil, err
	}
	if cp.StrVal, err = childAs[*SQLVal](children[1]); err != nil {
		return nil, err
	}
	if cp.From, err = childAs[Expr](children[2]); err != nil {
		return nil, err
	}
	if cp.To, err = childAs[Expr](children[3]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *TrimExpr) Children() []SQLNode {
	return []SQLNode{node.Str, node.Pattern}
}

func (node *TrimExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Str, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Pattern, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *ConvertExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *ConvertExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *ConvertUsingExpr) Children() []SQLNode {
	return []SQLNode{node.Expr}
}

func (node *ConvertUsingExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	expr, err := childAs[Expr](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Expr = expr
	return &cp, nil
}

func (node *CharExpr) Children() []SQLNode {
	return []SQLNode{node.Exprs}
}

func (node *CharExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 1, len(children)); err != nil {
		return nil, err
	}

	exprs, err := childAs[SelectExprs](children[0])
	if err != nil {
		return nil, err
	}

	cp := *node
	cp.Exprs = exprs
	return &cp, nil
}

func (node *MatchExpr) Children() []SQLNode {
	return []SQLNode{node.Columns, node.Expr}
}

func (node *MatchExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Columns, err = childAs[SelectExprs](children[0]); err != nil {
		return nil, err
	}
	if cp.Expr, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}

func (node *CaseExpr) Children() []SQLNode {
	children := make([]SQLNode, 2+len(node.Whens))
	children[0] = node.Expr
	children[1] = node.Else
	for i, w := range node.Whens {
		children[i+2] = ptrNodeOrNil(w)
	}

	return children
}

func (node *CaseExpr) WithChildren(children ...SQLNode) (SQLNode, error) {
	if len(children) < 2 {
		return nil, fmt.Errorf("%T: expected at least 2 children, got %d", node, len(children))
	}

	var err error
	cp := *node
	if cp.Expr, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Else, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	if len(children) > 2 {
		whens := make([]*When, len(children)-2)
		for i, ch := range children[2:] {
			if whens[i], err = childAs[*When](ch); err != nil {
				return nil, err
			}
		}
		cp.Whens = whens
	} else {
		cp.Whens = nil
	}

	return &cp, nil
}

func (node *When) Children() []SQLNode {
	return []SQLNode{node.Cond, node.Val}
}

func (node *When) WithChildren(children ...SQLNode) (SQLNode, error) {
	if err := checkChildrenLen(node, 2, len(children)); err != nil {
		return nil, err
	}

	var err error
	cp := *node
	if cp.Cond, err = childAs[Expr](children[0]); err != nil {
		return nil, err
	}
	if cp.Val, err = childAs[Expr](children[1]); err != nil {
		return nil, err
	}

	return &cp, nil
}
