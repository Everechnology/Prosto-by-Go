package builtins

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"prosto/interpreter"
	"prosto/value"
)

func RegisterTUI(interp *interpreter.Interpreter) {
	interp.Builtins["tui_clear"] = value.FunctionVal(&value.Function{
		Name:   "tui_clear",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			fmt.Print("\033[2J\033[H")
			return value.Null()
		},
	})

	interp.Builtins["tui_color"] = value.FunctionVal(&value.Function{
		Name:   "tui_color",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			text := args[0].ToString()
			color := "white"
			if len(args) > 1 && !args[1].IsNull() {
				color = args[1].ToString()
			}
			bold := false
			if len(args) > 2 {
				bold = args[2].ToBool()
			}
			bg := ""
			if len(args) > 3 && !args[3].IsNull() {
				bg = args[3].ToString()
			}

			var out strings.Builder
			if bg != "" {
				out.WriteString(ansiBg(bg))
			}
			if bold {
				out.WriteString("\033[1m")
			}
			out.WriteString(ansiColor(color))
			out.WriteString(text)
			out.WriteString("\033[0m")
			return value.String(out.String())
		},
	})

	interp.Builtins["tui_box"] = value.FunctionVal(&value.Function{
		Name:   "tui_box",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			title := ""
			if len(args) > 0 {
				title = args[0].ToString()
			}
			var lines []string
			if len(args) > 1 {
				if args[1].IsList() && args[1].List != nil {
					for _, v := range *args[1].List {
						lines = append(lines, v.ToString())
					}
				} else {
					lines = append(lines, args[1].ToString())
				}
			}
			width := int64(40)
			if len(args) > 2 {
				width = args[2].ToInt()
			}
			if int64(len(title))+6 > width {
				width = int64(len(title)) + 6
			}

			var out strings.Builder
			// Top
			if title != "" {
				out.WriteString("┌ ")
				out.WriteString(title)
				out.WriteString(" ")
				out.WriteString(strings.Repeat("─", int(width-int64(len(title))-4)))
				out.WriteString("┐\n")
			} else {
				out.WriteString("┌")
				out.WriteString(strings.Repeat("─", int(width-2)))
				out.WriteString("┐\n")
			}

			// Body
			for _, line := range lines {
				pad := int(width) - len(line) - 4
				if pad < 0 {
					pad = 0
				}
				out.WriteString("│ ")
				out.WriteString(line)
				out.WriteString(strings.Repeat(" ", pad))
				out.WriteString(" │\n")
			}

			// Bottom
			out.WriteString("└")
			out.WriteString(strings.Repeat("─", int(width-2)))
			out.WriteString("┘")
			return value.String(out.String())
		},
	})

	interp.Builtins["tui_table"] = value.FunctionVal(&value.Function{
		Name:   "tui_table",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 || !args[0].IsList() || args[0].List == nil || !args[1].IsList() || args[1].List == nil {
				return value.String("")
			}
			colWidth := int64(15)
			if len(args) > 2 {
				colWidth = args[2].ToInt()
			}

			// Headers
			var headers []string
			for _, h := range *args[0].List {
				headers = append(headers, h.ToString())
			}

			// Rows
			var rows [][]string
			for _, rowVal := range *args[1].List {
				var row []string
				if rowVal.IsList() && rowVal.List != nil {
					for _, cell := range *rowVal.List {
						row = append(row, cell.ToString())
					}
				} else {
					row = append(row, rowVal.ToString())
				}
				// 补齐列数
				for len(row) < len(headers) {
					row = append(row, "")
				}
				rows = append(rows, row)
			}

			center := func(s string) string {
				pad := int(colWidth) - len(s)
				if pad <= 0 {
					return s
				}
				left := pad / 2
				right := pad - left
				return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
			}

			rowStr := func(cells []string) string {
				var out strings.Builder
				out.WriteString("│")
				for _, cell := range cells {
					out.WriteString(center(cell))
					out.WriteString("│")
				}
				return out.String()
			}

			// 构建多列表格
			sepLine := "├"
			topLine := "┌"
			botLine := "└"
			for i := 0; i < len(headers); i++ {
				sepLine += strings.Repeat("─", int(colWidth))
				topLine += strings.Repeat("─", int(colWidth))
				botLine += strings.Repeat("─", int(colWidth))
				if i+1 < len(headers) {
					sepLine += "┼"
					topLine += "┬"
					botLine += "┴"
				} else {
					sepLine += "┤"
					topLine += "┐"
					botLine += "┘"
				}
			}

			var out strings.Builder
			out.WriteString(topLine)
			out.WriteString("\n")
			out.WriteString(rowStr(headers))
			out.WriteString("\n")
			out.WriteString(sepLine)
			out.WriteString("\n")
			for _, row := range rows {
				out.WriteString(rowStr(row))
				out.WriteString("\n")
			}
			out.WriteString(botLine)
			return value.String(out.String())
		},
	})

	interp.Builtins["tui_progress"] = value.FunctionVal(&value.Function{
		Name:   "tui_progress",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			current := int64(0)
			total := int64(0)
			width := int64(30)
			label := ""
			if len(args) > 0 {
				current = args[0].ToInt()
			}
			if len(args) > 1 {
				total = args[1].ToInt()
			}
			if len(args) > 2 {
				width = args[2].ToInt()
			}
			if len(args) > 3 {
				label = args[3].ToString()
			}

			pct := 0.0
			if total > 0 {
				pct = float64(current) / float64(total)
			}
			filled := int64(float64(width) * pct)
			if filled < 0 {
				filled = 0
			}
			if filled > width {
				filled = width
			}
			bar := strings.Repeat("█", int(filled)) + strings.Repeat("░", int(width-filled))
			if label != "" {
				label += " "
			}
			return value.String(fmt.Sprintf("%s[%s] %.0f%%", label, bar, pct*100))
		},
	})

	interp.Builtins["tui_bar"] = value.FunctionVal(&value.Function{
		Name:   "tui_bar",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			label := ""
			valueVal := int64(0)
			maxVal := int64(0)
			width := int64(20)
			if len(args) > 0 {
				label = args[0].ToString()
			}
			if len(args) > 1 {
				valueVal = args[1].ToInt()
			}
			if len(args) > 2 {
				maxVal = args[2].ToInt()
			}
			if len(args) > 3 {
				width = args[3].ToInt()
			}

			pct := 0.0
			if maxVal > 0 {
				pct = float64(valueVal) / float64(maxVal)
			}
			filled := int64(float64(width) * pct)
			if filled < 0 {
				filled = 0
			}
			if filled > width {
				filled = width
			}
			bar := strings.Repeat("█", int(filled)) + strings.Repeat("░", int(width-filled))
			return value.String(fmt.Sprintf("%12s │%s│ %d", label, bar, valueVal))
		},
	})

	interp.Builtins["tui_menu"] = value.FunctionVal(&value.Function{
		Name:   "tui_menu",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			i := interp.(*interpreter.Interpreter)
			title := ""
			if len(args) > 0 {
				title = args[0].ToString()
			}
			var options []string
			if len(args) > 1 && args[1].IsList() && args[1].List != nil {
				for _, opt := range *args[1].List {
					options = append(options, opt.ToString())
				}
			}

			// 构建菜单显示
			var lines []string
			for i, opt := range options {
				lines = append(lines, fmt.Sprintf("  %d. %s", i+1, opt))
			}

			// 用 tui_box 显示
			boxArgs := []value.Value{value.String(title), value.List(toStringValues(lines))}
			box := i.CallValue(i.Builtins["tui_box"], boxArgs, nil)
			fmt.Println(box.ToString())

			scanner := bufio.NewScanner(os.Stdin)
			for {
				fmt.Print(tuiColorString("  Select: ", "cyan"))
				if !scanner.Scan() {
					return value.Int(-1)
				}
				input := strings.TrimSpace(scanner.Text())
				var idx int64
				if _, err := fmt.Sscanf(input, "%d", &idx); err == nil {
					if idx >= 1 && idx <= int64(len(options)) {
						return value.Int(idx - 1)
					}
				}
				fmt.Println(tuiColorString("  Invalid choice.", "red"))
			}
		},
	})

	interp.Builtins["tui_confirm"] = value.FunctionVal(&value.Function{
		Name:   "tui_confirm",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			prompt := "Continue?"
			if len(args) > 0 {
				prompt = args[0].ToString()
			}
			fmt.Printf("%s [y/N]: ", prompt)
			scanner := bufio.NewScanner(os.Stdin)
			if !scanner.Scan() {
				return value.Bool(false)
			}
			input := strings.ToLower(strings.TrimSpace(scanner.Text()))
			return value.Bool(input == "y" || input == "yes")
		},
	})

	interp.Builtins["tui_cursor"] = value.FunctionVal(&value.Function{
		Name:   "tui_cursor",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			x := int64(1)
			y := int64(1)
			if len(args) > 0 {
				x = args[0].ToInt()
			}
			if len(args) > 1 {
				y = args[1].ToInt()
			}
			fmt.Printf("\033[%d;%dH", y, x)
			return value.Null()
		},
	})

	interp.Builtins["tui_hide_cursor"] = value.FunctionVal(&value.Function{
		Name:   "tui_hide_cursor",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			fmt.Print("\033[?25l")
			return value.Null()
		},
	})

	interp.Builtins["tui_show_cursor"] = value.FunctionVal(&value.Function{
		Name:   "tui_show_cursor",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			fmt.Print("\033[?25h")
			return value.Null()
		},
	})

	interp.Builtins["tui_title"] = value.FunctionVal(&value.Function{
		Name:   "tui_title",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) > 0 {
				fmt.Printf("\033]0;%s\007", args[0].ToString())
			}
			return value.Null()
		},
	})

	interp.Builtins["tui_spinner"] = value.FunctionVal(&value.Function{
		Name:   "tui_spinner",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			label := ""
			duration := 2.0
			if len(args) > 0 {
				label = args[0].ToString()
			}
			if len(args) > 1 {
				duration = args[1].ToFloat()
			}
			frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
			end := time.Now().Add(time.Duration(duration * float64(time.Second)))
			i := 0
			for time.Now().Before(end) {
				fmt.Printf("\r  %s %s", frames[i%len(frames)], label)
				i++
				time.Sleep(80 * time.Millisecond)
			}
			fmt.Printf("\r  ✓ %s    \n", label)
			return value.Null()
		},
	})
}

// ====== 辅助函数 ======

func ansiColor(color string) string {
	switch color {
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "magenta":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	case "white":
		return "\033[37m"
	default:
		return "\033[37m"
	}
}

func ansiBg(color string) string {
	switch color {
	case "red":
		return "\033[41m"
	case "green":
		return "\033[42m"
	case "yellow":
		return "\033[43m"
	case "blue":
		return "\033[44m"
	case "magenta":
		return "\033[45m"
	case "cyan":
		return "\033[46m"
	default:
		return ""
	}
}

func tuiColorString(text, color string) string {
	return ansiColor(color) + text + "\033[0m"
}

func toStringValues(strs []string) []value.Value {
	result := make([]value.Value, len(strs))
	for i, s := range strs {
		result[i] = value.String(s)
	}
	return result
}