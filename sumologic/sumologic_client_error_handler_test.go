package sumologic

import (
	"errors"
	"net/http"
	"net/url"
	"testing"
)

func TestErrorHandler_NilResponse(t *testing.T) {
	someErr := errors.New("dial tcp: connection refused")
	resp, err := ErrorHandler(nil, someErr, 3)
	if resp != nil || err != someErr {
		t.Fatalf("got (%v, %v), want (nil, %v)", resp, err, someErr)
	}
}

func TestErrorHandler_NonNilResponse(t *testing.T) {
	u, _ := url.Parse("https://api.sumologic.com/api/v1/x")
	in := &http.Response{Status: "503 Service Unavailable", Request: &http.Request{URL: u}}
	someErr := errors.New("giving up")
	resp, err := ErrorHandler(in, someErr, 3)
	if resp != in || err != someErr {
		t.Fatalf("got (%v, %v), want (%v, %v)", resp, err, in, someErr)
	}
}
