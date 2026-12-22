package sumologic

import (
	"context"
	"fmt"
	"log"
	"strings"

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

		CustomizeDiff: dojoIntegrationCustomizeDiff,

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
			// The policy of each tool must be allow, ask or deny. The SDK does not run a ValidateFunc on the values of a
			// map, so dojoIntegrationCustomizeDiff checks them at plan time instead.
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

var dojoAllowedToolPolicies = []string{"allow", "ask", "deny"}

// dojoIntegrationCustomizeDiff does two things at plan time:
//   - it rejects a tool_policy value other than allow, ask or deny;
//   - when the apply will disconnect and reconnect the integration (a different connection_id, or a tool removed from
//     tool_policy), it marks tools as unknown. A CustomizeDiff cannot print a warning, but Terraform shows
//     "tools = ... -> (known after apply)", which tells the reader that the policies of the tools will be recomputed.
func dojoIntegrationCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if d.NewValueKnown("tool_policy") {
		policies, _ := d.Get("tool_policy").(map[string]interface{})
		for toolId, v := range policies {
			policy, _ := v.(string)
			if policy == dojoUnknownValue {
				continue // not known until apply
			}
			valid := false
			for _, allowed := range dojoAllowedToolPolicies {
				valid = valid || policy == allowed
			}
			if !valid {
				return fmt.Errorf("tool_policy[%q] is %q, it must be one of: %s", toolId, policy, strings.Join(dojoAllowedToolPolicies, ", "))
			}
		}
	}
	// Nothing to recompute on create: tools is unknown already.
	if d.Id() != "" && (d.HasChange("connection_id") || dojoToolPolicyRemoved(d)) {
		return d.SetNewComputed("tools")
	}
	return nil
}

// dojoUnknownValue is what the SDK puts in a map element whose value is not known until apply.
const dojoUnknownValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

type dojoChangeGetter interface {
	GetChange(key string) (interface{}, interface{})
}

// dojoToolPolicyRemoved reports whether a tool that was in tool_policy is no longer in it.
func dojoToolPolicyRemoved(d dojoChangeGetter) bool {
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
	//
	// Between the disconnect and the end of this function the integration is not in its final state, so every
	// failure in that window says what state it was left in.
	reconnect := d.HasChange("connection_id") || dojoToolPolicyRemoved(d)
	if reconnect {
		oldConnection, newConnection := d.GetChange("connection_id")
		if _, err := c.DeleteDojoAgentIntegrationConnection(agentId, integrationId); err != nil {
			return err // nothing has changed yet
		}
		if _, err := c.SetDojoAgentIntegrationConnection(agentId, integrationId, newConnection.(string)); err != nil {
			return dojoReconnectFailed(c, agentId, integrationId, oldConnection.(string), newConnection.(string), err)
		}
	}
	if reconnect || d.HasChange("tool_policy") {
		if err := applyDojoToolPolicies(d, c, agentId, integrationId); err != nil {
			if reconnect {
				return fmt.Errorf("the integration was reconnected and every tool is at its default policy, but the policies in tool_policy could not be applied, run terraform apply again: %w", err)
			}
			return fmt.Errorf("could not set the tool policies: %w", err)
		}
	}
	return resourceSumologicDojoAgentIntegrationRead(d, meta)
}

// dojoReconnectFailed is called when the integration was disconnected and could not be connected again through the
// new connection. If the connection changed, it connects through the previous one so that the agent is not left
// without the integration, and it says which of the two states the integration is in.
func dojoReconnectFailed(c *Client, agentId, integrationId, oldConnection, newConnection string, cause error) error {
	if oldConnection != "" && oldConnection != newConnection {
		if _, restoreErr := c.SetDojoAgentIntegrationConnection(agentId, integrationId, oldConnection); restoreErr == nil {
			return fmt.Errorf("could not connect the integration through connection %q: %w. It is connected through the previous connection %q again, with every tool at its default policy", newConnection, cause, oldConnection)
		}
	}
	return fmt.Errorf("the integration was disconnected to reset its tool policies and could not be connected again through connection %q: %w. It is now disconnected: fix the cause and run terraform apply again, which connects it", newConnection, cause)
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
