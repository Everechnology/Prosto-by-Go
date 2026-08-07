package value

import (
	"strconv"
	"strings"
	"sync"
)

type Type int

const (
	TNull Type = iota
	TBool
	TInt
	TFloat
	TString
	TList
	TDict
	TFunction
	TClass
	TObject
	TNativeObject
	THandle
)

type Value struct {
	Type   Type
	B      bool
	I      int64
	F      float64
	S      string
	List   *[]Value
	Dict   *Dict
	Fn     *Function
	Cls    *Class
	Obj    *Object
	Native NativeObject
	Handle interface{}
}

type Dict struct {
	mu    sync.RWMutex
	Items []DictItem
}

type DictItem struct {
	Key   Value
	Value Value
}

type Function struct {
	Name   string
	Params []string
	Block  []string
	Native bool
	Fn     func(interp interface{}, args []Value) Value
}

type Class struct {
	Name    string
	Methods map[string]*Function
}

type Object struct {
	Class *Class
	Attrs *Dict
}

type NativeObject interface {
	GetAttr(interp interface{}, name string) Value
	SetAttr(interp interface{}, name string, val Value)
	Repr() string
}

// --- 构造函数 ---

func Null() Value          { return Value{Type: TNull} }
func Bool(b bool) Value    { return Value{Type: TBool, B: b} }
func Int(i int64) Value    { return Value{Type: TInt, I: i} }
func Float(f float64) Value { return Value{Type: TFloat, F: f} }
func String(s string) Value { return Value{Type: TString, S: s} }

func List(vals []Value) Value {
	return Value{Type: TList, List: &vals}
}

func DictFromPairs(pairs []DictItem) Value {
	d := &Dict{Items: pairs}
	return Value{Type: TDict, Dict: d}
}

func FunctionVal(fn *Function) Value {
	return Value{Type: TFunction, Fn: fn}
}

func ClassVal(cls *Class) Value {
	return Value{Type: TClass, Cls: cls}
}

func ObjectVal(obj *Object) Value {
	return Value{Type: TObject, Obj: obj}
}

func NativeObjectVal(n NativeObject) Value {
	return Value{Type: TNativeObject, Native: n}
}

func HandleVal(h interface{}) Value {
	return Value{Type: THandle, Handle: h}
}

// --- 类型判断 ---

func (v Value) IsNull() bool      { return v.Type == TNull }
func (v Value) IsBool() bool      { return v.Type == TBool }
func (v Value) IsInt() bool       { return v.Type == TInt }
func (v Value) IsFloat() bool     { return v.Type == TFloat }
func (v Value) IsNumber() bool    { return v.Type == TInt || v.Type == TFloat || v.Type == TBool }
func (v Value) IsString() bool    { return v.Type == TString }
func (v Value) IsList() bool      { return v.Type == TList }
func (v Value) IsDict() bool      { return v.Type == TDict }
func (v Value) IsFunction() bool  { return v.Type == TFunction }
func (v Value) IsClass() bool     { return v.Type == TClass }
func (v Value) IsObject() bool    { return v.Type == TObject }
func (v Value) IsNative() bool    { return v.Type == TNativeObject }
func (v Value) IsHandle() bool    { return v.Type == THandle }

// --- 类型转换 ---

func (v Value) ToBool() bool {
	switch v.Type {
	case TNull:
		return false
	case TBool:
		return v.B
	case TInt:
		return v.I != 0
	case TFloat:
		return v.F != 0
	case TString:
		return len(v.S) > 0
	case TList:
		return v.List != nil && len(*v.List) > 0
	case TDict:
		return v.Dict != nil && len(v.Dict.Items) > 0
	default:
		return true
	}
}

func (v Value) ToInt() int64 {
	switch v.Type {
	case TNull:
		return 0
	case TBool:
		if v.B { return 1 }
		return 0
	case TInt:
		return v.I
	case TFloat:
		return int64(v.F)
	case TString:
		if n, err := strconv.ParseInt(v.S, 0, 64); err == nil { return n }
		return 0
	default:
		return 0
	}
}

func (v Value) ToFloat() float64 {
	switch v.Type {
	case TNull:
		return 0
	case TBool:
		if v.B { return 1 }
		return 0
	case TInt:
		return float64(v.I)
	case TFloat:
		return v.F
	case TString:
		if f, err := strconv.ParseFloat(v.S, 64); err == nil { return f }
		return 0
	default:
		return 0
	}
}

