package continued

import (
	"fmt"
	"strings"
)

type Continued struct {
	prefix    []int
	repeating []int
}

type Expression struct {
	a int
	b int
	c int
	d int
}

func (e Expression) String() string {
	return halfExpression(e.a, e.b) + " / " + halfExpression(e.c, e.d)
}

func (e *Expression) Simplify() {
	if e.c == 0 {
		return
	}
	return halfExpression(e.a, e.b) + " / " + halfExpression(e.c, e.d)
}

func halfExpression(a, b int) string {
	if a == 0 && b == 0 {
		return "0"
	}
	var sb strings.Builder
	if a != 0 {
		sb.WriteString(fmt.Sprintf("√%d", a))
		switch {
		case b < 0:
			sb.WriteString(" - ")
		case b > 0:
			sb.WriteString(" + ")
		}
	}
	if b < 0 {
		b = b * -1
	}
	if b != 0 {
		sb.WriteString(fmt.Sprintf("%d", b))
	}
	return sb.String()
}

func NewExpression(a, b, c, d int) Expression {
	return Expression{
		a: a,
		b: b,
		c: c,
		d: d,
	}
}
