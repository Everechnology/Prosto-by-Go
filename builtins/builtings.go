package builtins

import (
	"archive/zip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"math"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"prosto/interpreter"
	"prosto/value"
)

func RegisterBuiltins(interp *interpreter.Interpreter) {
	interp.Builtins["PROJECT_NAME"] = value.String("ProstoGo")
	interp.Builtins["VERSION"] = value.String("2.0.0")
	interp.Builtins["system"] = value.String(GetPlatform())
	interp.Builtins["now"] = value.String(time.Now().Format("2006-01-02 15:04:05"))

	interp.Builtins["true"] = value.Bool(true)
	interp.Builtins["True"] = value.Bool(true)
	interp.Builtins["false"] = value.Bool(false)
	interp.Builtins["False"] = value.Bool(false)
	interp.Builtins["None"] = value.Null()
	interp.Builtins["null"] = value.Null()

	// ====== 基础 I/O ======
	interp.Builtins["print"] = value.FunctionVal(&value.Function{
		Name:   "print",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			// 检查 kwargs
			var endStr string = "\n"
			actualArgs := args
			if len(args) > 0 && args[len(args)-1].IsDict() {
				if v, ok := args[len(args)-1].Dict.Find(value.String("end")); ok {
					endStr = v.ToString()
					actualArgs = args[:len(args)-1]
				}
			}
			var parts []string
			for i, arg := range actualArgs {
				if i > 0 {
					parts = append(parts, " ")
				}
				if arg.IsList() {
					for _, item := range *arg.List {
						if item.IsNative() && item.Native != nil {
							parts = append(parts, item.Native.Repr())
						} else {
							parts = append(parts, item.ToString())
						}
					}
				} else if arg.IsNative() && arg.Native != nil {
					parts = append(parts, arg.Native.Repr())
				} else {
					parts = append(parts, arg.ToString())
				}
			}
			fmt.Print(strings.Join(parts, "") + endStr)
			return value.Null()
		},
	})

	interp.Builtins["input"] = value.FunctionVal(&value.Function{
		Name:   "input",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				fmt.Print(args[0].ToString())
			}
			var s string
			fmt.Scanln(&s)
			return value.String(s)
		},
	})

	interp.Builtins["exit"] = value.FunctionVal(&value.Function{
		Name:   "exit",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			os.Exit(0)
			return value.Null()
		},
	})

	// ====== 数学 ======
	interp.Builtins["abs"] = value.FunctionVal(&value.Function{
		Name:   "abs",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			if args[0].IsInt() {
				if args[0].I < 0 {
					return value.Int(-args[0].I)
				}
				return args[0]
			}
			return value.Float(math.Abs(args[0].ToFloat()))
		},
	})

	interp.Builtins["len"] = value.FunctionVal(&value.Function{
		Name:   "len",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			v := args[0]
			if v.IsString() {
				return value.Int(int64(len(v.S)))
			}
			if v.IsList() && v.List != nil {
				return value.Int(int64(len(*v.List)))
			}
			if v.IsDict() && v.Dict != nil {
				return value.Int(int64(len(v.Dict.Items)))
			}
			if v.IsHandle() {
				return value.Int(1)
			}
			return value.Int(0)
		},
	})

	interp.Builtins["min"] = value.FunctionVal(&value.Function{
		Name:   "min",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("min() arg is empty"))
			}
			var vals []value.Value
			if len(args) == 1 && args[0].IsList() && args[0].List != nil {
				vals = *args[0].List
			} else {
				vals = args
			}
			if len(vals) == 0 {
				panic(fmt.Errorf("min() arg is empty"))
			}
			best := vals[0]
			for _, v := range vals[1:] {
				if value.Less(v, best) {
					best = v
				}
			}
			return best
		},
	})

	interp.Builtins["max"] = value.FunctionVal(&value.Function{
		Name:   "max",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("max() arg is empty"))
			}
			var vals []value.Value
			if len(args) == 1 && args[0].IsList() && args[0].List != nil {
				vals = *args[0].List
			} else {
				vals = args
			}
			if len(vals) == 0 {
				panic(fmt.Errorf("max() arg is empty"))
			}
			best := vals[0]
			for _, v := range vals[1:] {
				if value.Less(best, v) {
					best = v
				}
			}
			return best
		},
	})

	interp.Builtins["sum"] = value.FunctionVal(&value.Function{
		Name:   "sum",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			var vals []value.Value
			if len(args) == 1 && args[0].IsList() && args[0].List != nil {
				vals = *args[0].List
			} else {
				vals = args
			}
			if len(vals) == 0 {
				return value.Int(0)
			}
			allInt := true
			var sumInt int64
			var sumFloat float64
			for _, v := range vals {
				if !v.IsInt() {
					allInt = false
				}
				sumInt += v.ToInt()
				sumFloat += v.ToFloat()
			}
			if allInt {
				return value.Int(sumInt)
			}
			return value.Float(sumFloat)
		},
	})

	interp.Builtins["round"] = value.FunctionVal(&value.Function{
		Name:   "round",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			n := int64(0)
			if len(args) > 1 {
				n = args[1].ToInt()
			}
			pow10 := math.Pow(10, float64(n))
			r := math.Round(args[0].ToFloat()*pow10) / pow10
			if n <= 0 {
				return value.Int(int64(r))
			}
			return value.Float(r)
		},
	})

	interp.Builtins["pi"] = value.Float(math.Pi)
	interp.Builtins["e"] = value.Float(math.E)

	interp.Builtins["sin"] = value.FunctionVal(&value.Function{
		Name:   "sin",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Float(math.Sin(x))
		},
	})

	interp.Builtins["cos"] = value.FunctionVal(&value.Function{
		Name:   "cos",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Float(math.Cos(x))
		},
	})

	interp.Builtins["tan"] = value.FunctionVal(&value.Function{
		Name:   "tan",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Float(math.Tan(x))
		},
	})

	interp.Builtins["sqrt"] = value.FunctionVal(&value.Function{
		Name:   "sqrt",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Float(math.Sqrt(x))
		},
	})

	interp.Builtins["log"] = value.FunctionVal(&value.Function{
		Name:   "log",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Float(0)
			}
			x := args[0].ToFloat()
			if len(args) > 1 && !args[1].IsNull() {
				return value.Float(math.Log(x) / math.Log(args[1].ToFloat()))
			}
			return value.Float(math.Log(x))
		},
	})

	interp.Builtins["floor"] = value.FunctionVal(&value.Function{
		Name:   "floor",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Int(int64(math.Floor(x)))
		},
	})

	interp.Builtins["ceil"] = value.FunctionVal(&value.Function{
		Name:   "ceil",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := 0.0
			if len(args) > 0 {
				x = args[0].ToFloat()
			}
			return value.Int(int64(math.Ceil(x)))
		},
	})

	interp.Builtins["pow"] = value.FunctionVal(&value.Function{
		Name:   "pow",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Int(0)
			}
			return applyBinary("**", args[0], args[1])
		},
	})

	// ====== 字符串 ======
	interp.Builtins["str"] = value.FunctionVal(&value.Function{
		Name:   "str",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(args[0].ToString())
		},
	})

	interp.Builtins["int"] = value.FunctionVal(&value.Function{
		Name:   "int",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			if len(args) >= 2 && args[0].IsString() {
				base := int(args[1].ToInt())
				if n, err := strconv.ParseInt(args[0].S, base, 64); err == nil {
					return value.Int(n)
				}
			}
			return value.Int(args[0].ToInt())
		},
	})

	interp.Builtins["float"] = value.FunctionVal(&value.Function{
		Name:   "float",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Float(0)
			}
			return value.Float(args[0].ToFloat())
		},
	})

	interp.Builtins["upper"] = value.FunctionVal(&value.Function{
		Name:   "upper",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(strings.ToUpper(args[0].ToString()))
		},
	})

	interp.Builtins["lower"] = value.FunctionVal(&value.Function{
		Name:   "lower",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(strings.ToLower(args[0].ToString()))
		},
	})

	interp.Builtins["split"] = value.FunctionVal(&value.Function{
		Name:   "split",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			s := args[0].ToString()
			sep := " "
			if len(args) > 1 && !args[1].IsNull() {
				sep = args[1].ToString()
			}
			var parts []string
			if sep == "" {
				parts = strings.Fields(s)
			} else {
				parts = strings.Split(s, sep)
			}
			result := make([]value.Value, len(parts))
			for i, p := range parts {
				result[i] = value.String(p)
			}
			return value.List(result)
		},
	})

	interp.Builtins["join"] = value.FunctionVal(&value.Function{
		Name:   "join",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil {
				return value.String("")
			}
			sep := " "
			if len(args) > 1 {
				sep = args[1].ToString()
			}
			parts := make([]string, len(*args[0].List))
			for i, v := range *args[0].List {
				parts[i] = v.ToString()
			}
			return value.String(strings.Join(parts, sep))
		},
	})

	interp.Builtins["replace"] = value.FunctionVal(&value.Function{
		Name:   "replace",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 3 {
				panic(fmt.Errorf("replace(s, old, new) requires 3 arguments"))
			}
			s := args[0].ToString()
			old := args[1].ToString()
			new := args[2].ToString()
			count := -1
			if len(args) > 3 && args[3].IsInt() {
				count = int(args[3].ToInt())
			}
			if count < 0 {
				return value.String(strings.ReplaceAll(s, old, new))
			}
			return value.String(strings.Replace(s, old, new, count))
		},
	})

	interp.Builtins["find"] = value.FunctionVal(&value.Function{
		Name:   "find",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Int(-1)
			}
			pos := strings.Index(args[0].ToString(), args[1].ToString())
			return value.Int(int64(pos))
		},
	})

	interp.Builtins["slice"] = value.FunctionVal(&value.Function{
		Name:   "slice",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 3 {
				panic(fmt.Errorf("slice(x, start, end) requires 3 arguments"))
			}
			i := interp.(*interpreter.Interpreter)
			return i.SliceValue(args[0], args[1], args[2], value.Null())
		},
	})

	interp.Builtins["format"] = value.FunctionVal(&value.Function{
		Name:   "format",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			fmtStr := args[0].ToString()
			rest := args[1:]
			var formatArgs []interface{}
			kwargsMap := make(map[string]interface{})
			for _, arg := range rest {
				if arg.IsDict() && arg.Dict != nil {
					for _, item := range arg.Dict.Items {
						kwargsMap[item.Key.ToString()] = item.Value.ToString()
					}
				} else {
					formatArgs = append(formatArgs, arg.ToString())
				}
			}
			result := fmtStr
			// 处理 {0} {1} 风格
			for i, arg := range formatArgs {
				placeholder := fmt.Sprintf("{%d}", i)
				result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", arg))
			}
			// 处理 {name} 风格
			for k, v := range kwargsMap {
				placeholder := fmt.Sprintf("{%s}", k)
				result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", v))
			}
			return value.String(result)
		},
	})

	interp.Builtins["template"] = value.FunctionVal(&value.Function{
		Name:   "template",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			tmpl := args[0].ToString()
			var data *value.Dict
			if len(args) > 1 && args[1].IsDict() {
				data = args[1].Dict
			}
			result := tmpl
			re := regexp.MustCompile(`\$\{([^}]+)\}`)
			result = re.ReplaceAllStringFunc(result, func(match string) string {
				key := match[2 : len(match)-1]
				if data != nil {
					if v, ok := data.Find(value.String(key)); ok {
						return v.ToString()
					}
				}
				return match
			})
			return value.String(result)
		},
	})

	// ====== 时间 ======
	interp.Builtins["time"] = value.FunctionVal(&value.Function{
		Name:   "time",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			return value.Int(time.Now().Unix())
		},
	})

	interp.Builtins["date"] = value.FunctionVal(&value.Function{
		Name:   "date",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			fmtStr := "2006-01-02 15:04:05"
			if len(args) > 0 && args[0].IsString() {
				fmtStr = args[0].S
			}
			return value.String(time.Now().Format(fmtStr))
		},
	})

	interp.Builtins["sleep"] = value.FunctionVal(&value.Function{
		Name:   "sleep",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			sec := 0.0
			if len(args) > 0 {
				sec = args[0].ToFloat()
			}
			time.Sleep(time.Duration(sec * float64(time.Second)))
			return value.Null()
		},
	})

	// ====== 路径 ======
	interp.Builtins["basename"] = value.FunctionVal(&value.Function{
		Name:   "basename",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(filepath.Base(args[0].ToString()))
		},
	})

	interp.Builtins["dirname"] = value.FunctionVal(&value.Function{
		Name:   "dirname",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(filepath.Dir(args[0].ToString()))
		},
	})

	interp.Builtins["extname"] = value.FunctionVal(&value.Function{
		Name:   "extname",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(filepath.Ext(args[0].ToString()))
		},
	})

	interp.Builtins["joinpath"] = value.FunctionVal(&value.Function{
		Name:   "joinpath",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.String("")
			}
			paths := make([]string, len(args))
			for i, arg := range args {
				paths[i] = arg.ToString()
			}
			return value.String(filepath.Join(paths...))
		},
	})

	interp.Builtins["abspath"] = value.FunctionVal(&value.Function{
		Name:   "abspath",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if path, err := filepath.Abs(args[0].ToString()); err == nil {
				return value.String(path)
			}
			return args[0]
		},
	})

	interp.Builtins["cwd"] = value.FunctionVal(&value.Function{
		Name:   "cwd",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if dir, err := os.Getwd(); err == nil {
				return value.String(dir)
			}
			return value.String("")
		},
	})

	interp.Builtins["chdir"] = value.FunctionVal(&value.Function{
		Name:   "chdir",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				os.Chdir(args[0].ToString())
			}
			return value.Null()
		},
	})

	// ====== 类型 ======
	interp.Builtins["type"] = value.FunctionVal(&value.Function{
		Name:   "type",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("null")
			}
			switch args[0].Type {
			case value.TNull:
				return value.String("null")
			case value.TBool:
				return value.String("bool")
			case value.TInt:
				return value.String("int")
			case value.TFloat:
				return value.String("float")
			case value.TString:
				return value.String("str")
			case value.TList:
				return value.String("list")
			case value.TDict:
				return value.String("dict")
			case value.TFunction:
				return value.String("function")
			case value.TClass:
				return value.String("class")
			case value.TObject:
				return value.String("object")
			case value.TNativeObject:
				return value.String("native")
			case value.THandle:
				return value.String("handle")
			default:
				return value.String("unknown")
			}
		},
	})

	// ====== 容器 ======
	interp.Builtins["list"] = value.FunctionVal(&value.Function{
		Name:   "list",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			if args[0].IsList() {
				return args[0]
			}
			if args[0].IsString() {
				result := make([]value.Value, len(args[0].S))
				for i, c := range args[0].S {
					result[i] = value.String(string(c))
				}
				return value.List(result)
			}
			if args[0].IsDict() && args[0].Dict != nil {
				result := make([]value.Value, len(args[0].Dict.Items))
				for i, item := range args[0].Dict.Items {
					result[i] = item.Key
				}
				return value.List(result)
			}
			return value.List([]value.Value{args[0]})
		},
	})

	interp.Builtins["dict"] = value.FunctionVal(&value.Function{
		Name:   "dict",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 && args[0].IsDict() {
				return args[0]
			}
			return value.DictFromPairs([]value.DictItem{})
		},
	})

	interp.Builtins["tuple"] = interp.Builtins["list"]
	interp.Builtins["set"] = interp.Builtins["list"]

	interp.Builtins["range"] = value.FunctionVal(&value.Function{
		Name:   "range",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			start, end, step := int64(0), int64(0), int64(1)
			switch len(args) {
			case 1:
				end = args[0].ToInt()
			case 2:
				start = args[0].ToInt()
				end = args[1].ToInt()
			case 3:
				start = args[0].ToInt()
				end = args[1].ToInt()
				step = args[2].ToInt()
			}
			if step == 0 {
				panic(fmt.Errorf("range step cannot be zero"))
			}
			var result []value.Value
			if step > 0 {
				for i := start; i < end; i += step {
					result = append(result, value.Int(i))
				}
			} else {
				for i := start; i > end; i += step {
					result = append(result, value.Int(i))
				}
			}
			return value.List(result)
		},
	})

	interp.Builtins["sorted"] = value.FunctionVal(&value.Function{
		Name:   "sorted",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, len(*args[0].List))
			copy(result, *args[0].List)
			rev := false
			if len(args) > 1 {
				rev = args[1].ToBool()
			}
			// 简单冒泡排序（保持与 Python 版一致）
			for i := 0; i < len(result); i++ {
				for j := i + 1; j < len(result); j++ {
					if rev {
						if value.Less(result[i], result[j]) {
							result[i], result[j] = result[j], result[i]
						}
					} else {
						if value.Less(result[j], result[i]) {
							result[i], result[j] = result[j], result[i]
						}
					}
				}
			}
			return value.List(result)
		},
	})

	interp.Builtins["enumerate"] = value.FunctionVal(&value.Function{
		Name:   "enumerate",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, len(*args[0].List))
			for i, v := range *args[0].List {
				result[i] = value.List([]value.Value{value.Int(int64(i)), v})
			}
			return value.List(result)
		},
	})

	interp.Builtins["zip"] = value.FunctionVal(&value.Function{
		Name:   "zip",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			for _, a := range args {
				if !a.IsList() {
					panic(fmt.Errorf("zip() arguments must be lists"))
				}
			}
			minLen := int64(1<<62 - 1)
			for _, a := range args {
				if a.List != nil && int64(len(*a.List)) < minLen {
					minLen = int64(len(*a.List))
				}
			}
			if minLen == 1<<62-1 {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, minLen)
			for i := int64(0); i < minLen; i++ {
				row := make([]value.Value, len(args))
				for j, a := range args {
					if a.List != nil {
						row[j] = (*a.List)[i]
					}
				}
				result[i] = value.List(row)
			}
			return value.List(result)
		},
	})

	// ====== 函数式 ======
	interp.Builtins["map"] = value.FunctionVal(&value.Function{
		Name:   "map",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 || !args[0].IsFunction() || !args[1].IsList() {
				return value.List([]value.Value{})
			}
			i := interp.(*interpreter.Interpreter)
			result := make([]value.Value, 0)
			if args[1].List != nil {
				for _, v := range *args[1].List {
					result = append(result, i.CallValue(args[0], []value.Value{v}, nil))
				}
			}
			return value.List(result)
		},
	})

	interp.Builtins["filter"] = value.FunctionVal(&value.Function{
		Name:   "filter",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 || !args[0].IsFunction() || !args[1].IsList() {
				return value.List([]value.Value{})
			}
			i := interp.(*interpreter.Interpreter)
			result := make([]value.Value, 0)
			if args[1].List != nil {
				for _, v := range *args[1].List {
					if i.CallValue(args[0], []value.Value{v}, nil).ToBool() {
						result = append(result, v)
					}
				}
			}
			return value.List(result)
		},
	})

	// ====== JSON ======
	interp.Builtins["json_parse"] = value.FunctionVal(&value.Function{
		Name:   "json_parse",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Null()
			}
			var data interface{}
			if err := json.Unmarshal([]byte(args[0].ToString()), &data); err != nil {
				panic(fmt.Errorf("invalid JSON: %v", err))
			}
			return jsonToValue(data)
		},
	})

	interp.Builtins["json_stringify"] = value.FunctionVal(&value.Function{
		Name:   "json_stringify",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("null")
			}
			indent := ""
			if len(args) > 1 && args[1].IsInt() {
				indent = strings.Repeat(" ", int(args[1].ToInt()))
			}
			v := valueToJSON(args[0])
			var result []byte
			var err error
			if indent != "" {
				result, err = json.MarshalIndent(v, "", indent)
			} else {
				result, err = json.Marshal(v)
			}
			if err != nil {
				panic(fmt.Errorf("JSON stringify error: %v", err))
			}
			return value.String(string(result))
		},
	})

	interp.Builtins["json_stream_parse"] = value.FunctionVal(&value.Function{
		Name:   "json_stream_parse",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			reader := strings.NewReader(args[0].ToString())
			decoder := json.NewDecoder(reader)
			var items []value.Value
			for {
				var item interface{}
				if err := decoder.Decode(&item); err != nil {
					if err == io.EOF {
						break
					}
					panic(fmt.Errorf("JSON stream parse error: %v", err))
				}
				items = append(items, jsonToValue(item))
			}
			return value.List(items)
		},
	})

	interp.Builtins["json_stream"] = interp.Builtins["json_stream_parse"]

	interp.Builtins["import"] = value.FunctionVal(&value.Function{
		Name:   "import",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("import(path) requires path"))
			}
			return importModule(interp.(*interpreter.Interpreter), args[0].ToString(), false)
		},
	})

	interp.Builtins["import_pkg"] = value.FunctionVal(&value.Function{
		Name:   "import_pkg",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("import_pkg(name) requires package name"))
			}
			return importModule(interp.(*interpreter.Interpreter), args[0].ToString(), true)
		},
	})

	interp.Builtins["db_open"] = value.FunctionVal(&value.Function{
		Name:   "db_open",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("db_open(path) requires path"))
			}
			conn, err := NewDBConnection(args[0].ToString())
			if err != nil {
				panic(fmt.Errorf("db_open failed: %v", err))
			}
			return value.NativeObjectVal(conn)
		},
	})

	interp.Builtins["db_connect"] = interp.Builtins["db_open"]

	interp.Builtins["db_query"] = value.FunctionVal(&value.Function{
		Name:   "db_query",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				panic(fmt.Errorf("db_query(conn, sql[, params]) requires connection and SQL"))
			}
			connVal := args[0]
			if !connVal.IsNative() || connVal.Native == nil {
				panic(fmt.Errorf("db_query requires a DB connection object"))
			}
			conn, ok := connVal.Native.(*DBConnection)
			if !ok {
				panic(fmt.Errorf("db_query requires a DBConnection object"))
			}
			return conn.query(args[1].ToString())
		},
	})

	interp.Builtins["db_exec"] = value.FunctionVal(&value.Function{
		Name:   "db_exec",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				panic(fmt.Errorf("db_exec(conn, sql[, params]) requires connection and SQL"))
			}
			connVal := args[0]
			if !connVal.IsNative() || connVal.Native == nil {
				panic(fmt.Errorf("db_exec requires a DB connection object"))
			}
			conn, ok := connVal.Native.(*DBConnection)
			if !ok {
				panic(fmt.Errorf("db_exec requires a DBConnection object"))
			}
			return conn.exec(args[1].ToString())
		},
	})

	interp.Builtins["db_close"] = value.FunctionVal(&value.Function{
		Name:   "db_close",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("db_close(conn) requires connection"))
			}
			connVal := args[0]
			if !connVal.IsNative() || connVal.Native == nil {
				panic(fmt.Errorf("db_close requires a DB connection object"))
			}
			conn, ok := connVal.Native.(*DBConnection)
			if !ok {
				panic(fmt.Errorf("db_close requires a DBConnection object"))
			}
			return conn.close()
		},
	})

	// ====== 编码 ======
	interp.Builtins["base64_encode"] = value.FunctionVal(&value.Function{
		Name:   "base64_encode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(base64.StdEncoding.EncodeToString([]byte(args[0].ToString())))
		},
	})

	interp.Builtins["base64_decode"] = value.FunctionVal(&value.Function{
		Name:   "base64_decode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if data, err := base64.StdEncoding.DecodeString(args[0].ToString()); err == nil {
				return value.String(string(data))
			}
			return value.String("")
		},
	})

	interp.Builtins["base64url_encode"] = value.FunctionVal(&value.Function{
		Name:   "base64url_encode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(base64.URLEncoding.EncodeToString([]byte(args[0].ToString())))
		},
	})

	interp.Builtins["base64url_decode"] = value.FunctionVal(&value.Function{
		Name:   "base64url_decode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if data, err := base64.URLEncoding.DecodeString(args[0].ToString()); err == nil {
				return value.String(string(data))
			}
			return value.String("")
		},
	})

	interp.Builtins["hex_encode"] = value.FunctionVal(&value.Function{
		Name:   "hex_encode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(hex.EncodeToString([]byte(args[0].ToString())))
		},
	})

	interp.Builtins["hex_decode"] = value.FunctionVal(&value.Function{
		Name:   "hex_decode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if data, err := hex.DecodeString(args[0].ToString()); err == nil {
				return value.String(string(data))
			}
			return value.String("")
		},
	})

	interp.Builtins["url_encode"] = value.FunctionVal(&value.Function{
		Name:   "url_encode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(url.QueryEscape(args[0].ToString()))
		},
	})

	interp.Builtins["url_decode"] = value.FunctionVal(&value.Function{
		Name:   "url_decode",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if data, err := url.QueryUnescape(args[0].ToString()); err == nil {
				return value.String(data)
			}
			return args[0]
		},
	})

	interp.Builtins["html_escape"] = value.FunctionVal(&value.Function{
		Name:   "html_escape",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			s := args[0].ToString()
			s = strings.ReplaceAll(s, "&", "&amp;")
			s = strings.ReplaceAll(s, "<", "&lt;")
			s = strings.ReplaceAll(s, ">", "&gt;")
			s = strings.ReplaceAll(s, `"`, "&quot;")
			s = strings.ReplaceAll(s, "'", "&#39;")
			return value.String(s)
		},
	})

	interp.Builtins["html_unescape"] = value.FunctionVal(&value.Function{
		Name:   "html_unescape",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			s := args[0].ToString()
			s = strings.ReplaceAll(s, "&amp;", "&")
			s = strings.ReplaceAll(s, "&lt;", "<")
			s = strings.ReplaceAll(s, "&gt;", ">")
			s = strings.ReplaceAll(s, "&quot;", `"`)
			s = strings.ReplaceAll(s, "&#39;", "'")
			return value.String(s)
		},
	})

	interp.Builtins["utf8_bytes"] = value.FunctionVal(&value.Function{
		Name:   "utf8_bytes",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, len(args[0].ToString()))
			for i, b := range []byte(args[0].ToString()) {
				result[i] = value.Int(int64(b))
			}
			return value.List(result)
		},
	})

	interp.Builtins["utf8_str"] = value.FunctionVal(&value.Function{
		Name:   "utf8_str",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() {
				return value.String("")
			}
			var buf []byte
			for _, v := range *args[0].List {
				buf = append(buf, byte(v.ToInt()&0xFF))
			}
			return value.String(string(buf))
		},
	})

	// ====== 哈希 ======
	interp.Builtins["md5"] = value.FunctionVal(&value.Function{
		Name:   "md5",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			hash := md5.Sum([]byte(args[0].ToString()))
			return value.String(hex.EncodeToString(hash[:]))
		},
	})

	interp.Builtins["sha1"] = value.FunctionVal(&value.Function{
		Name:   "sha1",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			hash := sha1.Sum([]byte(args[0].ToString()))
			return value.String(hex.EncodeToString(hash[:]))
		},
	})

	interp.Builtins["sha256"] = value.FunctionVal(&value.Function{
		Name:   "sha256",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			hash := sha256.Sum256([]byte(args[0].ToString()))
			return value.String(hex.EncodeToString(hash[:]))
		},
	})

	interp.Builtins["sha512"] = value.FunctionVal(&value.Function{
		Name:   "sha512",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			hash := sha512.Sum512([]byte(args[0].ToString()))
			return value.String(hex.EncodeToString(hash[:]))
		},
	})

	interp.Builtins["crc32"] = value.FunctionVal(&value.Function{
		Name:   "crc32",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			return value.Int(int64(crc32.ChecksumIEEE([]byte(args[0].ToString()))))
		},
	})

	interp.Builtins["hash_file"] = value.FunctionVal(&value.Function{
		Name:   "hash_file",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			path := args[0].ToString()
			algo := "sha256"
			if len(args) > 1 {
				algo = args[1].ToString()
			}
			file, err := os.Open(path)
			if err != nil {
				panic(fmt.Errorf("cannot open file: %v", err))
			}
			defer file.Close()
			var hash []byte
			switch algo {
			case "md5":
				h := md5.New()
				io.Copy(h, file)
				hash = h.Sum(nil)
			case "sha1":
				h := sha1.New()
				io.Copy(h, file)
				hash = h.Sum(nil)
			case "sha256":
				h := sha256.New()
				io.Copy(h, file)
				hash = h.Sum(nil)
			case "sha512":
				h := sha512.New()
				io.Copy(h, file)
				hash = h.Sum(nil)
			default:
				panic(fmt.Errorf("unsupported hash algorithm: %s", algo))
			}
			return value.String(hex.EncodeToString(hash))
		},
	})

	// ====== 随机 ======
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	interp.Builtins["random"] = value.FunctionVal(&value.Function{
		Name:   "random",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			return value.Float(rng.Float64())
		},
	})

	interp.Builtins["randint"] = value.FunctionVal(&value.Function{
		Name:   "randint",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Int(0)
			}
			a := args[0].ToInt()
			b := args[1].ToInt()
			if a > b {
				a, b = b, a
			}
			return value.Int(a + rng.Int63n(b-a+1))
		},
	})

	interp.Builtins["randfloat"] = value.FunctionVal(&value.Function{
		Name:   "randfloat",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Float(0)
			}
			a := args[0].ToFloat()
			b := args[1].ToFloat()
			if a > b {
				a, b = b, a
			}
			return value.Float(a + rng.Float64()*(b-a))
		},
	})

	interp.Builtins["choice"] = value.FunctionVal(&value.Function{
		Name:   "choice",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil || len(*args[0].List) == 0 {
				return value.Null()
			}
			return (*args[0].List)[rng.Intn(len(*args[0].List))]
		},
	})

	interp.Builtins["sample"] = value.FunctionVal(&value.Function{
		Name:   "sample",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil {
				return value.List([]value.Value{})
			}
			k := int64(0)
			if len(args) > 1 {
				k = args[1].ToInt()
			}
			src := *args[0].List
			if k > int64(len(src)) {
				k = int64(len(src))
			}
			if k < 0 {
				k = 0
			}
			// Fisher-Yates shuffle
			shuffled := make([]value.Value, len(src))
			copy(shuffled, src)
			for i := len(shuffled) - 1; i > 0; i-- {
				j := rng.Intn(i + 1)
				shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
			}
			return value.List(shuffled[:k])
		},
	})

	interp.Builtins["shuffle"] = value.FunctionVal(&value.Function{
		Name:   "shuffle",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || !args[0].IsList() || args[0].List == nil {
				return value.List([]value.Value{})
			}
			src := *args[0].List
			for i := len(src) - 1; i > 0; i-- {
				j := rng.Intn(i + 1)
				src[i], src[j] = src[j], src[i]
			}
			return args[0]
		},
	})

	interp.Builtins["seed"] = value.FunctionVal(&value.Function{
		Name:   "seed",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				rng.Seed(args[0].ToInt())
			} else {
				rng.Seed(time.Now().UnixNano())
			}
			return value.Null()
		},
	})

	interp.Builtins["randbytes"] = value.FunctionVal(&value.Function{
		Name:   "randbytes",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			n := int64(0)
			if len(args) > 0 {
				n = args[0].ToInt()
			}
			buf := make([]byte, n)
			for i := int64(0); i < n; i++ {
				buf[i] = byte(rng.Intn(256))
			}
			return value.String(hex.EncodeToString(buf))
		},
	})

	interp.Builtins["uuid"] = value.FunctionVal(&value.Function{
		Name:   "uuid",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			const hex = "0123456789abcdef"
			buf := make([]byte, 36)
			for i := range buf {
				if i == 8 || i == 13 || i == 18 || i == 23 {
					buf[i] = '-'
				} else if i == 14 {
					buf[i] = '4'
				} else if i == 19 {
					buf[i] = hex[8+rng.Intn(4)]
				} else {
					buf[i] = hex[rng.Intn(16)]
				}
			}
			return value.String(string(buf))
		},
	})

	// ====== 文件系统 ======
	interp.Builtins["mkdir"] = value.FunctionVal(&value.Function{
		Name:   "mkdir",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				os.MkdirAll(args[0].ToString(), 0755)
			}
			return value.Null()
		},
	})

	interp.Builtins["rmdir"] = value.FunctionVal(&value.Function{
		Name:   "rmdir",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				os.RemoveAll(args[0].ToString())
			}
			return value.Null()
		},
	})

	interp.Builtins["isfile"] = value.FunctionVal(&value.Function{
		Name:   "isfile",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Bool(false)
			}
			info, err := os.Stat(args[0].ToString())
			if err != nil {
				return value.Bool(false)
			}
			return value.Bool(!info.IsDir())
		},
	})

	interp.Builtins["isdir"] = value.FunctionVal(&value.Function{
		Name:   "isdir",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Bool(false)
			}
			info, err := os.Stat(args[0].ToString())
			if err != nil {
				return value.Bool(false)
			}
			return value.Bool(info.IsDir())
		},
	})

	interp.Builtins["exists"] = value.FunctionVal(&value.Function{
		Name:   "exists",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Bool(false)
			}
			_, err := os.Stat(args[0].ToString())
			return value.Bool(err == nil)
		},
	})

	interp.Builtins["listdir"] = value.FunctionVal(&value.Function{
		Name:   "listdir",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			path := "."
			if len(args) > 0 {
				path = args[0].ToString()
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, len(entries))
			for i, entry := range entries {
				result[i] = value.String(entry.Name())
			}
			return value.List(result)
		},
	})

	interp.Builtins["glob"] = value.FunctionVal(&value.Function{
		Name:   "glob",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			matches, err := filepath.Glob(args[0].ToString())
			if err != nil {
				return value.List([]value.Value{})
			}
			result := make([]value.Value, len(matches))
			for i, m := range matches {
				result[i] = value.String(m)
			}
			return value.List(result)
		},
	})

	interp.Builtins["filesize"] = value.FunctionVal(&value.Function{
		Name:   "filesize",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			info, err := os.Stat(args[0].ToString())
			if err != nil {
				return value.Int(0)
			}
			return value.Int(info.Size())
		},
	})

	interp.Builtins["copyfile"] = value.FunctionVal(&value.Function{
		Name:   "copyfile",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				panic(fmt.Errorf("copyfile(src, dst) requires 2 arguments"))
			}
			src := args[0].ToString()
			dst := args[1].ToString()
			input, err := os.ReadFile(src)
			if err != nil {
				panic(fmt.Errorf("copyfile: %v", err))
			}
			if err := os.WriteFile(dst, input, 0644); err != nil {
				panic(fmt.Errorf("copyfile: %v", err))
			}
			return value.Null()
		},
	})

	interp.Builtins["movefile"] = value.FunctionVal(&value.Function{
		Name:   "movefile",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				panic(fmt.Errorf("movefile(src, dst) requires 2 arguments"))
			}
			if err := os.Rename(args[0].ToString(), args[1].ToString()); err != nil {
				panic(fmt.Errorf("movefile: %v", err))
			}
			return value.Null()
		},
	})

	interp.Builtins["sound"] = value.FunctionVal(&value.Function{
		Name:   "sound",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 || args[0].IsNull() {
				// 蜂鸣
				fmt.Print("\a")
			} else {
				// 尝试打开文件
				path := args[0].ToString()
				fmt.Printf("Would open: %s\n", path)
			}
			return value.Null()
		},
	})

	interp.Builtins["zip_folder"] = value.FunctionVal(&value.Function{
		Name:   "zip_folder",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("zip_folder(path[, level, remove]) requires path"))
			}
			source := args[0].ToString()
			level := 5
			if len(args) > 1 {
				level = int(args[1].ToInt())
			}
			remove := false
			if len(args) > 2 {
				remove = args[2].ToBool()
			}
			zipPath := source + ".zip"
			if err := zipFolder(source, zipPath, level, remove); err != nil {
				panic(fmt.Errorf("zip_folder failed: %v", err))
			}
			return value.Bool(true)
		},
	})
}

