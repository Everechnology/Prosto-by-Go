package builtins

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
        "os"
	"net/http"
	"net/url"
	"strings"
	"time"

	"prosto/interpreter"
	"prosto/value"
)

func RegisterHTTP(interp *interpreter.Interpreter) {
	interp.Builtins["http_get"] = value.FunctionVal(&value.Function{
		Name:   "http_get",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("http_get(url) requires url"))
			}
			urlStr := args[0].ToString()
			headers := value.Null()
			timeout := 10
			if len(args) > 1 {
				headers = args[1]
			}
			if len(args) > 2 {
				timeout = int(args[2].ToInt())
			}
			return doHTTPRequest("GET", urlStr, value.Null(), headers, timeout)
		},
	})

	interp.Builtins["http_post"] = value.FunctionVal(&value.Function{
		Name:   "http_post",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("http_post(url) requires url"))
			}
			urlStr := args[0].ToString()
			data := value.Null()
			headers := value.Null()
			timeout := 10
			if len(args) > 1 {
				data = args[1]
			}
			if len(args) > 2 {
				headers = args[2]
			}
			if len(args) > 3 {
				timeout = int(args[3].ToInt())
			}
			return doHTTPRequest("POST", urlStr, data, headers, timeout)
		},
	})

	interp.Builtins["http_put"] = value.FunctionVal(&value.Function{
		Name:   "http_put",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("http_put(url) requires url"))
			}
			urlStr := args[0].ToString()
			data := value.Null()
			headers := value.Null()
			timeout := 10
			if len(args) > 1 {
				data = args[1]
			}
			if len(args) > 2 {
				headers = args[2]
			}
			if len(args) > 3 {
				timeout = int(args[3].ToInt())
			}
			return doHTTPRequest("PUT", urlStr, data, headers, timeout)
		},
	})

	interp.Builtins["http_delete"] = value.FunctionVal(&value.Function{
		Name:   "http_delete",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) == 0 {
				panic(fmt.Errorf("http_delete(url) requires url"))
			}
			urlStr := args[0].ToString()
			headers := value.Null()
			timeout := 10
			if len(args) > 1 {
				headers = args[1]
			}
			if len(args) > 2 {
				timeout = int(args[2].ToInt())
			}
			return doHTTPRequest("DELETE", urlStr, value.Null(), headers, timeout)
		},
	})

	interp.Builtins["http_download"] = value.FunctionVal(&value.Function{
		Name:   "http_download",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			if len(args) < 2 {
				return value.Bool(false)
			}
			urlStr := args[0].ToString()
			savePath := args[1].ToString()
			timeout := 30
			if len(args) > 2 {
				timeout = int(args[2].ToInt())
			}
			client := &http.Client{
				Timeout: time.Duration(timeout) * time.Second,
			}
			resp, err := client.Get(urlStr)
			if err != nil {
				return value.Bool(false)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return value.Bool(false)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return value.Bool(false)
			}
			if err := os.WriteFile(savePath, body, 0644); err != nil {
				return value.Bool(false)
			}
			return value.Bool(true)
		},
	})

	interp.Builtins["HttpResponse"] = value.FunctionVal(&value.Function{
		Name:   "HttpResponse",
		Native: true,
		Fn: func(interp interface{}, args []value.Value) value.Value {
			return value.NativeObjectVal(&HttpResponseNative{
				Status:  0,
				Headers: &value.Dict{},
				Body:    "",
			})
		},
	})
}

// ====== HttpResponse Native Object ======

type HttpResponseNative struct {
	Status  int
	Headers *value.Dict
	Body    string
}

func (h *HttpResponseNative) GetAttr(interp interface{}, name string) value.Value {
	switch name {
	case "status":
		return value.Int(int64(h.Status))
	case "headers":
		return value.DictFromPairs(h.Headers.Items)
	case "body":
		return value.String(h.Body)
	case "json":
		return value.FunctionVal(&value.Function{
			Name:   "json",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				var data interface{}
				if err := json.Unmarshal([]byte(h.Body), &data); err != nil {
					panic(fmt.Errorf("invalid JSON: %v", err))
				}
				return jsonToValue(data)
			},
		})
	case "ok":
		return value.FunctionVal(&value.Function{
			Name:   "ok",
			Native: true,
			Fn: func(interp interface{}, args []value.Value) value.Value {
				return value.Bool(h.Status >= 200 && h.Status < 300)
			},
		})
	default:
		panic(fmt.Errorf("HttpResponse has no attribute '%s'", name))
	}
}

func (h *HttpResponseNative) SetAttr(interp interface{}, name string, val value.Value) {
	panic(fmt.Errorf("HttpResponse is read-only"))
}

func (h *HttpResponseNative) Repr() string {
	return fmt.Sprintf("<HttpResponse %d>", h.Status)
}

// ====== 辅助函数 ======

func doHTTPRequest(method, urlStr string, data, headers value.Value, timeout int) value.Value {
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	var body io.Reader
	contentType := ""

	if !data.IsNull() {
		if data.IsDict() && data.Dict != nil {
			// 检查是否有 Content-Type 头
			hasContentType := false
			if headers.IsDict() && headers.Dict != nil {
				if v, ok := headers.Dict.Find(value.String("Content-Type")); ok {
					contentType = v.ToString()
					hasContentType = true
				}
				if v, ok := headers.Dict.Find(value.String("content-type")); ok {
					contentType = v.ToString()
					hasContentType = true
				}
			}
			if !hasContentType {
				// 默认 JSON
				jsonData, err := json.Marshal(valueToJSON(data))
				if err != nil {
					panic(fmt.Errorf("failed to marshal JSON: %v", err))
				}
				body = bytes.NewReader(jsonData)
				contentType = "application/json"
			} else {
				// URL encode
				params := url.Values{}
				for _, item := range data.Dict.Items {
					params.Add(item.Key.ToString(), item.Value.ToString())
				}
				body = strings.NewReader(params.Encode())
				if contentType == "" {
					contentType = "application/x-www-form-urlencoded"
				}
			}
		} else {
			body = strings.NewReader(data.ToString())
		}
	}

	req, err := http.NewRequest(method, urlStr, body)
	if err != nil {
		panic(fmt.Errorf("HTTP request failed: %v", err))
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if headers.IsDict() && headers.Dict != nil {
		for _, item := range headers.Dict.Items {
			key := item.Key.ToString()
			val := item.Value.ToString()
			if strings.ToLower(key) != "content-type" {
				req.Header.Set(key, val)
			}
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return value.NativeObjectVal(&HttpResponseNative{
			Status:  0,
			Headers: &value.Dict{},
			Body:    err.Error(),
		})
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return value.NativeObjectVal(&HttpResponseNative{
			Status:  resp.StatusCode,
			Headers: &value.Dict{},
			Body:    err.Error(),
		})
	}

	headerDict := &value.Dict{}
	for k, v := range resp.Header {
		if len(v) > 0 {
			headerDict.Set(value.String(k), value.String(v[0]))
		}
	}

	return value.NativeObjectVal(&HttpResponseNative{
		Status:  resp.StatusCode,
		Headers: headerDict,
		Body:    string(respBody),
	})
}