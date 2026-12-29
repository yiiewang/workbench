// Package business 提供声明式业务对象契约、严格校验与生命周期状态机。
// 本包只依赖标准库；不接受任意代码或表达式。
package business

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrDisabled          = errors.New("business: disabled")
	ErrNotFound          = errors.New("business: not found")
	ErrInvalidDefinition = errors.New("business: invalid definition")
	ErrInvalidRecord     = errors.New("business: invalid record")
	ErrChecksumMismatch  = errors.New("business: checksum mismatch")
	ErrVersionConflict   = errors.New("business: version conflict")
	ErrInvalidTransition = errors.New("business: invalid transition")
	ErrVersionImmutable  = errors.New("business: published version is immutable")
	ErrInputTooLarge     = errors.New("business: input too large")
)

const MaxJSONBytes = 64 * 1024

var identRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

type Field struct {
	Name      string   `json:"name,omitempty"`
	Type      string   `json:"type,omitempty"`
	Required  bool     `json:"required,omitempty"`
	Enum      []string `json:"enum,omitempty"`
	MaxLength int      `json:"maxLength,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
}

type Rule struct {
	ID    string `json:"id,omitempty"`
	Kind  string `json:"kind,omitempty"`
	Field string `json:"field,omitempty"`
}

type Transition struct {
	From       string `json:"from,omitempty"`
	Action     string `json:"action,omitempty"`
	To         string `json:"to,omitempty"`
	GuardField string `json:"guardField,omitempty"`
	GuardValue any    `json:"guardValue,omitempty"`
}

type Lifecycle struct {
	Initial     string       `json:"initial,omitempty"`
	States      []string     `json:"states,omitempty"`
	Transitions []Transition `json:"transitions,omitempty"`
}

type Definition struct {
	Name      string    `json:"name,omitempty"`
	Fields    []Field   `json:"fields,omitempty"`
	Rules     []Rule    `json:"rules,omitempty"`
	Lifecycle Lifecycle `json:"lifecycle"`
}

type SimulationResult struct {
	Valid                   bool
	DefinitionErrors        []string
	RecordErrors            []string
	ReachableStates         []string
	UnreachableStates       []string
	GuardBlockedTransitions int
}

func ChecksumOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ParseDefinition 是定义的唯一严格 JSON 入口（拒绝未知字段、尾随数据与超大输入）。
func ParseDefinition(raw []byte) (Definition, error) {
	var d Definition
	if err := strictDecode(raw, &d); err != nil {
		return Definition{}, err
	}
	if err := ValidateDefinition(d); err != nil {
		return Definition{}, err
	}
	return d, nil
}

// ParseRecordData 解析记录数据为 JSON 对象；未知字段由 ValidateRecord 按 Fields 白名单拒绝。
func ParseRecordData(raw []byte) (map[string]any, error) {
	if len(raw) > MaxJSONBytes {
		return nil, ErrInputTooLarge
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("%w: record data must be a JSON object", ErrInvalidRecord)
	}
	var data map[string]any
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRecord, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data", ErrInvalidRecord)
	}
	if data == nil {
		return nil, fmt.Errorf("%w: null record data", ErrInvalidRecord)
	}
	return data, nil
}

func strictDecode(raw []byte, dst any) error {
	if len(raw) > MaxJSONBytes {
		return ErrInputTooLarge
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidDefinition, err)
	}
	return ensureEOF(dec)
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("%w: trailing data", ErrInvalidDefinition)
	}
	return nil
}

func ValidateDefinition(d Definition) error {
	if !identRe.MatchString(d.Name) {
		return fmt.Errorf("%w: invalid name %q", ErrInvalidDefinition, d.Name)
	}
	fields := map[string]Field{}
	for _, f := range d.Fields {
		if !identRe.MatchString(f.Name) {
			return fmt.Errorf("%w: invalid field name %q", ErrInvalidDefinition, f.Name)
		}
		if _, dup := fields[f.Name]; dup {
			return fmt.Errorf("%w: duplicate field %q", ErrInvalidDefinition, f.Name)
		}
		switch f.Type {
		case "string":
			if f.MaxLength < 0 || f.Min != nil || f.Max != nil || len(f.Enum) > 0 {
				return fmt.Errorf("%w: invalid string field %q", ErrInvalidDefinition, f.Name)
			}
		case "number":
			if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
				return fmt.Errorf("%w: invalid number range %q", ErrInvalidDefinition, f.Name)
			}
			if f.MaxLength != 0 || len(f.Enum) > 0 {
				return fmt.Errorf("%w: invalid number field %q", ErrInvalidDefinition, f.Name)
			}
		case "boolean", "datetime":
			if f.Min != nil || f.Max != nil || f.MaxLength != 0 || len(f.Enum) > 0 {
				return fmt.Errorf("%w: invalid field options %q", ErrInvalidDefinition, f.Name)
			}
		case "enum":
			if len(f.Enum) == 0 || f.Min != nil || f.Max != nil || f.MaxLength != 0 {
				return fmt.Errorf("%w: invalid enum field %q", ErrInvalidDefinition, f.Name)
			}
			seen := map[string]bool{}
			for _, v := range f.Enum {
				if v == "" || seen[v] {
					return fmt.Errorf("%w: invalid enum values %q", ErrInvalidDefinition, f.Name)
				}
				seen[v] = true
			}
		default:
			return fmt.Errorf("%w: unsupported field type %q", ErrInvalidDefinition, f.Type)
		}
		fields[f.Name] = f
	}
	seenRules := map[string]bool{}
	seenPair := map[string]bool{}
	for _, r := range d.Rules {
		if !identRe.MatchString(r.ID) || seenRules[r.ID] {
			return fmt.Errorf("%w: invalid or duplicate rule id %q", ErrInvalidDefinition, r.ID)
		}
		seenRules[r.ID] = true
		f, ok := fields[r.Field]
		if !ok {
			return fmt.Errorf("%w: rule field %q missing", ErrInvalidDefinition, r.Field)
		}
		pair := r.Field + "|" + r.Kind
		if seenPair[pair] {
			return fmt.Errorf("%w: duplicate rule %q", ErrInvalidDefinition, pair)
		}
		seenPair[pair] = true
		switch r.Kind {
		case "required":
			if !f.Required {
				return fmt.Errorf("%w: required rule mismatches field %q", ErrInvalidDefinition, r.Field)
			}
		case "range":
			if f.Type != "number" || f.Min == nil || f.Max == nil {
				return fmt.Errorf("%w: range rule mismatches field %q", ErrInvalidDefinition, r.Field)
			}
		case "enum":
			if f.Type != "enum" || len(f.Enum) == 0 {
				return fmt.Errorf("%w: enum rule mismatches field %q", ErrInvalidDefinition, r.Field)
			}
		case "max_length":
			if f.Type != "string" || f.MaxLength <= 0 {
				return fmt.Errorf("%w: max_length rule mismatches field %q", ErrInvalidDefinition, r.Field)
			}
		default:
			return fmt.Errorf("%w: unsupported rule kind %q", ErrInvalidDefinition, r.Kind)
		}
	}
	lc := d.Lifecycle
	if len(lc.States) == 0 || lc.Initial == "" {
		return fmt.Errorf("%w: lifecycle states required", ErrInvalidDefinition)
	}
	states := map[string]bool{}
	for _, st := range lc.States {
		if !identRe.MatchString(st) || states[st] {
			return fmt.Errorf("%w: invalid or duplicate state %q", ErrInvalidDefinition, st)
		}
		states[st] = true
	}
	if !states[lc.Initial] {
		return fmt.Errorf("%w: initial state %q not in states", ErrInvalidDefinition, lc.Initial)
	}
	seenAction := map[string]bool{}
	for _, t := range lc.Transitions {
		if !states[t.From] || !states[t.To] || !identRe.MatchString(t.Action) {
			return fmt.Errorf("%w: invalid transition %q/%q", ErrInvalidDefinition, t.From, t.Action)
		}
		key := t.From + "|" + t.Action
		if seenAction[key] {
			return fmt.Errorf("%w: duplicate transition %q", ErrInvalidDefinition, key)
		}
		seenAction[key] = true
		if t.GuardField != "" {
			f, ok := fields[t.GuardField]
			if !ok {
				return fmt.Errorf("%w: guard field %q missing", ErrInvalidDefinition, t.GuardField)
			}
			if err := checkGuardValueType(f, t.GuardValue); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkGuardValueType(f Field, v any) error {
	switch f.Type {
	case "string", "datetime":
		if _, ok := v.(string); !ok {
			return fmt.Errorf("%w: guard value type mismatches field %q", ErrInvalidDefinition, f.Name)
		}
	case "number":
		if _, ok := toFloat(v); !ok {
			return fmt.Errorf("%w: guard value type mismatches field %q", ErrInvalidDefinition, f.Name)
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%w: guard value type mismatches field %q", ErrInvalidDefinition, f.Name)
		}
	case "enum":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("%w: guard value type mismatches field %q", ErrInvalidDefinition, f.Name)
		}
		for _, e := range f.Enum {
			if e == s {
				return nil
			}
		}
		return fmt.Errorf("%w: guard value not in enum %q", ErrInvalidDefinition, f.Name)
	}
	return nil
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

func ValidateRecord(d Definition, data map[string]any) error {
	for name, val := range data {
		f, ok := fieldByName(d, name)
		if !ok {
			return fmt.Errorf("%w: unknown field %q", ErrInvalidRecord, name)
		}
		if val == nil {
			if f.Required {
				return fmt.Errorf("%w: required field %q is null", ErrInvalidRecord, name)
			}
			continue
		}
		switch f.Type {
		case "string":
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("%w: field %q must be string", ErrInvalidRecord, name)
			}
			if f.MaxLength > 0 && len([]rune(s)) > f.MaxLength {
				return fmt.Errorf("%w: field %q exceeds maxLength", ErrInvalidRecord, name)
			}
		case "number":
			n, ok := toFloat(val)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
				return fmt.Errorf("%w: field %q must be number", ErrInvalidRecord, name)
			}
			if f.Min != nil && n < *f.Min || f.Max != nil && n > *f.Max {
				return fmt.Errorf("%w: field %q out of range", ErrInvalidRecord, name)
			}
		case "boolean":
			if _, ok := val.(bool); !ok {
				return fmt.Errorf("%w: field %q must be boolean", ErrInvalidRecord, name)
			}
		case "datetime":
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("%w: field %q must be datetime string", ErrInvalidRecord, name)
			}
			if _, err := time.Parse(time.RFC3339, s); err != nil {
				return fmt.Errorf("%w: field %q must be RFC3339", ErrInvalidRecord, name)
			}
		case "enum":
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("%w: field %q must be enum string", ErrInvalidRecord, name)
			}
			found := false
			for _, e := range f.Enum {
				if e == s {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%w: field %q value not in enum", ErrInvalidRecord, name)
			}
		}
	}
	for _, f := range d.Fields {
		if !f.Required {
			continue
		}
		if _, ok := data[f.Name]; !ok {
			return fmt.Errorf("%w: required field %q missing", ErrInvalidRecord, f.Name)
		}
	}
	return nil
}

func fieldByName(d Definition, name string) (Field, bool) {
	for _, f := range d.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func canonicalJSONValue(v any) string {
	switch x := v.(type) {
	case json.Number:
		if f, err := strconv.ParseFloat(string(x), 64); err == nil {
			return canonicalJSONValue(f)
		}
		return string(x)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case map[string]any:
		out := make(map[string]string, len(x))
		for k, val := range x {
			out[k] = canonicalJSONValue(val)
		}
		b, _ := json.Marshal(out)
		return string(b)
	case []any:
		parts := make([]string, 0, len(x))
		for _, val := range x {
			parts = append(parts, canonicalJSONValue(val))
		}
		return "[" + strings.Join(parts, ",") + "]"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func ResolveTransition(d Definition, currentState, action string, data map[string]any) (string, error) {
	for _, t := range d.Lifecycle.Transitions {
		if t.From != currentState || t.Action != action {
			continue
		}
		if t.GuardField != "" {
			got, ok := data[t.GuardField]
			if !ok || got == nil || canonicalJSONValue(got) != canonicalJSONValue(t.GuardValue) {
				return "", fmt.Errorf("%w: guard %q not satisfied", ErrInvalidTransition, t.GuardField)
			}
		}
		return t.To, nil
	}
	return "", fmt.Errorf("%w: no transition from %q on %q", ErrInvalidTransition, currentState, action)
}

// Simulate 静态校验定义与样本，并返回结构可达性与守卫阻断计数；无副作用。
func Simulate(d Definition, sampleJSON string) (SimulationResult, error) {
	res := SimulationResult{}
	if err := ValidateDefinition(d); err != nil {
		res.DefinitionErrors = append(res.DefinitionErrors, err.Error())
	}
	if sampleJSON != "" {
		data, err := ParseRecordData([]byte(sampleJSON))
		if err != nil {
			res.RecordErrors = append(res.RecordErrors, err.Error())
		} else if len(res.DefinitionErrors) == 0 {
			if err := ValidateRecord(d, data); err != nil {
				res.RecordErrors = append(res.RecordErrors, err.Error())
			} else {
				for _, t := range d.Lifecycle.Transitions {
					if t.GuardField == "" {
						continue
					}
					got, ok := data[t.GuardField]
					if !ok || canonicalJSONValue(got) != canonicalJSONValue(t.GuardValue) {
						res.GuardBlockedTransitions++
					}
				}
			}
		}
	}
	// 结构可达性 BFS（忽略 Guard，Guard 阻断单独计数）。
	states := map[string]bool{}
	for _, s := range d.Lifecycle.States {
		states[s] = false
	}
	if _, ok := states[d.Lifecycle.Initial]; ok {
		states[d.Lifecycle.Initial] = true
		queue := []string{d.Lifecycle.Initial}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, t := range d.Lifecycle.Transitions {
				if _, exists := states[t.To]; t.From == cur && exists && !states[t.To] {
					states[t.To] = true
					queue = append(queue, t.To)
				}
			}
		}
	}
	for _, s := range d.Lifecycle.States {
		if states[s] {
			res.ReachableStates = append(res.ReachableStates, s)
		} else {
			res.UnreachableStates = append(res.UnreachableStates, s)
		}
	}
	res.Valid = len(res.DefinitionErrors) == 0 && len(res.RecordErrors) == 0
	return res, nil
}
