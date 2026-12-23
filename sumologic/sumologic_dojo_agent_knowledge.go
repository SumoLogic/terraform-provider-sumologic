package sumologic

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// Agent knowledge: knowledge sources (synchronous), knowledge documents (asynchronous indexing via jobs),
// skills and the single per-agent instruction. All under v1/dojo/agent/{agent_id}/...

// ---- Knowledge sources ----

// ContentFormat is one of text, pdf, csv, md, txt. For anything but text, Content is the base64-encoded file.
type DojoKnowledgeSource struct {
	Id            string `json:"id"`
	Title         string `json:"title"`
	ContentFormat string `json:"contentFormat"`
	Content       string `json:"content"`
	AgentId       string `json:"agentId"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type DojoCreateKnowledgeRequest struct {
	Title         string `json:"title"`
	ContentFormat string `json:"contentFormat"`
	Content       string `json:"content"`
}

// DojoUpdateKnowledgeRequest only sends the fields that are set (non-nil).
type DojoUpdateKnowledgeRequest struct {
	Title         *string `json:"title,omitempty"`
	ContentFormat *string `json:"contentFormat,omitempty"`
	Content       *string `json:"content,omitempty"`
}

type dojoListKnowledgeSourcesResponse struct {
	Status                  string                `json:"status"`
	KnowledgeSources        []DojoKnowledgeSource `json:"knowledgeSources"`
	IsKnowledgeConfigurable bool                  `json:"isKnowledgeConfigurable"`
	IsAsyncIndexingEnabled  bool                  `json:"isAsyncIndexingEnabled"`
}

func (s *Client) CreateDojoKnowledgeSource(agentId string, req DojoCreateKnowledgeRequest) (*DojoKnowledgeSource, error) {
	var out DojoKnowledgeSource
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/knowledge_source", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) ListDojoKnowledgeSources(agentId string) ([]DojoKnowledgeSource, error) {
	var resp dojoListKnowledgeSourcesResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/knowledge_sources", dojoBasePath, agentId), &resp); err != nil {
		return nil, err
	}
	return resp.KnowledgeSources, nil
}

// GetDojoKnowledgeSource returns nil, nil if it does not exist.
func (s *Client) GetDojoKnowledgeSource(agentId, sourceId string) (*DojoKnowledgeSource, error) {
	var out DojoKnowledgeSource
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/knowledge_source/%s", dojoBasePath, agentId, sourceId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (s *Client) UpdateDojoKnowledgeSource(agentId, sourceId string, req DojoUpdateKnowledgeRequest) (*DojoKnowledgeSource, error) {
	var out DojoKnowledgeSource
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s/knowledge_source/%s", dojoBasePath, agentId, sourceId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) DeleteDojoKnowledgeSource(agentId, sourceId string) error {
	return s.dojoDelete(fmt.Sprintf("%s/agent/%s/knowledge_source/%s", dojoBasePath, agentId, sourceId), nil)
}

// ---- Knowledge documents ----

const (
	DojoJobStatusQueued    = "QUEUED"
	DojoJobStatusRunning   = "RUNNING"
	DojoJobStatusSucceeded = "SUCCEEDED"
	DojoJobStatusFailed    = "FAILED"
)

// dojoJobPollInterval is how often WaitForDojoKnowledgeDocumentJob polls. A variable so tests can shorten it.
var dojoJobPollInterval = 2 * time.Second

type DojoKnowledgeDocumentJob struct {
	DocumentId   string `json:"documentId,omitempty"`
	JobId        string `json:"jobId"`
	Op           string `json:"op"` // CREATE, UPDATE or DELETE
	Status       string `json:"status"`
	ErrorKind    string `json:"errorKind,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	CreatedAt    string `json:"createdAt"`
	FinishedAt   string `json:"finishedAt,omitempty"`
}

// IsFinal reports whether the job reached SUCCEEDED or FAILED.
func (j *DojoKnowledgeDocumentJob) IsFinal() bool {
	return j.Status == DojoJobStatusSucceeded || j.Status == DojoJobStatusFailed
}

