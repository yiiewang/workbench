package pipeline

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// condition/eval：纯内置声明式谓词求值器（不调模型、零成本、可写真值表单测）。
//
// 语法（操作符大小写不敏感，优先级 not > and > or）：
//
//	expr       := or
//	or         := and { "or" and }
//	and        := not { "and" not }
//	not        := "not" not | primary
//	primary    := "(" expr ")" | comparison
//	comparison := operand [ op operand ]
//	op         := eq | neq | in | gte | lte | contains | regex
//	operand    := "{{ run.* }}" | "{{ steps.<id>.<字段> }}" | "{{ params.* }}"
//	              | '文本' | "文本" | 裸词 | [列表]
//
// 操作数在解析期不取值、运行期才解析——同一份定义每天/每次运行都得到确定结果，
// 日期判断因此不依赖模型感知时间。比较语义：
//   - eq / neq：两侧都能解析成数字时按数值比，否则按字符串比；
//   - gte / lte：同上，字符串按字典序（ISO 日期可直接比）；
//   - in：右侧必须列表，逐个按 eq 语义比对；
//   - contains：子串；regex：右侧当正则，匹配左侧全文；
//   - 裸操作数（不带操作符）只接受 true/false/1/0。
//
// 说明：`{{ params.* }}` 是任务解析期（expandJobParams）替换的占位符，允许出现在
// 表达式里；运行期若还残留 params 引用会报未解析错误，而不是静默当成空串。

// condRefRe 允许作为操作数的引用形态（与插值器支持的 run.* / steps.<id>.<字段> 对齐）
var condRefRe = regexp.MustCompile(`^\{\{\s*(?:run\.[A-Za-z0-9_]+|steps\.[A-Za-z0-9_-]+\.[A-Za-z0-9_]+|params\.[A-Za-z0-9_]+)\s*\}\}$`)

// parseCondition 解析并静态校验表达式（不碰运行上下文）：语法错误、非法引用、
// 字面量正则编译失败都在这里报出，Definition.Validate 直接复用。
func parseCondition(expr string) (condNode, error) {
	toks, err := tokenizeCond(expr)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, fmt.Errorf("expression is empty")
	}
	p := &condParser{toks: toks}
	node, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("unexpected token %q", p.toks[p.pos].text)
	}
	return node, nil
}

// evalConditionStep 执行单个 condition/* 步骤，产出固定 {pass, reason}：
// pass 供 if / 下游步骤引用（steps.<id>.pass），reason 直接进运行日志与运行视图。
func evalConditionStep(name string, with map[string]any, rctx *RunContext) (any, error) {
	if name != "eval" {
		return nil, fmt.Errorf("unknown condition %q (only condition/eval)", name)
	}
	expr, _ := with["expr"].(string)
	if strings.TrimSpace(expr) == "" {
		return nil, fmt.Errorf("condition/eval requires with.expr")
	}
	node, err := parseCondition(expr)
	if err != nil {
		return nil, err
	}
	pass, rendered, err := node.eval(rctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"pass":   pass,
		"reason": rendered + " → " + strconv.FormatBool(pass),
	}, nil
}

// condNode 求值节点：返回是否通过 + 已解析操作数的可读表达式（给 reason 用）
type condNode interface {
	eval(r *RunContext) (pass bool, rendered string, err error)
}

// condOperand 一个操作数：引用 / 字面量 / 列表（三选一）
type condOperand struct {
	ref    string // 非空：{{ ... }} 原文，运行期解析
	text   string // 字面量
	items  []condOperand
	isList bool
}

func (o condOperand) resolve(r *RunContext) (string, error) {
	if o.ref == "" {
		return o.text, nil
	}
	v, _ := r.Interpolate(o.ref).(string)
	if strings.Contains(v, "{{") {
		return "", fmt.Errorf("unresolved reference %s", strings.TrimSpace(o.ref))
	}
	return v, nil
}

