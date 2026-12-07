package sumologic

import (
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceSumologicKinesisLogSource() *schema.Resource {
	kinesisLogSource := resourceSumologicSource()
	kinesisLogSource.Create = resourceSumologicKinesisLogSourceCreate
	kinesisLogSource.Read = resourceSumologicKinesisLogSourceRead
	kinesisLogSource.Update = resourceSumologicKinesisLogSourceUpdate
	kinesisLogSource.Importer = &schema.ResourceImporter{
		State: resourceSumologicSourceImport,
	}

	kinesisLogSource.Schema["content_type"] = &schema.Schema{
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.StringInSlice([]string{"KinesisLog"}, false),
	}

	kinesisLogSource.Schema["message_per_request"] = &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
		Default:  false,
	}
	kinesisLogSource.Schema["url"] = &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
	}
	kinesisLogSource.Schema["authentication"] = &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"type": {
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "NoAuthentication",
					ValidateFunc: validation.StringInSlice([]string{"S3BucketAuthentication", "AWSRoleBasedAuthentication", "NoAuthentication"}, false),
				},
				"access_key": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"secret_key": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"role_arn": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"region": {
					Type:     schema.TypeString,
					Optional: true,
				},
			},
		},
	}

	kinesisLogSource.Schema["path"] = &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"type": {
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "NoPathExpression",
					ValidateFunc: validation.StringInSlice([]string{"KinesisLogPath", "NoPathExpression"}, false),
				},
				"bucket_name": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"path_expression": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"scan_interval": {
					Type:     schema.TypeInt,
					Optional: true,
					// When it is not set, Sumo Logic fills in its own default, which is read back into the state.
					DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
						return new == "" || new == "0"
					},
				},
			},
		},
	}

	return kinesisLogSource
}

func resourceSumologicKinesisLogSourceCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	if d.Id() == "" {
		source, err := resourceToKinesisLogSource(d)
		if err != nil {
			return err
		}

		id, err := c.CreateKinesisLogSource(source, d.Get("collector_id").(int))

		if err != nil {
			return err
		}

		d.SetId(strconv.Itoa(id))
	}

	return resourceSumologicKinesisLogSourceRead(d, meta)
}

func resourceSumologicKinesisLogSourceUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	source, err := resourceToKinesisLogSource(d)
	if err != nil {
		return err
	}

	err = c.UpdateKinesisLogSource(source, d.Get("collector_id").(int))

	if err != nil {
		return err
	}

	return resourceSumologicKinesisLogSourceRead(d, meta)
}

func resourceSumologicKinesisLogSourceRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	id, _ := strconv.Atoi(d.Id())
	source, err := c.GetKinesisLogSource(d.Get("collector_id").(int), id)

	if err != nil {
		return err
	}

	if source == nil {
		log.Printf("[WARN] KinesisLog source not found, removing from state: %v - %v", id, err)
		d.SetId("")

		return nil
	}

	if err := resourceSumologicSourceRead(d, source.Source); err != nil {
		return fmt.Errorf("%s", err)
	}
	d.Set("content_type", source.ContentType)
	d.Set("message_per_request", source.MessagePerRequest)
	d.Set("url", source.URL)

	if err := d.Set("path", flattenKinesisLogPath(source.ThirdPartyRef.Resources, len(d.Get("path").([]interface{})) > 0)); err != nil {
		return fmt.Errorf("error setting path: %s", err)
	}
	currentAuth := d.Get("authentication").([]interface{})
	if err := d.Set("authentication", flattenKinesisLogAuthentication(source.ThirdPartyRef.Resources, currentAuth)); err != nil {
		return fmt.Errorf("error setting authentication: %s", err)
	}

	return nil
}

func resourceToKinesisLogSource(d *schema.ResourceData) (KinesisLogSource, error) {
	source := resourceToSource(d)
	source.Type = "HTTP"

	kinesisLogSource := KinesisLogSource{
		Source:            source,
		MessagePerRequest: d.Get("message_per_request").(bool),
		URL:               d.Get("url").(string),
	}

	authSettings, errAuthSettings := getKinesisLogAuthentication(d)
	if errAuthSettings != nil {
		return kinesisLogSource, errAuthSettings
	}

	pathSettings, errPathSettings := getKinesisLogPathSettings(d)
	if errPathSettings != nil {
		return kinesisLogSource, errPathSettings
	}

	kinesisLogResource := KinesisLogResource{
		ServiceType:    d.Get("content_type").(string),
		Authentication: authSettings,
		Path:           pathSettings,
	}

	kinesisLogSource.ThirdPartyRef.Resources = append(kinesisLogSource.ThirdPartyRef.Resources, kinesisLogResource)

	return kinesisLogSource, nil
}

