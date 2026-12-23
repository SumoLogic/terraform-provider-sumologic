package sumologic

import (
	"fmt"
	"net/url"
)

// Agent tasks and their triggers: v1/dojo/agent/{agent_id}/tasks, v1/dojo/agent/{agent_id}/task/{taskId},
// v1/dojo/tasks, v1/dojo/task-templates, v1/dojo/trigger-schema.

// A trigger condition is in disjunctive normal form: it is satisfied if any clause is satisfied,
// and a clause is satisfied if all of its leaves are.

// DojoTaskLeafCondition: Operator is one of eq, neq, gt, gte, lt, lte, in, notIn, contains, notContains,
// containsSubstring, startsWith, endsWith, exists, notExists. Value must be absent for exists/notExists
// and an array for in/notIn.
type DojoTaskLeafCondition struct {
	Subject  string      `json:"subject"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value,omitempty"`
}

// DojoTaskTriggerCondition: Mode is include or exclude.
type DojoTaskTriggerCondition struct {
	Mode    string                    `json:"mode"`
	Clauses [][]DojoTaskLeafCondition `json:"clauses"`
}

// DojoTaskTrigger: EventType is one of sumoAlert, insight, webhook, cron.
type DojoTaskTrigger struct {
	Id        string                   `json:"id,omitempty"`
	EventType string                   `json:"eventType"`
	Condition DojoTaskTriggerCondition `json:"condition"`
	Enabled   bool                     `json:"enabled"`
}

// DojoAgentTask: Origin is user or system; TaskType is custom for user tasks.
type DojoAgentTask struct {
	Id             string            `json:"id"`
	AgentId        string            `json:"agentId"`
	Name           string            `json:"name"`
	Instruction    string            `json:"instruction,omitempty"`
	TaskType       string            `json:"taskType"`
	Origin         string            `json:"origin,omitempty"`
	TaskTemplateId string            `json:"taskTemplateId,omitempty"`
	Enabled        bool              `json:"enabled"`
	Triggers       []DojoTaskTrigger `json:"triggers"`
	CreatedBy      string            `json:"createdBy,omitempty"`
	CreatedByName  string            `json:"createdByName,omitempty"`
	UpdatedAt      string            `json:"updatedAt,omitempty"`
	LastRun        string            `json:"lastRun,omitempty"`
}

type DojoCreateAgentTaskRequest struct {
	Name        string            `json:"name"`
	Instruction string            `json:"instruction"`
	Enabled     *bool             `json:"enabled,omitempty"`
	Triggers    []DojoTaskTrigger `json:"triggers,omitempty"`
}

// DojoUpdateAgentTaskRequest only sends the fields that are set. Triggers, when non-nil, replaces all
// triggers of the task (a pointer to an empty slice removes them all). Use ToggleDojoAgentTask for enabled.
type DojoUpdateAgentTaskRequest struct {
	Name        *string            `json:"name,omitempty"`
	Instruction *string            `json:"instruction,omitempty"`
	Triggers    *[]DojoTaskTrigger `json:"triggers,omitempty"`
}

type dojoListAgentTasksResponse struct {
	Status string          `json:"status"`
	Tasks  []DojoAgentTask `json:"tasks"`
}

type dojoListAllTasksResponse struct {
	Status string          `json:"status"`
	Tasks  []DojoAgentTask `json:"tasks"`
	Count  int             `json:"count"`
	Next   string          `json:"next,omitempty"`
}

type dojoToggleTaskRequest struct {
	Enabled bool `json:"enabled"`
}

func dojoTaskPath(agentId, taskId string) string {
	return fmt.Sprintf("%s/agent/%s/task/%s", dojoBasePath, agentId, taskId)
}

func (s *Client) CreateDojoAgentTask(agentId string, req DojoCreateAgentTaskRequest) (*DojoAgentTask, error) {
	var out DojoAgentTask
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/tasks", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) ListDojoAgentTasks(agentId string) ([]DojoAgentTask, error) {
	var resp dojoListAgentTasksResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/tasks", dojoBasePath, agentId), &resp); err != nil {
		return nil, err
	}
	return resp.Tasks, nil
}

// ListAllDojoTasks lists the tasks of every agent the caller can use, following pagination.
// q, when not empty, keeps the tasks whose name contains it.
func (s *Client) ListAllDojoTasks(q string) ([]DojoAgentTask, error) {
	var all []DojoAgentTask
	next := ""
	for {
		params := url.Values{}
		params.Set("limit", "100")
		if q != "" {
			params.Set("q", q)
		}
		if next != "" {
			params.Set("next", next)
		}
		var resp dojoListAllTasksResponse
		if _, err := s.dojoGet(fmt.Sprintf("%s/tasks?%s", dojoBasePath, params.Encode()), &resp); err != nil {
			return nil, err
		}
		all = append(all, resp.Tasks...)
		if resp.Next == "" {
			return all, nil
		}
		next = resp.Next
	}
}

