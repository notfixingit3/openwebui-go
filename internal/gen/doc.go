// Package gen holds generated type stubs from openapi.json.
//
// This package is internal and should not be imported by external consumers;
// generated types are re-exported as type aliases in the public client package.
//
//go:generate go run ../../cmd/gentypes -spec ../../openapi.json -out . -client-out ../../client/types_gen.go
package gen