// ====== 辅助函数 ======

func GetPlatform() string {
	return "Go"
}

type DBConnection struct {
	Path   string
	Tables map[string][]map[string]value.Value
	open   bool
}

func NewDBConnection(path string) (*DBConnection, error) {
	db := &DBConnection{
		Path:   path,
		Tables: make(map[string][]map[string]value.Value),
		open:   true,
	}
	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var raw map[string][]map[string]interface{}
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		for table, rows := range raw {
			for _, row := range rows {
				record := make(map[string]value.Value)
				for key, val := range row {
					record[key] = jsonToValue(val)
				}
				db.Tables[table] = append(db.Tables[table], record)
			}
		}
	}
	return db, nil
}

func (d *DBConnection) GetAttr(interp interface{}, name string) value.Value {
	switch name {
	case "path":
		return value.String(d.Path)
	case "query":
		return value.FunctionVal(&value.Function{
			Name:   "query",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("query(sql) requires SQL"))
				}
				return d.query(args[0].ToString())
			},
		})
	case "exec":
		return value.FunctionVal(&value.Function{
			Name:   "exec",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("exec(sql) requires SQL"))
				}
				return d.exec(args[0].ToString())
			},
		})
	case "close":
		return value.FunctionVal(&value.Function{
			Name:   "close",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				return d.close()
			},
		})
	default:
		panic(fmt.Errorf("DBConnection has no attribute '%s'", name))
	}
}

