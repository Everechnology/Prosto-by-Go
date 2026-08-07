package builtins

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"regexp"
	"strings"

	"prosto/interpreter"
	"prosto/value"
)

func RegisterCrypto(interp *interpreter.Interpreter) {
	// ====== 正则常量 ======
	interp.Builtins["RE_IGNORECASE"] = value.Int(1)
	interp.Builtins["RE_MULTILINE"] = value.Int(4)
	interp.Builtins["RE_DOTALL"] = value.Int(8)
	interp.Builtins["RE_VERBOSE"] = value.Int(16)

	// ====== MD5 ======
	interp.Builtins["md5"] = value.FunctionVal(&value.Function{
		Name:   "md5",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			data := args[0].ToString()
			h := md5.Sum([]byte(data))
			return value.String(hex.EncodeToString(h[:]))
		},
	})

	// ====== SHA1 ======
	interp.Builtins["sha1"] = value.FunctionVal(&value.Function{
		Name:   "sha1",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			data := args[0].ToString()
			h := sha1.Sum([]byte(data))
			return value.String(hex.EncodeToString(h[:]))
		},
	})

	// ====== SHA256 ======
	interp.Builtins["sha256"] = value.FunctionVal(&value.Function{
		Name:   "sha256",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			data := args[0].ToString()
			h := sha256.Sum256([]byte(data))
			return value.String(hex.EncodeToString(h[:]))
		},
	})

	// ====== SHA512 ======
	interp.Builtins["sha512"] = value.FunctionVal(&value.Function{
		Name:   "sha512",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			data := args[0].ToString()
			h := sha512.Sum512([]byte(data))
			return value.String(hex.EncodeToString(h[:]))
		},
	})

	// ====== CRC32 ======
	interp.Builtins["crc32"] = value.FunctionVal(&value.Function{
		Name:   "crc32",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.Int(0)
			}
			data := args[0].ToString()
			return value.Int(int64(crc32.ChecksumIEEE([]byte(data))))
		},
	})

	// ====== HMAC-SHA256 ======
	interp.Builtins["hmac_sha256"] = value.FunctionVal(&value.Function{
		Name:   "hmac_sha256",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.String("")
			}
			key := []byte(args[0].ToString())
			msg := []byte(args[1].ToString())
			h := hmac.New(sha256.New, key)
			h.Write(msg)
			return value.String(hex.EncodeToString(h.Sum(nil)))
		},
	})

	// ====== HMAC-SHA1 ======
	interp.Builtins["hmac_sha1"] = value.FunctionVal(&value.Function{
		Name:   "hmac_sha1",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.String("")
			}
			key := []byte(args[0].ToString())
			msg := []byte(args[1].ToString())
			h := hmac.New(sha1.New, key)
			h.Write(msg)
			return value.String(hex.EncodeToString(h.Sum(nil)))
		},
	})

	// ====== HMAC-MD5 ======
	interp.Builtins["hmac_md5"] = value.FunctionVal(&value.Function{
		Name:   "hmac_md5",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.String("")
			}
			key := []byte(args[0].ToString())
			msg := []byte(args[1].ToString())
			h := hmac.New(md5.New, key)
			h.Write(msg)
			return value.String(hex.EncodeToString(h.Sum(nil)))
		},
	})

	// ====== HMAC-SHA512 ======
	interp.Builtins["hmac_sha512"] = value.FunctionVal(&value.Function{
		Name:   "hmac_sha512",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.String("")
			}
			key := []byte(args[0].ToString())
			msg := []byte(args[1].ToString())
			h := hmac.New(sha512.New, key)
			h.Write(msg)
			return value.String(hex.EncodeToString(h.Sum(nil)))
		},
	})

	// ====== hash_file ======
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

			var h hash.Hash
			switch algo {
			case "md5":
				h = md5.New()
			case "sha1":
				h = sha1.New()
			case "sha256":
				h = sha256.New()
			case "sha512":
				h = sha512.New()
			default:
				panic(fmt.Errorf("unsupported hash algorithm: %s", algo))
			}

			if _, err := io.Copy(h, file); err != nil {
				panic(fmt.Errorf("hash_file error: %v", err))
			}

			return value.String(hex.EncodeToString(h.Sum(nil)))
		},
	})

	// ====== 正则表达式 (完整版) ======
	interp.Builtins["regex_match"] = value.FunctionVal(&value.Function{
		Name:   "regex_match",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Bool(false)
			}
			pattern := args[0].ToString()
			text := args[1].ToString()
			flags := 0
			if len(args) > 2 {
				flags = int(args[2].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				return value.Bool(false)
			}
			return value.Bool(re.MatchString(text))
		},
	})

	interp.Builtins["regex_fullmatch"] = value.FunctionVal(&value.Function{
		Name:   "regex_fullmatch",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Bool(false)
			}
			pattern := args[0].ToString()
			text := args[1].ToString()
			flags := 0
			if len(args) > 2 {
				flags = int(args[2].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				return value.Bool(false)
			}
			return value.Bool(re.MatchString(text) && len(re.FindString(text)) == len(text))
		},
	})

	interp.Builtins["regex_search"] = value.FunctionVal(&value.Function{
		Name:   "regex_search",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Null()
			}
			pattern := args[0].ToString()
			text := args[1].ToString()
			flags := 0
			if len(args) > 2 {
				flags = int(args[2].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				return value.Null()
			}

			match := re.FindStringSubmatch(text)
			if match == nil {
				return value.Null()
			}

			// 构建结果字典
			d := &value.Dict{}
			d.Set(value.String("match"), value.String(match[0]))

			// groups
			groups := make([]value.Value, 0)
			for i := 1; i < len(match); i++ {
				groups = append(groups, value.String(match[i]))
			}
			d.Set(value.String("groups"), value.List(groups))

			// 查找位置
			loc := re.FindStringIndex(text)
			if loc != nil {
				d.Set(value.String("start"), value.Int(int64(loc[0])))
				d.Set(value.String("end"), value.Int(int64(loc[1])))
			}

			return value.DictFromPairs(d.Items)
		},
	})

	interp.Builtins["regex_findall"] = value.FunctionVal(&value.Function{
		Name:   "regex_findall",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.List([]value.Value{})
			}
			pattern := args[0].ToString()
			text := args[1].ToString()
			flags := 0
			if len(args) > 2 {
				flags = int(args[2].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				return value.List([]value.Value{})
			}

			matches := re.FindAllStringSubmatch(text, -1)
			result := make([]value.Value, 0)

			for _, match := range matches {
				if len(match) > 1 {
					// 有捕获组，返回捕获组
					for i := 1; i < len(match); i++ {
						result = append(result, value.String(match[i]))
					}
				} else {
					result = append(result, value.String(match[0]))
				}
			}

			return value.List(result)
		},
	})

	interp.Builtins["regex_replace"] = value.FunctionVal(&value.Function{
		Name:   "regex_replace",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 3 {
				panic(fmt.Errorf("regex_replace(pattern, replacement, text) requires 3 arguments"))
			}
			pattern := args[0].ToString()
			replacement := args[1].ToString()
			text := args[2].ToString()
			count := -1
			flags := 0

			if len(args) > 3 && args[3].IsInt() {
				count = int(args[3].ToInt())
			}
			if len(args) > 4 {
				flags = int(args[4].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				return value.String(text)
			}

			// 处理替换中的捕获组引用 $1, $2, ...
			result := re.ReplaceAllStringFunc(text, func(match string) string {
				// 简单替换，完整版需要处理 $1, $2 等
				// 这里用简单的字符串替换
				submatches := re.FindStringSubmatch(match)
				if submatches == nil {
					return replacement
				}
				// 替换 $1, $2, ... 为对应的捕获组
				out := replacement
				for i := 1; i < len(submatches); i++ {
					placeholder := fmt.Sprintf("$%d", i)
					out = strings.ReplaceAll(out, placeholder, submatches[i])
				}
				return out
			})

			if count >= 0 {
				// 限制替换次数 (简单实现)
				parts := strings.SplitN(result, "", count+1)
				if len(parts) > count {
					return value.String(strings.Join(parts[:count+1], ""))
				}
			}

			return value.String(result)
		},
	})

	interp.Builtins["regex_split"] = value.FunctionVal(&value.Function{
		Name:   "regex_split",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.List([]value.Value{})
			}
			pattern := args[0].ToString()
			text := args[1].ToString()
			flags := 0
			if len(args) > 2 {
				flags = int(args[2].ToInt())
			}

			re, err := compileRegex(pattern, flags)
			if err != nil {
				// 按普通字符串分割
				parts := strings.Split(text, pattern)
				result := make([]value.Value, len(parts))
				for i, p := range parts {
					result[i] = value.String(p)
				}
				return value.List(result)
			}

			// 使用正则分割
			parts := re.Split(text, -1)
			result := make([]value.Value, len(parts))
			for i, p := range parts {
				result[i] = value.String(p)
			}
			return value.List(result)
		},
	})

	interp.Builtins["regex_escape"] = value.FunctionVal(&value.Function{
		Name:   "regex_escape",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				return value.String("")
			}
			return value.String(regexp.QuoteMeta(args[0].ToString()))
		},
	})

	// ====== 额外便捷函数 ======

	// regex_compile: 编译正则表达式返回正则对象
	interp.Builtins["regex_compile"] = value.FunctionVal(&value.Function{
		Name:   "regex_compile",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("regex_compile(pattern) requires pattern"))
			}
			pattern := args[0].ToString()
			flags := 0
			if len(args) > 1 {
				flags = int(args[1].ToInt())
			}
			re, err := compileRegex(pattern, flags)
			if err != nil {
				panic(fmt.Errorf("regex compile error: %v", err))
			}
			// 返回一个包含编译后正则的 NativeObject
			return value.NativeObjectVal(&RegexObject{re: re, pattern: pattern, flags: flags})
		},
	})
}

