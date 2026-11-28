package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/client"
)

func TestAllExportedClientMethodsContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeFor[context.Context]()
	readerType := reflect.TypeFor[io.Reader]()
	rawMsgType := reflect.TypeFor[json.RawMessage]()
	httpReqType := reflect.TypeFor[*http.Request]()
	readCloserType := reflect.TypeFor[io.ReadCloser]()
	httpRespType := reflect.TypeFor[*http.Response]()

	buildArgs := func(mt reflect.Type) []reflect.Value {
		numIn := mt.NumIn()
		isVariadic := mt.IsVariadic()
		args := make([]reflect.Value, 0, numIn)

		// Skip receiver at index 0.
		for i := 1; i < numIn; i++ {
			pt := mt.In(i)
			if isVariadic && i == numIn-1 {
				// Pass one element for variadic parameters to exercise optional query logic.
				elemType := pt.Elem()
				args = append(args, makeSampleValue(elemType, ctxType, readerType, rawMsgType, httpReqType))
				continue
			}
			// Method arguments Named "method" (e.g., OpenAIProxy, ProxyTerminal): use "POST" when first string arg before path.
			args = append(args, makeSampleValue(pt, ctxType, readerType, rawMsgType, httpReqType))
		}
		return args
	}

	t.Run("happy_path_all_methods", func(t *testing.T) {
		var currentReturnType reflect.Type
		c := newMockClient(t, "https://openwebui.example.com", "sk-contract", 0, func(req *http.Request) (*http.Response, error) {
			if strings.Contains(req.URL.Path, "http:") || strings.Contains(req.URL.Path, "https:") {
				t.Errorf("corrupted double-prefixed URL path: %q", req.URL.Path)
			}
			if strings.Contains(req.URL.Path, "{") || strings.Contains(req.URL.Path, "}") {
				t.Errorf("unsubstituted path placeholder in URL: %q", req.URL.Path)
			}
			if req.Body != nil {
				_, _ = io.Copy(io.Discard, req.Body)
				_ = req.Body.Close()
			}
			body := mockSuccessJSONForReturn(currentReturnType)
			return jsonResponse(http.StatusOK, body), nil
		})

		cv := reflect.ValueOf(c)
		ct := cv.Type()

		for i := 0; i < ct.NumMethod(); i++ {
			m := ct.Method(i)
			if m.Name == "String" || m.Name == "GoString" {
				continue
			}

			mt := m.Type
			currentReturnType = nil
			if mt.NumOut() == 2 {
				currentReturnType = mt.Out(0)
			}

			args := buildArgs(mt)
			if m.Name == "OpenAIProxy" || m.Name == "ProxyTerminal" {
				args[1] = reflect.ValueOf(http.MethodPost)
			}

			outs := cv.Method(i).Call(args)

			// Streaming methods return (<-chan StreamEvent, <-chan error).
			if mt.NumOut() == 2 && mt.Out(0).Kind() == reflect.Chan {
				evCh := outs[0]
				errCh := outs[1]
				for {
					_, ok := evCh.Recv()
					if !ok {
						break
					}
				}
				errVal, _ := errCh.Recv()
				if !errVal.IsNil() {
					t.Errorf("%s stream returned unexpected error: %v", m.Name, errVal.Interface())
				}
				continue
			}

			errOut := outs[len(outs)-1]
			if !errOut.IsNil() {
				t.Errorf("%s returned unexpected error on 200 OK: %v", m.Name, errOut.Interface())
				continue
			}

			if len(outs) == 2 {
				if mt.Out(0) == readCloserType && !outs[0].IsNil() {
					_ = outs[0].Interface().(io.ReadCloser).Close()
				}
				if mt.Out(0) == httpRespType && !outs[0].IsNil() {
					_ = outs[0].Interface().(*http.Response).Body.Close()
				}
			}
		}
	})

	t.Run("error_path_returns_HTTPError", func(t *testing.T) {
		c := newMockClient(t, "https://openwebui.example.com", "sk-contract", 0, func(req *http.Request) (*http.Response, error) {
			if req.Body != nil {
				_, _ = io.Copy(io.Discard, req.Body)
				_ = req.Body.Close()
			}
			return jsonResponse(http.StatusInternalServerError, `{"detail":"boom"}`), nil
		})

		cv := reflect.ValueOf(c)
		ct := cv.Type()

		for i := 0; i < ct.NumMethod(); i++ {
			m := ct.Method(i)
			if m.Name == "String" || m.Name == "GoString" {
				continue
			}

			mt := m.Type
			args := buildArgs(mt)
			if m.Name == "OpenAIProxy" || m.Name == "ProxyTerminal" {
				args[1] = reflect.ValueOf(http.MethodPost)
			}

			outs := cv.Method(i).Call(args)

			var gotErr error
			if mt.NumOut() == 2 && mt.Out(0).Kind() == reflect.Chan {
				evCh := outs[0]
				errCh := outs[1]
				for {
					_, ok := evCh.Recv()
					if !ok {
						break
					}
				}
				errVal, _ := errCh.Recv()
				if !errVal.IsNil() {
					gotErr = errVal.Interface().(error)
				}
			} else {
				errOut := outs[len(outs)-1]
				if !errOut.IsNil() {
					gotErr = errOut.Interface().(error)
				}
			}

			if gotErr == nil {
				t.Errorf("%s returned nil error on HTTP 500", m.Name)
				continue
			}
			var he *client.HTTPError
			if !errors.As(gotErr, &he) || he.StatusCode != http.StatusInternalServerError {
				t.Errorf("%s error = %T (%v), want *client.HTTPError with StatusCode=500", m.Name, gotErr, gotErr)
			}
		}
	})
}

