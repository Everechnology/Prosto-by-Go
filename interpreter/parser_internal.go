package interpreter

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"prosto/value"
)

type Parser struct {
	src   string
	pos   int
	interp *Interpreter
	scope *Scope
}

func NewParser(src string, interp *Interpreter, scope *Scope) *Parser {
	return &Parser{src: src, interp: interp, scope: scope}
}

func (p *Parser) skip() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func (p *Parser) peek() byte {
	if p.pos >= len(p.src) { return 0 }
	return p.src[p.pos]
}

func (p *Parser) match(s string) bool {
	p.skip()
	if p.pos+len(s) <= len(p.src) && p.src[p.pos:p.pos+len(s)] == s {
		p.pos += len(s)
		return true
	}
	return false
}

func (p *Parser) matchWord(w string) bool {
	p.skip()
	if p.pos+len(w) <= len(p.src) && p.src[p.pos:p.pos+len(w)] == w {
		next := p.pos + len(w)
		if next >= len(p.src) || !(unicode.IsLetter(rune(p.src[next])) || unicode.IsDigit(rune(p.src[next])) || p.src[next] == '_') {
			p.pos = next
			return true
		}
	}
	return false
}

func (p *Parser) expect(s string) {
	if !p.match(s) {
		panic(fmt.Errorf("expected '%s'", s))
	}
}

func (p *Parser) expectWord(w string) {
	if !p.matchWord(w) {
		panic(fmt.Errorf("expected '%s'", w))
	}
}

func (p *Parser) isDunder(s string) bool {
	return len(s) >= 4 && strings.HasPrefix(s, "__") && strings.HasSuffix(s, "__")
}

func (p *Parser) parseName() string {
	p.skip()
	if p.pos >= len(p.src) {
		panic(fmt.Errorf("expected name"))
	}
	if !unicode.IsLetter(rune(p.src[p.pos])) && p.src[p.pos] != '_' {
		panic(fmt.Errorf("expected name"))
	}
	start := p.pos
	for p.pos < len(p.src) && (unicode.IsLetter(rune(p.src[p.pos])) || unicode.IsDigit(rune(p.src[p.pos])) || p.src[p.pos] == '_') {
		p.pos++
	}
	name := p.src[start:p.pos]
	if p.isDunder(name) {
		panic(fmt.Errorf("blocked: '%s'", name))
	}
	return name
}

func (p *Parser) parseTop() value.Value {
	v := p.parseTernary()
	p.skip()
	if p.pos < len(p.src) && p.src[p.pos] == ',' {
		items := []value.Value{v}
		for p.match(",") {
			p.skip()
			if p.pos >= len(p.src) || p.src[p.pos] == ')' || p.src[p.pos] == ']' || p.src[p.pos] == '}' {
				break
			}
			items = append(items, p.parseTernary())
		}
		return value.List(items)
	}
	return v
}

func (p *Parser) parseTernary() value.Value {
	v := p.parseOr()
	if p.matchWord("if") {
		cond := p.parseOr()
		p.expectWord("else")
		other := p.parseTernary()
		if cond.ToBool() {
			return v
		}
		return other
	}
	return v
}

func (p *Parser) parseOr() value.Value {
	v := p.parseAnd()
	for p.matchWord("or") {
		r := p.parseAnd()
		v = value.Bool(v.ToBool() || r.ToBool())
	}
	return v
}

func (p *Parser) parseAnd() value.Value {
	v := p.parseNot()
	for p.matchWord("and") {
		r := p.parseNot()
		v = value.Bool(v.ToBool() && r.ToBool())
	}
	return v
}

func (p *Parser) parseNot() value.Value {
	if p.matchWord("not") {
		v := p.parseNot()
		return value.Bool(!v.ToBool())
	}
	return p.parseComparison()
}

func (p *Parser) parseComparison() value.Value {
	first := p.parseBitOr()
	var comps []struct{ op string; v value.Value }

	for {
		p.skip()
		var op string
		switch {
		case p.match("=="):
			op = "=="
		case p.match("!="):
			op = "!="
		case p.match("<="):
			op = "<="
		case p.match(">="):
			op = ">="
		case p.match("<"):
			op = "<"
		case p.match(">"):
			op = ">"
		case p.matchWord("in"):
			op = "in"
		case p.matchWord("not") && p.matchWord("in"):
			op = "notin"
		default:
			goto done
		}
		comps = append(comps, struct{ op string; v value.Value }{op, p.parseBitOr()})
	}
done:
	if len(comps) == 0 {
		return first
	}

	prev := first
	ok := true
	for _, c := range comps {
		var r bool
		switch c.op {
		case "in":
			r = valueIn(prev, c.v)
		case "notin":
			r = !valueIn(prev, c.v)
		default:
			r = compareValues(prev, c.op, c.v)
		}
		if !r {
			ok = false
		}
		prev = c.v
	}
	return value.Bool(ok)
}

