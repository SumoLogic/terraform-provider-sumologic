package sumologic

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestWaitForLookupJob(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantErr     bool
		wantWarning bool
	}{
		{
			name: "success",
			body: `{"jobId":"job1","status":"Success"}`,
		},
		{
			name:        "partial success does not fail the job but returns a warning",
			body:        `{"jobId":"job1","status":"PartialSuccess","warnings":[{"message":"60 rows were dropped"}]}`,
			wantWarning: true,
		},
		{
			name:    "failed",
			body:    `{"jobId":"job1","status":"Failed","errors":[{"code":"x","message":"boom"}]}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &http.Response{
				Status:     http.StatusText(200),
				StatusCode: 200,
				Body:       io.NopCloser(bytes.NewReader([]byte(tt.body))),
			}
			client := newTestClient(response)

			warning, err := waitForLookupJob("job1", 5*time.Second, client)
			if (err != nil) != tt.wantErr {
				t.Errorf("waitForLookupJob() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if (warning != "") != tt.wantWarning {
				t.Errorf("waitForLookupJob() warning = %q, wantWarning = %v", warning, tt.wantWarning)
			}
		})
	}
}

func TestHashLookupContent(t *testing.T) {
	if got := hashLookupContent(""); got != "" {
		t.Errorf("hashLookupContent(\"\") = %q, want empty string", got)
	}

	a := hashLookupContent("host,team\na,b\n")
	b := hashLookupContent("host,team\na,b\n")
	if a != b {
		t.Errorf("hashLookupContent is not stable: %q != %q", a, b)
	}
	if len(a) != 64 {
		t.Errorf("hashLookupContent returned %d hex chars, want 64 (sha256)", len(a))
	}

	c := hashLookupContent("host,team\nc,d\n")
	if a == c {
		t.Errorf("hashLookupContent returned the same hash for different content: %q", a)
	}
}

func TestValidateLookupContent(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		wantErrors   bool
		wantWarnings bool
	}{
		{name: "empty is fine", content: ""},
		{name: "small csv is fine", content: "host,team\na,b\n"},
		{
			name:         "over warn threshold warns",
			content:      strings.Repeat("a", warnContentBytes+1),
			wantWarnings: true,
		},
		{
			name:       "over max threshold errors",
			content:    strings.Repeat("a", maxContentBytes+1),
			wantErrors: true,
		},
		{
			name:         "crlf warns",
			content:      "host,team\r\na,b\r\n",
			wantWarnings: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings, errs := validateLookupContent(tt.content, "content")
			if (len(errs) > 0) != tt.wantErrors {
				t.Errorf("errors = %v, wantErrors = %v", errs, tt.wantErrors)
			}
			if (len(warnings) > 0) != tt.wantWarnings {
				t.Errorf("warnings = %v, wantWarnings = %v", warnings, tt.wantWarnings)
			}
		})
	}
}

func TestValidateLookupCSV(t *testing.T) {
	fields := []LookupTableField{
		{FieldName: "host", FieldType: "string"},
		{FieldName: "team", FieldType: "string"},
	}
	primaryKeys := []string{"host"}

	tests := []struct {
		name        string
		content     string
		fields      []LookupTableField
		primaryKeys []string
		wantErr     bool
	}{
		{
			name:    "happy path",
			content: "host,team\nweb-1,team-a\n",
			fields:  fields, primaryKeys: primaryKeys,
		},
		{
			name:    "header case differs from fields",
			content: "Host,TEAM\nweb-1,team-a\n",
			fields:  fields, primaryKeys: primaryKeys,
		},
		{
			name:    "header-only is valid",
			content: "host,team\n",
			fields:  fields, primaryKeys: primaryKeys,
		},
		{
			name:    "missing column",
			content: "host\nweb-1\n",
			fields:  fields, primaryKeys: primaryKeys,
			wantErr: true,
		},
		{
			name:    "unknown extra column",
			content: "host,team,extra\nweb-1,team-a,x\n",
			fields:  fields, primaryKeys: primaryKeys,
			wantErr: true,
		},
		{
			name:    "primary key absent from header",
			content: "host,team\nweb-1,team-a\n",
			fields:  fields, primaryKeys: []string{"missing"},
			wantErr: true,
		},
		{
			name:    "ragged row",
			content: "host,team\nweb-1,team-a,extra-value\n",
			fields:  fields, primaryKeys: primaryKeys,
			wantErr: true,
		},
		{
			name:    "unbalanced quote",
			content: "host,team\n\"web-1,team-a\n",
			fields:  fields, primaryKeys: primaryKeys,
			wantErr: true,
		},
		{
			name:    "empty header name",
			content: ",team\nweb-1,team-a\n",
			fields:  fields, primaryKeys: primaryKeys,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLookupCSV(tt.content, tt.fields, tt.primaryKeys)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateLookupCSV() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

// TestLookupTableCustomizeDiff exercises lookupTableCustomizeDiff itself
// (rather than validateLookupCSV directly), through the same *schema.Resource
// entry point Terraform uses at plan time - covering the NewValueKnown gating
// and the ResourceDiff-to-Go-slice reconstruction that TestValidateLookupCSV,
// operating on hand-built slices, doesn't touch.
func TestLookupTableCustomizeDiff(t *testing.T) {
	fields := []interface{}{
		map[string]interface{}{"field_name": "host", "field_type": "string"},
		map[string]interface{}{"field_name": "team", "field_type": "string"},
	}

	tests := []struct {
		name         string
		raw          map[string]interface{}
		computedKeys []string
		wantErr      bool
	}{
		{
			name: "valid content matching fields",
			raw: map[string]interface{}{
				"content":      "host,team\nweb-1,team-a\n",
				"fields":       fields,
				"primary_keys": []interface{}{"host"},
			},
		},
		{
			name: "content header does not match fields",
			raw: map[string]interface{}{
				"content":      "host,other\nweb-1,x\n",
				"fields":       fields,
				"primary_keys": []interface{}{"host"},
			},
			wantErr: true,
		},
		{
			name: "empty content skips validation",
			raw: map[string]interface{}{
				"content": "",
				"fields":  fields,
			},
		},
		{
			name: "empty fields list skips validation even with mismatched content",
			raw: map[string]interface{}{
				"content": "anything,goes\nhere,too\n",
				"fields":  []interface{}{},
			},
		},
		{
			name: "unknown content at plan time skips validation",
			raw: map[string]interface{}{
				"content": "",
				"fields":  fields,
			},
			computedKeys: []string{"content"},
		},
		{
			name: "unknown fields at plan time skips validation",
			raw: map[string]interface{}{
				"content": "host,other\nweb-1,x\n",
				"fields":  fields,
			},
			computedKeys: []string{"fields"},
		},
	}

	resource := resourceSumologicLookupTable()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := terraform.NewResourceConfigRaw(tt.raw)
			config.ComputedKeys = tt.computedKeys

			_, err := resource.Diff(context.Background(), nil, config, nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("Diff() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

// The PUT /v1/lookupTables/{id} API only accepts ttl, description and
// sizeLimitAction, so any change to a column must replace the table. A
// list-level ForceNew only covers the list length, so renaming or retyping an
// existing column has to be forced on the nested attributes.
func TestLookupTableFieldChangeRequiresReplacement(t *testing.T) {
	prior := &terraform.InstanceState{
		ID: "0000000001C41EE4",
		Attributes: map[string]string{
			"id":                  "0000000001C41EE4",
			"name":                "t",
			"description":         "d",
			"ttl":                 "0",
			"size_limit_action":   "StopIncomingMessages",
			"fields.#":            "1",
			"fields.0.field_name": "old_name",
			"fields.0.field_type": "string",
		},
	}

	tests := []struct {
		name            string
		fieldName       string
		fieldType       string
		ttl             int
		wantRequiresNew bool
	}{
		{name: "column rename", fieldName: "new_name", fieldType: "string", wantRequiresNew: true},
		{name: "column type change", fieldName: "old_name", fieldType: "long", wantRequiresNew: true},
		{name: "ttl only change updates in place", fieldName: "old_name", fieldType: "string", ttl: 60},
	}

	resource := resourceSumologicLookupTable()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"name":        "t",
				"description": "d",
				"ttl":         tt.ttl,
				"fields": []interface{}{
					map[string]interface{}{"field_name": tt.fieldName, "field_type": tt.fieldType},
				},
			})

			diff, err := resource.Diff(context.Background(), prior, config, nil)
			if err != nil {
				t.Fatalf("Diff() error = %v", err)
			}
			if diff == nil {
				t.Fatal("expected a diff, got none")
			}
			if diff.RequiresNew() != tt.wantRequiresNew {
				t.Errorf("RequiresNew() = %v, want %v", diff.RequiresNew(), tt.wantRequiresNew)
			}
		})
	}
}

// Mirrors the table from the report: several columns, one renamed in place
// while the rest are unchanged.
func TestLookupTableRenameOneOfManyFieldsRequiresReplacement(t *testing.T) {
	prior := &terraform.InstanceState{
		ID: "0000000001C41EE4",
		Attributes: map[string]string{
			"id":                  "0000000001C41EE4",
			"name":                "t",
			"description":         "d",
			"ttl":                 "0",
			"size_limit_action":   "StopIncomingMessages",
			"primary_keys.#":      "1",
			"primary_keys.0":      "project_id",
			"fields.#":            "4",
			"fields.0.field_name": "project_id",
			"fields.0.field_type": "string",
			"fields.1.field_name": "name",
			"fields.1.field_type": "string",
			"fields.2.field_name": "env",
			"fields.2.field_type": "string",
			"fields.3.field_name": "team",
			"fields.3.field_type": "string",
		},
	}

	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"name":         "t",
		"description":  "d",
		"primary_keys": []interface{}{"project_id"},
		"fields": []interface{}{
			map[string]interface{}{"field_name": "project_id", "field_type": "string"},
			map[string]interface{}{"field_name": "project_name", "field_type": "string"},
			map[string]interface{}{"field_name": "env", "field_type": "string"},
			map[string]interface{}{"field_name": "team", "field_type": "string"},
		},
	})

	diff, err := resourceSumologicLookupTable().Diff(context.Background(), prior, config, nil)
	if err != nil {
		t.Fatalf("Diff() error = %v", err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Errorf("renaming one of four fields must require replacement, got %v", diff)
	}
}