func makeSampleValue(t, ctxType, readerType, rawMsgType, httpReqType reflect.Type) reflect.Value {
	switch t {
	case ctxType:
		return reflect.ValueOf(context.Background())
	case readerType:
		return reflect.ValueOf(strings.NewReader("sample-content"))
	case rawMsgType:
		return reflect.ValueOf(json.RawMessage(`{"ok":true}`))
	case httpReqType:
		req, _ := http.NewRequest(http.MethodGet, "https://openwebui.example.com/stream", nil)
		return reflect.ValueOf(req)
	}

	switch t.Kind() {
	case reflect.String:
		return reflect.ValueOf("item-1")
	case reflect.Int, reflect.Int64:
		v := reflect.New(t).Elem()
		v.SetInt(1)
		return v
	case reflect.Bool:
		return reflect.ValueOf(true)
	case reflect.Pointer:
		elem := makeSampleValue(t.Elem(), ctxType, readerType, rawMsgType, httpReqType)
		ptr := reflect.New(t.Elem())
		ptr.Elem().Set(elem)
		return ptr
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return reflect.ValueOf([]byte(`{"ok":true}`))
		}
		s := reflect.MakeSlice(t, 1, 1)
		s.Index(0).Set(makeSampleValue(t.Elem(), ctxType, readerType, rawMsgType, httpReqType))
		return s
	case reflect.Map:
		m := reflect.MakeMap(t)
		if t.Key().Kind() == reflect.String {
			val := reflect.ValueOf("val")
			if t.Elem().Kind() == reflect.Interface {
				m.SetMapIndex(reflect.ValueOf("key"), val)
			} else if t.Elem().Kind() == reflect.String {
				m.SetMapIndex(reflect.ValueOf("key"), val)
			}
		}
		return m
	case reflect.Interface:
		return reflect.ValueOf(map[string]any{"ok": true})
	case reflect.Struct:
		st := reflect.New(t).Elem()
		// Populate exported fields on Options structs so query() branches are exercised too!
		if strings.HasSuffix(t.Name(), "Options") {
			for f := 0; f < t.NumField(); f++ {
				fv := st.Field(f)
				if !fv.CanSet() {
					continue
				}
				fv.Set(makeSampleValue(fv.Type(), ctxType, readerType, rawMsgType, httpReqType))
			}
		}
		return st
	default:
		return reflect.Zero(t)
	}
}

func mockSuccessJSONForReturn(rt reflect.Type) string {
	if rt == nil {
		return `{}`
	}
	if rt.Kind() == reflect.Chan {
		return `{"type":"chunk","delta":"ok"}` + "\n"
	}
	for rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	switch rt.Kind() {
	case reflect.Bool:
		return `true`
	case reflect.String:
		return `"ok"`
	case reflect.Slice:
		if rt.Elem().Kind() == reflect.Uint8 {
			return `raw-bytes`
		}
		if rt.Elem().Kind() == reflect.String {
			return `["tag-1"]`
		}
		return `[]`
	default:
		return `{}`
	}
}