func valueIn(item, container value.Value) bool {
	if container.IsString() {
		return strings.Contains(container.S, item.ToString())
	}
	if container.IsList() && container.List != nil {
		for _, v := range *container.List {
			if value.Equal(v, item) {
				return true
			}
		}
		return false
	}
	if container.IsDict() && container.Dict != nil {
		_, ok := container.Dict.Find(item)
		return ok
	}
	return false
}

func compareValues(a value.Value, op string, b value.Value) bool {
	switch op {
	case "==":
		return value.Equal(a, b)
	case "!=":
		return !value.Equal(a, b)
	case "<":
		return value.Less(a, b)
	case ">":
		return value.Less(b, a)
	case "<=":
		return !value.Less(b, a)
	case ">=":
		return !value.Less(a, b)
	}
	return false
}

func (p *Parser) parseBitOr() value.Value {
	v := p.parseBitXor()
	for p.match("|") {
		v = applyBinary("|", v, p.parseBitXor())
	}
	return v
}

func (p *Parser) parseBitXor() value.Value {
	v := p.parseBitAnd()
	for p.match("^") {
		v = applyBinary("^", v, p.parseBitAnd())
	}
	return v
}

func (p *Parser) parseBitAnd() value.Value {
	v := p.parseShift()
	for p.match("&") {
		v = applyBinary("&", v, p.parseShift())
	}
	return v
}

func (p *Parser) parseShift() value.Value {
	v := p.parseAdd()
	for {
		if p.match("<<") {
			v = applyBinary("<<", v, p.parseAdd())
		} else if p.match(">>") {
			v = applyBinary(">>", v, p.parseAdd())
		} else {
			break
		}
	}
	return v
}

func (p *Parser) parseAdd() value.Value {
	v := p.parseTerm()
	for {
		if p.match("+") {
			v = applyBinary("+", v, p.parseTerm())
		} else if p.match("-") {
			v = applyBinary("-", v, p.parseTerm())
		} else {
			break
		}
	}
	return v
}

func (p *Parser) parseTerm() value.Value {
	v := p.parseFactor()
	for {
		if p.match("//") {
			v = applyBinary("//", v, p.parseFactor())
		} else if p.match("*") {
			v = applyBinary("*", v, p.parseFactor())
		} else if p.match("/") {
			v = applyBinary("/", v, p.parseFactor())
		} else if p.match("%") {
			v = applyBinary("%", v, p.parseFactor())
		} else {
			break
		}
	}
	return v
}

func (p *Parser) parseFactor() value.Value {
	if p.match("-") {
		v := p.parseFactor()
		if v.IsInt() {
			return value.Int(-v.I)
		}
		return value.Float(-v.ToFloat())
	}
	if p.match("+") {
		return p.parseFactor()
	}
	return p.parsePower()
}

func (p *Parser) parsePower() value.Value {
	v := p.parsePostfix()
	if p.match("**") {
		r := p.parseFactor()
		return applyBinary("**", v, r)
	}
	return v
}

func (p *Parser) parsePostfix() value.Value {
	v := p.parsePrimary()

	for {
		p.skip()
		if p.match(".") {
			name := p.parseName()
			v = p.interp.GetAttr(v, name)
		} else if p.match("[") {
			isSlice := false
			var start, end, step value.Value
			p.skip()
			if !p.match(":") {
				start = p.parseTernary()
			}
			p.skip()
			if p.match(":") {
				isSlice = true
				p.skip()
				if p.pos < len(p.src) && p.src[p.pos] != ']' && p.src[p.pos] != ':' {
					end = p.parseTernary()
				}
				p.skip()
				if p.match(":") {
					step = p.parseTernary()
				}
			}
			p.expect("]")
			if isSlice {
				v = p.interp.SliceValue(v, start, end, step)
			} else {
				v = p.interp.IndexValue(v, start)
			}
		} else if p.match("(") {
			var args []value.Value
			var kwargs []struct{ key, val value.Value }
			p.skip()
			if !p.match(")") {
				for {
					p.skip()
					save := p.pos
					var kw bool
					var key string
					if p.pos < len(p.src) && (unicode.IsLetter(rune(p.src[p.pos])) || p.src[p.pos] == '_') {
						old := p.pos
						name := p.parseName()
						p.skip()
						if p.pos < len(p.src) && p.src[p.pos] == '=' && !(p.pos+1 < len(p.src) && p.src[p.pos+1] == '=') {
							p.pos++
							kw = true
							key = name
						} else {
							p.pos = old
						}
					}
					if kw {
						val := p.parseTernary()
						kwargs = append(kwargs, struct{ key, val value.Value }{value.String(key), val})
					} else {
						p.pos = save
						args = append(args, p.parseTernary())
					}
					p.skip()
					if p.match(",") {
						continue
					}
					p.expect(")")
					break
				}
			}

			if len(kwargs) > 0 {
				d := &value.Dict{}
				for _, kv := range kwargs {
					d.Set(kv.key, kv.val)
				}
				kwv := value.DictFromPairs(d.Items)
				args = append(args, kwv)
			}

			v = p.interp.CallValue(v, args, p.scope)
		} else {
			break
		}
	}
	return v
}