func (d *DBConnection) SetAttr(interp interface{}, name string, val value.Value) {
	panic(fmt.Errorf("DBConnection is read-only"))
}

func (d *DBConnection) Repr() string {
	return fmt.Sprintf("<DBConnection %s>", d.Path)
}

func (d *DBConnection) persist() error {
	raw := make(map[string][]map[string]interface{})
	for table, rows := range d.Tables {
		for _, row := range rows {
			record := make(map[string]interface{})
			for key, cell := range row {
				record[key] = jsonValue(cell)
			}
			raw[table] = append(raw[table], record)
		}
	}
	data, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(d.Path, data, 0644)
}

func (d *DBConnection) query(sqlText string) value.Value {
	query := strings.TrimSpace(sqlText)
	upper := strings.ToUpper(query)
	if strings.HasPrefix(upper, "SELECT * FROM ") {
		body := strings.TrimSpace(query[len("SELECT * FROM "):])
		table := body
		var filter map[string]value.Value
		if idx := strings.Index(strings.ToUpper(body), " WHERE "); idx >= 0 {
			table = strings.TrimSpace(body[:idx])
			filter = parseSimpleFilter(body[idx+7:])
		}
		return d.selectRows(table, filter)
	}
	if upper == "SHOW TABLES" {
		result := make([]value.Value, 0, len(d.Tables))
		for table := range d.Tables {
			result = append(result, value.String(table))
		}
		return value.List(result)
	}
	panic(fmt.Errorf("unsupported query: %s", sqlText))
}

