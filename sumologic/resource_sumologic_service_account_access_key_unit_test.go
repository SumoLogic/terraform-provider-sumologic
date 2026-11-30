package sumologic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// These tests run the access key resource against a stateful fake of the service account access key API. The response
// bodies and error codes are the ones the real API returned. The acceptance tests call the real API.

type fakeAccessKeyApi struct {
	mu              sync.Mutex
	keys            map[string]map[string]interface{}
	calls           []string
	next            int
	secrets         int
	rotationEnabled bool
	failPut         int
	failDelete      int
}

func newFakeAccessKeyApi() *fakeAccessKeyApi {
	return &fakeAccessKeyApi{keys: map[string]map[string]interface{}{}, rotationEnabled: true}
}

func (f *fakeAccessKeyApi) callLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.calls...)
}

func (f *fakeAccessKeyApi) writes() []string {
	out := []string{}
	for _, call := range f.callLog() {
		if !strings.HasPrefix(call, "GET ") {
			out = append(out, call)
		}
	}
	return out
}

func (f *fakeAccessKeyApi) client(t *testing.T) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(server.Close)
	client, err := NewClient("id", "key", "", "us2", server.URL+"/", false)
	if err != nil {
		t.Fatalf("could not create client: %v", err)
	}
	return client
}

const (
	fakeMissingKeyBody = `{"id":"TXA8W-WFV2A-JPK43","errors":[{"code":"accesskeys:nonexistent_access_id","message":"Access ID does not exist."}]}`
	fakeMissingSABody  = `{"id":"EPCC0-KSTPD-VY19N","errors":[{"code":"serviceaccount:service_account_not_found","message":"Service Account with given ID does not exist."}]}`
	// The body of the rotation switched off answer is illustrative; the tests only check that it is passed through.
	fakeRotationOffBody = `{"id":"ABC","errors":[{"code":"not_implemented_yet","message":"Rotation is not enabled."}]}`
)

func (f *fakeAccessKeyApi) respond(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	switch b := body.(type) {
	case string:
		w.Write([]byte(b))
	case nil:
	default:
		json.NewEncoder(w).Encode(b)
	}
}

// view returns the stored key, with the secret only when asked, like the real API.
func (f *fakeAccessKeyApi) view(id string, secret string) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range f.keys[id] {
		out[k] = v
	}
	if secret != "" {
		out["key"] = secret
	}
	return out
}

