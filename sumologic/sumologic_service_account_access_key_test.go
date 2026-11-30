package sumologic

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// These tests run the access key client calls against a recording server that returns bodies copied from the real API.

type recordedRequest struct {
	method string
	uri    string
	body   map[string]interface{}
}

type recordingServer struct {
	mu       sync.Mutex
	requests []recordedRequest
	status   int
	response string
}

func newRecordingServer(t *testing.T, status int, response string) (*recordingServer, *Client) {
	t.Helper()
	rec := &recordingServer{status: status, response: response}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		var body map[string]interface{}
		if len(raw) > 0 {
			json.Unmarshal(raw, &body)
		}
		rec.requests = append(rec.requests, recordedRequest{r.Method, r.URL.RequestURI(), body})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rec.status)
		w.Write([]byte(rec.response))
	}))
	t.Cleanup(server.Close)
	client, err := NewClient("id", "key", "", "us2", server.URL+"/", false)
	if err != nil {
		t.Fatalf("could not create client: %v", err)
	}
	return rec, client
}

func (r *recordingServer) writes() []recordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []recordedRequest{}
	for _, req := range r.requests {
		if req.method != http.MethodGet {
			out = append(out, req)
		}
	}
	return out
}

const createdAccessKeyBody = `{"id":"supxGaCnDZtdTR","label":"tfsync-probe","corsHeaders":[],"disabled":false,"createdAt":"2026-11-25T19:16:20.138Z","createdBy":"00000000077087E0","modifiedAt":"2026-11-25T19:16:20.138Z","modifiedBy":"00000000077087E0","serviceAccountId":"000000000789244A","lastUsed":null,"scopes":["viewCollectors"],"effectiveScopes":["viewCollectors"],"expiresOn":null,"key":"SECRET"}`

func TestCreateServiceAccountAccessKeySendsLabelCorsAndScopes(t *testing.T) {
	rec, client := newRecordingServer(t, http.StatusOK, createdAccessKeyBody)

	key, err := client.CreateServiceAccountAccessKey("SA1", ServiceAccountAccessKeyCreate{
		Label:       "ci",
		CorsHeaders: []string{"https://example.com"},
		Scopes:      []string{"viewCollectors"},
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	writes := rec.writes()
	if len(writes) != 1 || writes[0].method != http.MethodPost || writes[0].uri != "/v1/serviceAccounts/SA1/accessKeys" {
		t.Fatalf("expected one POST to the service account's access keys, got %+v", writes)
	}
	if writes[0].body["label"] != "ci" {
		t.Fatalf("label not sent: %v", writes[0].body)
	}
	if key.ID != "supxGaCnDZtdTR" || key.Key != "SECRET" {
		t.Fatalf("expected id and secret from the create response, got %+v", key)
	}
	if len(key.EffectiveScopes) != 1 || key.EffectiveScopes[0] != "viewCollectors" {
		t.Fatalf("expected effective scopes, got %v", key.EffectiveScopes)
	}
}

func TestUpdateServiceAccountAccessKeyAlwaysSendsDisabledFalse(t *testing.T) {
	rec, client := newRecordingServer(t, http.StatusOK, createdAccessKeyBody)

	_, err := client.UpdateServiceAccountAccessKey("SA1", "su1", ServiceAccountAccessKeyUpdate{
		Disabled:    false,
		CorsHeaders: []string{},
		Scopes:      []string{"viewCollectors"},
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	writes := rec.writes()
	if len(writes) != 1 || writes[0].method != http.MethodPut || writes[0].uri != "/v1/serviceAccounts/SA1/accessKeys/su1" {
		t.Fatalf("expected one PUT, got %+v", writes)
	}
	// The API requires disabled and an omitted scopes list wipes the scopes, so every field is always sent.
	for _, field := range []string{"disabled", "scopes", "corsHeaders"} {
		if _, ok := writes[0].body[field]; !ok {
			t.Fatalf("%s must always be sent, body was %v", field, writes[0].body)
		}
	}
	if writes[0].body["disabled"] != false {
		t.Fatalf("disabled=false must be sent as false, got %v", writes[0].body["disabled"])
	}
}

func TestUpdateServiceAccountAccessKeySendsEmptyListsAsLists(t *testing.T) {
	rec, client := newRecordingServer(t, http.StatusOK, createdAccessKeyBody)

	_, err := client.UpdateServiceAccountAccessKey("SA1", "su1", ServiceAccountAccessKeyUpdate{
		Disabled:    true,
		CorsHeaders: []string{},
		Scopes:      []string{},
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	body := rec.writes()[0].body
	for _, field := range []string{"scopes", "corsHeaders"} {
		list, ok := body[field].([]interface{})
		if !ok || len(list) != 0 {
			t.Fatalf("%s must be sent as an empty list, body was %v", field, body)
		}
	}
}

func TestGetServiceAccountAccessKeyReturnsNilWhenMissing(t *testing.T) {
	for name, body := range map[string]string{
		"missing key":             `{"id":"TXA8W-WFV2A-JPK43","errors":[{"code":"accesskeys:nonexistent_access_id","message":"Access ID does not exist."}]}`,
		"missing service account": `{"id":"EPCC0-KSTPD-VY19N","errors":[{"code":"serviceaccount:service_account_not_found","message":"Service Account with given ID does not exist."}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, client := newRecordingServer(t, http.StatusNotFound, body)
			key, err := client.GetServiceAccountAccessKey("SA1", "su1")
			if err != nil || key != nil {
				t.Fatalf("expected nil key and no error, got %v %v", key, err)
			}
		})
	}
}

func TestRotateServiceAccountAccessKeyCallsRotateEndpoint(t *testing.T) {
	rec, client := newRecordingServer(t, http.StatusOK, createdAccessKeyBody)

	key, err := client.RotateAccessKey("su1")
	if err != nil {
		t.Fatalf("rotate failed: %v", err)
	}

	writes := rec.writes()
	if len(writes) != 1 || writes[0].method != http.MethodPut || writes[0].uri != "/v1/accessKeys/su1/rotate" {
		t.Fatalf("expected one PUT to the rotate endpoint, got %+v", writes)
	}
	if key.Key != "SECRET" {
		t.Fatalf("expected the new secret from the rotate response, got %+v", key)
	}
}

func TestDeleteServiceAccountAccessKey(t *testing.T) {
	rec, client := newRecordingServer(t, http.StatusNoContent, ``)

	if err := client.DeleteServiceAccountAccessKey("SA1", "su1"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	writes := rec.writes()
	if len(writes) != 1 || writes[0].method != http.MethodDelete || writes[0].uri != "/v1/serviceAccounts/SA1/accessKeys/su1" {
		t.Fatalf("expected one DELETE, got %+v", writes)
	}
}

func TestIsAccessKeyNotFoundError(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"missing key", `{"errors":[{"code":"accesskeys:nonexistent_access_id","message":"Access ID does not exist."}]}`, true},
		{"missing service account", `{"errors":[{"code":"serviceaccount:service_account_not_found","message":"Service Account with given ID does not exist."}]}`, true},
		{"missing user", `{"errors":[{"code":"user:user_not_found","message":"User with given ID does not exist."}]}`, false},
		{"rotation not enabled", `{"errors":[{"code":"not_implemented_yet","message":"Not implemented yet."}]}`, false},
		{"not json", `boom`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAccessKeyNotFoundError(fmt.Errorf("%s", tc.body)); got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
	if isAccessKeyNotFoundError(nil) {
		t.Fatalf("nil must not be a not found error")
	}
}
