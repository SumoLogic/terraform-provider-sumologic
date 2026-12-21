package sumologic

import (
	"errors"
	"net/http"
	"testing"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var errDeclined = errors.New("declined")

type recordingHTTPClient struct {
	requests []*http.Request
}

func (c *recordingHTTPClient) Do(req *http.Request) (*http.Response, error) {
	c.requests = append(c.requests, req)
	return nil, errDeclined
}

func TestNewClient_DefaultHTTPClientIsRetrying(t *testing.T) {
	client, err := NewClient("id", "key", "", "us2", "", false)
	if err != nil {
		t.Fatal(err)
	}
	std, ok := client.httpClient.(*http.Client)
	if !ok {
		t.Fatalf("httpClient is %T, want *http.Client", client.httpClient)
	}
	rt, ok := std.Transport.(*retryablehttp.RoundTripper)
	if !ok {
		t.Fatalf("transport is %T, want *retryablehttp.RoundTripper", std.Transport)
	}
	if rt.Client.RetryMax != 10 || rt.Client.Logger != nil || rt.Client.ErrorHandler == nil {
		t.Fatalf("unexpected retry client config: RetryMax=%d Logger=%v ErrorHandler set=%t",
			rt.Client.RetryMax, rt.Client.Logger, rt.Client.ErrorHandler != nil)
	}
}

func TestNewClient_InjectedHTTPClientReceivesRequestWithoutRetry(t *testing.T) {
	rec := &recordingHTTPClient{}
	client, err := NewClient("id", "key", "", "us2", "", false, WithClientHTTPClient(rec))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get("v1/collectors/1"); !errors.Is(err, errDeclined) {
		t.Fatalf("err = %v, want %v", err, errDeclined)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("got %d requests, want 1 (no retries)", len(rec.requests))
	}
	if got := rec.requests[0].URL.String(); got != "https://api.us2.sumologic.com/api/v1/collectors/1" {
		t.Fatalf("request URL = %s", got)
	}
}

func TestProvider_InjectedHTTPClientReceivesRegionLookup(t *testing.T) {
	t.Setenv("SUMOLOGIC_AUTHJWT", "")
	t.Setenv("SUMOLOGIC_ENVIRONMENT", "")
	t.Setenv("SUMOLOGIC_BASE_URL", "")
	rec := &recordingHTTPClient{}
	p := ProviderWithOptions(WithHTTPClient(rec))
	d := schema.TestResourceDataRaw(t, p.Schema, map[string]interface{}{
		"access_id":  "id",
		"access_key": "key",
	})
	meta, err := p.ConfigureFunc(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.requests) != 1 || rec.requests[0].Method != http.MethodHead ||
		rec.requests[0].URL.String() != "https://api.sumologic.com/api/v1/collectors" {
		t.Fatalf("unexpected region lookup requests: %v", rec.requests)
	}
	if got := meta.(*Client).httpClient; got != rec {
		t.Fatalf("configured client httpClient = %T, want injected client", got)
	}
}