func (f *fakeAccessKeyApi) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())

	raw, _ := io.ReadAll(r.Body)
	var parsed map[string]interface{}
	if len(raw) > 0 {
		json.Unmarshal(raw, &parsed)
	}

	path := r.URL.Path
	if strings.HasPrefix(path, "/v1/accessKeys/") && strings.HasSuffix(path, "/rotate") && r.Method == http.MethodPut {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/accessKeys/"), "/rotate")
		if !f.rotationEnabled {
			f.respond(w, http.StatusNotImplemented, fakeRotationOffBody)
			return
		}
		if _, found := f.keys[id]; !found {
			f.respond(w, http.StatusNotFound, fakeMissingKeyBody)
			return
		}
		f.secrets++
		// Rotating sets the key to enabled, as the real API does.
		f.keys[id]["disabled"] = false
		f.respond(w, http.StatusOK, f.view(id, fmt.Sprintf("SECRET%d", f.secrets)))
		return
	}

	parts := strings.Split(strings.TrimPrefix(path, "/v1/serviceAccounts/"), "/")
	if !strings.HasPrefix(path, "/v1/serviceAccounts/") || len(parts) < 2 || parts[1] != "accessKeys" {
		f.respond(w, http.StatusNotFound, `{}`)
		return
	}
	if parts[0] != "SA1" {
		f.respond(w, http.StatusNotFound, fakeMissingSABody)
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		f.next++
		f.secrets++
		id := fmt.Sprintf("su%d", f.next)
		cors := parsed["corsHeaders"]
		if cors == nil {
			cors = []interface{}{}
		}
		f.keys[id] = map[string]interface{}{
			"id": id, "label": parsed["label"], "serviceAccountId": "SA1", "disabled": false,
			"corsHeaders": cors, "scopes": parsed["scopes"], "effectiveScopes": parsed["scopes"],
			"createdAt": "2026-11-25T19:16:20.138Z", "modifiedAt": "2026-11-25T19:16:20.138Z",
		}
		f.respond(w, http.StatusOK, f.view(id, fmt.Sprintf("SECRET%d", f.secrets)))
		return
	}

	if len(parts) != 3 {
		f.respond(w, http.StatusNotFound, `{}`)
		return
	}
	id := parts[2]
	if _, found := f.keys[id]; !found {
		f.respond(w, http.StatusNotFound, fakeMissingKeyBody)
		return
	}
	switch r.Method {
	case http.MethodGet:
		f.respond(w, http.StatusOK, f.view(id, ""))
	case http.MethodPut:
		if f.failPut != 0 {
			f.respond(w, f.failPut, `{"errors":[{"code":"invalid_request","message":"boom"}]}`)
			return
		}
		// The API requires disabled, and a request without scopes removes them.
		disabled, ok := parsed["disabled"].(bool)
		if !ok {
			f.respond(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_request","message":"disabled is required"}]}`)
			return
		}
		scopes := parsed["scopes"]
		if scopes == nil {
			scopes = []interface{}{}
		}
		cors := parsed["corsHeaders"]
		if cors == nil {
			cors = []interface{}{}
		}
		f.keys[id]["disabled"] = disabled
		f.keys[id]["scopes"] = scopes
		f.keys[id]["effectiveScopes"] = scopes
		f.keys[id]["corsHeaders"] = cors
		f.respond(w, http.StatusOK, f.view(id, ""))
	case http.MethodDelete:
		if f.failDelete != 0 {
			f.respond(w, f.failDelete, `{"errors":[{"code":"invalid_request","message":"boom"}]}`)
			return
		}
		delete(f.keys, id)
		f.respond(w, http.StatusNoContent, nil)
	}
}

func accessKeyConfig(extra map[string]interface{}) map[string]interface{} {
	config := map[string]interface{}{
		"service_account_id": "SA1",
		"label":              "ci",
		"scopes":             []interface{}{"viewCollectors"},
	}
	for k, v := range extra {
		config[k] = v
	}
	return config
}

func createAccessKey(t *testing.T, client *Client, config map[string]interface{}) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceSumologicServiceAccountAccessKey().Schema, config)
	if err := resourceSumologicServiceAccountAccessKeyCreate(d, client); err != nil {
		t.Fatalf("create failed: %v", err)
	}
	return d
}

// plannedAccessKey returns the resource data Terraform would pass to Update: the prior state plus the diff to config.
func plannedAccessKey(t *testing.T, prior *schema.ResourceData, config map[string]interface{}) *schema.ResourceData {
	t.Helper()
	r := resourceSumologicServiceAccountAccessKey()
	state := prior.State()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("could not build resource data: %v", err)
	}
	return d
}

func TestServiceAccountKeyCreateSendsFieldsAndKeepsSecret(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)

	d := createAccessKey(t, client, accessKeyConfig(map[string]interface{}{
		"cors_headers": []interface{}{"https://example.com"},
	}))

	if d.Id() != "SA1/su1" || d.Get("access_id") != "su1" {
		t.Fatalf("unexpected id %q access_id %v", d.Id(), d.Get("access_id"))
	}
	if d.Get("key") != "SECRET1" {
		t.Fatalf("the secret from the create response must be kept in state, got %v", d.Get("key"))
	}
	if got := fake.writes(); len(got) != 1 || got[0] != "POST /v1/serviceAccounts/SA1/accessKeys" {
		t.Fatalf("an enabled key must be created with one POST, got %v", got)
	}
	if d.Get("effective_scopes").(*schema.Set).Len() != 1 || d.Get("created_at") == "" {
		t.Fatalf("computed attributes missing: %v", d.State())
	}
}

