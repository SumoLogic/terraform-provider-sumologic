package sumologic

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceSumologicDojoAgent() *schema.Resource {
	return &schema.Resource{
		Create: resourceSumologicDojoAgentCreate,
		Read:   resourceSumologicDojoAgentRead,
		Update: resourceSumologicDojoAgentUpdate,
		Delete: resourceSumologicDojoAgentDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		CustomizeDiff: validateDojoAgentAvatar,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 256),
			},
			"description": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(0, 1024),
			},
			"tags": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"base_template": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(1, 128),
			},
			"enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"learnings": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"avatar": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"simple", "image"}, false),
						},
						"bg_color": {
							Type:     schema.TypeString,
							Required: true,
							// The API returns the color in lowercase whatever case it was sent in.
							DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool {
								return strings.EqualFold(old, new)
							},
						},
						"symbol_id": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"image_content_format": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice([]string{"jpg", "gif", "png", "webp"}, false),
						},
						"image_content": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"image_url": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"is_system_profile": {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
	}
}

// validateDojoAgentAvatar checks at plan time that the avatar fields fit its type. A value that is not known yet
// (for example read from another resource) counts as set, so planning never fails spuriously.
func validateDojoAgentAvatar(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	items, ok := d.Get("avatar").([]interface{})
	if !ok || len(items) == 0 || items[0] == nil {
		return nil
	}
	avatar := items[0].(map[string]interface{})
	set := func(attr string) bool {
		if !d.NewValueKnown("avatar.0." + attr) {
			return true
		}
		switch v := avatar[attr].(type) {
		case string:
			return v != ""
		case int:
			return v != 0
		}
		return false
	}
	if !d.NewValueKnown("avatar.0.type") {
		return nil
	}
	switch avatar["type"] {
	case "simple":
		if !set("symbol_id") {
			return fmt.Errorf("avatar.symbol_id is required when avatar.type is \"simple\"")
		}
		if set("image_content") || set("image_content_format") {
			return fmt.Errorf("avatar.image_content and avatar.image_content_format can only be set when avatar.type is \"image\"")
		}
	case "image":
		if !set("image_content") || !set("image_content_format") {
			return fmt.Errorf("avatar.image_content and avatar.image_content_format are required when avatar.type is \"image\"")
		}
		if set("symbol_id") {
			return fmt.Errorf("avatar.symbol_id can only be set when avatar.type is \"simple\"")
		}
	}
	return nil
}

func expandDojoAvatar(d *schema.ResourceData) (DojoCreateAvatarRequest, error) {
	items := d.Get("avatar").([]interface{})
	if len(items) == 0 || items[0] == nil {
		return DojoCreateAvatarRequest{}, fmt.Errorf("avatar is required")
	}
	m := items[0].(map[string]interface{})
	req := DojoCreateAvatarRequest{
		Type:    m["type"].(string),
		BgColor: m["bg_color"].(string),
	}
	switch req.Type {
	case "simple":
		symbolId := m["symbol_id"].(int)
		if symbolId == 0 {
			return req, fmt.Errorf("avatar.symbol_id is required when avatar.type is \"simple\"")
		}
		req.SymbolId = &symbolId
	case "image":
		req.ContentFormat = m["image_content_format"].(string)
		req.Content = m["image_content"].(string)
		if req.ContentFormat == "" || req.Content == "" {
			return req, fmt.Errorf("avatar.image_content_format and avatar.image_content are required when avatar.type is \"image\"")
		}
	}
	return req, nil
}

// flattenDojoAvatar keeps the uploaded image from the previous state, because the API never returns it.
func flattenDojoAvatar(avatar DojoAvatar, previous []interface{}) []interface{} {
	m := map[string]interface{}{
		"type":      strings.ToLower(avatar.Type),
		"bg_color":  avatar.BgColor,
		"symbol_id": int(avatar.SymbolId),
		"image_url": avatar.ImageUrl,
	}
	if len(previous) > 0 && previous[0] != nil {
		prev := previous[0].(map[string]interface{})
		m["image_content_format"] = prev["image_content_format"]
		m["image_content"] = prev["image_content"]
	}
	return []interface{}{m}
}

func resourceSumologicDojoAgentCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	avatar, err := expandDojoAvatar(d)
	if err != nil {
		return err
	}
	profile, err := c.CreateDojoAgentProfile(DojoCreateAgentProfileRequest{
		Name:         d.Get("name").(string),
		Description:  d.Get("description").(string),
		Tags:         dojoStringSet(d.Get("tags")),
		NewAvatar:    avatar,
		BaseTemplate: d.Get("base_template").(string),
		Enabled:      dojoOptionalBool(d, "enabled"),
		Learnings:    dojoOptionalBool(d, "learnings"),
	})
	if err != nil {
		return err
	}
	d.SetId(profile.Id)
	return resourceSumologicDojoAgentRead(d, meta)
}

func resourceSumologicDojoAgentRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	profile, err := c.GetDojoAgentProfile(d.Id())
	if err != nil {
		return err
	}
	if profile == nil {
		log.Printf("[WARN] Dojo agent (%s) not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}

	d.Set("name", profile.Name)
	d.Set("description", profile.Description)
	d.Set("tags", profile.Tags)
	d.Set("base_template", profile.BaseTemplate)
	if profile.Enabled != nil {
		d.Set("enabled", *profile.Enabled)
	}
	if profile.Learnings != nil {
		d.Set("learnings", *profile.Learnings)
	}
	d.Set("is_system_profile", profile.IsSystemProfile)
	d.Set("avatar", flattenDojoAvatar(profile.Avatar, d.Get("avatar").([]interface{})))
	return nil
}

func resourceSumologicDojoAgentUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	req := DojoUpdateAgentProfileRequest{}
	if d.HasChange("name") {
		req.Name = strPtr(d.Get("name").(string))
	}
	if d.HasChange("description") {
		req.Description = strPtr(d.Get("description").(string))
	}
	if d.HasChange("tags") {
		tags := dojoStringSet(d.Get("tags"))
		req.Tags = &tags
	}
	if d.HasChange("base_template") {
		req.BaseTemplate = strPtr(d.Get("base_template").(string))
	}
	if d.HasChange("enabled") {
		req.Enabled = dojoOptionalBool(d, "enabled")
	}
	if d.HasChange("learnings") {
		req.Learnings = dojoOptionalBool(d, "learnings")
	}
	if d.HasChange("avatar") {
		avatar, err := expandDojoAvatar(d)
		if err != nil {
			return err
		}
		req.NewAvatar = &avatar
	}

	if _, err := c.UpdateDojoAgentProfile(d.Id(), req); err != nil {
		return err
	}
	return resourceSumologicDojoAgentRead(d, meta)
}

func resourceSumologicDojoAgentDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	err := c.DeleteDojoAgentProfile(d.Id())
	return dojoDeleteOrGone(err, func() (bool, error) {
		profile, getErr := c.GetDojoAgentProfile(d.Id())
		return profile == nil, getErr
	})
}
