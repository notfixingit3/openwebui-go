package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSigninForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  SigninForm
	}{
		{
			name: "valid_credentials",
			val: SigninForm{
				Email:    "test@example.com",
				Password: "secret123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got SigninForm
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestSessionUserResponse(t *testing.T) {
	t.Parallel()

	expiresAt := int64(1_800_000_000)
	permissions := json.RawMessage(`{"admin":true}`)

	tests := []struct {
		name string
		val  SessionUserResponse
	}{
		{
			name: "all_fields_set",
			val: SessionUserResponse{
				Email:           "alice@example.com",
				Id:              "user-alice",
				Name:            "Alice",
				Role:            "admin",
				ProfileImageUrl: "https://example.com/avatar.png",
				Token:           "eyJ...",
				TokenType:       "bearer",
				ExpiresAt:       &expiresAt,
				Permissions:     permissions,
			},
		},
		{
			name: "pointer_fields_nil",
			val: SessionUserResponse{
				Email:           "bob@example.com",
				Id:              "user-bob",
				Name:            "Bob",
				Role:            "user",
				ProfileImageUrl: "",
				Token:           "tok_xxx",
				TokenType:       "bearer",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got SessionUserResponse
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestAdminConfig(t *testing.T) {
	t.Parallel()

	adminEmail := "admin@example.com"
	autoMaxCount := json.RawMessage(`10`)
	autoMinInterval := json.RawMessage(`3600`)
	folderMaxFileCount := json.RawMessage(`100`)

	tests := []struct {
		name string
		val  AdminConfig
	}{
		{
			name: "all_fields_set",
			val: AdminConfig{
				ADMINEMAIL:                        &adminEmail,
				APIKEYSALLOWEDENDPOINTS:           "/api/v1/*",
				AUTOMATIONMAXCOUNT:                autoMaxCount,
				AUTOMATIONMININTERVAL:             autoMinInterval,
				DEFAULTGROUPID:                    "default",
				DEFAULTUSERROLE:                   "user",
				ENABLEAPIKEYS:                     true,
				ENABLEAPIKEYSENDPOINTRESTRICTIONS: false,
				ENABLEAUTOMATIONS:                 true,
				ENABLECALENDAR:                    false,
				ENABLECHANNELS:                    true,
				ENABLECOMMUNITYSHARING:            false,
				ENABLEFOLDERS:                     true,
				ENABLEMEMORIES:                    false,
				ENABLEMESSAGERATING:               true,
				ENABLENOTES:                       false,
				ENABLESIGNUP:                      true,
				ENABLEUSERSTATUS:                  false,
				ENABLEUSERWEBHOOKS:                true,
				FOLDERMAXFILECOUNT:                folderMaxFileCount,
				JWTEXPIRESIN:                      "24h",
				WEBUIURL:                          "http://localhost:8080",
				SHOWADMINDETAILS:                  true,
			},
		},
		{
			name: "minimal",
			val: AdminConfig{
				APIKEYSALLOWEDENDPOINTS:           "",
				DEFAULTGROUPID:                    "",
				DEFAULTUSERROLE:                   "",
				ENABLEAPIKEYS:                     false,
				ENABLEAPIKEYSENDPOINTRESTRICTIONS: false,
				ENABLEAUTOMATIONS:                 false,
				ENABLECALENDAR:                    false,
				ENABLECHANNELS:                    false,
				ENABLECOMMUNITYSHARING:            false,
				ENABLEFOLDERS:                     false,
				ENABLEMEMORIES:                    false,
				ENABLEMESSAGERATING:               false,
				ENABLENOTES:                       false,
				ENABLESIGNUP:                      false,
				ENABLEUSERSTATUS:                  false,
				ENABLEUSERWEBHOOKS:                false,
				JWTEXPIRESIN:                      "",
				SHOWADMINDETAILS:                  false,
				WEBUIURL:                          "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got AdminConfig
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}

func TestApiKey(t *testing.T) {
	t.Parallel()

	key := "sk-abc123"

	tests := []struct {
		name string
		val  ApiKey
	}{
		{
			name: "key_set",
			val: ApiKey{
				ApiKey: &key,
			},
		},
		{
			name: "key_nil",
			val:  ApiKey{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.val)
			if err != nil {
				t.Fatal("marshal:", err)
			}
			var got ApiKey
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal("unmarshal:", err)
			}
			if !reflect.DeepEqual(tt.val, got) {
				t.Errorf("round-trip mismatch:\n  want %+v\n  got  %+v", tt.val, got)
			}
		})
	}
}