func (d *DBConnection) exec(sqlText string) value.Value {
	query := strings.TrimSpace(sqlText)
	upper := strings.ToUpper(query)
	if strings.HasPrefix(upper, "CREATE TABLE ") {
		table := strings.TrimSpace(query[len("CREATE TABLE "):])
		if table == "" {
			panic(fmt.Errorf("CREATE TABLE requires table name"))
		}
		if _, ok := d.Tables[table]; !ok {
			d.Tables[table] = nil
		}
		if err := d.persist(); err != nil {
			panic(fmt.Errorf("db exec failed: %v", err))
		}
		dict := &value.Dict{}
		dict.Set(value.String("rows_affected"), value.Int(0))
		return value.DictFromPairs(dict.Items)
	}
	if strings.HasPrefix(upper, "DROP TABLE ") {
		table := strings.TrimSpace(query[len("DROP TABLE "):])
		delete(d.Tables, table)
		if err := d.persist(); err != nil {
			panic(fmt.Errorf("db exec failed: %v", err))
		}
		dict := &value.Dict{}
		dict.Set(value.String("rows_affected"), value.Int(0))
		return value.DictFromPairs(dict.Items)
	}
	if strings.HasPrefix(upper, "INSERT INTO ") {
		parts := strings.SplitN(query[len("INSERT INTO "):], " VALUES ", 2)
		if len(parts) != 2 {
			panic(fmt.Errorf("INSERT INTO must use VALUES with a JSON object"))
		}
		table := strings.TrimSpace(parts[0])
		content := strings.TrimSpace(parts[1])
		row := parseJSONObject(content)
		d.Tables[table] = append(d.Tables[table], row)
		if err := d.persist(); err != nil {
			panic(fmt.Errorf("db exec failed: %v", err))
		}
		dict := &value.Dict{}
		dict.Set(value.String("rows_affected"), value.Int(1))
		return value.DictFromPairs(dict.Items)
	}
	if strings.HasPrefix(upper, "DELETE FROM ") {
		body := strings.TrimSpace(query[len("DELETE FROM "):])
		parts := strings.SplitN(body, " WHERE ", 2)
		table := strings.TrimSpace(parts[0])
		filter := map[string]value.Value{}
		if len(parts) == 2 {
			filter = parseSimpleFilter(parts[1])
		}
		removed := d.deleteRows(table, filter)
		if err := d.persist(); err != nil {
			panic(fmt.Errorf("db exec failed: %v", err))
		}
		dict := &value.Dict{}
		dict.Set(value.String("rows_affected"), value.Int(int64(removed)))
		return value.DictFromPairs(dict.Items)
	}
	panic(fmt.Errorf("unsupported exec: %s", sqlText))
}

