// Command gentypes reads openapi.json and generates internal/gen/*_types.go
// struct definitions along with public type aliases in client/types_gen.go.
//
// Usage: go run ./cmd/gentypes
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Spec models the top-level OpenAPI document fields needed for schema generation.
type Spec struct {
	OpenAPI    string              `json:"openapi"`
	Paths      map[string]PathItem `json:"paths"`
	Components Components          `json:"components"`
}

// PathItem maps HTTP methods to OpenAPI operations.
type PathItem map[string]Operation

// Operation models an OpenAPI endpoint operation.
type Operation struct {
	Tags        []string                   `json:"tags"`
	Parameters  []json.RawMessage          `json:"parameters"`
	RequestBody *json.RawMessage           `json:"requestBody"`
	Responses   map[string]json.RawMessage `json:"responses"`
}

// Components holds reusable OpenAPI schemas.
type Components struct {
	Schemas map[string]json.RawMessage `json:"schemas"`
}

// SchemaNode models a JSON Schema / OpenAPI 3.1 schema node.
type SchemaNode struct {
	Type                 string                     `json:"type"`
	Properties           map[string]json.RawMessage `json:"properties"`
	Required             []string                   `json:"required"`
	AdditionalProperties json.RawMessage            `json:"additionalProperties"`
	Title                string                     `json:"title"`
	AnyOf                []json.RawMessage          `json:"anyOf"`
	OneOf                []json.RawMessage          `json:"oneOf"`
	Ref                  string                     `json:"$ref"`
	Items                json.RawMessage            `json:"items"`
	AllOf                []json.RawMessage          `json:"allOf"`
	Format               string                     `json:"format"`
}

type goTypeResult struct {
	GoType   string
	NeedsPkg bool
	RefType  string
}

// clientCustomTypes lists types hand-defined in package client with richer Go ergonomics
// that should not be overwritten by generated type aliases in client/types_gen.go.
var clientCustomTypes = map[string]bool{
	"HTTPValidationError":     true,
	"ModelAccessListResponse": true,
	"ModelAccessResponse":     true,
	"ModelResponse":           true,
	"SyncModelsForm":          true,
	"ValidationError":         true,
}

func main() {
	specPath := flag.String("spec", "openapi.json", "path to OpenAPI JSON specification")
	outDir := flag.String("out", "internal/gen", "output directory for generated internal types")
	clientOut := flag.String("client-out", "client/types_gen.go", "output file for re-exported client type aliases (empty to skip)")
	flag.Parse()

	if err := run(*specPath, *outDir, *clientOut); err != nil {
		fmt.Fprintf(os.Stderr, "gentypes: %v\n", err)
		os.Exit(1)
	}
}

func run(specPath, outDir, clientOut string) error {
	spec, err := loadSpec(specPath)
	if err != nil {
		return fmt.Errorf("error loading %s: %w", specPath, err)
	}

	rawSchemas := make(map[string]SchemaNode)
	for name, raw := range spec.Components.Schemas {
		var n SchemaNode
		if err := json.Unmarshal(raw, &n); err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot decode schema %q: %v (skipping)\n", name, err)
			continue
		}
		rawSchemas[name] = n
	}
	fmt.Printf("Parsed %d schemas\n", len(rawSchemas))

	tagDirectRefs := collectEndpointRefs(spec)
	schemaDeps := collectSchemaRefs(rawSchemas)

	tagAllSchemas := make(map[string]map[string]bool)
	for tag, direct := range tagDirectRefs {
		full := make(map[string]bool)
		for s := range direct {
			walkTransitive(s, schemaDeps, full)
		}
		tagAllSchemas[tag] = full
	}

	counter := make(map[string]int)
	for _, ss := range tagAllSchemas {
		for s := range ss {
			counter[s]++
		}
	}

	commonSchemas := make(map[string]bool)
	walkTransitive("HTTPValidationError", schemaDeps, commonSchemas)
	commonSchemas["EmptyResponse"] = true

	for s, c := range counter {
		if c > 1 && !commonSchemas[s] {
			commonSchemas[s] = true
		}
	}

	fmt.Printf("Common schemas: %d\n", len(commonSchemas))

	if err := ensureDir(outDir); err != nil {
		return err
	}

	domainNames := make([]string, 0, len(tagAllSchemas))
	for tag := range tagAllSchemas {
		domainNames = append(domainNames, tag)
	}
	sort.Strings(domainNames)

	for _, tag := range domainNames {
		ss := tagAllSchemas[tag]
		domainOnly := make(map[string]bool)
		for s := range ss {
			if !commonSchemas[s] {
				domainOnly[s] = true
			}
		}
		if len(domainOnly) == 0 {
			fmt.Printf("  %s: 0 schemas (all common) — skipping\n", tag)
			continue
		}
		if err := genDomainFile(outDir, tag, domainOnly, rawSchemas, schemaDeps); err != nil {
			return err
		}
		fmt.Printf("  %s: %d schemas\n", tag, len(domainOnly))
	}

	allReferenced := make(map[string]bool)
	for _, ss := range tagAllSchemas {
		for s := range ss {
			allReferenced[s] = true
		}
	}
	for name := range rawSchemas {
		if !allReferenced[name] && !commonSchemas[name] {
			commonSchemas[name] = true
		}
	}
	if err := genCommonFile(outDir, commonSchemas, rawSchemas, schemaDeps); err != nil {
		return err
	}

	if clientOut != "" {
		allSchemas := make(map[string]bool, len(rawSchemas)+1)
		for name := range rawSchemas {
			allSchemas[name] = true
		}
		allSchemas["EmptyResponse"] = true
		if err := genClientAliasesFile(clientOut, allSchemas); err != nil {
			return err
		}
	}

	fmt.Println("Done.")
	return nil
}

