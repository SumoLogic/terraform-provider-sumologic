package sumologic

import (
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// A knowledge source is the synchronous way to give an agent knowledge. Organizations that have asynchronous
// indexing enabled use sumologic_dojo_agent_knowledge_document instead.
func resourceSumologicDojoAgentKnowledgeSource() *schema.Resource {
	return &schema.Resource{
		Create:   resourceSumologicDojoAgentKnowledgeSourceCreate,
		Read:     resourceSumologicDojoAgentKnowledgeSourceRead,
		Update:   resourceSumologicDojoAgentKnowledgeSourceUpdate,
		Delete:   resourceSumologicDojoAgentKnowledgeSourceDelete,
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
			"content_format": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"text", "pdf", "csv", "md", "txt"}, false),
			},
			"content": {
				Type:     schema.TypeString,
				Required: true,
			},
			"source_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceSumologicDojoAgentKnowledgeSourceCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	source, err := c.CreateDojoKnowledgeSource(agentId, DojoCreateKnowledgeRequest{
		Title:         d.Get("title").(string),
		ContentFormat: d.Get("content_format").(string),
		Content:       d.Get("content").(string),
	})
	if err != nil {
		return err
	}
	d.SetId(dojoCompositeId(agentId, source.Id))
	return resourceSumologicDojoAgentKnowledgeSourceRead(d, meta)
}

func resourceSumologicDojoAgentKnowledgeSourceRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, sourceId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	source, err := c.GetDojoKnowledgeSource(agentId, sourceId)
	if err != nil {
		return err
	}
	if source == nil {
		log.Printf("[WARN] Dojo knowledge source (%s) not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	d.Set("agent_id", agentId)
	d.Set("source_id", source.Id)
	d.Set("title", source.Title)
	d.Set("content_format", source.ContentFormat)
	// The API does not document how it returns a file, so only text is read back; for a file the configured
	// (base64) content stays in state and an edit made outside Terraform is not detected. Documented under
	// "Drift detection" on the docs page.
	if source.ContentFormat == "text" {
		d.Set("content", source.Content)
	}
	return nil
}

func resourceSumologicDojoAgentKnowledgeSourceUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, sourceId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	req := DojoUpdateKnowledgeRequest{}
	if d.HasChange("title") {
		req.Title = strPtr(d.Get("title").(string))
	}
	if d.HasChange("content_format") {
		req.ContentFormat = strPtr(d.Get("content_format").(string))
	}
	if d.HasChange("content") {
		req.Content = strPtr(d.Get("content").(string))
	}
	if _, err := c.UpdateDojoKnowledgeSource(agentId, sourceId, req); err != nil {
		return err
	}
	return resourceSumologicDojoAgentKnowledgeSourceRead(d, meta)
}

func resourceSumologicDojoAgentKnowledgeSourceDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, sourceId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	delErr := c.DeleteDojoKnowledgeSource(agentId, sourceId)
	return dojoDeleteOrGone(delErr, func() (bool, error) {
		source, getErr := c.GetDojoKnowledgeSource(agentId, sourceId)
		return source == nil, getErr
	})
}
