package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestChatForm(t *testing.T) {
	t.Parallel()

	folderID := "folder-42"
	chatData := json.RawMessage(`{"title":"Hello","messages":[]}`)

	tests := []struct {
		name string
		val  ChatForm
	}{
		{
			name: "all_fields_set",
			val: ChatForm{
				Chat:     chatData,
				FolderId: &folderID,
			},
		},
		{
			name: "folder_id_nil",
			val: ChatForm{
				Chat: json.RawMessage(`{"title":"No folder"}`),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got ChatForm
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestChatResponse(t *testing.T) {
	t.Parallel()

	folderID := "folder-99"
	pinned := true
	shareID := "share-abc"
	summary := "A conversation about Go"
	tasks := &[]json.RawMessage{json.RawMessage(`{"id":"t1","done":true}`)}
	meta := json.RawMessage(`{"source":"web"}`)
	chat := json.RawMessage(`{"title":"Test Chat","messages":[{"role":"user","content":"hello"}]}`)

	tests := []struct {
		name string
		val  ChatResponse
	}{
		{
			name: "all_fields_set",
			val: ChatResponse{
				Archived:  false,
				Chat:      chat,
				CreatedAt: 1_700_000_000,
				FolderId:  &folderID,
				Id:        "chat-1",
				Meta:      meta,
				Pinned:    &pinned,
				ShareId:   &shareID,
				Summary:   &summary,
				Tasks:     tasks,
				Title:     "Test Chat",
				UpdatedAt: 1_700_000_001,
				UserId:    "user-42",
			},
		},
		{
			name: "pointer_fields_nil",
			val: ChatResponse{
				Archived:  true,
				Chat:      json.RawMessage(`{}`),
				CreatedAt: 1_700_000_000,
				Id:        "chat-2",
				Title:     "Empty Chat",
				UpdatedAt: 1_700_000_001,
				UserId:    "user-7",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got ChatResponse
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestTagForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  TagForm
	}{
		{
			name: "valid_tag",
			val: TagForm{
				Name: "golang",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got TagForm
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestChatAccessGrantsForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  ChatAccessGrantsForm
	}{
		{
			name: "with_grants",
			val: ChatAccessGrantsForm{
				AccessGrants: []json.RawMessage{
					json.RawMessage(`{"user_id":"u1","permission":"read"}`),
					json.RawMessage(`{"user_id":"u2","permission":"write"}`),
				},
			},
		},
		{
			name: "empty_grants",
			val: ChatAccessGrantsForm{
				AccessGrants: []json.RawMessage{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got ChatAccessGrantsForm
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}