func (d *DBConnection) close() value.Value {
	if d.open {
		d.open = false
	}
	return value.Null()
}

func (d *DBConnection) selectRows(table string, filter map[string]value.Value) value.Value {
	rows := make([]value.Value, 0)
	for _, record := range d.Tables[table] {
		if matchesFilter(record, filter) {
			dict := &value.Dict{}
			for key, val := range record {
				dict.Set(value.String(key), val)
			}
			rows = append(rows, value.DictFromPairs(dict.Items))
		}
	}
	return value.List(rows)
}

func (d *DBConnection) deleteRows(table string, filter map[string]value.Value) int {
	rows := d.Tables[table]
	kept := make([]map[string]value.Value, 0, len(rows))
	removed := 0
	for _, record := range rows {
		if matchesFilter(record, filter) {
			removed++
			continue
		}
		kept = append(kept, record)
	}
	d.Tables[table] = kept
	return removed
}

func sqlValue(v value.Value) interface{} {
	switch v.Type {
	case value.TNull:
		return nil
	case value.TBool:
		return v.B
	case value.TInt:
		return v.I
	case value.TFloat:
		return v.F
	case value.TString:
		return v.S
	case value.TList:
		var items []interface{}
		for _, item := range *v.List {
			items = append(items, sqlValue(item))
		}
		return items
	case value.TDict:
		m := make(map[string]interface{})
		for _, item := range v.Dict.Items {
			m[item.Key.ToString()] = sqlValue(item.Value)
		}
		return m
	default:
		return v.ToString()
	}
}