func TestServiceAccountKeyCreateDisabledUpdatesAfterCreate(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)

	d := createAccessKey(t, client, accessKeyConfig(map[string]interface{}{"disabled": true}))

	writes := fake.writes()
	if len(writes) != 2 || writes[0] != "POST /v1/serviceAccounts/SA1/accessKeys" || writes[1] != "PUT /v1/serviceAccounts/SA1/accessKeys/su1" {
		t.Fatalf("expected POST then PUT, got %v", writes)
	}
	if d.Get("disabled") != true {
		t.Fatalf("expected disabled in state")
	}
	if d.Get("key") != "SECRET1" {
		t.Fatalf("reading after the update must not overwrite the secret, got %v", d.Get("key"))
	}
}

func TestServiceAccountKeyCreateKeepsIdAndSecretWhenFollowUpFails(t *testing.T) {
	fake := newFakeAccessKeyApi()
	fake.failPut = http.StatusBadRequest
	client := fake.client(t)

	d := schema.TestResourceDataRaw(t, resourceSumologicServiceAccountAccessKey().Schema, accessKeyConfig(map[string]interface{}{"disabled": true}))
	if err := resourceSumologicServiceAccountAccessKeyCreate(d, client); err == nil {
		t.Fatalf("expected the failed update to be returned")
	}

	// The key exists and its secret is shown only once, so both must be in state for the resource to be replaced.
	if d.Id() != "SA1/su1" || d.Get("key") != "SECRET1" {
		t.Fatalf("id and secret must be kept after a partial failure, got id=%q key=%v", d.Id(), d.Get("key"))
	}
}

func TestServiceAccountKeyReadKeepsSecretAndRemovesMissing(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(nil))

	if err := resourceSumologicServiceAccountAccessKeyRead(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if d.Get("key") != "SECRET1" {
		t.Fatalf("read must not overwrite the secret, got %v", d.Get("key"))
	}

	delete(fake.keys, "su1")
	if err := resourceSumologicServiceAccountAccessKeyRead(d, client); err != nil {
		t.Fatalf("read of a deleted key failed: %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("a missing key must be removed from state, id=%q", d.Id())
	}
}

func TestServiceAccountKeyReadRemovesKeyWhenServiceAccountIsGone(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := schema.TestResourceDataRaw(t, resourceSumologicServiceAccountAccessKey().Schema, accessKeyConfig(nil))
	d.SetId("GONE/su1")

	if err := resourceSumologicServiceAccountAccessKeyRead(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("deleting a service account deletes its keys, so the key must leave the state, id=%q", d.Id())
	}
}

func lastPutBody(t *testing.T, fake *fakeAccessKeyApi) map[string]interface{} {
	t.Helper()
	// The fake keeps the stored result, which mirrors what the last PUT sent.
	return fake.keys["su1"]
}

func TestServiceAccountKeyUpdateSendsFullScopesAndDisabled(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(map[string]interface{}{
		"cors_headers": []interface{}{"https://example.com"},
	}))

	planned := plannedAccessKey(t, d, accessKeyConfig(map[string]interface{}{
		"cors_headers": []interface{}{"https://example.com"},
		"scopes":       []interface{}{"viewCollectors", "manageCollectors"},
	}))
	if err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	stored := lastPutBody(t, fake)
	if len(stored["scopes"].([]interface{})) != 2 {
		t.Fatalf("expected both scopes on the server, got %v", stored["scopes"])
	}
	if len(stored["corsHeaders"].([]interface{})) != 1 || stored["disabled"] != false {
		t.Fatalf("cors headers and disabled must be sent unchanged, got %v", stored)
	}
	if planned.Get("key") != "SECRET1" {
		t.Fatalf("an update must keep the secret, got %v", planned.Get("key"))
	}
}

