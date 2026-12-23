package sumologic

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceSumologicDojoAgentKnowledgeDocument() *schema.Resource {
	return &schema.Resource{
		Create:   resourceSumologicDojoAgentKnowledgeDocumentCreate,
		Read:     resourceSumologicDojoAgentKnowledgeDocumentRead,
		Update:   resourceSumologicDojoAgentKnowledgeDocumentUpdate,
		Delete:   resourceSumologicDojoAgentKnowledgeDocumentDelete,
		Importer: dojoCompositeImporter(""),

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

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
			"document_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceSumologicDojoAgentKnowledgeDocumentCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	job, err := c.CreateDojoKnowledgeDocument(agentId, DojoCreateKnowledgeRequest{
		Title:         d.Get("title").(string),
		ContentFormat: d.Get("content_format").(string),
		Content:       d.Get("content").(string),
	})
	if err != nil {
		return err
	}
	if job.DocumentId == "" {
		return fmt.Errorf("Sumo Logic accepted the knowledge document but did not return its ID (job %s)", job.JobId)
	}
	// Track the document right away, so that a failed or slow indexing job is not left behind untracked.
	d.SetId(dojoCompositeId(agentId, job.DocumentId))
	if _, err := c.WaitForDojoKnowledgeDocumentJob(agentId, job.JobId, d.Timeout(schema.TimeoutCreate)); err != nil {
		return err
	}
	return resourceSumologicDojoAgentKnowledgeDocumentRead(d, meta)
}

func resourceSumologicDojoAgentKnowledgeDocumentRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, documentId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	doc, err := c.GetDojoKnowledgeDocument(agentId, documentId)
	if err != nil {
		return err
	}
	if doc == nil {
		log.Printf("[WARN] Dojo knowledge document (%s) not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	d.Set("agent_id", agentId)
	d.Set("document_id", doc.Id)
	d.Set("title", doc.Title)
	d.Set("content_format", doc.ContentFormat)
	// The API returns no content for a file document (pdf, csv, md, txt), so the configured content stays and an
	// edit made outside Terraform is not detected. Hashing the configured content would not help: it would come from
	// our own configuration, not from Sumo Logic. Documented under "Drift detection" on the docs page.
	if doc.Content != "" {
		d.Set("content", doc.Content)
	}
	return nil
}

func resourceSumologicDojoAgentKnowledgeDocumentUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, documentId, err := dojoParseCompositeId(d.Id())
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
	job, err := c.UpdateDojoKnowledgeDocument(agentId, documentId, req)
	if err != nil {
		return err
	}
	if _, err := c.WaitForDojoKnowledgeDocumentJob(agentId, job.JobId, d.Timeout(schema.TimeoutUpdate)); err != nil {
		return err
	}
	return resourceSumologicDojoAgentKnowledgeDocumentRead(d, meta)
}

func resourceSumologicDojoAgentKnowledgeDocumentDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, documentId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	job, delErr := c.DeleteDojoKnowledgeDocument(agentId, documentId)
	if delErr != nil {
		return dojoDeleteOrGone(delErr, func() (bool, error) {
			doc, getErr := c.GetDojoKnowledgeDocument(agentId, documentId)
			return doc == nil, getErr
		})
	}
	// The document stays until the removal job succeeds.
	_, err = c.WaitForDojoKnowledgeDocumentJob(agentId, job.JobId, d.Timeout(schema.TimeoutDelete))
	return err
}
