package sumologic

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var dojoTriggerEventTypes = []string{"sumoAlert", "insight", "webhook", "cron"}

var dojoTriggerOperators = []string{
	"eq", "neq", "gt", "gte", "lt", "lte", "in", "notIn", "contains", "notContains",
	"containsSubstring", "startsWith", "endsWith", "exists", "notExists",
}

// NOTE: custom tasks are not generally available yet. Until Sumo Logic enables them for an organization, creating
// a task fails with dojo:feature_not_enabled, so this resource has no acceptance test.
func resourceSumologicDojoAgentTask() *schema.Resource {
	return &schema.Resource{
		Create:   resourceSumologicDojoAgentTaskCreate,
		Read:     resourceSumologicDojoAgentTaskRead,
		Update:   resourceSumologicDojoAgentTaskUpdate,
		Delete:   resourceSumologicDojoAgentTaskDelete,
		Importer: dojoCompositeImporter(""),

		Schema: map[string]*schema.Schema{
			"agent_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 256),
			},
			"instruction": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 12000),
			},
			"enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"trigger": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"event_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(dojoTriggerEventTypes, false),
						},
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  true,
						},
						"mode": {
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "include",
							ValidateFunc: validation.StringInSlice([]string{"include", "exclude"}, false),
						},
						"clause": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"condition": {
										Type:     schema.TypeList,
										Required: true,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"subject": {
													Type:     schema.TypeString,
													Required: true,
												},
												"operator": {
													Type:         schema.TypeString,
													Required:     true,
													ValidateFunc: validation.StringInSlice(dojoTriggerOperators, false),
												},
												"value": {
													Type:             schema.TypeString,
													Optional:         true,
													Description:      "JSON encoded value",
													ValidateFunc:     validation.StringIsJSON,
													DiffSuppressFunc: dojoJSONValuesEqual,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"task_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"task_type": {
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

// dojoJSONValuesEqual reports whether two condition values are the same JSON value. The value is read back from the
// API as Go re-encodes it, which drops whitespace, sorts object keys, escapes <, > and & and writes 1.0 as 1, so a
// plain string comparison would show a permanent diff. An empty string and null both mean "no value".
func dojoJSONValuesEqual(_, old, new string, _ *schema.ResourceData) bool {
	parse := func(raw string) (interface{}, bool) {
		if strings.TrimSpace(raw) == "" {
			return nil, true
		}
		var v interface{}
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, false
		}
		return v, true
	}
	a, okA := parse(old)
	b, okB := parse(new)
	return okA && okB && reflect.DeepEqual(a, b)
}

// The API takes the right side of a condition as any JSON value, the schema as a JSON string, so that
// strings, numbers, booleans and lists all fit one attribute (jsonencode("x"), jsonencode(5), jsonencode(["a"])).
func expandDojoTriggers(raw []interface{}) ([]DojoTaskTrigger, error) {
	triggers := make([]DojoTaskTrigger, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		trigger := DojoTaskTrigger{
			EventType: m["event_type"].(string),
			Enabled:   m["enabled"].(bool),
			Condition: DojoTaskTriggerCondition{Mode: m["mode"].(string), Clauses: [][]DojoTaskLeafCondition{}},
		}
		for _, clauseRaw := range m["clause"].([]interface{}) {
			leaves := []DojoTaskLeafCondition{}
			for _, condRaw := range clauseRaw.(map[string]interface{})["condition"].([]interface{}) {
				cm := condRaw.(map[string]interface{})
				leaf := DojoTaskLeafCondition{Subject: cm["subject"].(string), Operator: cm["operator"].(string)}
				if v := cm["value"].(string); v != "" {
					if err := json.Unmarshal([]byte(v), &leaf.Value); err != nil {
						return nil, fmt.Errorf("condition value %q is not valid JSON, use jsonencode(): %v", v, err)
					}
				}
				leaves = append(leaves, leaf)
			}
			trigger.Condition.Clauses = append(trigger.Condition.Clauses, leaves)
		}
		triggers = append(triggers, trigger)
	}
	return triggers, nil
}

func flattenDojoTriggers(triggers []DojoTaskTrigger) ([]interface{}, error) {
	out := make([]interface{}, 0, len(triggers))
	for _, t := range triggers {
		clauses := make([]interface{}, 0, len(t.Condition.Clauses))
		for _, clause := range t.Condition.Clauses {
			conditions := make([]interface{}, 0, len(clause))
			for _, leaf := range clause {
				value := ""
				if leaf.Value != nil {
					b, err := json.Marshal(leaf.Value)
					if err != nil {
						return nil, err
					}
					value = string(b)
				}
				conditions = append(conditions, map[string]interface{}{
					"subject": leaf.Subject, "operator": leaf.Operator, "value": value,
				})
			}
			clauses = append(clauses, map[string]interface{}{"condition": conditions})
		}
		out = append(out, map[string]interface{}{
			"id":         t.Id,
			"event_type": t.EventType,
			"enabled":    t.Enabled,
			"mode":       t.Condition.Mode,
			"clause":     clauses,
		})
	}
	return out, nil
}

func resourceSumologicDojoAgentTaskCreate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId := d.Get("agent_id").(string)
	triggers, err := expandDojoTriggers(d.Get("trigger").([]interface{}))
	if err != nil {
		return err
	}
	enabled := d.Get("enabled").(bool)
	task, err := c.CreateDojoAgentTask(agentId, DojoCreateAgentTaskRequest{
		Name:        d.Get("name").(string),
		Instruction: d.Get("instruction").(string),
		Enabled:     &enabled,
		Triggers:    triggers,
	})
	if err != nil {
		return err
	}
	d.SetId(dojoCompositeId(agentId, task.Id))
	return resourceSumologicDojoAgentTaskRead(d, meta)
}