func TestServiceAccountKeyUpdateDisablingKeepsScopes(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(nil))

	planned := plannedAccessKey(t, d, accessKeyConfig(map[string]interface{}{"disabled": true}))
	if err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	stored := lastPutBody(t, fake)
	if stored["disabled"] != true || len(stored["scopes"].([]interface{})) != 1 {
		t.Fatalf("disabling must not wipe the scopes, got %v", stored)
	}
}

func TestServiceAccountKeyRotationTriggerChangeRotatesOnce(t *testing.T) {
	cases := []struct {
		name   string
		before map[string]interface{}
		after  map[string]interface{}
		rotate int
	}{
		{"value to new value", map[string]interface{}{"rotation_trigger": "v1"}, map[string]interface{}{"rotation_trigger": "v2"}, 1},
		{"unset to value", nil, map[string]interface{}{"rotation_trigger": "v1"}, 1},
		{"unchanged", map[string]interface{}{"rotation_trigger": "v1"}, map[string]interface{}{"rotation_trigger": "v1", "label": "ci"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeAccessKeyApi()
			client := fake.client(t)
			d := createAccessKey(t, client, accessKeyConfig(tc.before))

			planned := plannedAccessKey(t, d, accessKeyConfig(tc.after))
			if err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client); err != nil {
				t.Fatalf("update failed: %v", err)
			}

			rotations := 0
			for _, call := range fake.writes() {
				if call == "PUT /v1/accessKeys/su1/rotate" {
					rotations++
				}
			}
			if rotations != tc.rotate {
				t.Fatalf("expected %d rotations, got %d (%v)", tc.rotate, rotations, fake.writes())
			}
			wantKey := "SECRET1"
			if tc.rotate == 1 {
				wantKey = "SECRET2"
			}
			if planned.Get("key") != wantKey || planned.Id() != "SA1/su1" {
				t.Fatalf("expected key %s and the same id, got key=%v id=%q", wantKey, planned.Get("key"), planned.Id())
			}
		})
	}
}

func TestServiceAccountKeyRotationKeepsDisabledKeyDisabled(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(map[string]interface{}{"disabled": true}))

	planned := plannedAccessKey(t, d, accessKeyConfig(map[string]interface{}{"disabled": true, "rotation_trigger": "v2"}))
	if err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	// Rotating enables the key, so the disabled setting has to be sent again after it.
	writes := fake.writes()
	last := writes[len(writes)-1]
	if writes[len(writes)-2] != "PUT /v1/accessKeys/su1/rotate" || last != "PUT /v1/serviceAccounts/SA1/accessKeys/su1" {
		t.Fatalf("expected rotate then PUT, got %v", writes)
	}
	if fake.keys["su1"]["disabled"] != true || planned.Get("disabled") != true {
		t.Fatalf("the key must be disabled again after the rotation")
	}
}

func TestServiceAccountKeyRotationNotEnabledSurfacesTheError(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(nil))
	fake.rotationEnabled = false

	planned := plannedAccessKey(t, d, accessKeyConfig(map[string]interface{}{"rotation_trigger": "v1"}))
	err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client)

	if err == nil || !strings.Contains(err.Error(), "Rotation is not enabled.") {
		t.Fatalf("expected the server message unmodified, got %v", err)
	}
	if planned.Get("key") != "SECRET1" {
		t.Fatalf("the old secret must stay in state when the rotation fails, got %v", planned.Get("key"))
	}
}

func TestServiceAccountKeyFailedRotationKeepsOldTriggerSoItIsRetried(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(map[string]interface{}{"rotation_trigger": "v1"}))
	fake.rotationEnabled = false

	planned := plannedAccessKey(t, d, accessKeyConfig(map[string]interface{}{"rotation_trigger": "v2"}))
	if err := resourceSumologicServiceAccountAccessKeyUpdate(planned, client); err == nil {
		t.Fatalf("expected the rotation error")
	}

	// After a failed update, Terraform saves the state of a partially applied resource. If that state held the new
	// trigger, the next plan would show no change and the rotation would never be tried again.
	saved := planned.State()
	if saved == nil || saved.Attributes["rotation_trigger"] != "v1" {
		t.Fatalf("expected the old trigger v1 in the saved state, got %v", saved)
	}
}