// ====== RegexObject (NativeObject) ======

type RegexObject struct {
	re      *regexp.Regexp
	pattern string
	flags   int
}

func (r *RegexObject) GetAttr(interp interface{}, name string) value.Value {
	switch name {
	case "pattern":
		return value.String(r.pattern)
	case "flags":
		return value.Int(int64(r.flags))
	case "match":
		return value.FunctionVal(&value.Function{
			Name:   "match",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					return value.Bool(false)
				}
				return value.Bool(r.re.MatchString(args[0].ToString()))
			},
		})
	case "search":
		return value.FunctionVal(&value.Function{
			Name:   "search",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					return value.Null()
				}
				text := args[0].ToString()
				match := r.re.FindStringSubmatch(text)
				if match == nil {
					return value.Null()
				}
				d := &value.Dict{}
				d.Set(value.String("match"), value.String(match[0]))
				groups := make([]value.Value, 0)
				for i := 1; i < len(match); i++ {
					groups = append(groups, value.String(match[i]))
				}
				d.Set(value.String("groups"), value.List(groups))
				loc := r.re.FindStringIndex(text)
				if loc != nil {
					d.Set(value.String("start"), value.Int(int64(loc[0])))
					d.Set(value.String("end"), value.Int(int64(loc[1])))
				}
				return value.DictFromPairs(d.Items)
			},
		})
	case "findall":
		return value.FunctionVal(&value.Function{
			Name:   "findall",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					return value.List([]value.Value{})
				}
				text := args[0].ToString()
				matches := r.re.FindAllStringSubmatch(text, -1)
				result := make([]value.Value, 0)
				for _, match := range matches {
					if len(match) > 1 {
						for i := 1; i < len(match); i++ {
							result = append(result, value.String(match[i]))
						}
					} else {
						result = append(result, value.String(match[0]))
					}
				}
				return value.List(result)
			},
		})
	case "replace":
		return value.FunctionVal(&value.Function{
			Name:   "replace",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) < 2 {
					return value.String("")
				}
				replacement := args[0].ToString()
				text := args[1].ToString()
				count := -1
				if len(args) > 2 && args[2].IsInt() {
					count = int(args[2].ToInt())
				}
				result := r.re.ReplaceAllString(text, replacement)
				if count >= 0 {
					// 限制替换次数
					parts := strings.SplitN(result, "", count+1)
					if len(parts) > count {
						result = strings.Join(parts[:count+1], "")
					}
				}
				return value.String(result)
			},
		})
	case "split":
		return value.FunctionVal(&value.Function{
			Name:   "split",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				if len(args) == 0 {
					return value.List([]value.Value{})
				}
				text := args[0].ToString()
				parts := r.re.Split(text, -1)
				result := make([]value.Value, len(parts))
				for i, p := range parts {
					result[i] = value.String(p)
				}
				return value.List(result)
			},
		})
	default:
		panic(fmt.Errorf("RegexObject has no attribute '%s'", name))
	}
}