func resourceSumologicDojoAgentTaskRead(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, taskId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	task, err := c.GetDojoAgentTask(agentId, taskId)
	if err != nil {
		return err
	}
	if task == nil {
		log.Printf("[WARN] Dojo task (%s) not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	triggers, err := flattenDojoTriggers(task.Triggers)
	if err != nil {
		return err
	}
	d.Set("agent_id", agentId)
	d.Set("task_id", task.Id)
	d.Set("name", task.Name)
	d.Set("instruction", task.Instruction)
	d.Set("enabled", task.Enabled)
	d.Set("task_type", task.TaskType)
	d.Set("origin", task.Origin)
	return d.Set("trigger", triggers)
}

func resourceSumologicDojoAgentTaskUpdate(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, taskId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	req := DojoUpdateAgentTaskRequest{}
	changed := false
	if d.HasChange("name") {
		req.Name = strPtr(d.Get("name").(string))
		changed = true
	}
	if d.HasChange("instruction") {
		req.Instruction = strPtr(d.Get("instruction").(string))
		changed = true
	}
	if d.HasChange("trigger") {
		triggers, err := expandDojoTriggers(d.Get("trigger").([]interface{}))
		if err != nil {
			return err
		}
		req.Triggers = &triggers
		changed = true
	}
	if changed {
		if _, err := c.UpdateDojoAgentTask(agentId, taskId, req); err != nil {
			return err
		}
	}
	// The enabled flag has its own endpoint.
	if d.HasChange("enabled") {
		if err := c.ToggleDojoAgentTask(agentId, taskId, d.Get("enabled").(bool)); err != nil {
			return err
		}
	}
	return resourceSumologicDojoAgentTaskRead(d, meta)
}

func resourceSumologicDojoAgentTaskDelete(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*Client)

	agentId, taskId, err := dojoParseCompositeId(d.Id())
	if err != nil {
		return err
	}
	delErr := c.DeleteDojoAgentTask(agentId, taskId)
	return dojoDeleteOrGone(delErr, func() (bool, error) {
		task, getErr := c.GetDojoAgentTask(agentId, taskId)
		return task == nil, getErr
	})
}