func TestServiceAccountKeyDelete(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(nil))

	if err := resourceSumologicServiceAccountAccessKeyDelete(d, client); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, found := fake.keys["su1"]; found {
		t.Fatalf("the key must be deleted on the server")
	}
	if err := resourceSumologicServiceAccountAccessKeyDelete(d, client); err != nil {
		t.Fatalf("deleting an already deleted key must succeed, got %v", err)
	}

	gone := schema.TestResourceDataRaw(t, resourceSumologicServiceAccountAccessKey().Schema, accessKeyConfig(nil))
	gone.SetId("GONE/su1")
	if err := resourceSumologicServiceAccountAccessKeyDelete(gone, client); err != nil {
		t.Fatalf("deleting a key of a deleted service account must succeed, got %v", err)
	}
}

func TestServiceAccountKeyDeleteReturnsOtherErrors(t *testing.T) {
	fake := newFakeAccessKeyApi()
	client := fake.client(t)
	d := createAccessKey(t, client, accessKeyConfig(nil))
	fake.failDelete = http.StatusBadRequest

	if err := resourceSumologicServiceAccountAccessKeyDelete(d, client); err == nil {
		t.Fatalf("an error that is not a missing key must be returned")
	}
}

func TestServiceAccountKeySchema(t *testing.T) {
	s := resourceSumologicServiceAccountAccessKey().Schema
	for _, name := range []string{"service_account_id", "label"} {
		if !s[name].Required || !s[name].ForceNew {
			t.Errorf("%s must be required and force a new resource", name)
		}
	}
	if !s["scopes"].Required || s["scopes"].MinItems != 1 || s["scopes"].ForceNew {
		t.Errorf("scopes must be required, have at least one item and update in place")
	}
	if !s["cors_headers"].Optional || s["cors_headers"].MaxItems != 20 {
		t.Errorf("cors_headers must be optional with at most 20 items")
	}
	if s["disabled"].Default != false || !s["disabled"].Optional {
		t.Errorf("disabled must be optional and default to false")
	}
	if !s["key"].Computed || !s["key"].Sensitive {
		t.Errorf("key must be computed and sensitive")
	}
	if !s["rotation_trigger"].Optional || s["rotation_trigger"].Computed || s["rotation_trigger"].ForceNew {
		t.Errorf("rotation_trigger must be a plain optional string")
	}
	for _, name := range []string{"access_id", "effective_scopes", "created_at", "modified_at"} {
		if !s[name].Computed {
			t.Errorf("%s must be computed", name)
		}
	}
}

func TestServiceAccountKeyLabelRejectsEmptyAndLongValues(t *testing.T) {
	validate := resourceSumologicServiceAccountAccessKey().Schema["label"].ValidateFunc
	for label, wantErr := range map[string]bool{"ci": false, "": true, strings.Repeat("a", 128): false, strings.Repeat("a", 129): true} {
		if _, errs := validate(label, "label"); (len(errs) > 0) != wantErr {
			t.Errorf("label of length %d: expected error=%v, got %v", len(label), wantErr, errs)
		}
	}
}

func TestServiceAccountKeyImportSplitsTheId(t *testing.T) {
	r := resourceSumologicServiceAccountAccessKey()
	d := r.TestResourceData()
	d.SetId("SA1/su1")

	imported, err := r.Importer.State(d, nil)
	if err != nil || len(imported) != 1 {
		t.Fatalf("import failed: %v", err)
	}
	if imported[0].Get("service_account_id") != "SA1" || imported[0].Get("access_id") != "su1" {
		t.Fatalf("expected both ids set, got %v", imported[0].State())
	}

	for _, bad := range []string{"su1", "/su1", "SA1/", "a/b/c", ""} {
		d := r.TestResourceData()
		d.SetId(bad)
		if _, err := r.Importer.State(d, nil); err == nil {
			t.Errorf("id %q must be rejected", bad)
		}
	}
}
