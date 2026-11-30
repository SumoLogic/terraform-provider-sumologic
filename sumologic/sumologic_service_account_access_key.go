package sumologic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// CreateServiceAccountAccessKey creates an access key for a service account. The secret is only in this response.
func (s *Client) CreateServiceAccountAccessKey(serviceAccountId string, create ServiceAccountAccessKeyCreate) (*ServiceAccountAccessKey, error) {
	data, err := s.Post(fmt.Sprintf("v1/serviceAccounts/%s/accessKeys", url.PathEscape(serviceAccountId)), create)
	if err != nil {
		return nil, err
	}
	return decodeServiceAccountAccessKey(data)
}

// GetServiceAccountAccessKey returns nil when the access key, or its service account, does not exist.
func (s *Client) GetServiceAccountAccessKey(serviceAccountId string, accessId string) (*ServiceAccountAccessKey, error) {
	data, err := s.GetWithErrOpt(accessKeyPath(serviceAccountId, accessId), true)
	if isAccessKeyNotFoundError(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeServiceAccountAccessKey(data)
}

// UpdateServiceAccountAccessKey sends disabled, scopes and cors headers. The API needs disabled, and a request without
// scopes removes them, so all of the fields are always sent.
func (s *Client) UpdateServiceAccountAccessKey(serviceAccountId string, accessId string, update ServiceAccountAccessKeyUpdate) (*ServiceAccountAccessKey, error) {
	data, err := s.Put(accessKeyPath(serviceAccountId, accessId), update)
	if err != nil {
		return nil, err
	}
	return decodeServiceAccountAccessKey(data)
}

func (s *Client) DeleteServiceAccountAccessKey(serviceAccountId string, accessId string) error {
	_, err := s.Delete(accessKeyPath(serviceAccountId, accessId))
	return err
}

// RotateAccessKey replaces the secret of an access key and returns the new secret. The access id stays the same, and
// rotating sets the key to enabled.
func (s *Client) RotateAccessKey(accessId string) (*ServiceAccountAccessKey, error) {
	req, err := s.createSumoRequest(http.MethodPut, fmt.Sprintf("v1/accessKeys/%s/rotate", url.PathEscape(accessId)), bytes.NewBuffer(nil))
	if err != nil {
		return nil, err
	}
	resp, err := s.doSumoRequest(req)
	if err != nil {
		return nil, err
	}
	data, err := s.handleSumoResponse(resp)
	if err != nil {
		return nil, err
	}
	return decodeServiceAccountAccessKey(data)
}

func accessKeyPath(serviceAccountId string, accessId string) string {
	return fmt.Sprintf("v1/serviceAccounts/%s/accessKeys/%s", url.PathEscape(serviceAccountId), url.PathEscape(accessId))
}

func decodeServiceAccountAccessKey(data []byte) (*ServiceAccountAccessKey, error) {
	var key ServiceAccountAccessKey
	if err := json.Unmarshal(data, &key); err != nil {
		return nil, err
	}
	return &key, nil
}

// isAccessKeyNotFoundError reports whether an API error body says the access key, or the service account that owns it,
// does not exist. It matches the error codes exactly.
func isAccessKeyNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	return HasErrorCode(err.Error(), []string{"accesskeys:nonexistent_access_id", "serviceaccount:service_account_not_found"}) != ""
}

// models
type ServiceAccountAccessKeyCreate struct {
	Label       string   `json:"label"`
	CorsHeaders []string `json:"corsHeaders"`
	Scopes      []string `json:"scopes"`
}

// ServiceAccountAccessKeyUpdate holds the fields sent on update. Every field is always sent, so no omitempty.
type ServiceAccountAccessKeyUpdate struct {
	Disabled    bool     `json:"disabled"`
	CorsHeaders []string `json:"corsHeaders"`
	Scopes      []string `json:"scopes"`
}

type ServiceAccountAccessKey struct {
	ID               string   `json:"id"`
	Label            string   `json:"label"`
	ServiceAccountID string   `json:"serviceAccountId"`
	Disabled         bool     `json:"disabled"`
	CorsHeaders      []string `json:"corsHeaders"`
	Scopes           []string `json:"scopes"`
	EffectiveScopes  []string `json:"effectiveScopes"`
	CreatedAt        string   `json:"createdAt"`
	ModifiedAt       string   `json:"modifiedAt"`
	// Key is the secret. The API returns it only when the key is created or rotated.
	Key string `json:"key"`
}
