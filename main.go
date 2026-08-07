package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"runtime/debug"
	"strings"

	"prosto/builtins"
	"prosto/interpreter"
	"prosto/runtime"
)

func main() {
	interp := interpreter.NewInterpreter()

	// 注册所有内置函数
	builtins.RegisterBuiltins(interp)
	builtins.RegisterHTTP(interp)
	runtime.RegisterRuntime(interp)

	defer func() {
		if r := recover(); r != nil {
			fmt.Print(formatError(interp, r))
			os.Exit(1)
		}
	}()

	if len(os.Args) < 2 {
		repl(interp)
		return
	}

	scriptFile := os.Args[1]
	if !strings.HasSuffix(scriptFile, ".ptc") && !strings.HasSuffix(scriptFile, ".ptcp") {
		fmt.Println("Warning: File extension should be .ptc or .ptcp")
	}

	data, err := os.ReadFile(scriptFile)
	if err != nil {
		fmt.Printf("Error: Script '%s' not found.\n", scriptFile)
		return
	}

	lines := strings.Split(string(data), "\n")
	interp.RunLines(lines, nil, 1)
}

func repl(interp *interpreter.Interpreter) {
	fmt.Println("ProstoGo v2.0.0 — Interactive REPL")
	fmt.Println("Commands: exit | vars | funcs | help")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	var buffer []string
	braceDepth := 0

	for {
		prompt := "ptcp> "
		if braceDepth > 0 {
			prompt = "... "
		}
		fmt.Print(prompt)

		if !scanner.Scan() {
			fmt.Println("\nBye!")
			break
		}
		line := scanner.Text()
		stripped := strings.TrimSpace(line)

		if braceDepth == 0 && len(buffer) == 0 {
			switch stripped {
			case "exit", "quit":
				fmt.Println("Bye!")
				return
			case "vars":
				if len(interp.Globals) == 0 {
					fmt.Println("  (empty)")
				}
				for k, v := range interp.Globals {
					fmt.Printf("  %s = %s\n", k, v.Repr())
				}
				continue
			case "funcs":
				if len(interp.Functions) == 0 {
					fmt.Println("  (empty)")
				}
				for k, fn := range interp.Functions {
					params := strings.Join(fn.Params, ", ")
					fmt.Printf("  %s(%s)\n", k, params)
				}
				continue
			case "help":
				fmt.Println("  Type ProstoGo code. Multi-line: use { }")
				fmt.Println("  Commands: exit, vars, funcs, help")
				continue
			case "":
				continue
			}
		}

		buffer = append(buffer, line)
		braceDepth += interpreter.BraceDelta(line)
		if braceDepth > 0 {
			continue
		}

		if len(buffer) == 1 {
			s := strings.TrimSpace(buffer[0])
			isExpr := s != "" &&
				!strings.HasPrefix(s, "#") &&
				!strings.HasPrefix(s, "--") &&
				!regexp.MustCompile(`^[\w, ]+\s*=`).MatchString(s) &&
				!startsWithSkipKeyword(s)

			if isExpr {
				defer func() {
					if r := recover(); r != nil {
						fmt.Print(formatError(interp, r))
					}
				}()
				val := interp.EvalExpr(s, nil)
				if !val.IsNull() {
					fmt.Println(val.Repr())
				}
				buffer = []string{}
				braceDepth = 0
				continue
			}
		}

		defer func() {
			if r := recover(); r != nil {
				fmt.Print(formatError(interp, r))
			}
		}()
		interp.RunLines(buffer, nil, 1)

		buffer = []string{}
		braceDepth = 0
	}
}

func formatError(interp *interpreter.Interpreter, err interface{}) string {
	message := fmt.Sprintf("Error: %v\n", err)
	if interp != nil {
		if interp.CurrentLine > 0 {
			message += fmt.Sprintf("  at line %d\n", interp.CurrentLine)
		}
		if len(interp.CallStack) > 0 {
			message += "Stack trace:\n"
			for i := len(interp.CallStack) - 1; i >= 0; i-- {
				frame := interp.CallStack[i]
				message += fmt.Sprintf("  at %s:%d\n", frame.Name, frame.Line)
			}
		}
	}
	message += string(debug.Stack())
	return message
}

func startsWithSkipKeyword(s string) bool {
	keywords := []string{
		"if", "elif", "else", "while", "def", "try", "except",
		"circulate", "multithreading", "multiprocess", "print",
		"return", "break", "continue", "global", "switch", "class",
		"case", "default", "import_pkg", "import",
	}
	for _, kw := range keywords {
		if s == kw || strings.HasPrefix(s, kw+" ") || strings.HasPrefix(s, kw+"{") || strings.HasPrefix(s, kw+"(") {
			return true
		}
	}
	return false
}
