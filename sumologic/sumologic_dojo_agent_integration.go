package sumologic

import (
	"fmt"
)

// Connected systems (integrations) of an agent: v1/dojo/agents/{agentId}/integrations/...
// Note the plural "agents" in these paths, unlike the rest of the Dojo API.

type DojoAgentOwner struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type DojoIntegrationConnection struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault,omitempty"`
}

// Policy is one of allow, ask, deny.
type DojoIntegrationTool struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Policy      string `json:"policy"`
}

type DojoIntegrationToolGroup struct {
	Name             string                `json:"name,omitempty"`
	ToolCount        int32                 `json:"toolCount"`
	EnabledToolCount int32                 `json:"enabledToolCount"`
	Tools            []DojoIntegrationTool `json:"tools"`
}

// Status is connected or not_connected. Connection, counts and ToolGroups are only set when connected.
type DojoAgentIntegration struct {
	Id               string                     `json:"id"`
	Name             string                     `json:"name"`
	Type             string                     `json:"type"`
	Category         string                     `json:"category,omitempty"`
	Logo             string                     `json:"logo,omitempty"`
	Status           string                     `json:"status"`
	Connection       *DojoIntegrationConnection `json:"connection,omitempty"`
	ToolCount        int32                      `json:"toolCount,omitempty"`
	EnabledToolCount int32                      `json:"enabledToolCount,omitempty"`
	ToolGroups       []DojoIntegrationToolGroup `json:"toolGroups,omitempty"`
}

type DojoListAgentIntegrationsResponse struct {
	Owner              *DojoAgentOwner        `json:"owner,omitempty"`
	CanEdit            bool                   `json:"canEdit"`
	CanChangeOwnership bool                   `json:"canChangeOwnership"`
	Integrations       []DojoAgentIntegration `json:"integrations"`
}

type DojoListIntegrationConnectionsResponse struct {
	Connections   []DojoIntegrationConnection `json:"connections"`
	ConfigurePath string                      `json:"configurePath"`
}

type dojoSetIntegrationConnectionRequest struct {
	Id string `json:"id"`
}

type DojoToolPolicyUpdate struct {
	Id     string `json:"id"`
	Policy string `json:"policy"` // allow, ask or deny
}

type dojoUpdateIntegrationToolsRequest struct {
	Tools []DojoToolPolicyUpdate `json:"tools"`
}

func dojoIntegrationPath(agentId, integrationId string) string {
	return fmt.Sprintf("%s/agents/%s/integrations/%s", dojoBasePath, agentId, integrationId)
}

// ListDojoAgentIntegrations lists every integration enabled in the org with its status for this agent.
func (s *Client) ListDojoAgentIntegrations(agentId string) (*DojoListAgentIntegrationsResponse, error) {
	var out DojoListAgentIntegrationsResponse
	found, err := s.dojoGet(fmt.Sprintf("%s/agents/%s/integrations", dojoBasePath, agentId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// GetDojoAgentIntegration finds one integration in the agent's integration list. Returns nil, nil if absent.
func (s *Client) GetDojoAgentIntegration(agentId, integrationId string) (*DojoAgentIntegration, error) {
	list, err := s.ListDojoAgentIntegrations(agentId)
	if err != nil || list == nil {
		return nil, err
	}
	for i := range list.Integrations {
		if list.Integrations[i].Id == integrationId {
			return &list.Integrations[i], nil
		}
	}
	return nil, nil
}

// ListDojoAgentIntegrationConnections lists the connections the caller may select for the integration.
func (s *Client) ListDojoAgentIntegrationConnections(agentId, integrationId string) (*DojoListIntegrationConnectionsResponse, error) {
	var out DojoListIntegrationConnectionsResponse
	found, err := s.dojoGet(dojoIntegrationPath(agentId, integrationId)+"/connections", &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// SetDojoAgentIntegrationConnection connects the integration to the agent through the given connection.
func (s *Client) SetDojoAgentIntegrationConnection(agentId, integrationId, connectionId string) (*DojoAgentIntegration, error) {
	var out DojoAgentIntegration
	err := s.dojoPut(dojoIntegrationPath(agentId, integrationId)+"/connection", dojoSetIntegrationConnectionRequest{Id: connectionId}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDojoAgentIntegrationConnection disconnects the integration and deletes its saved tool policies.
func (s *Client) DeleteDojoAgentIntegrationConnection(agentId, integrationId string) (*DojoAgentIntegration, error) {
	var out DojoAgentIntegration
	if err := s.dojoDelete(dojoIntegrationPath(agentId, integrationId)+"/connection", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDojoAgentIntegrationTools sets the policy of the listed tools; unlisted tools keep theirs.
func (s *Client) UpdateDojoAgentIntegrationTools(agentId, integrationId string, tools []DojoToolPolicyUpdate) (*DojoAgentIntegration, error) {
	var out DojoAgentIntegration
	err := s.dojoPatch(dojoIntegrationPath(agentId, integrationId)+"/tools", dojoUpdateIntegrationToolsRequest{Tools: tools}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