func parseSimpleFilter(text string) map[string]value.Value {
	filter := make(map[string]value.Value)
	parts := strings.Split(text, "=")
	if len(parts) != 2 {
		return filter
	}
	key := strings.TrimSpace(parts[0])
	valueText := strings.TrimSpace(parts[1])
	if strings.HasPrefix(valueText, "\"") && strings.HasSuffix(valueText, "\"") {
		filter[key] = value.String(valueText[1 : len(valueText)-1])
	} else if strings.HasPrefix(valueText, "'") && strings.HasSuffix(valueText, "'") {
		filter[key] = value.String(valueText[1 : len(valueText)-1])
	} else if strings.EqualFold(valueText, "true") {
		filter[key] = value.Bool(true)
	} else if strings.EqualFold(valueText, "false") {
		filter[key] = value.Bool(false)
	} else if valueText == "null" {
		filter[key] = value.Null()
	} else if n, err := strconv.ParseInt(valueText, 10, 64); err == nil {
		filter[key] = value.Int(n)
	} else if f, err := strconv.ParseFloat(valueText, 64); err == nil {
		filter[key] = value.Float(f)
	} else {
		filter[key] = value.String(valueText)
	}
	return filter
}

func matchesFilter(record map[string]value.Value, filter map[string]value.Value) bool {
	if len(filter) == 0 {
		return true
	}
	for key, want := range filter {
		if got, ok := record[key]; !ok || !value.Equal(got, want) {
			return false
		}
	}
	return true
}

