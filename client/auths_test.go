package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestSignIn(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/signin" {
			t.Errorf("path = %s, want /api/v1/auths/signin", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "user@example.com", Id: "u1", Name: "User", Role: "user",
			Token: "tok-123", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.SignIn(context.Background(), "user@example.com", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "" {
		t.Errorf("Authorization = %q, want empty", gotAuth)
	}
	if !strings.Contains(string(gotBody), `"email":"user@example.com"`) {
		t.Errorf("body = %q, want email field", string(gotBody))
	}
	if result.Id != "u1" {
		t.Errorf("Id = %q, want u1", result.Id)
	}
	if result.Token != "tok-123" {
		t.Errorf("Token = %q, want tok-123", result.Token)
	}
}

func TestSignUp(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/signup" {
			t.Errorf("path = %s, want /api/v1/auths/signup", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "new@example.com", Id: "u2", Name: "NewUser", Role: "user",
			Token: "tok-456", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.SignUp(context.Background(), "NewUser", "new@example.com", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "" {
		t.Errorf("Authorization = %q, want empty", gotAuth)
	}
	if !strings.Contains(string(gotBody), `"name":"NewUser"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if result.Id != "u2" {
		t.Errorf("Id = %q, want u2", result.Id)
	}
}

func TestSignOut(t *testing.T) {
	t.Parallel()

	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/signout" {
			t.Errorf("path = %s, want /api/v1/auths/signout", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	if err := c.SignOut(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "" {
		t.Errorf("Authorization = %q, want empty", gotAuth)
	}
}

func TestGetSessionUser(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/" {
			t.Errorf("path = %s, want /api/v1/auths/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "me@example.com", Id: "u-me", Name: "Me", Role: "admin",
			Token: "tok-me", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetSessionUser(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Id != "u-me" {
		t.Errorf("Id = %q, want u-me", result.Id)
	}
	if result.Role != "admin" {
		t.Errorf("Role = %q, want admin", result.Role)
	}
}

func TestUpdateProfile(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/update/profile" {
			t.Errorf("path = %s, want /api/v1/auths/update/profile", r.URL.Path)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.UserProfileImageResponse{
			Email: "me@example.com", Id: "u-me", Name: "UpdatedName", Role: "user",
			ProfileImageUrl: "https://example.com/avatar.png",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.UpdateProfile(context.Background(), &UpdateProfileForm{
		Name:            "UpdatedName",
		ProfileImageUrl: "https://example.com/avatar.png",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"name":"UpdatedName"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"profile_image_url":"https://example.com/avatar.png"`) {
		t.Errorf("body = %q, want profile_image_url field", string(gotBody))
	}
	if result.Name != "UpdatedName" {
		t.Errorf("Name = %q, want UpdatedName", result.Name)
	}
}

func TestUpdateTimezone(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "", Id: "u", Name: "", Role: "user",
			Token: "", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.UpdateTimezone(context.Background(), "UTC")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"timezone":"UTC"`) {
		t.Errorf("body = %q, want timezone field", string(gotBody))
	}
}

func TestUpdatePassword(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	ok, err := c.UpdatePassword(context.Background(), "old", "new")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("result = false, want true")
	}
	if !strings.Contains(string(gotBody), `"password":"old"`) {
		t.Errorf("body = %q, want password field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"new_password":"new"`) {
		t.Errorf("body = %q, want new_password field", string(gotBody))
	}
}

func TestGetAdminDetails(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/admin/details" {
			t.Errorf("path = %s, want /api/v1/auths/admin/details", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"version":"1.0"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAdminDetails(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["version"] != "1.0" {
		t.Errorf("version = %v, want 1.0", result["version"])
	}
}

func TestGetAdminConfig(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/admin/config" {
			t.Errorf("path = %s, want /api/v1/auths/admin/config", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.AdminConfig{
			APIKEYSALLOWEDENDPOINTS:           "",
			DEFAULTGROUPID:                    "g1",
			DEFAULTUSERROLE:                   "user",
			ENABLEAPIKEYS:                     true,
			ENABLEAPIKEYSENDPOINTRESTRICTIONS: false,
			ENABLEAUTOMATIONS:                 true,
			ENABLECALENDAR:                    true,
			ENABLECHANNELS:                    true,
			ENABLECOMMUNITYSHARING:            true,
			ENABLEFOLDERS:                     true,
			ENABLEMEMORIES:                    true,
			ENABLEMESSAGERATING:               true,
			ENABLENOTES:                       true,
			ENABLESIGNUP:                      true,
			ENABLEUSERSTATUS:                  true,
			ENABLEUSERWEBHOOKS:                true,
			JWTEXPIRESIN:                      "24h",
			SHOWADMINDETAILS:                  true,
			WEBUIURL:                          "http://localhost:8080",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAdminConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DEFAULTGROUPID != "g1" {
		t.Errorf("DEFAULT_GROUP_ID = %q, want g1", result.DEFAULTGROUPID)
	}
}

func TestUpdateAdminConfig(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.AdminConfig{
			APIKEYSALLOWEDENDPOINTS: "", DEFAULTGROUPID: "g2", DEFAULTUSERROLE: "user",
			ENABLEAPIKEYS: true, ENABLEAPIKEYSENDPOINTRESTRICTIONS: false,
			ENABLEAUTOMATIONS: true, ENABLECALENDAR: true, ENABLECHANNELS: true,
			ENABLECOMMUNITYSHARING: true, ENABLEFOLDERS: true, ENABLEMEMORIES: true,
			ENABLEMESSAGERATING: true, ENABLENOTES: true, ENABLESIGNUP: true,
			ENABLEUSERSTATUS: true, ENABLEUSERWEBHOOKS: true,
			JWTEXPIRESIN: "48h", SHOWADMINDETAILS: true, WEBUIURL: "http://localhost:8080",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	cfg := &gen.AdminConfig{
		APIKEYSALLOWEDENDPOINTS: "", DEFAULTGROUPID: "g2", DEFAULTUSERROLE: "user",
		ENABLEAPIKEYS: true, ENABLEAPIKEYSENDPOINTRESTRICTIONS: false,
		ENABLEAUTOMATIONS: true, ENABLECALENDAR: true, ENABLECHANNELS: true,
		ENABLECOMMUNITYSHARING: true, ENABLEFOLDERS: true, ENABLEMEMORIES: true,
		ENABLEMESSAGERATING: true, ENABLENOTES: true, ENABLESIGNUP: true,
		ENABLEUSERSTATUS: true, ENABLEUSERWEBHOOKS: true,
		JWTEXPIRESIN: "48h", SHOWADMINDETAILS: true, WEBUIURL: "http://localhost:8080",
	}
	result, err := c.UpdateAdminConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"JWT_EXPIRES_IN"`) {
		t.Errorf("body = %q, want JWT_EXPIRES_IN field", string(gotBody))
	}
	if result.JWTEXPIRESIN != "48h" {
		t.Errorf("JWT_EXPIRES_IN = %q, want 48h", result.JWTEXPIRESIN)
	}
}

func TestGetAPIKey(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/api_key" {
			t.Errorf("path = %s, want /api/v1/auths/api_key", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.ApiKey{ApiKey: strPtr("sk-test")})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAPIKey(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ApiKey == nil || *result.ApiKey != "sk-test" {
		t.Errorf("ApiKey = %v, want sk-test", result.ApiKey)
	}
}

func TestGenerateAPIKey(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/api_key" {
			t.Errorf("path = %s, want /api/v1/auths/api_key", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.ApiKey{ApiKey: strPtr("sk-new")})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateAPIKey(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ApiKey == nil || *result.ApiKey != "sk-new" {
		t.Errorf("ApiKey = %v, want sk-new", result.ApiKey)
	}
}

func TestDeleteAPIKey(t *testing.T) {
	t.Parallel()

	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/api_key" {
			t.Errorf("path = %s, want /api/v1/auths/api_key", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	if err := c.DeleteAPIKey(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotAuth, "Bearer test-key") {
		t.Errorf("Authorization = %q, want Bearer test-key", gotAuth)
	}
}

func TestLDAPAuth(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/ldap" {
			t.Errorf("path = %s, want /api/v1/auths/ldap", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "ldap@example.com", Id: "u-ldap", Name: "LDAP User", Role: "user",
			Token: "tok-ldap", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.LdapForm{User: "ldapuser", Password: "ldappass"}
	result, err := c.LDAPAuth(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "" {
		t.Errorf("Authorization = %q, want empty", gotAuth)
	}
	if !strings.Contains(string(gotBody), `"user":"ldapuser"`) {
		t.Errorf("body = %q, want user field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"password":"ldappass"`) {
		t.Errorf("body = %q, want password field", string(gotBody))
	}
	if result.Id != "u-ldap" {
		t.Errorf("Id = %q, want u-ldap", result.Id)
	}
}

func TestAddUser(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SigninResponse{
			Email: "added@example.com", Id: "u-add", Name: "Added", Role: "user",
			Token: "tok-add", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.AddUserForm{Email: "added@example.com", Name: "Added", Password: "pw"}
	result, err := c.AddUser(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"email":"added@example.com"`) {
		t.Errorf("body = %q, want email field", string(gotBody))
	}
	if result.Id != "u-add" {
		t.Errorf("Id = %q, want u-add", result.Id)
	}
}

func TestDeleteOAuthSession(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	if err := c.DeleteOAuthSession(context.Background(), "google"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/auths/oauth/sessions/google" {
		t.Errorf("path = %q, want /api/v1/auths/oauth/sessions/google", gotPath)
	}
}

func TestGetLDAPConfig(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/admin/config/ldap" {
			t.Errorf("path = %s, want /api/v1/auths/admin/config/ldap", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ENABLE_LDAP":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	cfg, err := c.GetLDAPConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg["ENABLE_LDAP"] != true {
		t.Errorf("ENABLE_LDAP = %v, want true", cfg["ENABLE_LDAP"])
	}
}

func TestUpdateLDAPConfig(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.LdapConfigForm{EnableLdap: boolPtr(true)}
	if err := c.UpdateLDAPConfig(context.Background(), form); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"enable_ldap":true`) {
		t.Errorf("body = %q, want enable_ldap field", string(gotBody))
	}
}

func TestGetLDAPServerConfig(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/auths/admin/config/ldap/server" {
			t.Errorf("path = %s, want /api/v1/auths/admin/config/ldap/server", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.LdapServerConfig{
			AppDn: "cn=app", AppDnPassword: "secret", Host: "ldap.example.com",
			Label: "main", SearchBase: "dc=example,dc=com",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetLDAPServerConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Host != "ldap.example.com" {
		t.Errorf("Host = %q, want ldap.example.com", result.Host)
	}
}

func TestUpdateLDAPServerConfig(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	cfg := &gen.LdapServerConfig{
		AppDn: "cn=app", AppDnPassword: "secret", Host: "ldap.example.com",
		Label: "main", SearchBase: "dc=example,dc=com",
	}
	if err := c.UpdateLDAPServerConfig(context.Background(), cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"host":"ldap.example.com"`) {
		t.Errorf("body = %q, want host field", string(gotBody))
	}
}

func TestTokenExchange(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SessionUserResponse{
			Email: "oauth@example.com", Id: "u-oauth", Name: "OAuthUser", Role: "user",
			Token: "tok-oauth", TokenType: "bearer", ProfileImageUrl: "",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.TokenExchange(context.Background(), "google", "oauth-token-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "google") {
		t.Errorf("path = %q, want google", gotPath)
	}
	if !strings.Contains(string(gotBody), `"token":"oauth-token-123"`) {
		t.Errorf("body = %q, want token field", string(gotBody))
	}
	if result.Id != "u-oauth" {
		t.Errorf("Id = %q, want u-oauth", result.Id)
	}
}

func TestAuthsHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetSessionUser(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusUnauthorized)
	}
	if !strings.Contains(string(he.Body), "unauthorized") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
