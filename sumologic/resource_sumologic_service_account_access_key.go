package sumologic

import (
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceSumologicServiceAccountAccessKey() *schema.Resource {
	return &schema.Resource{
		Create: resourceSumologicServiceAccountAccessKeyCreate,
		Read:   resourceSumologicServiceAccountAccessKeyRead,
		Update: resourceSumologicServiceAccountAccessKeyUpdate,
		Delete: resourceSumologicServiceAccountAccessKeyDelete,
		Importer: &schema.ResourceImporter{
			State: resourceSumologicServiceAccountAccessKeyImport,
		},

		Schema: map[string]*schema.Schema{
			"service_account_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"label": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringLenBetween(1, 128),
			},
			"scopes": {
				Type:     schema.TypeSet,
				Required: true,
				MinItems: 1,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"cors_headers": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 20,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"rotation_trigger": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"key": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			"access_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"effective_scopes": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"created_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"modified_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func accessKeyResourceId(serviceAccountId string, accessId string) string {
	return serviceAccountId + "/" + accessId
}

// splitAccessKeyResourceId splits the resource id "<service account id>/<access id>".
func splitAccessKeyResourceId(id string) (string, string, error) {
	parts := strings.Split(id, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected the id in the format <service_account_id>/<access_id>, got %q", id)
	}
	return parts[0], parts[1], nil
}

func accessKeyStringSet(d *schema.ResourceData, name string) []string {
	out := []string{}
	for _, v := range d.Get(name).(*schema.Set).List() {
		out = append(out, v.(string))
	}
	return out
}

func resourceSumologicServiceAccountAccessKeyCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	serviceAccountId := d.Get("service_account_id").(string)
	key, err := c.CreateServiceAccountAccessKey(serviceAccountId, ServiceAccountAccessKeyCreate{
		Label:       d.Get("label").(string),
		CorsHeaders: accessKeyStringSet(d, "cors_headers"),
		Scopes:      accessKeyStringSet(d, "scopes"),
	})
	if err != nil {
		return err
	}

	// The secret is only returned now. The id and the secret go into state before any follow-up call, so a failure
	// later leaves a resource that can be replaced.
	d.SetId(accessKeyResourceId(serviceAccountId, key.ID))
	d.Set("access_id", key.ID)
	d.Set("key", key.Key)

	// The API creates every key enabled, so a disabled key is an update.
	if d.Get("disabled").(bool) {
		if err := updateAccessKeyFromConfig(d, c); err != nil {
			return err
		}
	}

	return resourceSumologicServiceAccountAccessKeyRead(d, meta)
}

func updateAccessKeyFromConfig(d *schema.ResourceData, c *Client) error {
	serviceAccountId, accessId, err := splitAccessKeyResourceId(d.Id())
	if err != nil {
		return err
	}
	_, err = c.UpdateServiceAccountAccessKey(serviceAccountId, accessId, ServiceAccountAccessKeyUpdate{
		Disabled:    d.Get("disabled").(bool),
		CorsHeaders: accessKeyStringSet(d, "cors_headers"),
		Scopes:      accessKeyStringSet(d, "scopes"),
	})
	return err
}

func resourceSumologicServiceAccountAccessKeyRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	serviceAccountId, accessId, err := splitAccessKeyResourceId(d.Id())
	if err != nil {
		return err
	}
	key, err := c.GetServiceAccountAccessKey(serviceAccountId, accessId)
	if err != nil {
		return err
	}
	if key == nil {
		log.Printf("[WARN] Service account access key not found, removing from state: %v", d.Id())
		d.SetId("")
		return nil
	}

	// The secret is not returned by a read, so it is never set here.
	d.Set("service_account_id", serviceAccountId)
	d.Set("access_id", accessId)
	d.Set("label", key.Label)
	d.Set("disabled", key.Disabled)
	d.Set("created_at", key.CreatedAt)
	d.Set("modified_at", key.ModifiedAt)
	if err := d.Set("scopes", key.Scopes); err != nil {
		return fmt.Errorf("error setting scopes for resource %s: %s", d.Id(), err)
	}
	if err := d.Set("cors_headers", key.CorsHeaders); err != nil {
		return fmt.Errorf("error setting cors headers for resource %s: %s", d.Id(), err)
	}
	if err := d.Set("effective_scopes", key.EffectiveScopes); err != nil {
		return fmt.Errorf("error setting effective scopes for resource %s: %s", d.Id(), err)
	}
	return nil
}

func resourceSumologicServiceAccountAccessKeyUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	_, accessId, err := splitAccessKeyResourceId(d.Id())
	if err != nil {
		return err
	}

	rotate := d.HasChange("rotation_trigger")
	if rotate {
		oldTrigger, newTrigger := d.GetChange("rotation_trigger")
		rotated, err := c.RotateAccessKey(accessId)
		if err != nil {
			// When an update fails, Terraform stores the new configuration. Put the old trigger back, so the
			// rotation is tried again on the next apply.
			d.Set("rotation_trigger", oldTrigger)
			return err
		}
		d.Set("key", rotated.Key)
		d.Set("rotation_trigger", newTrigger)
	}

	// Rotating enables the key, so the settings are sent again after a rotation. If this call fails after a rotation,
	// the new secret and trigger are already set, so they are kept in state.
	if rotate || d.HasChanges("scopes", "cors_headers", "disabled") {
		if err := updateAccessKeyFromConfig(d, c); err != nil {
			return err
		}
	}

	return resourceSumologicServiceAccountAccessKeyRead(d, meta)
}

func resourceSumologicServiceAccountAccessKeyDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	serviceAccountId, accessId, err := splitAccessKeyResourceId(d.Id())
	if err != nil {
		return err
	}
	err = c.DeleteServiceAccountAccessKey(serviceAccountId, accessId)
	if isAccessKeyNotFoundError(err) {
		return nil
	}
	return err
}

func resourceSumologicServiceAccountAccessKeyImport(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	serviceAccountId, accessId, err := splitAccessKeyResourceId(d.Id())
	if err != nil {
		return nil, err
	}
	d.Set("service_account_id", serviceAccountId)
	d.Set("access_id", accessId)
	return []*schema.ResourceData{d}, nil
}