func (o condOperand) resolveList(r *RunContext) ([]string, error) {
	out := make([]string, 0, len(o.items))
	for _, it := range o.items {
		v, err := it.resolve(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// condCmp 比较节点；bare=true 表示裸操作数（只做布尔解析）
type condCmp struct {
	left  condOperand
	right condOperand
	op    string
	bare  bool
}

func (c condCmp) eval(r *RunContext) (bool, string, error) {
	lv, err := c.left.resolve(r)
	if err != nil {
		return false, "", err
	}
	if c.bare {
		pass, perr := parseIfBool(lv)
		if perr != nil {
			return false, lv, fmt.Errorf("bare operand %q: %w", lv, perr)
		}
		return pass, lv, nil
	}
	var items []string
	var rv string
	if c.right.isList {
		if items, err = c.right.resolveList(r); err != nil {
			return false, "", err
		}
		rv = "[" + strings.Join(items, ", ") + "]"
	} else if rv, err = c.right.resolve(r); err != nil {
		return false, "", err
	}
	pass, err := applyCondOp(c.op, lv, rv, items)
	rendered := lv + " " + c.op + " " + rv
	if err != nil {
		return false, rendered, err
	}
	return pass, rendered, nil
}

func applyCondOp(op, lv, rv string, items []string) (bool, error) {
	switch op {
	case "eq":
		return condEqual(lv, rv), nil
	case "neq":
		return !condEqual(lv, rv), nil
	case "in":
		for _, it := range items {
			if condEqual(lv, it) {
				return true, nil
			}
		}
		return false, nil
	case "gte":
		return condCompare(lv, rv) >= 0, nil
	case "lte":
		return condCompare(lv, rv) <= 0, nil
	case "contains":
		return strings.Contains(lv, rv), nil
	case "regex":
		re, err := regexp.Compile(rv)
		if err != nil {
			return false, fmt.Errorf("invalid regex %q: %w", rv, err)
		}
		return re.MatchString(lv), nil
	}
	return false, fmt.Errorf("unknown operator %q", op)
}

// condEqual 两侧都是数字时按数值比（"3" eq 3 为真），否则按字符串比
func condEqual(a, b string) bool {
	if x, y, ok := condNumbers(a, b); ok {
		return x == y
	}
	return a == b
}

// condCompare 同 condEqual 的类型规则，返回 -1/0/1；字符串按字典序（ISO 日期可用）
func condCompare(a, b string) int {
	if x, y, ok := condNumbers(a, b); ok {
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(a, b)
}

func condNumbers(a, b string) (float64, float64, bool) {
	x, errX := strconv.ParseFloat(strings.TrimSpace(a), 64)
	y, errY := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if errX != nil || errY != nil {
		return 0, 0, false
	}
	return x, y, true
}

// condAnd / condOr 逻辑节点：全量求值（纯函数、零成本），保证 reason 里每段都有解析值
type condAnd struct{ items []condNode }

func (c condAnd) eval(r *RunContext) (bool, string, error) {
	pass, parts := true, make([]string, 0, len(c.items))
	for _, it := range c.items {
		p, rendered, err := it.eval(r)
		if err != nil {
			return false, "", err
		}
		pass = pass && p
		parts = append(parts, rendered)
	}
	return pass, strings.Join(parts, " and "), nil
}

type condOr struct{ items []condNode }

func (c condOr) eval(r *RunContext) (bool, string, error) {
	pass, parts := false, make([]string, 0, len(c.items))
	for _, it := range c.items {
		p, rendered, err := it.eval(r)
		if err != nil {
			return false, "", err
		}
		pass = pass || p
		parts = append(parts, rendered)
	}
	return pass, strings.Join(parts, " or "), nil
}

type condNot struct{ inner condNode }

func (c condNot) eval(r *RunContext) (bool, string, error) {
	pass, rendered, err := c.inner.eval(r)
	if err != nil {
		return false, "", err
	}
	return !pass, "not " + rendered, nil
}

// ---- 词法/语法分析 ----

type condToken struct {
	kind string // ref | str | word | punct
	text string
}

func tokenizeCond(s string) ([]condToken, error) {
	out := make([]condToken, 0, 8)
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case c == '{' && i+1 < len(s) && s[i+1] == '{':
			end := strings.Index(s[i:], "}}")
			if end < 0 {
				return nil, fmt.Errorf("unclosed reference")
			}
			out = append(out, condToken{kind: "ref", text: strings.TrimSpace(s[i : i+end+2])})
			i += end + 2
		case c == '\'' || c == '"':
			quote := c
			var b strings.Builder
			j := i + 1
			closed := false
			for j < len(s) {
				// 只认 \" \' \\ 三种转义；其它 \x 原样保留（正则里的 \d 不能被吃掉）
				if s[j] == '\\' && j+1 < len(s) && (s[j+1] == quote || s[j+1] == '\\') {
					b.WriteByte(s[j+1])
					j += 2
					continue
				}
				if s[j] == quote {
					closed = true
					j++
					break
				}
				b.WriteByte(s[j])
				j++
			}
			if !closed {
				return nil, fmt.Errorf("unclosed quoted string")
			}
			out = append(out, condToken{kind: "str", text: b.String()})
			i = j
		case c == '(' || c == ')' || c == '[' || c == ']' || c == ',':
			out = append(out, condToken{kind: "punct", text: string(c)})
			i++
		default:
			j := i
			for j < len(s) && !strings.ContainsRune(" \t\r\n()[],'\"{", rune(s[j])) {
				j++
			}
			if j == i {
				return nil, fmt.Errorf("unexpected character %q", string(c))
			}
			out = append(out, condToken{kind: "word", text: s[i:j]})
			i = j
		}
	}
	return out, nil
}

type condParser struct {
	toks []condToken
	pos  int
}

func (p *condParser) peek() (condToken, bool) {
	if p.pos >= len(p.toks) {
		return condToken{}, false
	}
	return p.toks[p.pos], true
}

func (p *condParser) next() (condToken, bool) {
	t, ok := p.peek()
	if ok {
		p.pos++
	}
	return t, ok
}

// isCondOp 比较操作符（不含逻辑连接词）
func isCondOp(s string) bool {
	switch strings.ToLower(s) {
	case "eq", "neq", "in", "gte", "lte", "contains", "regex":
		return true
	}
	return false
}

func isCondWord(s string) bool {
	switch strings.ToLower(s) {
	case "and", "or", "not":
		return true
	}
	return false
}

func (p *condParser) parseOr() (condNode, error) {
	first, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	items := []condNode{first}
	for {
		t, ok := p.peek()
		if !ok || t.kind != "word" || !strings.EqualFold(t.text, "or") {
			break
		}
		p.next()
		n, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	if len(items) == 1 {
		return first, nil
	}
	return condOr{items: items}, nil
}

func (p *condParser) parseAnd() (condNode, error) {
	first, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	items := []condNode{first}
	for {
		t, ok := p.peek()
		if !ok || t.kind != "word" || !strings.EqualFold(t.text, "and") {
			break
		}
		p.next()
		n, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	if len(items) == 1 {
		return first, nil
	}
	return condAnd{items: items}, nil
}

func (p *condParser) parseNot() (condNode, error) {
	if t, ok := p.peek(); ok && t.kind == "word" && strings.EqualFold(t.text, "not") {
		p.next()
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return condNot{inner: inner}, nil
	}
	return p.parsePrimary()
}

func (p *condParser) parsePrimary() (condNode, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("unexpected end of expression")
	}
	if t.kind == "punct" && t.text == "(" {
		p.next()
		n, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if closer, ok := p.next(); !ok || closer.kind != "punct" || closer.text != ")" {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		return n, nil
	}
	return p.parseComparison()
}

func (p *condParser) parseComparison() (condNode, error) {
	left, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	t, ok := p.peek()
	if ok && t.kind == "word" && isCondOp(t.text) {
		op := strings.ToLower(t.text)
		p.next()
		right, err := p.parseOperand()
		if err != nil {
			return nil, err
		}
		if op == "in" {
			if !right.isList {
				return nil, fmt.Errorf("operator in needs a list on the right, e.g. ['周一','周二']")
			}
		} else if right.isList {
			return nil, fmt.Errorf("operator %s does not accept a list", op)
		}
		// 字面量正则提前编译：保存期就报语法错误，不等运行时才发现
		if op == "regex" && right.ref == "" {
			if _, err := regexp.Compile(right.text); err != nil {
				return nil, fmt.Errorf("invalid regex %q: %w", right.text, err)
			}
		}
		return condCmp{left: left, right: right, op: op}, nil
	}
	if left.isList {
		return nil, fmt.Errorf("a bare list is not a boolean condition")
	}
	// 裸操作数：字面量必须本身就是布尔，引用留给运行期解析
	if left.ref == "" {
		if _, err := parseIfBool(left.text); err != nil {
			return nil, fmt.Errorf("bare operand %q is not a boolean (want true/false/1/0)", left.text)
		}
	}
	return condCmp{left: left, bare: true}, nil
}

func (p *condParser) parseOperand() (condOperand, error) {
	t, ok := p.next()
	if !ok {
		return condOperand{}, fmt.Errorf("unexpected end of expression")
	}
	switch t.kind {
	case "ref":
		if !condRefRe.MatchString(t.text) {
			return condOperand{}, fmt.Errorf("unsupported reference %s (want {{ run.* }}, {{ steps.<id>.<字段> }} or {{ params.* }})", t.text)
		}
		return condOperand{ref: t.text}, nil
	case "str":
		return condOperand{text: t.text}, nil
	case "word":
		if isCondOp(t.text) || isCondWord(t.text) {
			return condOperand{}, fmt.Errorf("operator %q is not an operand", t.text)
		}
		return condOperand{text: t.text}, nil
	case "punct":
		if t.text != "[" {
			return condOperand{}, fmt.Errorf("unexpected %q", t.text)
		}
		items := make([]condOperand, 0, 4)
		for {
			cur, ok := p.peek()
			if !ok {
				return condOperand{}, fmt.Errorf("unclosed list")
			}
			if cur.kind == "punct" && cur.text == "]" {
				p.next()
				break
			}
			if len(items) > 0 {
				if sep, ok := p.next(); !ok || sep.kind != "punct" || sep.text != "," {
					return condOperand{}, fmt.Errorf("list items must be separated by ,")
				}
			}
			item, err := p.parseOperand()
			if err != nil {
				return condOperand{}, err
			}
			if item.isList {
				return condOperand{}, fmt.Errorf("nested list is not supported")
			}
			items = append(items, item)
		}
		if len(items) == 0 {
			return condOperand{}, fmt.Errorf("empty list")
		}
		return condOperand{items: items, isList: true}, nil
	}
	return condOperand{}, fmt.Errorf("unexpected token %q", t.text)
}