func getKinesisLogPathSettings(d *schema.ResourceData) (KinesisLogPath, error) {
	pathSettings := KinesisLogPath{}
	paths := d.Get("path").([]interface{})
	if len(paths) > 0 {
		path := paths[0].(map[string]interface{})
		switch pathType := path["type"].(string); pathType {
		case "KinesisLogPath":
			pathSettings.Type = "KinesisLogPath"
			pathSettings.BucketName = path["bucket_name"].(string)
			pathSettings.PathExpression = path["path_expression"].(string)
			pathSettings.ScanInterval = path["scan_interval"].(int)
		case "NoPathExpression":
			pathSettings.Type = "NoPathExpression"
		default:
			errorMessage := fmt.Sprintf("[ERROR] Unknown resourceType in path: %v", pathType)
			log.Print(errorMessage)
			return pathSettings, errors.New(errorMessage)
		}
	} else {
		pathSettings.Type = "NoPathExpression"
	}
	return pathSettings, nil
}

func getKinesisLogAuthentication(d *schema.ResourceData) (PollingAuthentication, error) {
	auths := d.Get("authentication").([]interface{})
	authSettings := PollingAuthentication{}

	if len(auths) > 0 {
		auth := auths[0].(map[string]interface{})
		switch authType := auth["type"].(string); authType {
		case "S3BucketAuthentication":
			authSettings.Type = "S3BucketAuthentication"
			authSettings.AwsID = auth["access_key"].(string)
			authSettings.AwsKey = auth["secret_key"].(string)
			if auth["region"] != nil {
				authSettings.Region = auth["region"].(string)
			}
		case "AWSRoleBasedAuthentication":
			authSettings.Type = "AWSRoleBasedAuthentication"
			authSettings.RoleARN = auth["role_arn"].(string)
			if auth["region"] != nil {
				authSettings.Region = auth["region"].(string)
			}
		case "NoAuthentication":
			authSettings.Type = "NoAuthentication"
		default:
			errorMessage := fmt.Sprintf("[ERROR] Unknown authType: %v", authType)
			log.Print(errorMessage)
			return authSettings, errors.New(errorMessage)
		}
	} else {
		authSettings.Type = "NoAuthentication"
	}

	return authSettings, nil
}

// flattenKinesisLogPath converts the path of the source's first third party resource into the shape of the
// "path" block. A source without S3 replay comes back from the API as "NoPathExpression" (or with no path at
// all), which is the same as not having the block, so no block is written unless the configuration already has
// one. Otherwise users who never set "path" would see a permanent diff.
func flattenKinesisLogPath(resources []KinesisLogResource, configHasBlock bool) []map[string]interface{} {
	// A source without S3 replay can come back from the API without any third party resource.
	var path KinesisLogPath
	if len(resources) > 0 {
		path = resources[0].Path
	}
	if (path.Type == "" || path.Type == "NoPathExpression") && !configHasBlock {
		return nil
	}
	if path.Type == "" {
		// No path means the same as "NoPathExpression", which is what the schema defaults to.
		path.Type = "NoPathExpression"
	}
	return []map[string]interface{}{{
		"type":            path.Type,
		"bucket_name":     path.BucketName,
		"path_expression": path.PathExpression,
		"scan_interval":   path.ScanInterval,
	}}
}

// flattenKinesisLogAuthentication converts the authentication of the source's first third party resource into the
// shape of the "authentication" block. Credentials (access_key, secret_key) are never written from the API
// response; they keep the values from the current state, which come from the configuration. As with the path, an
// unset authentication ("NoAuthentication") produces no block unless the configuration already has one.
func flattenKinesisLogAuthentication(resources []KinesisLogResource, current []interface{}) []map[string]interface{} {
	// A source without S3 replay can come back from the API without any third party resource.
	var auth PollingAuthentication
	if len(resources) > 0 {
		auth = resources[0].Authentication
	}
	if (auth.Type == "" || auth.Type == "NoAuthentication") && len(current) == 0 {
		return nil
	}
	if auth.Type == "" {
		// No authentication means the same as "NoAuthentication".
		auth.Type = "NoAuthentication"
	}
	accessKey, secretKey := "", ""
	if len(current) > 0 {
		if m, ok := current[0].(map[string]interface{}); ok {
			accessKey, _ = m["access_key"].(string)
			secretKey, _ = m["secret_key"].(string)
		}
	}
	return []map[string]interface{}{{
		"type":       auth.Type,
		"access_key": accessKey,
		"secret_key": secretKey,
		"role_arn":   auth.RoleARN,
		"region":     auth.Region,
	}}
}
