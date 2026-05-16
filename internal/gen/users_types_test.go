package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestUserUpdateForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form UserUpdateForm
	}{
		{
			name: "all fields",
			form: UserUpdateForm{
				Email:           strPtr("user@example.com"),
				Name:            strPtr("Alice"),
				Password:        strPtr("newpass123"),
				ProfileImageUrl: strPtr("https://example.com/avatar.png"),
				Role:            strPtr("admin"),
			},
		},
		{
			name: "partial update",
			form: UserUpdateForm{
				Name: strPtr("Bob"),
				Role: strPtr("user"),
			},
		},
		{
			name: "empty",
			form: UserUpdateForm{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got UserUpdateForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestUserSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form UserSettings
	}{
		{
			name: "with ui config",
			form: UserSettings{
				Ui: json.RawMessage(`{"theme":"dark","language":"en"}`),
			},
		},
		{
			name: "empty",
			form: UserSettings{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got UserSettings
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestUserPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form UserPermissions
	}{
		{
			name: "all permissions set",
			form: UserPermissions{
				AccessGrants: AccessGrantsPermissions{
					AllowUsers: boolPtr(true),
				},
				Chat: ChatPermissions{
					Call:               boolPtr(true),
					ContinueResponse:   boolPtr(false),
					Controls:           boolPtr(true),
					Delete:             boolPtr(false),
					DeleteMessage:      boolPtr(true),
					Edit:               boolPtr(true),
					Export:             boolPtr(false),
					FileUpload:         boolPtr(true),
					MultipleModels:     boolPtr(false),
					Params:             boolPtr(true),
					RateResponse:       boolPtr(false),
					RegenerateResponse: boolPtr(true),
					Share:              boolPtr(false),
					Stt:                boolPtr(true),
					SystemPrompt:       boolPtr(false),
					Temporary:          boolPtr(true),
					TemporaryEnforced:  boolPtr(false),
					Tts:                boolPtr(true),
					Valves:             boolPtr(false),
					WebUpload:          boolPtr(true),
				},
				Features: FeaturesPermissions{
					ApiKeys:           boolPtr(true),
					Automations:       boolPtr(false),
					Calendar:          boolPtr(true),
					Channels:          boolPtr(false),
					CodeInterpreter:   boolPtr(true),
					DirectToolServers: boolPtr(false),
					Folders:           boolPtr(true),
					ImageGeneration:   boolPtr(false),
					Memories:          boolPtr(true),
					Notes:             boolPtr(false),
					WebSearch:         boolPtr(true),
				},
				Settings: SettingsPermissions{
					Interface: boolPtr(true),
				},
				Sharing: SharingPermissions{
					Knowledge:       boolPtr(true),
					Models:          boolPtr(false),
					Notes:           boolPtr(true),
					Prompts:         boolPtr(false),
					PublicCalendars: boolPtr(true),
					PublicChats:     boolPtr(false),
					PublicKnowledge: boolPtr(true),
					PublicModels:    boolPtr(false),
					PublicNotes:     boolPtr(true),
					PublicPrompts:   boolPtr(false),
					PublicSkills:    boolPtr(true),
					PublicTools:     boolPtr(false),
					Skills:          boolPtr(true),
					Tools:           boolPtr(false),
				},
				Workspace: WorkspacePermissions{
					Knowledge:     boolPtr(true),
					Models:        boolPtr(false),
					ModelsExport:  boolPtr(true),
					ModelsImport:  boolPtr(false),
					Prompts:       boolPtr(true),
					PromptsExport: boolPtr(false),
					PromptsImport: boolPtr(true),
					Skills:        boolPtr(false),
					Tools:         boolPtr(true),
					ToolsExport:   boolPtr(false),
					ToolsImport:   boolPtr(true),
				},
			},
		},
		{
			name: "defaults",
			form: UserPermissions{
				AccessGrants: AccessGrantsPermissions{},
				Chat:         ChatPermissions{},
				Features:     FeaturesPermissions{},
				Settings:     SettingsPermissions{},
				Sharing:      SharingPermissions{},
				Workspace:    WorkspacePermissions{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got UserPermissions
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}
