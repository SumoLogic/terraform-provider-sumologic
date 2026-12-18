package sumologic

import (
	"encoding/json"
)

// Thin helpers shared by the Dojo (AI agent) API wrappers in sumologic_dojo_*.go.
// All Dojo endpoints live under v1/dojo.

const dojoBasePath = "v1/dojo"

// dojoGet GETs urlPath and decodes the JSON response into out.
// It returns found=false (and a nil error) when the API answers 404.
func (s *Client) dojoGet(urlPath string, out interface{}) (found bool, err error) {
	data, err := s.Get(urlPath)
	if err != nil {
		return false, err
	}
	if data == nil {
		return false, nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return false, err
	}
	return true, nil
}

// dojoDecode decodes a response body into out, if both are set, passing err through.
func dojoDecode(data []byte, err error, out interface{}) error {
	if err != nil {
		return err
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func (s *Client) dojoPost(urlPath string, payload, out interface{}) error {
	data, err := s.Post(urlPath, payload)
	return dojoDecode(data, err, out)
}

func (s *Client) dojoPut(urlPath string, payload, out interface{}) error {
	data, err := s.Put(urlPath, payload)
	return dojoDecode(data, err, out)
}

func (s *Client) dojoPatch(urlPath string, payload, out interface{}) error {
	data, err := s.Patch(urlPath, payload)
	return dojoDecode(data, err, out)
}

func (s *Client) dojoDelete(urlPath string, out interface{}) error {
	data, err := s.Delete(urlPath)
	return dojoDecode(data, err, out)
}

func strPtr(s string) *string { return &s }

func boolPtr(b bool) *bool { return &b }