func (v Value) ToString() string {
	switch v.Type {
	case TNull:
		return "None"
	case TBool:
		if v.B { return "True" }
		return "False"
	case TInt:
		return strconv.FormatInt(v.I, 10)
	case TFloat:
		return strconv.FormatFloat(v.F, 'g', -1, 64)
	case TString:
		return v.S
	default:
		return v.Repr()
	}
}

func (v Value) Repr() string {
	switch v.Type {
	case TNull:
		return "None"
	case TBool:
		if v.B { return "True" }
		return "False"
	case TInt:
		return strconv.FormatInt(v.I, 10)
	case TFloat:
		return strconv.FormatFloat(v.F, 'g', -1, 64)
	case TString:
		return `"` + strings.ReplaceAll(v.S, `"`, `\"`) + `"`
	case TList:
		if v.List == nil { return "[]" }
		parts := make([]string, len(*v.List))
		for i, item := range *v.List {
			parts[i] = item.Repr()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case TDict:
		if v.Dict == nil { return "{}" }
		parts := make([]string, len(v.Dict.Items))
		for i, item := range v.Dict.Items {
			parts[i] = item.Key.Repr() + ": " + item.Value.Repr()
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case TFunction:
		if v.Fn != nil { return "<function " + v.Fn.Name + ">" }
		return "<function>"
	case TClass:
		if v.Cls != nil { return "<class " + v.Cls.Name + ">" }
		return "<class>"
	case TObject:
		if v.Obj != nil && v.Obj.Class != nil { return "<object " + v.Obj.Class.Name + ">" }
		return "<object>"
	case TNativeObject:
		if v.Native != nil { return v.Native.Repr() }
		return "<native>"
	case THandle:
		return "<handle>"
	default:
		return "<value>"
	}
}

// --- Dict 方法 ---

func (d *Dict) Find(key Value) (*Value, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for i := range d.Items {
		if Equal(d.Items[i].Key, key) {
			return &d.Items[i].Value, true
		}
	}
	return nil, false
}

func (d *Dict) Get(key, def Value) Value {
	if v, ok := d.Find(key); ok {
		return *v
	}
	return def
}

func (d *Dict) Set(key, val Value) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.Items {
		if Equal(d.Items[i].Key, key) {
			d.Items[i].Value = val
			return
		}
	}
	d.Items = append(d.Items, DictItem{Key: key, Value: val})
}

func (d *Dict) Delete(key Value) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.Items {
		if Equal(d.Items[i].Key, key) {
			d.Items = append(d.Items[:i], d.Items[i+1:]...)
			return true
		}
	}
	return false
}

func (d *Dict) Keys() []Value {
	d.mu.RLock()
	defer d.mu.RUnlock()
	keys := make([]Value, len(d.Items))
	for i, item := range d.Items {
		keys[i] = item.Key
	}
	return keys
}

func (d *Dict) Values() []Value {
	d.mu.RLock()
	defer d.mu.RUnlock()
	vals := make([]Value, len(d.Items))
	for i, item := range d.Items {
		vals[i] = item.Value
	}
	return vals
}

// --- 比较 ---

func Equal(a, b Value) bool {
	if a.Type != b.Type {
		if a.IsNumber() && b.IsNumber() {
			return a.ToFloat() == b.ToFloat()
		}
		return false
	}
	switch a.Type {
	case TNull:
		return true
	case TBool:
		return a.B == b.B
	case TInt:
		return a.I == b.I
	case TFloat:
		return a.F == b.F
	case TString:
		return a.S == b.S
	case TList:
		if a.List == nil || b.List == nil { return a.List == nil && b.List == nil }
		if len(*a.List) != len(*b.List) { return false }
		for i := range *a.List {
			if !Equal((*a.List)[i], (*b.List)[i]) { return false }
		}
		return true
	case TDict:
		if a.Dict == nil || b.Dict == nil { return a.Dict == nil && b.Dict == nil }
		if len(a.Dict.Items) != len(b.Dict.Items) { return false }
		for _, item := range a.Dict.Items {
			if val, ok := b.Dict.Find(item.Key); !ok || !Equal(item.Value, *val) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func Less(a, b Value) bool {
	if a.IsNumber() && b.IsNumber() {
		return a.ToFloat() < b.ToFloat()
	}
	if a.Type == TString && b.Type == TString {
		return a.S < b.S
	}
	if a.Type == TBool && b.Type == TBool {
		return !a.B && b.B
	}
	return a.Repr() < b.Repr()
}