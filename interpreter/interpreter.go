package interpreter

import (
	"fmt"
	"prosto/value"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Interpreter struct {
	Globals          map[string]value.Value
	Functions        map[string]*value.Function
	Classes          map[string]*value.Class
	Builtins         map[string]value.Value
	ImportedFiles    map[string]bool
	ImportedPackages map[string]bool
	CallStack        []CallFrame
	CurrentLine      int
	Mutex            sync.RWMutex
}

type CallFrame struct {
	Name string
	Line int
}

type Scope struct {
	Vars        map[string]value.Value
	GlobalNames map[string]bool
	Parent      *Scope
}

func NewScope(parent *Scope) *Scope {
	return &Scope{
		Vars:        make(map[string]value.Value),
		GlobalNames: make(map[string]bool),
		Parent:      parent,
	}
}

func NewInterpreter() *Interpreter {
	interp := &Interpreter{
		Globals:          make(map[string]value.Value),
		Functions:        make(map[string]*value.Function),
		Classes:          make(map[string]*value.Class),
		Builtins:         make(map[string]value.Value),
		ImportedFiles:    make(map[string]bool),
		ImportedPackages: make(map[string]bool),
		CallStack:        []CallFrame{},
	}
	return interp
}

func (i *Interpreter) GetVar(name string, scope *Scope) value.Value {
	for s := scope; s != nil; s = s.Parent {
		if v, ok := s.Vars[name]; ok {
			return v
		}
	}

	i.Mutex.RLock()
	if v, ok := i.Globals[name]; ok {
		i.Mutex.RUnlock()
		return v
	}
	i.Mutex.RUnlock()

	if cls, ok := i.Classes[name]; ok {
		return value.ClassVal(cls)
	}
	if fn, ok := i.Functions[name]; ok {
		return value.FunctionVal(fn)
	}
	if v, ok := i.Builtins[name]; ok {
		return v
	}

	panic(fmt.Errorf("NameError: name '%s' is not defined", name))
}

func (i *Interpreter) AssignVar(name string, val value.Value, scope *Scope) {
	if scope == nil {
		i.Mutex.Lock()
		i.Globals[name] = val
		i.Mutex.Unlock()
		return
	}

	for s := scope; s != nil; s = s.Parent {
		if s.GlobalNames[name] {
			i.Mutex.Lock()
			i.Globals[name] = val
			i.Mutex.Unlock()
			return
		}
	}

	scope.Vars[name] = val
}

func (i *Interpreter) GetAttr(obj value.Value, name string) value.Value {
	if obj.IsObject() && obj.Obj != nil {
		if v, ok := obj.Obj.Attrs.Find(value.String(name)); ok {
			return *v
		}
		if obj.Obj.Class != nil {
			if fn, ok := obj.Obj.Class.Methods[name]; ok {
				return value.FunctionVal(&value.Function{
					Name:   name,
					Params: fn.Params,
					Native: fn.Native,
					Fn: func(interp interface{}, args []value.Value) value.Value {
						i := interp.(*Interpreter)
						all := []value.Value{obj}
						all = append(all, args...)
						return i.CallValue(value.FunctionVal(fn), all, nil)
					},
				})
			}
		}
	}

	if obj.IsNative() && obj.Native != nil {
		return obj.Native.GetAttr(i, name)
	}

	if obj.IsDict() && obj.Dict != nil {
		if v, ok := obj.Dict.Find(value.String(name)); ok {
			return *v
		}
	}

	panic(fmt.Errorf("AttributeError: '%s' has no attribute '%s'", obj.Repr(), name))
}

func (i *Interpreter) SetAttr(obj value.Value, name string, val value.Value) {
	if obj.IsObject() && obj.Obj != nil {
		obj.Obj.Attrs.Set(value.String(name), val)
		return
	}
	if obj.IsNative() && obj.Native != nil {
		obj.Native.SetAttr(i, name, val)
		return
	}
	if obj.IsDict() && obj.Dict != nil {
		obj.Dict.Set(value.String(name), val)
		return
	}
	panic(fmt.Errorf("cannot set attribute '%s'", name))
}

func (i *Interpreter) IndexValue(obj value.Value, idx value.Value) value.Value {
	if obj.IsList() && obj.List != nil {
		index := idx.ToInt()
		n := int64(len(*obj.List))
		if index < 0 {
			index += n
		}
		if index < 0 || index >= n {
			panic(fmt.Errorf("IndexError: index out of range"))
		}
		return (*obj.List)[index]
	}
	if obj.IsString() {
		index := idx.ToInt()
		n := int64(len(obj.S))
		if index < 0 {
			index += n
		}
		if index < 0 || index >= n {
			panic(fmt.Errorf("IndexError: index out of range"))
		}
		return value.String(string(obj.S[index]))
	}
	if obj.IsDict() && obj.Dict != nil {
		if v, ok := obj.Dict.Find(idx); ok {
			return *v
		}
		panic(fmt.Errorf("KeyError: %s", idx.Repr()))
	}
	panic(fmt.Errorf("TypeError: not indexable"))
}

func (i *Interpreter) SliceValue(obj, start, end, step value.Value) value.Value {
	s := int64(1)
	if !step.IsNull() {
		s = step.ToInt()
	}
	if s == 0 {
		panic(fmt.Errorf("ValueError: slice step cannot be zero"))
	}

	normalize := func(x int64, n int64, def int64) int64 {
		if x < 0 {
			x += n
		}
		if x < 0 {
			if s > 0 {
				return 0
			}
			return -1
		}
		if x > n {
			if s > 0 {
				return n
			}
			return n - 1
		}
		return x
	}

	if obj.IsList() && obj.List != nil {
		n := int64(len(*obj.List))
		a := int64(0)
		if !start.IsNull() {
			a = normalize(start.ToInt(), n, 0)
		} else if s < 0 {
			a = n - 1
		}
		b := n
		if !end.IsNull() {
			b = normalize(end.ToInt(), n, n)
		} else if s < 0 {
			b = -1
		}
		var result []value.Value
		if s > 0 {
			for i := a; i < b; i += s {
				result = append(result, (*obj.List)[i])
			}
		} else {
			for i := a; i > b; i += s {
				result = append(result, (*obj.List)[i])
			}
		}
		return value.List(result)
	}

	if obj.IsString() {
		n := int64(len(obj.S))
		a := int64(0)
		if !start.IsNull() {
			a = normalize(start.ToInt(), n, 0)
		} else if s < 0 {
			a = n - 1
		}
		b := n
		if !end.IsNull() {
			b = normalize(end.ToInt(), n, n)
		} else if s < 0 {
			b = -1
		}
		var result strings.Builder
		if s > 0 {
			for i := a; i < b; i += s {
				result.WriteByte(obj.S[i])
			}
		} else {
			for i := a; i > b; i += s {
				result.WriteByte(obj.S[i])
			}
		}
		return value.String(result.String())
	}

	panic(fmt.Errorf("TypeError: not sliceable"))
}

func (i *Interpreter) CallValue(callee value.Value, args []value.Value, scope *Scope) value.Value {
	if callee.IsFunction() && callee.Fn != nil {
		fn := callee.Fn
		if fn.Native && fn.Fn != nil {
			return fn.Fn(i, args)
		}
		child := NewScope(scope)
		for idx, param := range fn.Params {
			if idx < len(args) {
				child.Vars[param] = args[idx]
			}
		}
		frameLine := i.CurrentLine
		i.CallStack = append(i.CallStack, CallFrame{Name: fn.Name, Line: frameLine})
		defer func() {
			if len(i.CallStack) > 0 {
				i.CallStack = i.CallStack[:len(i.CallStack)-1]
			}
		}()
		i.RunLines(fn.Block, child, 0)
		return value.Null()
	}

	if callee.IsClass() && callee.Cls != nil {
		obj := &value.Object{
			Class: callee.Cls,
			Attrs: &value.Dict{},
		}
		self := value.ObjectVal(obj)
		if fn, ok := callee.Cls.Methods["__init__"]; ok {
			all := []value.Value{self}
			all = append(all, args...)
			i.CallValue(value.FunctionVal(fn), all, scope)
		}
		return self
	}

	panic(fmt.Errorf("TypeError: not callable"))
}

func (i *Interpreter) EvalExpr(expr string, scope *Scope) value.Value {
	expr = TransformArrow(expr)
	return NewParser(expr, i, scope).parseTop()
}

func TransformArrow(expr string) string {
	var inStr byte
	depth := 0
	for idx := 0; idx+1 < len(expr); idx++ {
		c := expr[idx]
		if inStr != 0 {
			if c == inStr {
				inStr = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			inStr = c
		} else if c == '(' || c == '[' || c == '{' {
			depth++
		} else if c == ')' || c == ']' || c == '}' {
			depth--
		} else if c == '=' && expr[idx+1] == '>' && depth == 0 {
			left := strings.TrimSpace(expr[:idx])
			right := strings.TrimSpace(expr[idx+2:])
			params := left
			if len(left) >= 2 && left[0] == '(' && left[len(left)-1] == ')' {
				params = left[1 : len(left)-1]
			}
			return "lambda " + params + ": " + right
		}
	}
	return expr
}

func (i *Interpreter) RunLines(lines []string, scope *Scope, baseLine int) {
	var inMultilineComment bool
	for idx, line := range lines {
		i.CurrentLine = baseLine + idx
		line = strings.TrimRight(line, "\n")
		stripped := strings.TrimSpace(line)

		if inMultilineComment {
			if strings.HasSuffix(stripped, "--") {
				inMultilineComment = false
			}
			continue
		}
		if strings.HasPrefix(stripped, "--") {
			if !strings.HasSuffix(stripped, "--") {
				inMultilineComment = true
			}
			continue
		}
		if stripped == "" || strings.HasPrefix(stripped, "#") {
			continue
		}

		switch {
		case stripped == "return":
			panic(ReturnSignal{})
		case strings.HasPrefix(stripped, "return "):
			expr := strings.TrimSpace(stripped[6:])
			panic(ReturnSignal{Value: i.EvalExpr(expr, scope)})
		case stripped == "break":
			panic(BreakSignal{})
		case stripped == "continue":
			panic(ContinueSignal{})
		case strings.HasPrefix(stripped, "import "):
			target := strings.TrimSpace(strings.TrimPrefix(stripped, "import "))
			if len(target) >= 2 && ((target[0] == '"' && target[len(target)-1] == '"') || (target[0] == '\'' && target[len(target)-1] == '\'')) {
				target = target[1 : len(target)-1]
			}
			quoted := strconv.Quote(target)
			i.EvalExpr("import("+quoted+")", scope)
			continue
		case strings.HasPrefix(stripped, "import_pkg "):
			target := strings.TrimSpace(strings.TrimPrefix(stripped, "import_pkg "))
			if len(target) >= 2 && ((target[0] == '"' && target[len(target)-1] == '"') || (target[0] == '\'' && target[len(target)-1] == '\'')) {
				target = target[1 : len(target)-1]
			}
			quoted := strconv.Quote(target)
			i.EvalExpr("import_pkg("+quoted+")", scope)
			continue
		}

		i.EvalExpr(stripped, scope)
	}
}

type ReturnSignal struct{ Value value.Value }
type BreakSignal struct{}
type ContinueSignal struct{}

// 辅助函数
func isDunder(s string) bool {
	return len(s) >= 4 && strings.HasPrefix(s, "__") && strings.HasSuffix(s, "__")
}

func ParseParams(s string) []string {
	var result []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func BraceDelta(line string) int {
	delta := 0
	var inStr byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inStr != 0 {
			if c == '\\' {
				i++
				continue
			}
			if c == inStr {
				inStr = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			inStr = c
			continue
		}
		if c == '#' {
			break
		}
		if c == '{' {
			delta++
		} else if c == '}' {
			delta--
		}
	}
	return delta
}

func GetBraceBlock(lines []string, start int) ([]string, int) {
	i := start
	for i < len(lines) && !strings.Contains(lines[i], "{") {
		i++
	}
	if i >= len(lines) {
		return []string{}, len(lines)
	}
	var collected strings.Builder
	count := 0
	j := i
	for ; j < len(lines); j++ {
		collected.WriteString(lines[j])
		collected.WriteByte('\n')
		count += BraceDelta(lines[j])
		if count == 0 {
			break
		}
	}
	text := collected.String()
	first := strings.Index(text, "{")
	last := strings.LastIndex(text, "}")
	if first == -1 || last == -1 || last <= first {
		return []string{}, j + 1
	}
	inner := text[first+1 : last]
	var result []string
	for _, l := range strings.Split(inner, "\n") {
		if strings.TrimSpace(l) != "" {
			result = append(result, l)
		}
	}
	return result, j + 1
}

func SplitArgs(s string) []string {
	var result []string
	var current strings.Builder
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr != 0 {
			if c == '\\' {
				current.WriteByte(c)
				if i+1 < len(s) {
					current.WriteByte(s[i+1])
					i++
				}
				continue
			}
			if c == inStr {
				inStr = 0
			}
			current.WriteByte(c)
			continue
		}
		if c == '"' || c == '\'' {
			inStr = c
			current.WriteByte(c)
			continue
		}
		if c == '(' || c == '[' || c == '{' {
			depth++
		} else if c == ')' || c == ']' || c == '}' {
			depth--
		} else if c == ',' && depth == 0 {
			result = append(result, strings.TrimSpace(current.String()))
			current.Reset()
			continue
		}
		current.WriteByte(c)
	}
	if current.Len() > 0 {
		result = append(result, strings.TrimSpace(current.String()))
	}
	return result
}

func ParseSequence(interp *Interpreter, expr string, scope *Scope) []value.Value {
	expr = strings.TrimSpace(expr)
	re := regexp.MustCompile(`^(-?\d+)\s*,\s*(-?\d+)\s*,\s*(-?\d+)$`)
	if matches := re.FindStringSubmatch(expr); matches != nil {
		a, _ := strconv.ParseInt(matches[1], 10, 64)
		b, _ := strconv.ParseInt(matches[2], 10, 64)
		c, _ := strconv.ParseInt(matches[3], 10, 64)
		var result []value.Value
		if c > 0 {
			for i := a; i <= b; i += c {
				result = append(result, value.Int(i))
			}
		} else {
			for i := a; i >= b; i += c {
				result = append(result, value.Int(i))
			}
		}
		return result
	}
	val := interp.EvalExpr(expr, scope)
	if val.IsList() && val.List != nil {
		return *val.List
	}
	return nil
}
