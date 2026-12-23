package sumologic

import (
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceSumologicDojoAgentSkill() *schema.Resource {
	return &schema.Resource{
		Create:   resourceSumologicDojoAgentSkillCreate,
		Read:     resourceSumologicDojoAgentSkillRead,
		Update:   resourceSumologicDojoAgentSkillUpdate,
		Delete:   resourceSumologicDojoAgentSkillDelete,
		Importer: dojoCompositeImporter(""),

		Schema: map[string]*schema.Schema{
			"agent_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"title": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 256),
			},
			"description": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(0, 1024),
			},
			"content": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(0, 12000),
			},
			"skill_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"origin": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceSumologicDojoAgentSkillCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	skill, err := c.CreateDojoSkill(agentId, DojoCreateSkillRequest{
		Title:       d.Get("title").(string),
		Description: d.Get("description").(string),
		Content:     d.Get("content").(string),
	})
	if err != nil {
		return err
	}
	d.SetId(dojoCompositeId(agentId, skill.Id))
	return resourceSumologicDojoAgentSkillRead(d, meta)
}

func resourceSumologicDojoAgentSkillRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, skillId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	skill, err := c.GetDojoSkill(agentId, skillId)
	if err != nil {
		return err
	}
	if skill == nil {
		log.Printf("[WARN] Dojo skill (%s) not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	d.Set("agent_id", agentId)
	d.Set("skill_id", skill.Id)
	d.Set("title", skill.Title)
	d.Set("description", skill.Description)
	d.Set("content", skill.Content)
	d.Set("origin", skill.Origin)
	return nil
}

func resourceSumologicDojoAgentSkillUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, skillId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	req := DojoUpdateSkillRequest{}
	if d.HasChange("title") {
		req.Title = strPtr(d.Get("title").(string))
	}
	if d.HasChange("description") {
		req.Description = strPtr(d.Get("description").(string))
	}
	if d.HasChange("content") {
		req.Content = strPtr(d.Get("content").(string))
	}
	if _, err := c.UpdateDojoSkill(agentId, skillId, req); err != nil {
		return err
	}
	return resourceSumologicDojoAgentSkillRead(d, meta)
}

func resourceSumologicDojoAgentSkillDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, skillId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	delErr := c.DeleteDojoSkill(agentId, skillId)
	return dojoDeleteOrGone(delErr, func() (bool, error) {
		skill, getErr := c.GetDojoSkill(agentId, skillId)
		return skill == nil, getErr
	})
}