func (p *Parser) parsePrimary() value.Value {
	p.skip()
	if p.pos >= len(p.src) {
		panic(fmt.Errorf("unexpected end of expression"))
	}

	c := p.src[p.pos]

	if unicode.IsDigit(rune(c)) || (c == '.' && p.pos+1 < len(p.src) && unicode.IsDigit(rune(p.src[p.pos+1]))) {
		return p.parseNumber()
	}

	if c == '"' || c == '\'' {
		return p.parseString()
	}

	if c == '[' {
		p.pos++
		var items []value.Value
		p.skip()
		if p.match("]") {
			return value.List(items)
		}
		for {
			items = append(items, p.parseTernary())
			p.skip()
			if p.match(",") {
				p.skip()
				if p.match("]") {
					break
				}
				continue
			}
			p.expect("]")
			break
		}
		return value.List(items)
	}

	if c == '{' {
		p.pos++
		d := &value.Dict{}
		var listItems []value.Value
		isDict := false
		p.skip()
		if p.match("}") {
			return value.DictFromPairs(d.Items)
		}
		for {
			key := p.parseTernary()
			p.skip()
			if p.match(":") {
				isDict = true
				val := p.parseTernary()
				d.Set(key, val)
			} else {
				listItems = append(listItems, key)
			}
			p.skip()
			if p.match(",") {
				p.skip()
				if p.match("}") {
					break
				}
				continue
			}
			p.expect("}")
			break
		}
		if isDict {
			return value.DictFromPairs(d.Items)
		}
		return value.List(listItems)
	}

	if c == '(' {
		p.pos++
		p.skip()
		if p.match(")") {
			return value.List([]value.Value{})
		}
		first := p.parseTernary()
		p.skip()
		if p.match(",") {
			items := []value.Value{first}
			for {
				p.skip()
				if p.match(")") {
					break
				}
				items = append(items, p.parseTernary())
				p.skip()
				if p.match(",") {
					continue
				}
				p.expect(")")
				break
			}
			return value.List(items)
		}
		p.expect(")")
		return first
	}

	if unicode.IsLetter(rune(c)) || c == '_' {
		name := p.parseName()
		switch name {
		case "true", "True":
			return value.Bool(true)
		case "false", "False":
			return value.Bool(false)
		case "None", "null":
			return value.Null()
		}

		if name == "lambda" {
			var params []string
			p.skip()
			if p.pos < len(p.src) && p.src[p.pos] != ':' {
				for {
					params = append(params, p.parseName())
					p.skip()
					if p.match(",") {
						continue
					}
					break
				}
			}
			p.expect(":")
			p.skip()
			bodyStart := p.pos
			p.parseTernary()
			body := strings.TrimSpace(p.src[bodyStart:p.pos])

			fn := &value.Function{
				Name:   "<lambda>",
				Params: params,
				Native: true,
				Fn: func(interp interface{}, args []value.Value) value.Value {
					i := interp.(*Interpreter)
					scope := NewScope(p.scope)
					for iidx, param := range params {
						if iidx < len(args) {
							scope.Vars[param] = args[iidx]
						}
					}
					return i.EvalExpr(body, scope)
				},
			}
			return value.FunctionVal(fn)
		}

		return p.interp.GetVar(name, p.scope)
	}

	panic(fmt.Errorf("unexpected character: %c", c))
}

