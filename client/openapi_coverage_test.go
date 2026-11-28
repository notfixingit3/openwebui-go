package client_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestOpenAPIFullEndpointCoverageAndPublicSignatures(t *testing.T) {
	t.Parallel()

	specBytes, err := os.ReadFile(filepath.Join("..", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi.json: %v", err)
	}

	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		t.Fatalf("unmarshal openapi.json: %v", err)
	}

	httpMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "DELETE": true,
		"PATCH": true, "HEAD": true, "OPTIONS": true,
	}
	methodConsts := map[string]string{
		"http.MethodGet":     "GET",
		"http.MethodPost":    "POST",
		"http.MethodPut":     "PUT",
		"http.MethodDelete":  "DELETE",
		"http.MethodPatch":   "PATCH",
		"http.MethodHead":    "HEAD",
		"http.MethodOptions": "OPTIONS",
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	pathLiteralRe := regexp.MustCompile(`"(/[a-zA-Z0-9_./{}-]+)"`)
	exportedSigGenRe := regexp.MustCompile(`(?m)^func \(c \*Client\) [A-Z][^\n]*\bgen\.`)

	implOps := make(map[string]bool)
	implAnyMethod := make(map[string]bool)

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if name == "client.go" || name == "errors.go" || name == "doc.go" || name == "types_gen.go" {
			continue
		}

		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		src := string(data)

		if exportedSigGenRe.MatchString(src) {
			t.Errorf("%s exposes unexported internal/gen type qualifier in an exported Client method signature", name)
		}

		funcs := strings.Split(src, "\nfunc ")
		for _, fn := range funcs {
			matches := pathLiteralRe.FindAllStringSubmatch(fn, -1)
			if len(matches) == 0 {
				continue
			}
			var foundMethods []string
			for mc, mv := range methodConsts {
				if strings.Contains(fn, mc) {
					foundMethods = append(foundMethods, mv)
				}
			}
			for _, m := range matches {
				p := m[1]
				if len(foundMethods) == 0 && strings.Contains(fn, "method") {
					implAnyMethod[p] = true
				}
				for _, mv := range foundMethods {
					implOps[mv+" "+p] = true
				}
			}
		}
	}

	var total int
	var missing []string
	for p, methods := range spec.Paths {
		for m := range methods {
			mu := strings.ToUpper(m)
			if !httpMethods[mu] {
				continue
			}
			total++
			key := mu + " " + p
			if !implOps[key] && !implAnyMethod[p] {
				missing = append(missing, key)
			}
		}
	}

	if total == 0 {
		t.Fatal("parsed 0 OpenAPI operations")
	}
	if len(missing) > 0 {
		t.Errorf("missing %d/%d OpenAPI operations:\n  %s", len(missing), total, strings.Join(missing, "\n  "))
	}
}