func loadSpec(path string) (*Spec, error) {
	path = filepath.Clean(path)
	data, err := os.ReadFile(path) // #nosec G304 -- CLI generator reads user-specified OpenAPI spec path
	if err != nil {
		return nil, err
	}
	var s Spec
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

var schemaRefRe = regexp.MustCompile(`#/components/schemas/(\w[\w.]*)`)

func collectRefsFromRaw(raw json.RawMessage) map[string]bool {
	matches := schemaRefRe.FindAllSubmatch(raw, -1)
	out := make(map[string]bool)
	for _, m := range matches {
		out[string(m[1])] = true
	}
	return out
}

func collectEndpointRefs(spec *Spec) map[string]map[string]bool {
	result := make(map[string]map[string]bool)
	for _, ops := range spec.Paths {
		for _, op := range ops {
			if len(op.Tags) == 0 {
				continue
			}
			refs := make(map[string]bool)
			for _, p := range op.Parameters {
				for r := range collectRefsFromRaw(p) {
					refs[r] = true
				}
			}
			if op.RequestBody != nil {
				for r := range collectRefsFromRaw(*op.RequestBody) {
					refs[r] = true
				}
			}
			for _, resp := range op.Responses {
				for r := range collectRefsFromRaw(resp) {
					refs[r] = true
				}
			}
			for _, tag := range op.Tags {
				if result[tag] == nil {
					result[tag] = make(map[string]bool)
				}
				for r := range refs {
					result[tag][r] = true
				}
			}
		}
	}
	return result
}

func collectSchemaRefs(rawSchemas map[string]SchemaNode) map[string]map[string]bool {
	deps := make(map[string]map[string]bool)
	for name := range rawSchemas {
		data, err := json.Marshal(rawSchemas[name])
		if err != nil {
			continue
		}
		refs := collectRefsFromRaw(data)
		delete(refs, name)
		deps[name] = refs
	}
	return deps
}

func walkTransitive(s string, deps map[string]map[string]bool, result map[string]bool) {
	if result[s] {
		return
	}
	result[s] = true
	for dep := range deps[s] {
		walkTransitive(dep, deps, result)
	}
}

func resolveGoType(raw json.RawMessage, required bool, schemaName string) goTypeResult {
	var n SchemaNode
	if err := json.Unmarshal(raw, &n); err != nil {
		return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
	}

	if n.Ref != "" {
		typeName := refToGoType(n.Ref)
		if required {
			return goTypeResult{GoType: typeName, RefType: typeName}
		}
		return goTypeResult{GoType: "*" + typeName, RefType: typeName}
	}

	if len(n.AnyOf) > 0 {
		nonNull := filterNull(n.AnyOf)
		if len(nonNull) == 0 {
			return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
		}
		if len(nonNull) == 1 {
			t := resolveGoType(nonNull[0], true, schemaName)
			if len(n.AnyOf) > len(nonNull) {
				if t.GoType == "json.RawMessage" {
					return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
				}
				return goTypeResult{GoType: "*" + t.GoType, RefType: t.RefType}
			}
			return t
		}
		return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
	}

	if len(n.OneOf) > 0 || len(n.AllOf) > 0 {
		return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
	}

	switch n.Type {
	case "string":
		if required {
			return goTypeResult{GoType: "string"}
		}
		return goTypeResult{GoType: "*string"}
	case "integer":
		if required {
			return goTypeResult{GoType: "int64"}
		}
		return goTypeResult{GoType: "*int64"}
	case "number":
		if required {
			return goTypeResult{GoType: "float64"}
		}
		return goTypeResult{GoType: "*float64"}
	case "boolean":
		if required {
			return goTypeResult{GoType: "bool"}
		}
		return goTypeResult{GoType: "*bool"}
	case "array":
		if len(n.Items) == 0 {
			return goTypeResult{GoType: "[]json.RawMessage", NeedsPkg: true}
		}
		itemType := resolveGoType(n.Items, true, schemaName)
		return goTypeResult{GoType: "[]" + itemType.GoType, RefType: itemType.RefType, NeedsPkg: itemType.NeedsPkg}
	case "object":
		apType := classifyAdditional(n.AdditionalProperties)
		if apType != "" {
			return goTypeResult{GoType: apType, NeedsPkg: apType == "json.RawMessage"}
		}
		return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
	default:
		return goTypeResult{GoType: "json.RawMessage", NeedsPkg: true}
	}
}

func filterNull(anyOf []json.RawMessage) []json.RawMessage {
	var out []json.RawMessage
	for _, a := range anyOf {
		var n SchemaNode
		if err := json.Unmarshal(a, &n); err != nil || n.Type != "null" {
			out = append(out, a)
		}
	}
	return out
}

func classifyAdditional(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	if string(raw) == "true" {
		return "json.RawMessage"
	}
	if string(raw) == "false" || string(raw) == "{}" {
		return ""
	}
	var n SchemaNode
	if err := json.Unmarshal(raw, &n); err != nil {
		return ""
	}
	if n.Type != "" {
		switch n.Type {
		case "integer":
			return "map[string]int64"
		case "string":
			return "map[string]string"
		case "number":
			return "map[string]float64"
		case "boolean":
			return "map[string]bool"
		default:
			return "map[string]json.RawMessage"
		}
	}
	return "json.RawMessage"
}

func refToGoType(ref string) string {
	parts := strings.Split(ref, "/")
	raw := parts[len(parts)-1]
	return safeGoName(raw)
}

func safeGoName(name string) string {
	name = strings.ReplaceAll(name, "__", "_")
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	result := strings.Join(parts, "")
	if isReserved(result) {
		return result + "_"
	}
	return result
}

func goFieldName(jsonName string) string {
	parts := strings.Split(jsonName, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

func goFieldTag(jsonName string, required bool) string {
	if required {
		return fmt.Sprintf("`json:\"%s\"`", jsonName)
	}
	return fmt.Sprintf("`json:\"%s,omitempty\"`", jsonName)
}

func genCommonFile(outDir string, schemas map[string]bool, rawSchemas map[string]SchemaNode, deps map[string]map[string]bool) error {
	list := make([]string, 0, len(schemas))
	for s := range schemas {
		list = append(list, s)
	}
	sort.Strings(list)

	var buf strings.Builder
	buf.WriteString("// Code generated by cmd/gentypes from openapi.json. DO NOT EDIT.\n\n")
	buf.WriteString("package gen\n\n")
	buf.WriteString("import \"encoding/json\"\n\n")

	ordered := toposort(list, deps)
	for _, name := range ordered {
		if !schemas[name] {
			continue
		}
		if name == "EmptyResponse" {
			buf.WriteString("// EmptyResponse represents an empty API response.\n")
			buf.WriteString("type EmptyResponse struct{}\n\n")
			continue
		}
		writeStruct(&buf, name, rawSchemas[name])
	}

	return writeFormattedGoFile(filepath.Join(outDir, "common_types.go"), buf.String())
}

func genDomainFile(outDir, tag string, schemas map[string]bool, rawSchemas map[string]SchemaNode, deps map[string]map[string]bool) error {
	list := make([]string, 0, len(schemas))
	for s := range schemas {
		list = append(list, s)
	}
	sort.Strings(list)

	ordered := toposort(list, deps)

	var bodyBuf strings.Builder
	for _, name := range ordered {
		if !schemas[name] {
			continue
		}
		writeStruct(&bodyBuf, name, rawSchemas[name])
	}

	var buf strings.Builder
	buf.WriteString("// Code generated by cmd/gentypes from openapi.json. DO NOT EDIT.\n\n")
	buf.WriteString("package gen\n\n")

	if strings.Contains(bodyBuf.String(), "json.RawMessage") {
		buf.WriteString("import \"encoding/json\"\n\n")
	}

	buf.WriteString(bodyBuf.String())

	return writeFormattedGoFile(filepath.Join(outDir, tag+"_types.go"), buf.String())
}

func genClientAliasesFile(clientOut string, schemas map[string]bool) error {
	if err := ensureDir(filepath.Dir(clientOut)); err != nil {
		return err
	}

	goNamesSet := make(map[string]bool, len(schemas))
	for s := range schemas {
		gn := safeGoName(s)
		if clientCustomTypes[gn] {
			continue
		}
		goNamesSet[gn] = true
	}

	goNames := make([]string, 0, len(goNamesSet))
	for gn := range goNamesSet {
		goNames = append(goNames, gn)
	}
	sort.Strings(goNames)

	var buf strings.Builder
	buf.WriteString("// Code generated by cmd/gentypes from openapi.json. DO NOT EDIT.\n\n")
	buf.WriteString("package client\n\n")
	buf.WriteString("import \"github.com/notfixingit3/openwebui-go/internal/gen\"\n\n")
	buf.WriteString("// Re-exported OpenAPI request and response schema types.\n")
	buf.WriteString("type (\n")
	for _, gn := range goNames {
		fmt.Fprintf(&buf, "\t%s = gen.%s\n", gn, gn)
	}
	buf.WriteString(")\n")

	return writeFormattedGoFile(clientOut, buf.String())
}

func writeFormattedGoFile(path, src string) error {
	formatted, err := format.Source([]byte(src))
	if err != nil {
		return fmt.Errorf("format %s: %w", path, err)
	}
	if err := os.WriteFile(path, formatted, 0o600); err != nil {
		return fmt.Errorf("error writing %s: %w", path, err)
	}
	return nil
}

func writeStruct(buf *strings.Builder, name string, n SchemaNode) {
	goName := safeGoName(name)

	if len(n.Properties) == 0 && len(n.AllOf) == 0 {
		fmt.Fprintf(buf, "// %s corresponds to the OpenAPI schema of the same name.\n", goName)
		fmt.Fprintf(buf, "type %s struct{}\n\n", goName)
		return
	}

	fmt.Fprintf(buf, "// %s corresponds to the OpenAPI schema of the same name.\n", goName)
	fmt.Fprintf(buf, "type %s struct {\n", goName)

	reqSet := make(map[string]bool)
	for _, r := range n.Required {
		reqSet[r] = true
	}

	propNames := make([]string, 0, len(n.Properties))
	for p := range n.Properties {
		propNames = append(propNames, p)
	}
	sort.Strings(propNames)

	for _, pname := range propNames {
		raw := n.Properties[pname]
		fieldName := goFieldName(pname)
		required := reqSet[pname]
		gt := resolveGoType(raw, required, name)

		if isReserved(fieldName) {
			fieldName += "_"
		}

		comment := ""
		if gt.NeedsPkg {
			comment = " // json.RawMessage"
		}
		fmt.Fprintf(buf, "\t%s %s %s%s\n", fieldName, gt.GoType, goFieldTag(pname, required), comment)
	}

	buf.WriteString("}\n\n")
}

func isReserved(s string) bool {
	switch s {
	case "type", "func", "var", "const", "return", "if", "else", "for",
		"range", "switch", "case", "default", "struct", "interface",
		"map", "chan", "go", "select", "defer", "goto", "fallthrough",
		"package", "import", "break", "continue":
		return true
	}
	return false
}

func toposort(names []string, deps map[string]map[string]bool) []string {
	nameSet := make(map[string]bool)
	for _, n := range names {
		nameSet[n] = true
	}
	inDeg := make(map[string]int)
	graph := make(map[string][]string)

	for _, name := range names {
		inDeg[name] = 0
		for dep := range deps[name] {
			if !nameSet[dep] {
				continue
			}
			graph[dep] = append(graph[dep], name)
			inDeg[name]++
		}
	}

	queue := make([]string, 0)
	for _, name := range names {
		if inDeg[name] == 0 {
			queue = append(queue, name)
		}
	}

	result := make([]string, 0, len(names))
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		result = append(result, n)
		for _, dep := range graph[n] {
			inDeg[dep]--
			if inDeg[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}
	return result
}

func ensureDir(path string) error {
	if err := os.MkdirAll(path, 0o750); err != nil {
		return fmt.Errorf("error creating directory %s: %w", path, err)
	}
	return nil
}