func (p *Parser) parseNumber() value.Value {
	p.skip()
	start := p.pos
	isFloat := false

	if p.pos+2 <= len(p.src) && (p.src[p.pos:p.pos+2] == "0x" || p.src[p.pos:p.pos+2] == "0X") {
		p.pos += 2
		for p.pos < len(p.src) && unicode.Is(unicode.ASCII_Hex_Digit, rune(p.src[p.pos])) {
			p.pos++
		}
		if n, err := strconv.ParseInt(p.src[start:p.pos], 0, 64); err == nil {
			return value.Int(n)
		}
	}

	for p.pos < len(p.src) && unicode.IsDigit(rune(p.src[p.pos])) {
		p.pos++
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		isFloat = true
		p.pos++
		for p.pos < len(p.src) && unicode.IsDigit(rune(p.src[p.pos])) {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		isFloat = true
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		for p.pos < len(p.src) && unicode.IsDigit(rune(p.src[p.pos])) {
			p.pos++
		}
	}

	txt := p.src[start:p.pos]
	if isFloat {
		if f, err := strconv.ParseFloat(txt, 64); err == nil {
			return value.Float(f)
		}
	}
	if n, err := strconv.ParseInt(txt, 10, 64); err == nil {
		return value.Int(n)
	}
	return value.Int(0)
}

func (p *Parser) parseString() value.Value {
	p.skip()
	quote := p.src[p.pos]
	p.pos++
	triple := false
	if p.pos+1 < len(p.src) && p.src[p.pos] == quote && p.src[p.pos+1] == quote {
		triple = true
		p.pos += 2
	}

	var out strings.Builder
	if triple {
		end := string([]byte{quote, quote, quote})
		for p.pos < len(p.src) {
		    if p.pos+3 <= len(p.src) && p.src[p.pos:p.pos+3] == end {
		        p.pos += 3
		        return value.String(out.String())
		    }
		    out.WriteByte(p.src[p.pos])
		    p.pos++
		}
		panic(fmt.Errorf("unterminated triple-quoted string"))
	}

	for p.pos < len(p.src) && p.src[p.pos] != quote {
		if p.src[p.pos] == '\\' && p.pos+1 < len(p.src) {
		    p.pos++
		    switch p.src[p.pos] {
		    case 'n':
		        out.WriteByte('\n')
		    case 't':
		        out.WriteByte('\t')
		    case 'r':
		        out.WriteByte('\r')
		    case '\\':
		        out.WriteByte('\\')
		    case '"':
		        out.WriteByte('"')
		    case '\'':
		        out.WriteByte('\'')
		    case '0':
		        out.WriteByte(0)
		    default:
		        out.WriteByte(p.src[p.pos])
		    }
		    p.pos++
		} else {
		    out.WriteByte(p.src[p.pos])
		    p.pos++
		}
	}
	if p.pos >= len(p.src) {
		panic(fmt.Errorf("unterminated string"))
	}
	p.pos++
	return value.String(out.String())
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
	case "//":
		if a.IsNumber() && b.IsNumber() {
		    if a.IsInt() && b.IsInt() {
		        if b.I == 0 {
		            panic(fmt.Errorf("division by zero"))
		        }
		        q := a.I / b.I
		        r := a.I % b.I
		        if r != 0 && ((r < 0) != (b.I < 0)) {
		            q--
		        }
		        return value.Int(q)
		    }
		    rb := b.ToFloat()
		    if rb == 0 {
		        panic(fmt.Errorf("division by zero"))
		    }
		    return value.Float(float64(int64(a.ToFloat() / rb)))
		}
		panic(fmt.Errorf("unsupported //"))
	case "%":
		if a.IsNumber() && b.IsNumber() {
		    if a.IsInt() && b.IsInt() {
		        if b.I == 0 {
		            panic(fmt.Errorf("modulo by zero"))
		        }
		        r := a.I % b.I
		        if r != 0 && ((r < 0) != (b.I < 0)) {
		            r += b.I
		        }
		        return value.Int(r)
		    }
		    rb := b.ToFloat()
		    if rb == 0 {
		        panic(fmt.Errorf("modulo by zero"))
		    }
		    return value.Float(float64(int64(a.ToFloat()) % int64(rb)))
		}
		panic(fmt.Errorf("unsupported %%"))
	case "**":
		if a.IsInt() && b.IsInt() && b.I >= 0 {
		    result := int64(1)
		    for i := int64(0); i < b.I; i++ {
		        result *= a.I
		    }
		    return value.Int(result)
		}
		return value.Float(float64(int64(pow(a.ToFloat(), b.ToFloat()))))
	case "&":
		return value.Int(a.ToInt() & b.ToInt())
	case "|":
		return value.Int(a.ToInt() | b.ToInt())
	case "^":
		return value.Int(a.ToInt() ^ b.ToInt())
	case "<<":
		return value.Int(a.ToInt() << b.ToInt())
	case ">>":
		return value.Int(a.ToInt() >> b.ToInt())
	default:
		panic(fmt.Errorf("unknown operator: %s", op))
	}
}

func pow(a, b float64) float64 {
	result := 1.0
	for i := 0; i < int(b); i++ {
		result *= a
	}
	return result
}
