package sumologic

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Helpers shared by the sumologic_dojo_* resources.

// dojoCompositeId builds the id of a resource that lives under an agent: "<agent_id>/<child id>".
func dojoCompositeId(agentId, childId string) string {
	return agentId + "/" + childId
}

// dojoParseCompositeId splits an id built by dojoCompositeId.
func dojoParseCompositeId(id string) (agentId, childId string, err error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid id %q, expected <agent_id>/<id>", id)
	}
	return parts[0], parts[1], nil
}

// dojoCompositeImporter imports "<agent_id>/<id>" and stores the agent id in the agent_id attribute.
// childAttr, when not empty, is the attribute that also holds the second part of the id.
func dojoCompositeImporter(childAttr string) *schema.ResourceImporter {
	return &schema.ResourceImporter{
		StateContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
			agentId, childId, err := dojoParseCompositeId(d.Id())
			if err != nil {
				return nil, err
			}
			if err := d.Set("agent_id", agentId); err != nil {
				return nil, err
			}
			if childAttr != "" {
				// The key is a parameter on purpose: only sumologic_dojo_agent_integration uses it, for integration_id.
				//lintignore:R001
				if err := d.Set(childAttr, childId); err != nil {
					return nil, err
				}
			}
			return []*schema.ResourceData{d}, nil
		},
	}
}

// dojoOptionalBool returns the value of an Optional bool attribute only if the configuration sets it, so that an
// omitted attribute is not sent as false and the value kept by Sumo Logic stays.
func dojoOptionalBool(d *schema.ResourceData, key string) *bool {
	raw := d.GetRawConfig()
	if raw.IsKnown() && !raw.IsNull() {
		if raw.GetAttr(key).IsNull() {
			return nil
		}
	} else if _, ok := d.GetOkExists(key); !ok {
		return nil
	}
	value := d.Get(key).(bool)
	return &value
}

// dojoDeleteOrGone returns nil when a failed delete is explained by the resource being gone already.
func dojoDeleteOrGone(deleteErr error, gone func() (bool, error)) error {
	if deleteErr == nil {
		return nil
	}
	if isGone, err := gone(); err == nil && isGone {
		return nil
	}
	return deleteErr
}

func dojoStringSet(v interface{}) []string {
	set, ok := v.(*schema.Set)
	if !ok || set == nil {
		return []string{}
	}
	out := make([]string, 0, set.Len())
	for _, item := range set.List() {
		out = append(out, item.(string))
	}
	sort.Strings(out)
	return out
}