type DojoKnowledgeDocument struct {
	Id            string                    `json:"id"`
	Title         string                    `json:"title"`
	ContentFormat string                    `json:"contentFormat"`
	Content       string                    `json:"content"`
	AgentId       string                    `json:"agentId"`
	CreatedAt     string                    `json:"createdAt"`
	UpdatedAt     string                    `json:"updatedAt"`
	LatestJob     *DojoKnowledgeDocumentJob `json:"latestJob,omitempty"`
}

type dojoListKnowledgeDocumentsResponse struct {
	KnowledgeDocuments      []DojoKnowledgeDocument `json:"knowledgeDocuments"`
	IsKnowledgeConfigurable bool                    `json:"isKnowledgeConfigurable"`
	IsAsyncIndexingEnabled  bool                    `json:"isAsyncIndexingEnabled"`
}

// CreateDojoKnowledgeDocument starts indexing; poll the returned job (see WaitForDojoKnowledgeDocumentJob).
func (s *Client) CreateDojoKnowledgeDocument(agentId string, req DojoCreateKnowledgeRequest) (*DojoKnowledgeDocumentJob, error) {
	var out DojoKnowledgeDocumentJob
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/knowledge_document", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) ListDojoKnowledgeDocuments(agentId string) ([]DojoKnowledgeDocument, error) {
	var resp dojoListKnowledgeDocumentsResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/knowledge_documents", dojoBasePath, agentId), &resp); err != nil {
		return nil, err
	}
	return resp.KnowledgeDocuments, nil
}

