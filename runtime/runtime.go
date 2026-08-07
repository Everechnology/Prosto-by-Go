package runtime

import (
	"os/exec"
	"runtime"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"prosto/interpreter"
	"prosto/value"
)

// ====== EFCObject ======

type EFCObject struct {
	Path        string
	ExistsFlag  bool
	IsFile      bool
	IsDir       bool
	Content     string
}

func NewEFCObject(path string) *EFCObject {
	obj := &EFCObject{Path: path}
	obj.Refresh()
	return obj
}

func (e *EFCObject) Refresh() {
	info, err := os.Stat(e.Path)
	if err != nil {
		e.ExistsFlag = false
		e.IsFile = false
		e.IsDir = false
		e.Content = ""
		return
	}
	e.ExistsFlag = true
	e.IsFile = !info.IsDir()
	e.IsDir = info.IsDir()
	if e.ExistsFlag && e.IsFile {
		data, err := os.ReadFile(e.Path)
		if err != nil {
			e.Content = ""
		} else {
			e.Content = string(data)
		}
	} else {
		e.Content = ""
	}
}

func (e *EFCObject) Write(text string) {
	if err := os.WriteFile(e.Path, []byte(text), 0644); err != nil {
		panic(fmt.Errorf("write failed: %v", err))
	}
	e.Refresh()
}

func (e *EFCObject) Append(text string) {
	f, err := os.OpenFile(e.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Errorf("append failed: %v", err))
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		panic(fmt.Errorf("append failed: %v", err))
	}
	e.Refresh()
}

func (e *EFCObject) Size() int64 {
	info, err := os.Stat(e.Path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func (e *EFCObject) Mtime() string {
	info, err := os.Stat(e.Path)
	if err != nil {
		return ""
	}
	return info.ModTime().Format("2006-01-02 15:04:05")
}

func (e *EFCObject) Exists() bool {
	return e.ExistsFlag
}

func (e *EFCObject) Delete() {
	if !e.ExistsFlag {
		return
	}
	if err := os.RemoveAll(e.Path); err != nil {
		panic(fmt.Errorf("delete failed: %v", err))
	}
	e.Refresh()
}

func (e *EFCObject) Rename(newname string) {
	if !e.ExistsFlag {
		panic(fmt.Errorf("cannot rename: %s", e.Path))
	}
	newPath := filepath.Join(filepath.Dir(e.Path), newname)
	if err := os.Rename(e.Path, newPath); err != nil {
		panic(fmt.Errorf("rename failed: %v", err))
	}
	e.Path = newPath
	e.Refresh()
}

func (e *EFCObject) Copy(targetDir string) {
	if !e.ExistsFlag {
		return
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		panic(fmt.Errorf("copy failed: %v", err))
	}
	dest := filepath.Join(targetDir, filepath.Base(e.Path))
	if e.IsFile {
		data, err := os.ReadFile(e.Path)
		if err != nil {
			panic(fmt.Errorf("copy failed: %v", err))
		}
		if err := os.WriteFile(dest, data, 0644); err != nil {
			panic(fmt.Errorf("copy failed: %v", err))
		}
	} else if e.IsDir {
		if err := os.MkdirAll(dest, 0755); err != nil {
			panic(fmt.Errorf("copy failed: %v", err))
		}
		entries, err := os.ReadDir(e.Path)
		if err != nil {
			panic(fmt.Errorf("copy failed: %v", err))
		}
		for _, entry := range entries {
			subObj := NewEFCObject(filepath.Join(e.Path, entry.Name()))
			subObj.Copy(dest)
		}
	}
}

func (e *EFCObject) Move(targetDir string) {
	if !e.ExistsFlag {
		return
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		panic(fmt.Errorf("move failed: %v", err))
	}
	dest := filepath.Join(targetDir, filepath.Base(e.Path))
	if err := os.Rename(e.Path, dest); err != nil {
		// 如果重命名失败，尝试复制+删除
		e.Copy(targetDir)
		e.Delete()
	} else {
		e.Path = dest
		e.Refresh()
	}
}

func (e *EFCObject) Open() {
	if !e.ExistsFlag {
		return
	}
	// 跨平台打开
	var cmd string
	switch {
	case strings.Contains(os.Getenv("OS"), "Windows"):
		cmd = "start " + e.Path
	case strings.Contains(os.Getenv("TERM"), "darwin"):
		cmd = "open " + e.Path
	default:
		cmd = "xdg-open " + e.Path
	}
	// 在后台运行
	_ = cmd
	fmt.Printf("Would open: %s\n", e.Path)
}

// ====== EFCObject NativeObject 实现 ======

func (e *EFCObject) GetAttr(interp interface{}, name string) value.Value {
	switch name {
	case "path":
		return value.String(e.Path)
	case "exists_flag":
		return value.Bool(e.ExistsFlag)
	case "is_file":
		return value.Bool(e.IsFile)
	case "is_dir":
		return value.Bool(e.IsDir)
	case "content":
		if !e.ExistsFlag {
			panic(fmt.Errorf("File not found: %s", e.Path))
		}
		return value.String(e.Content)
	case "refresh":
		return value.FunctionVal(&value.Function{
			Name:   "refresh",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				e.Refresh()
				return value.Null()
			},
		})
	case "write":
		return value.FunctionVal(&value.Function{
			Name:   "write",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("write(text) requires 1 argument"))
				}
				e.Write(args[0].ToString())
				return value.Null()
			},
		})
	case "append":
		return value.FunctionVal(&value.Function{
			Name:   "append",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("append(text) requires 1 argument"))
				}
				e.Append(args[0].ToString())
				return value.Null()
			},
		})
	case "size":
		return value.FunctionVal(&value.Function{
			Name:   "size",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				return value.Int(e.Size())
			},
		})
	case "mtime":
		return value.FunctionVal(&value.Function{
			Name:   "mtime",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				return value.String(e.Mtime())
			},
		})
	case "exists":
		return value.FunctionVal(&value.Function{
			Name:   "exists",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				return value.Bool(e.Exists())
			},
		})
	case "delete":
		return value.FunctionVal(&value.Function{
			Name:   "delete",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				e.Delete()
				return value.Null()
			},
		})
	case "rename":
		return value.FunctionVal(&value.Function{
			Name:   "rename",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("rename(newname) requires 1 argument"))
				}
				e.Rename(args[0].ToString())
				return value.Null()
			},
		})
	case "copy":
		return value.FunctionVal(&value.Function{
			Name:   "copy",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("copy(target_dir) requires 1 argument"))
				}
				e.Copy(args[0].ToString())
				return value.Null()
			},
		})
	case "move":
		return value.FunctionVal(&value.Function{
			Name:   "move",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					panic(fmt.Errorf("move(target_dir) requires 1 argument"))
				}
				e.Move(args[0].ToString())
				return value.Null()
			},
		})
	case "open":
		return value.FunctionVal(&value.Function{
			Name:   "open",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				e.Open()
				return value.Null()
			},
		})
	default:
		panic(fmt.Errorf("EFCObject has no attribute '%s'", name))
	}
}

