package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestGenerateCompletionForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form GenerateCompletionForm
	}{
		{
			name: "all fields",
			form: GenerateCompletionForm{
				Context:   &[]int64{1, 2, 3},
				Format:    json.RawMessage(`"json"`),
				Images:    &[]string{"iVBORw0KGgo="},
				KeepAlive: json.RawMessage(`"5m"`),
				Model:     "llama3",
				Options:   json.RawMessage(`{"temperature":0.7}`),
				Prompt:    strPtr("hello"),
				Raw:       boolPtr(false),
				Stream:    boolPtr(true),
				Suffix:    strPtr("suffix"),
				System:    strPtr("you are a bot"),
				Template:  strPtr("template"),
			},
		},
		{
			name: "only required",
			form: GenerateCompletionForm{
				Model: "mistral",
			},
		},
		{
			name: "nil pointers and slices",
			form: GenerateCompletionForm{
				Model:  "llama3",
				Prompt: nil,
				Raw:    nil,
				Stream: nil,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got GenerateCompletionForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestGenerateEmbedForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form GenerateEmbedForm
	}{
		{
			name: "all fields",
			form: GenerateEmbedForm{
				Input:     json.RawMessage(`"hello world"`),
				KeepAlive: json.RawMessage(`"5m"`),
				Model:     "nomic-embed-text",
				Options:   json.RawMessage(`{"truncate":true}`),
				Truncate:  boolPtr(true),
			},
		},
		{
			name: "only required",
			form: GenerateEmbedForm{
				Input: json.RawMessage(`["hello","world"]`),
				Model: "nomic-embed-text",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got GenerateEmbedForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestCopyModelForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form CopyModelForm
	}{
		{
			name: "all fields",
			form: CopyModelForm{
				Destination: "llama3-copy",
				Source:      "llama3",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got CopyModelForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestPushModelForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form PushModelForm
	}{
		{
			name: "all fields",
			form: PushModelForm{
				Insecure: boolPtr(true),
				Model:    "llama3",
				Stream:   boolPtr(false),
			},
		},
		{
			name: "only required",
			form: PushModelForm{
				Model: "mistral",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got PushModelForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func strPtr(s string) *string { return &s }

func boolPtr(b bool) *bool { return &b }
