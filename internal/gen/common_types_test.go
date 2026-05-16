package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFileModel(t *testing.T) {
	t.Parallel()

	hash := "abc123"
	path := "/data/files"
	createdAt := int64(1_700_000_000)
	updatedAt := int64(1_700_000_001)
	data := json.RawMessage(`{"key":"value"}`)
	meta := json.RawMessage(`{"mime":"image/png"}`)

	tests := []struct {
		name string
		val  FileModel
	}{
		{
			name: "all_fields_set",
			val: FileModel{
				Id:        "file-1",
				Hash:      &hash,
				Filename:  "photo.png",
				Path:      &path,
				Data:      data,
				Meta:      meta,
				CreatedAt: &createdAt,
				UpdatedAt: &updatedAt,
				UserId:    "user-42",
			},
		},
		{
			name: "pointer_fields_nil",
			val: FileModel{
				Id:       "file-2",
				Filename: "doc.txt",
				UserId:   "user-7",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got FileModel
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestAccessGrantModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  AccessGrantModel
	}{
		{
			name: "all_fields",
			val: AccessGrantModel{
				CreatedAt:     1_700_000_000,
				Id:            "grant-1",
				Permission:    "read",
				PrincipalId:   "user-abc",
				PrincipalType: "user",
				ResourceId:    "chat-xyz",
				ResourceType:  "chat",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got AccessGrantModel
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestHTTPValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  HTTPValidationError
	}{
		{
			name: "with_detail",
			val: HTTPValidationError{
				Detail: []ValidationError{
					{
						Loc:  []json.RawMessage{json.RawMessage(`"body"`), json.RawMessage(`"name"`)},
						Msg:  "field required",
						Type: "missing",
					},
					{
						Loc:   []json.RawMessage{json.RawMessage(`"body"`), json.RawMessage(`"email"`)},
						Msg:   "invalid email",
						Type:  "value_error",
						Input: json.RawMessage(`"not-an-email"`),
					},
				},
			},
		},
		{
			name: "empty_detail",
			val:  HTTPValidationError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got HTTPValidationError
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  ValidationError
	}{
		{
			name: "all_fields",
			val: ValidationError{
				Loc:   []json.RawMessage{json.RawMessage(`"body"`)},
				Msg:   "must be positive",
				Type:  "value_error",
				Ctx:   json.RawMessage(`{"limit":1}`),
				Input: json.RawMessage(`-1`),
			},
		},
		{
			name: "minimal",
			val: ValidationError{
				Loc:  nil,
				Msg:  "required",
				Type: "error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got ValidationError
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}