func (e *EFCObject) SetAttr(interp interface{}, name string, val value.Value) {
	panic(fmt.Errorf("EFCObject is read-only"))
}

func (e *EFCObject) Repr() string {
	typ := "FILE"
	if e.IsDir {
		typ = "DIR"
	}
	return fmt.Sprintf("<EFCObject %s: %s>", typ, e.Path)
}

// ====== Search ======

func Search(pattern string, recursive value.Value) []value.Value {
	absPath, err := filepath.Abs(pattern)
	if err != nil {
		return []value.Value{}
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return []value.Value{}
	}

	result := []value.Value{}

	if !recursive.ToBool() {
		result = append(result, value.NativeObjectVal(NewEFCObject(absPath)))
		return result
	}

	maxDepth := 9999
	if recursive.IsInt() {
		maxDepth = int(recursive.ToInt())
	}

	if info.IsDir() {
		var walk func(path string, depth int)
		walk = func(path string, depth int) {
			if depth > maxDepth {
				return
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return
			}
			for _, entry := range entries {
				fullPath := filepath.Join(path, entry.Name())
				result = append(result, value.NativeObjectVal(NewEFCObject(fullPath)))
				if entry.IsDir() && depth < maxDepth {
					walk(fullPath, depth+1)
				}
			}
		}
		walk(absPath, 1)
	} else {
		result = append(result, value.NativeObjectVal(NewEFCObject(absPath)))
	}
	return result
}

// ====== 注册运行时函数 ======

func RegisterRuntime(interp *interpreter.Interpreter) {
	interp.Builtins["EFCObject"] = value.FunctionVal(&value.Function{
		Name:   "EFCObject",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("EFCObject(path) requires path"))
			}
			return value.NativeObjectVal(NewEFCObject(args[0].ToString()))
		},
	})

	interp.Builtins["search"] = value.FunctionVal(&value.Function{
		Name:   "search",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.List([]value.Value{})
			}
			recursive := value.Bool(false)
			if len(args) > 1 {
				recursive = args[1]
			}
			result := Search(args[0].ToString(), recursive)
			return value.List(result)
		},
	})

	// 环境变量
	interp.Builtins["env_get"] = value.FunctionVal(&value.Function{
		Name:   "env_get",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			if val := os.Getenv(args[0].ToString()); val != "" {
				return value.String(val)
			}
			if len(args) > 1 {
				return args[1]
			}
			return value.String("")
		},
	})

	interp.Builtins["env_set"] = value.FunctionVal(&value.Function{
		Name:   "env_set",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Null()
			}
			os.Setenv(args[0].ToString(), args[1].ToString())
			return value.Null()
		},
	})

	interp.Builtins["env_all"] = value.FunctionVal(&value.Function{
		Name:   "env_all",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			env := os.Environ()
			d := &value.Dict{}
			for _, e := range env {
				parts := strings.SplitN(e, "=", 2)
				if len(parts) == 2 {
					d.Set(value.String(parts[0]), value.String(parts[1]))
				}
			}
			return value.DictFromPairs(d.Items)
		},
	})

	// 进程
	interp.Builtins["exec_cmd"] = value.FunctionVal(&value.Function{
		Name:   "exec_cmd",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("exec_cmd(cmd) requires command"))
			}
			cmd := args[0].ToString()
			cwd := ""
			if len(args) > 1 && !args[1].IsNull() {
				cwd = args[1].ToString()
			}

			var stdout, stderr strings.Builder
			var cmdObj *exec.Cmd
			if runtime.GOOS == "windows" {
				cmdObj = exec.Command("cmd", "/c", cmd)
			} else {
				cmdObj = exec.Command("sh", "-c", cmd)
			}
			if cwd != "" {
				cmdObj.Dir = cwd
			}
			cmdObj.Stdout = &stdout
			cmdObj.Stderr = &stderr

			err := cmdObj.Run()
			code := 0
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					code = exitErr.ExitCode()
				} else {
					code = -1
				}
			}

			d := &value.Dict{}
			d.Set(value.String("stdout"), value.String(stdout.String()))
			d.Set(value.String("stderr"), value.String(stderr.String()))
			d.Set(value.String("code"), value.Int(int64(code)))
			return value.DictFromPairs(d.Items)
		},
	})
}