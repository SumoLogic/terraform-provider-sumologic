package sumologic

import (
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// The instruction of an agent is a singleton: every agent has exactly one, empty until first updated.
// The id of this resource is the agent id.
func resourceSumologicDojoAgentInstruction() *schema.Resource {
	return &schema.Resource{
		Create: resourceSumologicDojoAgentInstructionCreate,
		Read:   resourceSumologicDojoAgentInstructionRead,
		Update: resourceSumologicDojoAgentInstructionUpdate,
		Delete: resourceSumologicDojoAgentInstructionDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
				if err := d.Set("agent_id", d.Id()); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},

		Schema: map[string]*schema.Schema{
			"agent_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"content": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(0, 12000),
			},
		},
	}
}

func resourceSumologicDojoAgentInstructionCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	if _, err := c.UpdateDojoInstruction(agentId, d.Get("content").(string)); err != nil {
		return err
	}
	d.SetId(agentId)
	return resourceSumologicDojoAgentInstructionRead(d, meta)
}

func resourceSumologicDojoAgentInstructionRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	instruction, err := c.GetDojoInstruction(d.Id())
	if err != nil {
		return err
	}
	if instruction == nil {
		log.Printf("[WARN] Dojo agent (%s) not found, removing its instruction from state", d.Id())
		d.SetId("")
		return nil
	}
	d.Set("agent_id", d.Id())
	d.Set("content", instruction.Content)
	return nil
}

func resourceSumologicDojoAgentInstructionUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	if _, err := c.UpdateDojoInstruction(d.Id(), d.Get("content").(string)); err != nil {
		return err
	}
	return resourceSumologicDojoAgentInstructionRead(d, meta)
}

// Delete clears the instruction: the agent keeps an empty one.
func resourceSumologicDojoAgentInstructionDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	_, err := c.UpdateDojoInstruction(d.Id(), "")
	return dojoDeleteOrGone(err, func() (bool, error) {
		instruction, getErr := c.GetDojoInstruction(d.Id())
		return instruction == nil, getErr
	})
}