// GetDojoKnowledgeDocument returns nil, nil if it does not exist.
func (s *Client) GetDojoKnowledgeDocument(agentId, documentId string) (*DojoKnowledgeDocument, error) {
	var out DojoKnowledgeDocument
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/knowledge_document/%s", dojoBasePath, agentId, documentId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// UpdateDojoKnowledgeDocument starts re-indexing; the API answers 409 while the document has a non-final job.
func (s *Client) UpdateDojoKnowledgeDocument(agentId, documentId string, req DojoUpdateKnowledgeRequest) (*DojoKnowledgeDocumentJob, error) {
	var out DojoKnowledgeDocumentJob
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s/knowledge_document/%s", dojoBasePath, agentId, documentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDojoKnowledgeDocument starts the removal; the document stays until the returned job succeeds.
func (s *Client) DeleteDojoKnowledgeDocument(agentId, documentId string) (*DojoKnowledgeDocumentJob, error) {
	var out DojoKnowledgeDocumentJob
	if err := s.dojoDelete(fmt.Sprintf("%s/agent/%s/knowledge_document/%s", dojoBasePath, agentId, documentId), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDojoKnowledgeDocumentJob returns nil, nil if the job does not exist.
func (s *Client) GetDojoKnowledgeDocumentJob(agentId, jobId string) (*DojoKnowledgeDocumentJob, error) {
	var out DojoKnowledgeDocumentJob
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/knowledge_document_job/%s", dojoBasePath, agentId, jobId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// WaitForDojoKnowledgeDocumentJob polls the job until it succeeds, fails, or the timeout elapses.
// A FAILED job is returned together with an error carrying its message. On a timeout the last job seen is returned.
func (s *Client) WaitForDojoKnowledgeDocumentJob(agentId, jobId string, timeout time.Duration) (*DojoKnowledgeDocumentJob, error) {
	return s.waitForDojoKnowledgeDocumentJob(context.Background(), agentId, jobId, timeout)
}

func (s *Client) waitForDojoKnowledgeDocumentJob(ctx context.Context, agentId, jobId string, timeout time.Duration) (*DojoKnowledgeDocumentJob, error) {
	// The SDK returns no result on a timeout, so the last job seen is kept here.
	var last *DojoKnowledgeDocumentJob
	conf := &retry.StateChangeConf{
		Pending: []string{DojoJobStatusQueued, DojoJobStatusRunning},
		Target:  []string{DojoJobStatusSucceeded},
		Timeout: timeout,
		// A fixed interval rather than the SDK's backoff: the job is short and the caller waits on it.
		PollInterval: dojoJobPollInterval,
		Refresh: func() (interface{}, string, error) {
			job, err := s.GetDojoKnowledgeDocumentJob(agentId, jobId)
			if err != nil {
				return nil, "", err
			}
			if job == nil {
				// Returned as an error: a nil result would be retried as "not found yet" 20 times.
				return nil, "", fmt.Errorf("knowledge document job %s not found", jobId)
			}
			last = job
			if job.Status == DojoJobStatusFailed {
				return job, job.Status, fmt.Errorf("knowledge document job %s failed (%s): %s", jobId, job.ErrorKind, job.ErrorMessage)
			}
			return job, job.Status, nil
		},
	}
	if _, err := conf.WaitForStateContext(ctx); err != nil {
		return last, err
	}
	return last, nil
}

type DojoSummarizeKnowledgeResponse struct {
	ConversationId string `json:"conversationId"`
	QuestionId     string `json:"questionId"`
}

// SummarizeDojoKnowledge starts a conversation that summarizes the agent's knowledge learnings.
func (s *Client) SummarizeDojoKnowledge(agentId string) (*DojoSummarizeKnowledgeResponse, error) {
	var out DojoSummarizeKnowledgeResponse
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/knowledge/summarization", dojoBasePath, agentId), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Skills ----

type DojoSkill struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content,omitempty"`
	AgentId     string `json:"agentId"`
	Origin      string `json:"origin"` // "user" or "sumologic" (read-only)
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type DojoCreateSkillRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
}

// DojoUpdateSkillRequest only sends the fields that are set (non-nil).
type DojoUpdateSkillRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Content     *string `json:"content,omitempty"`
}

type dojoListSkillsResponse struct {
	Status string      `json:"status"`
	Skills []DojoSkill `json:"skills"`
}

func (s *Client) CreateDojoSkill(agentId string, req DojoCreateSkillRequest) (*DojoSkill, error) {
	var out DojoSkill
	if err := s.dojoPost(fmt.Sprintf("%s/agent/%s/skill", dojoBasePath, agentId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) ListDojoSkills(agentId string) ([]DojoSkill, error) {
	var resp dojoListSkillsResponse
	if _, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/skills", dojoBasePath, agentId), &resp); err != nil {
		return nil, err
	}
	return resp.Skills, nil
}

// GetDojoSkill returns nil, nil if it does not exist.
func (s *Client) GetDojoSkill(agentId, skillId string) (*DojoSkill, error) {
	var out DojoSkill
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/skill/%s", dojoBasePath, agentId, skillId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (s *Client) UpdateDojoSkill(agentId, skillId string, req DojoUpdateSkillRequest) (*DojoSkill, error) {
	var out DojoSkill
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s/skill/%s", dojoBasePath, agentId, skillId), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Client) DeleteDojoSkill(agentId, skillId string) error {
	return s.dojoDelete(fmt.Sprintf("%s/agent/%s/skill/%s", dojoBasePath, agentId, skillId), nil)
}

// ---- Instruction ----

type DojoInstruction struct {
	AgentId   string `json:"agentId"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type dojoUpdateInstructionRequest struct {
	Content string `json:"content"`
}

// GetDojoInstruction returns the agent's single instruction (empty until first updated).
func (s *Client) GetDojoInstruction(agentId string) (*DojoInstruction, error) {
	var out DojoInstruction
	found, err := s.dojoGet(fmt.Sprintf("%s/agent/%s/instruction", dojoBasePath, agentId), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

// UpdateDojoInstruction replaces the instruction; an empty string clears it.
func (s *Client) UpdateDojoInstruction(agentId, content string) (*DojoInstruction, error) {
	var out DojoInstruction
	if err := s.dojoPut(fmt.Sprintf("%s/agent/%s/instruction", dojoBasePath, agentId), dojoUpdateInstructionRequest{Content: content}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
