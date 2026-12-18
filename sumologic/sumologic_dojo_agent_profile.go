package sumologic

import (
	"fmt"
)

// Agent profiles: v1/dojo/agent/{id}, v1/dojo/agents. Avatars: v1/dojo/avatar(s).

type DojoAvatar struct {
	Type     string `json:"type"`
	SymbolId int32  `json:"symbolId,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`
	BgColor  string `json:"bgColor"`
}

// DojoCreateAvatarRequest: Type is "simple" (set SymbolId) or "image" (set ContentFormat and base64 Content).
type DojoCreateAvatarRequest struct {
	Type          string `json:"type"`
	SymbolId      *int   `json:"symbolId,omitempty"`
	ContentFormat string `json:"contentFormat,omitempty"`
	Content       string `json:"content,omitempty"`
	BgColor       string `json:"bgColor"`
}

type DojoConfigurability struct {
	Core            bool `json:"core"`
	Knowledge       bool `json:"knowledge"`
	ConnectedSystem bool `json:"connectedSystem"`
	Trigger         bool `json:"trigger"`
	Skill           bool `json:"skill"`
	Instruction     bool `json:"instruction"`
}

type DojoAgentProfile struct {
	Id                        string              `json:"id"`
	Name                      string              `json:"name"`
	Description               string              `json:"description"`
	Tags                      []string            `json:"tags"`
	Avatar                    DojoAvatar          `json:"avatar"`
	BaseTemplate              string              `json:"baseTemplate,omitempty"`
	Enabled                   *bool               `json:"enabled,omitempty"`
	Learnings                 *bool               `json:"learnings,omitempty"`
	IsSystemProfile           bool                `json:"isSystemProfile,omitempty"`
	Configurability           DojoConfigurability `json:"configurability"`
	Permissions               []string            `json:"permissions,omitempty"`
	OwnerNeedsAttention       bool                `json:"ownerNeedsAttention,omitempty"`
	OwnerNeedsAttentionReason string              `json:"ownerNeedsAttentionReason,omitempty"`
}

type DojoCreateAgentProfileRequest struct {
	Name         string                  `json:"name"`
	Description  string                  `json:"description"`
	Tags         []string                `json:"tags"`
	NewAvatar    DojoCreateAvatarRequest `json:"newAvatar"`
	BaseTemplate string                  `json:"baseTemplate,omitempty"`
	Enabled      *bool                   `json:"enabled,omitempty"`
	Learnings    *bool                   `json:"learnings,omitempty"`
}

// DojoUpdateAgentProfileRequest only sends the fields that are set (non-nil).
type DojoUpdateAgentProfileRequest struct {
	Name         *string                  `json:"name,omitempty"`
	Description  *string                  `json:"description,omitempty"`
	Tags         *[]string                `json:"tags,omitempty"`
	NewAvatar    *DojoCreateAvatarRequest `json:"newAvatar,omitempty"`
	BaseTemplate *string                  `json:"baseTemplate,omitempty"`
	Enabled      *bool                    `json:"enabled,omitempty"`
	Learnings    *bool                    `json:"learnings,omitempty"`
}

type dojoListAgentProfilesResponse struct {
	Status   string             `json:"status"`
	Profiles []DojoAgentProfile `json:"profiles"`
}

type dojoListAvatarsResponse struct {
	Status  string       `json:"status"`
	Avatars []DojoAvatar `json:"avatars"`
}

// GetDojoAgentProfile returns nil, nil if the profile does not exist.
func (s *Client) GetDojoAgentProfile(id string) (*DojoAgentProfile, error) {
	var profile DojoAgentProfile
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s", dojoBasePath, id), &profile)
	if err != nil || !found {
		return nil, err
	}
	return &profile, nil
}

func (s *Client) ListDojoAgentProfiles() ([]DojoAgentProfile, error) {
	var resp dojoListAgentProfilesResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/agents", dojoBasePath), &resp); err != nil {
		return nil, err
	}
	return resp.Profiles, nil
}

func (s *Client) CreateDojoAgentProfile(req DojoCreateAgentProfileRequest) (*DojoAgentProfile, error) {
	var profile DojoAgentProfile
	if err := s.dojoPost(fmt.Sprintf("%s/agents", dojoBasePath), req, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *Client) UpdateDojoAgentProfile(id string, req DojoUpdateAgentProfileRequest) (*DojoAgentProfile, error) {
	var profile DojoAgentProfile
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s", dojoBasePath, id), req, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *Client) DeleteDojoAgentProfile(id string) error {
	return s.dojoDelete(fmt.Sprintf("%s/agent/%s", dojoBasePath, id), nil)
}

// GetDojoAvatar returns the simple avatar with the given symbol ID. Returns nil, nil if it does not exist.
func (s *Client) GetDojoAvatar(symbolId int) (*DojoAvatar, error) {
	var avatar DojoAvatar
	found, err := s.dojoGet(fmt.Sprintf("%s/avatar?id=%d", dojoBasePath, symbolId), &avatar)
	if err != nil || !found {
		return nil, err
	}
	return &avatar, nil
}

func (s *Client) ListDojoAvatars() ([]DojoAvatar, error) {
	var resp dojoListAvatarsResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/avatars", dojoBasePath), &resp); err != nil {
		return nil, err
	}
	return resp.Avatars, nil
}