// GetDojoAgentTask returns nil, nil if it does not exist.
func (s *Client) GetDojoAgentTask(agentId, taskId string) (*DojoAgentTask, error) {
	var out DojoAgentTask
	found, err := s.dojoGet(dojoTaskPath(agentId, taskId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (s *Client) UpdateDojoAgentTask(agentId, taskId string, req DojoUpdateAgentTaskRequest) (*DojoAgentTask, error) {
	var out DojoAgentTask
	if err := s.dojoPut(dojoTaskPath(agentId, taskId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) DeleteDojoAgentTask(agentId, taskId string) error {
	return s.dojoDelete(dojoTaskPath(agentId, taskId), nil)
}

// ToggleDojoAgentTask enables or disables a task.
func (s *Client) ToggleDojoAgentTask(agentId, taskId string, enabled bool) error {
	return s.dojoPut(dojoTaskPath(agentId, taskId)+"/toggle", dojoToggleTaskRequest{Enabled: enabled}, nil)
}

// ---- Task templates ----

type DojoTaskTemplate struct {
	Id              string            `json:"id"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	AgentId         string            `json:"agentId"`
	TemplateId      string            `json:"templateId,omitempty"`
	IncludesSkill   bool              `json:"includesSkill,omitempty"`
	Category        *string           `json:"category,omitempty"`
	DefaultEnabled  bool              `json:"defaultEnabled"`
	DefaultTriggers []DojoTaskTrigger `json:"defaultTriggers"`
}

type dojoListTaskTemplatesResponse struct {
	Status string             `json:"status"`
	Tasks  []DojoTaskTemplate `json:"tasks"`
}

type DojoAttachTaskTemplateRequest struct {
	TaskTemplateId string `json:"taskTemplateId"`
	Instruction    string `json:"instruction,omitempty"`
	Name           string `json:"name,omitempty"`
	// RequestId makes the attach idempotent: repeating it creates no second task.
	RequestId string `json:"requestId,omitempty"`
	// Enabled and Triggers default to the template's defaults when nil. An empty non-nil Triggers means none.
	Enabled  *bool             `json:"enabled,omitempty"`
	Triggers []DojoTaskTrigger `json:"triggers,omitempty"`
}

func (s *Client) ListDojoTaskTemplates() ([]DojoTaskTemplate, error) {
	var resp dojoListTaskTemplatesResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/task-templates", dojoBasePath), &resp); err != nil {
		return nil, err
	}
	return resp.Tasks, nil
}

// AttachDojoTaskTemplate creates a task of the agent from a task template (at most 10 tasks per agent).
func (s *Client) AttachDojoTaskTemplate(agentId string, req DojoAttachTaskTemplateRequest) (*DojoAgentTask, error) {
	var out DojoAgentTask
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/task-templates", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Trigger schema ----

type DojoTriggerAllowedValue struct {
	Label string      `json:"label,omitempty"`
	Value interface{} `json:"value"`
}

type DojoTriggerFieldCondition struct {
	Field         string                    `json:"field"`
	FieldType     string                    `json:"fieldType"`
	DisplayName   string                    `json:"displayName"`
	Description   string                    `json:"description"`
	Operators     []string                  `json:"operators"`
	AllowedValues []DojoTriggerAllowedValue `json:"allowedValues,omitempty"`
}

type DojoTriggerEventSchema struct {
	EventType string                      `json:"eventType"`
	Fields    []DojoTriggerFieldCondition `json:"fields"`
}

type dojoTriggerSchemaResponse struct {
	Status string                   `json:"status"`
	Events []DojoTriggerEventSchema `json:"events"`
}

// GetDojoTriggerSchema lists what a trigger can test per event type. eventType (sumoAlert, insight,
// webhook or cron) restricts the result to one type; empty means all.
func (s *Client) GetDojoTriggerSchema(eventType string) ([]DojoTriggerEventSchema, error) {
	path := fmt.Sprintf("%s/trigger-schema", dojoBasePath)
	if eventType != "" {
		path += "?eventType=" + url.QueryEscape(eventType)
	}
	var resp dojoTriggerSchemaResponse
	if _, err := s.dojoGet(path, &resp); err != nil {
		return nil, err
	}
	return resp.Events, nil
}

// ---- Manual trigger ----

type DojoTriggerTaskTypeResponse struct {
	Status         string `json:"status"` // triggered, alreadyRunning or alreadyCompleted
	ConversationId string `json:"conversationId"`
	QuestionId     string `json:"questionId,omitempty"`
}

type dojoTriggerTaskTypeRequest struct {
	EventId string `json:"eventId"`
}

// TriggerDojoAgentTaskType starts one run of the agent for taskType ("rca" for an alert,
// "siem_investigation" for an insight) on the given alert or insight ID.
func (s *Client) TriggerDojoAgentTaskType(agentId, taskType, eventId string) (*DojoTriggerTaskTypeResponse, error) {
	var out DojoTriggerTaskTypeResponse
	path := fmt.Sprintf("%s/agent/%s/task-types/%s/trigger", dojoBasePath, agentId, taskType)
	if err := s.dojoPost(path, dojoTriggerTaskTypeRequest{EventId: eventId}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
