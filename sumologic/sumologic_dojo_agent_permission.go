package sumologic

import (
	"fmt"
	"net/url"
)

// Sharing and ownership of an agent: v1/dojo/agent/{agent_id}/permissions and .../owner.

// DojoAgentGrant: PrincipalType is user, role or org; Permission is use or manage (manage implies use).
// Name is only set in responses.
type DojoAgentGrant struct {
	PrincipalType string `json:"principalType"`
	PrincipalId   string `json:"principalId"`
	Permission    string `json:"permission"`
	Name          string `json:"name,omitempty"`
}

type dojoAgentGrantList struct {
	Data  []DojoAgentGrant `json:"data"`
	Next  string           `json:"next,omitempty"`
	Count int              `json:"count,omitempty"`
}

type dojoAgentGrantsRequest struct {
	Grants []DojoAgentGrant `json:"grants"`
}

// ListDojoAgentPermissions returns every grant held on the agent, following pagination.
func (s *Client) ListDojoAgentPermissions(agentId string) ([]DojoAgentGrant, error) {
	var all []DojoAgentGrant
	next := ""
	for {
		params := url.Values{}
		params.Set("limit", "100")
		if next != "" {
			params.Set("next", next)
		}
		var page dojoAgentGrantList
		if _, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/permissions?%s", dojoBasePath, agentId, params.Encode()), &page); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)
		if page.Next == "" {
			return all, nil
		}
		next = page.Next
	}
}

// GrantDojoAgentPermissions adds grants (1 to 50 per call).
func (s *Client) GrantDojoAgentPermissions(agentId string, grants []DojoAgentGrant) error {
	return s.dojoPost(fmt.Sprintf("%s/agent/%s/permissions", dojoBasePath, agentId), dojoAgentGrantsRequest{Grants: grants}, nil)
}

// RevokeDojoAgentPermissions removes grants (1 to 50 per call). The Owner's direct manage grant cannot be revoked.
func (s *Client) RevokeDojoAgentPermissions(agentId string, grants []DojoAgentGrant) error {
	return s.dojoPost(fmt.Sprintf("%s/agent/%s/permissions/revoke", dojoBasePath, agentId), dojoAgentGrantsRequest{Grants: grants}, nil)
}

type DojoAgentOwnerRole struct {
	Id           string   `json:"id,omitempty"`
	Name         string   `json:"name,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

// DojoAgentOwnerIdentity: Type is SYSTEM or USER. Only Type and UserId are sent in requests
// (and only USER can be set); the rest is read-only.
type DojoAgentOwnerIdentity struct {
	Type         string               `json:"type"`
	UserId       string               `json:"userId,omitempty"`
	Name         string               `json:"name,omitempty"`
	Roles        []DojoAgentOwnerRole `json:"roles,omitempty"`
	Status       string               `json:"status,omitempty"` // OK or NEEDS_ATTENTION
	StatusReason string               `json:"statusReason,omitempty"`
}

func (s *Client) GetDojoAgentOwner(agentId string) (*DojoAgentOwnerIdentity, error) {
	var out DojoAgentOwnerIdentity
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/owner", dojoBasePath, agentId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// SetDojoAgentOwner makes the given user the Owner of the agent.
func (s *Client) SetDojoAgentOwner(agentId, userId string) (*DojoAgentOwnerIdentity, error) {
	var out DojoAgentOwnerIdentity
	req := DojoAgentOwnerIdentity{Type: "USER", UserId: userId}
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s/owner", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