func parseJSONObject(text string) map[string]value.Value {
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		panic(fmt.Errorf("invalid JSON object: %v", err))
	}
	result := make(map[string]value.Value)
	for key, val := range parsed {
		result[key] = jsonToValue(val)
	}
	return result
}

func jsonValue(v value.Value) interface{} {
	switch v.Type {
	case value.TNull:
		return nil
	case value.TBool:
		return v.B
	case value.TInt:
		return v.I
	case value.TFloat:
		return v.F
	case value.TString:
		return v.S
	case value.TList:
		arr := make([]interface{}, len(*v.List))
		for i, item := range *v.List {
			arr[i] = jsonValue(item)
		}
		return arr
	case value.TDict:
		m := make(map[string]interface{})
		for _, item := range v.Dict.Items {
			m[item.Key.ToString()] = jsonValue(item.Value)
		}
		return m
	default:
		return v.ToString()
	}
}

func zipFolder(source, destination string, level int, remove bool) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	out, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()
	method := zip.Deflate
	if level == 0 {
		method = zip.Store
	}
	root := filepath.Dir(source)
	if info.IsDir() {
		root = filepath.Dir(source)
	}
	err = filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == destination {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if !strings.HasSuffix(rel, "/") {
				rel += "/"
			}
			head := &zip.FileHeader{Name: rel, Method: method}
			head.SetMode(0755)
			if _, err := zw.CreateHeader(head); err != nil {
				return err
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		head, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		head.Name = rel
		head.Method = method
		writer, err := zw.CreateHeader(head)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := io.Copy(writer, file); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	if remove {
		if err := os.RemoveAll(source); err != nil {
			return err
		}
	}
	return nil
}

func importModule(interp *interpreter.Interpreter, target string, packageStyle bool) value.Value {
	if target == "" {
		return value.Null()
	}
	cwd, _ := os.Getwd()
	resolved := target
	if packageStyle {
		if imported := interp.ImportedPackages[target]; imported {
			return value.Null()
		}
		interp.ImportedPackages[target] = true
		candidate, err := resolvePackagePath(target, cwd)
		if err != nil {
			panic(err)
		}
		resolved = candidate
	} else {
		candidate, err := resolveImportPath(target, cwd)
		if err != nil {
			panic(err)
		}
		resolved = candidate
	}
	absPath, err := filepath.Abs(resolved)
	if err != nil {
		panic(fmt.Errorf("import failed: %v", err))
	}
	if !packageStyle {
		if interp.ImportedFiles[absPath] {
			return value.Null()
		}
		interp.ImportedFiles[absPath] = true
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		panic(fmt.Errorf("import failed: %v", err))
	}
	if strings.HasSuffix(strings.ToLower(absPath), ".json") {
		var parsed interface{}
		if err := json.Unmarshal(data, &parsed); err != nil {
			panic(fmt.Errorf("import failed: %v", err))
		}
		return jsonToValue(parsed)
	}
	content := strings.TrimSpace(string(data))
	if content == "" {
		return value.Null()
	}
	if result, ok := tryEvalExpression(interp, content); ok {
		return result
	}
	moduleScope := interpreter.NewScope(nil)
	interp.RunLines(strings.Split(string(data), "\n"), moduleScope, 1)
	dict := &value.Dict{}
	for name, val := range moduleScope.Vars {
		dict.Set(value.String(name), val)
	}
	return value.DictFromPairs(dict.Items)
}

func resolveImportPath(target, cwd string) (string, error) {
	if filepath.IsAbs(target) {
		if _, err := os.Stat(target); err == nil {
			return target, nil
		}
	}
	candidates := []string{target, target + ".ptc", target + ".json", filepath.Join(cwd, target), filepath.Join(cwd, target+".ptc"), filepath.Join(cwd, target+".json")}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("import failed: module not found: %s", target)
}

func resolvePackagePath(target, cwd string) (string, error) {
	candidates := []string{
		target,
		filepath.Join(cwd, target+".ptc"),
		filepath.Join(cwd, "modules", target+".ptc"),
		filepath.Join(cwd, "modules", target, "init.ptc"),
		filepath.Join(cwd, target, "init.ptc"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("import_pkg failed: module not found: %s", target)
}

func tryEvalExpression(interp *interpreter.Interpreter, src string) (result value.Value, ok bool) {
	ok = true
	defer func() {
		if r := recover(); r != nil {
			result = value.Null()
			ok = false
		}
	}()
	result = interp.EvalExpr(src, nil)
	return result, ok
}

func jsonToValue(data interface{}) value.Value {
	switch v := data.(type) {
	case nil:
		return value.Null()
	case bool:
		return value.Bool(v)
	case float64:
		if v == float64(int64(v)) {
			return value.Int(int64(v))
		}
		return value.Float(v)
	case string:
		return value.String(v)
	case []interface{}:
		result := make([]value.Value, len(v))
		for i, item := range v {
			result[i] = jsonToValue(item)
		}
		return value.List(result)
	case map[string]interface{}:
		d := &value.Dict{}
		for k, val := range v {
			d.Set(value.String(k), jsonToValue(val))
		}
		return value.DictFromPairs(d.Items)
	default:
		return value.String(fmt.Sprintf("%v", v))
	}
}

func valueToJSON(v value.Value) interface{} {
	switch v.Type {
	case value.TNull:
		return nil
	case value.TBool:
		return v.B
	case value.TInt:
		return v.I
	case value.TFloat:
		return v.F
	case value.TString:
		return v.S
	case value.TList:
		if v.List == nil {
			return []interface{}{}
		}
		result := make([]interface{}, len(*v.List))
		for i, item := range *v.List {
			result[i] = valueToJSON(item)
		}
		return result
	case value.TDict:
		if v.Dict == nil {
			return map[string]interface{}{}
		}
		result := make(map[string]interface{})
		for _, item := range v.Dict.Items {
			result[item.Key.ToString()] = valueToJSON(item.Value)
		}
		return result
	default:
		return v.ToString()
	}
}

func applyBinary(op string, a, b value.Value) value.Value {
	switch op {
	case "+":
		if a.IsNumber() && b.IsNumber() {
			if a.IsInt() && b.IsInt() {
				return value.Int(a.I + b.I)
			}
			return value.Float(a.ToFloat() + b.ToFloat())
		}
		if a.IsString() && b.IsString() {
			return value.String(a.S + b.S)
		}
		if a.IsList() && b.IsList() {
			merged := make([]value.Value, 0)
			if a.List != nil {
				merged = append(merged, *a.List...)
			}
			if b.List != nil {
				merged = append(merged, *b.List...)
			}
			return value.List(merged)
		}
		panic(fmt.Errorf("unsupported +"))
	case "-":
		if a.IsNumber() && b.IsNumber() {
			if a.IsInt() && b.IsInt() {
				return value.Int(a.I - b.I)
			}
			return value.Float(a.ToFloat() - b.ToFloat())
		}
		panic(fmt.Errorf("unsupported -"))
	case "*":
		if a.IsNumber() && b.IsNumber() {
			if a.IsInt() && b.IsInt() {
				return value.Int(a.I * b.I)
			}
			return value.Float(a.ToFloat() * b.ToFloat())
		}
		if a.IsString() && b.IsInt() {
			return value.String(strings.Repeat(a.S, int(b.I)))
		}
		if a.IsList() && b.IsInt() && a.List != nil {
			var merged []value.Value
			for i := int64(0); i < b.I; i++ {
				merged = append(merged, *a.List...)
			}
			return value.List(merged)
		}
		panic(fmt.Errorf("unsupported *"))
	case "/":
		if a.IsNumber() && b.IsNumber() {
			rb := b.ToFloat()
			if rb == 0 {
				panic(fmt.Errorf("division by zero"))
			}
			return value.Float(a.ToFloat() / rb)
		}
		panic(fmt.Errorf("unsupported /"))
	case "**":
		if a.IsInt() && b.IsInt() && b.I >= 0 {
			result := int64(1)
			for i := int64(0); i < b.I; i++ {
				result *= a.I
			}
			return value.Int(result)
		}
		return value.Float(math.Pow(a.ToFloat(), b.ToFloat()))
	default:
		panic(fmt.Errorf("unknown operator: %s", op))
	}
}
