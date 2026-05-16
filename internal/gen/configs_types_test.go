package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSetBannersForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form SetBannersForm
	}{
		{
			name: "multiple banners",
			form: SetBannersForm{
				Banners: []BannerModel{
					{
						Content:     "System maintenance tonight",
						Dismissible: true,
						Id:          "banner-1",
						Timestamp:   1700000000,
						Title:       strPtr("Maintenance"),
						Type:        "info",
					},
					{
						Content:     "New features available",
						Dismissible: false,
						Id:          "banner-2",
						Timestamp:   1700000001,
						Title:       nil,
						Type:        "success",
					},
				},
			},
		},
		{
			name: "empty banners",
			form: SetBannersForm{
				Banners: []BannerModel{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got SetBannersForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestCodeInterpreterConfigForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form CodeInterpreterConfigForm
	}{
		{
			name: "all fields",
			form: CodeInterpreterConfigForm{
				CODEEXECUTIONENGINE:                "jupyter",
				CODEEXECUTIONJUPYTERAUTH:           strPtr("password"),
				CODEEXECUTIONJUPYTERAUTHPASSWORD:   strPtr("secret"),
				CODEEXECUTIONJUPYTERAUTHTOKEN:      strPtr("token123"),
				CODEEXECUTIONJUPYTERTIMEOUT:        int64Ptr(300),
				CODEEXECUTIONJUPYTERURL:            strPtr("http://jupyter:8888"),
				CODEINTERPRETERENGINE:              "python",
				CODEINTERPRETERJUPYTERAUTH:         strPtr("password"),
				CODEINTERPRETERJUPYTERAUTHPASSWORD: strPtr("secret2"),
				CODEINTERPRETERJUPYTERAUTHTOKEN:    strPtr("token456"),
				CODEINTERPRETERJUPYTERTIMEOUT:      int64Ptr(600),
				CODEINTERPRETERJUPYTERURL:          strPtr("http://interpreter:8888"),
				CODEINTERPRETERPROMPTTEMPLATE:      strPtr("template"),
				ENABLECODEEXECUTION:                true,
				ENABLECODEINTERPRETER:              true,
			},
		},
		{
			name: "minimal",
			form: CodeInterpreterConfigForm{
				CODEEXECUTIONENGINE:   "none",
				CODEINTERPRETERENGINE: "none",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got CodeInterpreterConfigForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func TestConnectionsConfigForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		form ConnectionsConfigForm
	}{
		{
			name: "all true",
			form: ConnectionsConfigForm{
				ENABLEBASEMODELSCACHE:   true,
				ENABLEDIRECTCONNECTIONS: true,
			},
		},
		{
			name: "all false",
			form: ConnectionsConfigForm{
				ENABLEBASEMODELSCACHE:   false,
				ENABLEDIRECTCONNECTIONS: false,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.form)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			var got ConnectionsConfigForm
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if !reflect.DeepEqual(tc.form, got) {
				t.Errorf("round-trip mismatch\nwant %+v\ngot  %+v", tc.form, got)
			}
		})
	}
}

func int64Ptr(n int64) *int64 { return &n }
