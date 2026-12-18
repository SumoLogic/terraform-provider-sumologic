package sumologic

import (
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// A connected system: one integration of the org connected to an agent through one of its connections.
// The id is "<agent_id>/<integration_id>". The integration id is opaque and may itself contain slashes, so
// only the first slash is a separator.
func resourceSumologicDojoAgentIntegration() *schema.Resource {
	return &schema.Resource{
		Create:   resourceSumologicDojoAgentIntegrationCreate,
		Read:     resourceSumologicDojoAgentIntegrationRead,
		Update:   resourceSumologicDojoAgentIntegrationUpdate,
		Delete:   resourceSumologicDojoAgentIntegrationDelete,
		Importer: dojoCompositeImporter("integration_id"),

		Schema: map[string]*schema.Schema{
			"agent_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"integration_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"connection_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			// The policy of each tool must be allow, ask or deny. The SDK does not validate the values of a map at plan
			// time, so an invalid value is only rejected by the API during apply.
			"tool_policy": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tools": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func dojoToolPolicies(integration *DojoAgentIntegration) map[string]interface{} {
	tools := map[string]interface{}{}
	for _, group := range integration.ToolGroups {
		for _, tool := range group.Tools {
			tools[tool.Id] = tool.Policy
		}
	}
	return tools
}

func applyDojoToolPolicies(d *schema.ResourceData, c *Client, agentId, integrationId string) error {
	policies := d.Get("tool_policy").(map[string]interface{})
	if len(policies) == 0 {
		return nil
	}
	updates := make([]DojoToolPolicyUpdate, 0, len(policies))
	for toolId, policy := range policies {
		updates = append(updates, DojoToolPolicyUpdate{Id: toolId, Policy: policy.(string)})
	}
	_, err := c.UpdateDojoAgentIntegrationTools(agentId, integrationId, updates)
	return err
}

func resourceSumologicDojoAgentIntegrationCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	integrationId := d.Get("integration_id").(string)
	if _, err := c.SetDojoAgentIntegrationConnection(agentId, integrationId, d.Get("connection_id").(string)); err != nil {
		return err
	}
	d.SetId(dojoCompositeId(agentId, integrationId))
	if err := applyDojoToolPolicies(d, c, agentId, integrationId); err != nil {
		return err
	}
	return resourceSumologicDojoAgentIntegrationRead(d, meta)
}

func resourceSumologicDojoAgentIntegrationRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, integrationId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	integration, err := c.GetDojoAgentIntegration(agentId, integrationId)
	if err != nil {
		return err
	}
	if integration == nil || integration.Status != "connected" || integration.Connection == nil {
		log.Printf("[WARN] Dojo integration (%s) is not connected, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	d.Set("agent_id", agentId)
	d.Set("integration_id", integrationId)
	d.Set("connection_id", integration.Connection.Id)
	d.Set("name", integration.Name)
	d.Set("type", integration.Type)
	tools := dojoToolPolicies(integration)
	d.Set("tools", tools)

	// Only the tools the configuration manages are tracked, so a tool left at its default does not show a diff.
	managed := map[string]interface{}{}
	for toolId := range d.Get("tool_policy").(map[string]interface{}) {
		if policy, ok := tools[toolId]; ok {
			managed[toolId] = policy
		}
	}
	return d.Set("tool_policy", managed)
}

// dojoToolPolicyRemoved reports whether a tool that was in tool_policy is no longer in it.
func dojoToolPolicyRemoved(d *schema.ResourceData) bool {
	o, n := d.GetChange("tool_policy")
	current := n.(map[string]interface{})
	for toolId := range o.(map[string]interface{}) {
		if _, ok := current[toolId]; !ok {
			return true
		}
	}
	return false
}

func resourceSumologicDojoAgentIntegrationUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, integrationId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	// Reconnecting drops the saved tool policies, so every tool goes back to its default. It is needed in two cases:
	// a different connection can only be set while disconnected (409 otherwise), and the API has no call that resets
	// a tool to its default, which is what a tool removed from tool_policy has to go back to. The policies that
	// are still configured are applied again below.
	reconnect := d.HasChange("connection_id") || dojoToolPolicyRemoved(d)
	if reconnect {
		if _, err := c.DeleteDojoAgentIntegrationConnection(agentId, integrationId); err != nil {
			return err
		}
		if _, err := c.SetDojoAgentIntegrationConnection(agentId, integrationId, d.Get("connection_id").(string)); err != nil {
			return err
		}
	}
	if reconnect || d.HasChange("tool_policy") {
		if err := applyDojoToolPolicies(d, c, agentId, integrationId); err != nil {
			return fmt.Errorf("could not set the tool policies: %w", err)
		}
	}
	return resourceSumologicDojoAgentIntegrationRead(d, meta)
}

func resourceSumologicDojoAgentIntegrationDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, integrationId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	// Disconnecting an integration that is not connected is a no-op.
	_, err = c.DeleteDojoAgentIntegrationConnection(agentId, integrationId)
	return err
}