func (r *RegexObject) SetAttr(interp interface{}, name string, val value.Value) {
	panic(fmt.Errorf("RegexObject is read-only"))
}

func (r *RegexObject) Repr() string {
	return fmt.Sprintf("<RegexObject pattern='%s'>", r.pattern)
}

// ====== 辅助函数 ======

func compileRegex(pattern string, flags int) (*regexp.Regexp, error) {
	// 转换 flags 为 Go regexp 标志
	flagStr := ""
	if flags&1 != 0 { // RE_IGNORECASE
		flagStr += "i"
	}
	if flags&4 != 0 { // RE_MULTILINE
		flagStr += "m"
	}
	if flags&8 != 0 { // RE_DOTALL
		flagStr += "s"
	}
	if flags&16 != 0 { // RE_VERBOSE
		flagStr += "x"
	}

	// 构建最终 pattern
	finalPattern := pattern
	if flagStr != "" {
		// 简单处理：在 pattern 前加标志
		flagStr := ""
		if flags&1 != 0 {
			flagStr += "i"
		}
		if flags&4 != 0 {
			flagStr += "m"
		}
		if flags&8 != 0 {
			flagStr += "s"
		}
		if flags&16 != 0 {
			flagStr += "x"
		}
		if flagStr != "" {
			finalPattern = "(?" + flagStr + ")" + pattern
		}
	}

	return regexp.Compile(finalPattern)
}