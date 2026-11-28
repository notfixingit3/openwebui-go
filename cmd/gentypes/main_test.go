package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeGoNameAndFieldFormatting(t *testing.T) {
	t.Parallel()

	if got := safeGoName("open_webui__models__chat_form"); got != "OpenWebuiModelsChatForm" {
		t.Errorf("safeGoName = %q, want OpenWebuiModelsChatForm", got)
	}
	if got := safeGoName("type"); got != "Type" {
		t.Errorf("safeGoName(type) = %q, want Type", got)
	}
	if got := goFieldTag("user_id", true); got != "`json:\"user_id\"`" {
		t.Errorf("goFieldTag(required) = %q", got)
	}
	if got := goFieldTag("bio", false); got != "`json:\"bio,omitempty\"`" {
		t.Errorf("goFieldTag(optional) = %q", got)
	}
}

func TestResolveGoType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		raw      string
		required bool
		want     string
	}{
		{"required string", `{"type":"string"}`, true, "string"},
		{"optional string", `{"type":"string"}`, false, "*string"},
		{"required int", `{"type":"integer"}`, true, "int64"},
		{"optional float", `{"type":"number"}`, false, "*float64"},
		{"required bool", `{"type":"boolean"}`, true, "bool"},
		{"nullable string anyOf", `{"anyOf":[{"type":"string"},{"type":"null"}]}`, true, "*string"},
		{"ref required", `{"$ref":"#/components/schemas/TagModel"}`, true, "TagModel"},
		{"ref optional", `{"$ref":"#/components/schemas/TagModel"}`, false, "*TagModel"},
		{"typed map", `{"type":"object","additionalProperties":{"type":"string"}}`, true, "map[string]string"},
		{"array of strings", `{"type":"array","items":{"type":"string"}}`, true, "[]string"},
	}

	for _, tc := range cases {
		res := resolveGoType(json.RawMessage(tc.raw), tc.required, "TestSchema")
		if res.GoType != tc.want {
			t.Errorf("%s: resolveGoType(%s) = %q, want %q", tc.name, tc.raw, res.GoType, tc.want)
		}
	}
}

func TestRunGeneratesInternalAndClientAliases(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "openapi.json")
	outDir := filepath.Join(tmp, "internal", "gen")
	clientOut := filepath.Join(tmp, "client", "types_gen.go")

	minimalSpec := `{
  "openapi": "3.1.0",
  "paths": {
    "/api/v1/widgets": {
      "post": {
        "tags": ["widgets"],
        "requestBody": {
          "content": {
            "application/json": {
              "schema": { "$ref": "#/components/schemas/WidgetForm" }
            }
          }
        },
        "responses": {
          "200": {
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ModelResponse" }
              }
            }
          }
        }
      }
    }
  },
  "components": {
    "schemas": {
      "WidgetForm": {
        "type": "object",
        "required": ["name"],
        "properties": {
          "name": { "type": "string" },
          "count": { "anyOf": [{ "type": "integer" }, { "type": "null" }] }
        }
      },
      "ModelResponse": {
        "type": "object",
        "required": ["id"],
        "properties": {
          "id": { "type": "string" }
        }
      }
    }
  }
}`

	if err := os.WriteFile(specPath, []byte(minimalSpec), 0o600); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	if err := run(specPath, outDir, clientOut); err != nil {
		t.Fatalf("run failed: %v", err)
	}

	widgetBytes, err := os.ReadFile(filepath.Join(outDir, "widgets_types.go"))
	if err != nil {
		t.Fatalf("read widgets_types.go: %v", err)
	}
	if !strings.Contains(string(widgetBytes), "type WidgetForm struct") {
		t.Errorf("widgets_types.go missing WidgetForm:\n%s", string(widgetBytes))
	}

	aliasBytes, err := os.ReadFile(clientOut)
	if err != nil {
		t.Fatalf("read types_gen.go: %v", err)
	}
	aliasSrc := string(aliasBytes)
	if !strings.Contains(aliasSrc, "= gen.WidgetForm") {
		t.Errorf("types_gen.go missing WidgetForm alias:\n%s", aliasSrc)
	}
	// ModelResponse is in clientCustomTypes and must be skipped.
	if strings.Contains(aliasSrc, "= gen.ModelResponse") {
		t.Errorf("types_gen.go should skip custom client type ModelResponse:\n%s", aliasSrc)
	}
}
