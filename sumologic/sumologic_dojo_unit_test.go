package sumologic

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// These tests run the Dojo API wrappers against a fake HTTP server, so they need no credentials.
// The live lifecycle test in sumologic_dojo_acc_test.go calls the real API.

type dojoRecordedRequest struct {
	Method string
	URI    string // path and query
	Body   string
}

type dojoFakeRoute struct {
	status int
	body   string
}

type dojoFakeApi struct {
	mu       sync.Mutex
	routes   map[string][]dojoFakeRoute // "METHOD /path?query" -> responses, the last one repeats
	requests []dojoRecordedRequest
}

func newDojoFakeApi() *dojoFakeApi {
	return &dojoFakeApi{routes: map[string][]dojoFakeRoute{}}
}

// on registers the responses for a request; successive calls get successive responses.
func (f *dojoFakeApi) on(method, uri string, responses ...dojoFakeRoute) {
	f.routes[method+" "+uri] = responses
}

func ok(body string) dojoFakeRoute { return dojoFakeRoute{200, body} }

func (f *dojoFakeApi) client(t *testing.T) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(server.Close)
	client, err := NewClient("id", "key", "", "us2", server.URL, false)
	if err != nil {
		t.Fatalf("could not create client: %v", err)
	}
	return client
}

func (f *dojoFakeApi) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	f.requests = append(f.requests, dojoRecordedRequest{r.Method, r.URL.RequestURI(), string(body)})

	w.Header().Set("Content-Type", "application/json")
	key := r.Method + " " + r.URL.RequestURI()
	responses, found := f.routes[key]
	if !found || len(responses) == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"errors":[{"code":"not_found","message":"no route"}]}`))
		return
	}
	resp := responses[0]
	if len(responses) > 1 {
		f.routes[key] = responses[1:]
	}
	w.WriteHeader(resp.status)
	w.Write([]byte(resp.body))
}

// lastWrite returns the last non-GET request. Client.Put first issues a GET for the ETag, which tests don't care about.
func (f *dojoFakeApi) lastWrite(t *testing.T) dojoRecordedRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.requests) - 1; i >= 0; i-- {
		if f.requests[i].Method != http.MethodGet {
			return f.requests[i]
		}
	}
	t.Fatalf("no write request was made, requests: %v", f.requests)
	return dojoRecordedRequest{}
}

func (f *dojoFakeApi) count(method, uri string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, r := range f.requests {
		if r.Method == method && r.URI == uri {
			n++
		}
	}
	return n
}

func assertRequest(t *testing.T, got dojoRecordedRequest, method, uri string, wantBody interface{}) {
	t.Helper()
	if got.Method != method || got.URI != uri {
		t.Fatalf("expected %s %s, got %s %s", method, uri, got.Method, got.URI)
	}
	if wantBody == nil {
		return
	}
	var gotJSON, wantJSON interface{}
	if err := json.Unmarshal([]byte(got.Body), &gotJSON); err != nil {
		t.Fatalf("request body is not JSON: %q", got.Body)
	}
	wantBytes, _ := json.Marshal(wantBody)
	json.Unmarshal(wantBytes, &wantJSON)
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Fatalf("expected body %s, got %s", wantBytes, got.Body)
	}
}

func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDojoAgentProfile(t *testing.T) {
	f := newDojoFakeApi()
	profileJSON := `{"id":"A1","name":"Bot","description":"d","tags":["x"],"avatar":{"type":"simple","symbolId":1,"bgColor":"#FF5C5D"},
		"enabled":true,"learnings":false,"configurability":{"core":true,"knowledge":true,"connectedSystem":true,"trigger":true,"skill":true,"instruction":true},
		"permissions":["use","manage"]}`
	f.on("GET", "/v1/dojo/agent/A1", ok(profileJSON))
	f.on("GET", "/v1/dojo/agents", ok(`{"status":"ok","profiles":[`+profileJSON+`]}`))
	f.on("POST", "/v1/dojo/agents", ok(profileJSON))
	f.on("PUT", "/v1/dojo/agent/A1", ok(profileJSON))
	f.on("DELETE", "/v1/dojo/agent/A1", ok(`{"status":"Ok"}`))
	f.on("GET", "/v1/dojo/avatar?id=1", ok(`{"type":"simple","symbolId":1,"bgColor":"#000000"}`))
	f.on("GET", "/v1/dojo/avatars", ok(`{"status":"ok","avatars":[{"type":"simple","symbolId":1,"bgColor":"#000000"}]}`))
	c := f.client(t)

	p, err := c.GetDojoAgentProfile("A1")
	noErr(t, err)
	if p == nil || p.Name != "Bot" || p.Avatar.SymbolId != 1 || p.Learnings == nil || *p.Learnings || !p.Configurability.Skill {
		t.Fatalf("unexpected profile: %+v", p)
	}

	missing, err := c.GetDojoAgentProfile("NOPE")
	noErr(t, err)
	if missing != nil {
		t.Fatalf("expected nil for a 404, got %+v", missing)
	}

	list, err := c.ListDojoAgentProfiles()
	noErr(t, err)
	if len(list) != 1 || list[0].Id != "A1" {
		t.Fatalf("unexpected list: %+v", list)
	}

	symbol := 1
	_, err = c.CreateDojoAgentProfile(DojoCreateAgentProfileRequest{
		Name: "Bot", Description: "d", Tags: []string{"x"},
		NewAvatar: DojoCreateAvatarRequest{Type: "simple", SymbolId: &symbol, BgColor: "#FF5C5D"},
		Enabled:   boolPtr(false),
	})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agents", map[string]interface{}{
		"name": "Bot", "description": "d", "tags": []string{"x"}, "enabled": false,
		"newAvatar": map[string]interface{}{"type": "simple", "symbolId": 1, "bgColor": "#FF5C5D"},
	})

	// Only the fields that are set are sent.
	_, err = c.UpdateDojoAgentProfile("A1", DojoUpdateAgentProfileRequest{Name: strPtr("New"), Learnings: boolPtr(false)})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1", map[string]interface{}{"name": "New", "learnings": false})

	noErr(t, c.DeleteDojoAgentProfile("A1"))
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agent/A1", nil)

	a, err := c.GetDojoAvatar(1)
	noErr(t, err)
	if a == nil || a.BgColor != "#000000" {
		t.Fatalf("unexpected avatar: %+v", a)
	}
	avatars, err := c.ListDojoAvatars()
	noErr(t, err)
	if len(avatars) != 1 {
		t.Fatalf("unexpected avatars: %+v", avatars)
	}
}

func TestDojoErrorsAreReturned(t *testing.T) {
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agents", dojoFakeRoute{403, `{"errors":[{"code":"dojo:forbidden"}]}`})
	f.on("PUT", "/v1/dojo/agent/A1", dojoFakeRoute{409, `{"errors":[{"code":"dojo:agent_disabled"}]}`})
	c := f.client(t)

	if _, err := c.CreateDojoAgentProfile(DojoCreateAgentProfileRequest{Name: "x"}); err == nil || !strings.Contains(err.Error(), "dojo:forbidden") {
		t.Fatalf("expected the API error, got %v", err)
	}
	if _, err := c.UpdateDojoAgentProfile("A1", DojoUpdateAgentProfileRequest{}); err == nil || !strings.Contains(err.Error(), "agent_disabled") {
		t.Fatalf("expected the API error, got %v", err)
	}
}

func TestDojoKnowledgeSource(t *testing.T) {
	f := newDojoFakeApi()
	src := `{"id":"S1","title":"t","contentFormat":"text","content":"hello","agentId":"A1","createdAt":"1","updatedAt":"2"}`
	f.on("POST", "/v1/dojo/agent/A1/knowledge_source", ok(src))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_sources", ok(`{"status":"ok","knowledgeSources":[`+src+`],"isKnowledgeConfigurable":true}`))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_source/S1", ok(src))
	f.on("PUT", "/v1/dojo/agent/A1/knowledge_source/S1", ok(src))
	f.on("DELETE", "/v1/dojo/agent/A1/knowledge_source/S1", ok(`{"status":"ok","id":"S1"}`))
	c := f.client(t)

	created, err := c.CreateDojoKnowledgeSource("A1", DojoCreateKnowledgeRequest{Title: "t", ContentFormat: "text", Content: "hello"})
	noErr(t, err)
	if created.Id != "S1" {
		t.Fatalf("unexpected source: %+v", created)
	}
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/knowledge_source",
		map[string]string{"title": "t", "contentFormat": "text", "content": "hello"})

	list, err := c.ListDojoKnowledgeSources("A1")
	noErr(t, err)
	if len(list) != 1 {
		t.Fatalf("unexpected list: %+v", list)
	}
	got, err := c.GetDojoKnowledgeSource("A1", "S1")
	noErr(t, err)
	if got == nil || got.Content != "hello" {
		t.Fatalf("unexpected source: %+v", got)
	}
	missing, err := c.GetDojoKnowledgeSource("A1", "NOPE")
	noErr(t, err)
	if missing != nil {
		t.Fatalf("expected nil for a 404")
	}

	_, err = c.UpdateDojoKnowledgeSource("A1", "S1", DojoUpdateKnowledgeRequest{Title: strPtr("t2")})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/knowledge_source/S1", map[string]string{"title": "t2"})

	noErr(t, c.DeleteDojoKnowledgeSource("A1", "S1"))
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agent/A1/knowledge_source/S1", nil)
}

func TestDojoKnowledgeDocumentAndJobPolling(t *testing.T) {
	old := dojoJobPollInterval
	dojoJobPollInterval = time.Millisecond
	t.Cleanup(func() { dojoJobPollInterval = old })

	job := func(status string) string {
		return `{"documentId":"D1","jobId":"J1","op":"CREATE","status":"` + status + `","createdAt":"1"}`
	}
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agent/A1/knowledge_document", dojoFakeRoute{202, job("QUEUED")})
	f.on("PUT", "/v1/dojo/agent/A1/knowledge_document/D1", dojoFakeRoute{202, job("QUEUED")})
	f.on("DELETE", "/v1/dojo/agent/A1/knowledge_document/D1", dojoFakeRoute{202, job("QUEUED")})
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document/D1",
		ok(`{"id":"D1","title":"t","contentFormat":"md","content":"","agentId":"A1","createdAt":"1","updatedAt":"2","latestJob":`+job("SUCCEEDED")+`}`))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_documents", ok(`{"knowledgeDocuments":[],"isKnowledgeConfigurable":true,"isAsyncIndexingEnabled":true}`))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document_job/J1", ok(job("QUEUED")), ok(job("RUNNING")), ok(job("SUCCEEDED")))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document_job/JBAD", ok(`{"documentId":"D1","jobId":"JBAD","op":"CREATE","status":"FAILED","errorKind":"content_blocked","errorMessage":"refused","createdAt":"1"}`))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document_job/JSLOW", ok(job("RUNNING")))
	c := f.client(t)

	j, err := c.CreateDojoKnowledgeDocument("A1", DojoCreateKnowledgeRequest{Title: "t", ContentFormat: "md", Content: "YQ=="})
	noErr(t, err)
	if j.JobId != "J1" || j.DocumentId != "D1" || j.IsFinal() {
		t.Fatalf("unexpected job: %+v", j)
	}
	_, err = c.UpdateDojoKnowledgeDocument("A1", "D1", DojoUpdateKnowledgeRequest{Content: strPtr("Yg==")})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/knowledge_document/D1", map[string]string{"content": "Yg=="})
	_, err = c.DeleteDojoKnowledgeDocument("A1", "D1")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agent/A1/knowledge_document/D1", nil)

	doc, err := c.GetDojoKnowledgeDocument("A1", "D1")
	noErr(t, err)
	if doc == nil || doc.LatestJob == nil || !doc.LatestJob.IsFinal() {
		t.Fatalf("unexpected document: %+v", doc)
	}
	docs, err := c.ListDojoKnowledgeDocuments("A1")
	noErr(t, err)
	if len(docs) != 0 {
		t.Fatalf("unexpected documents: %+v", docs)
	}

	done, err := c.WaitForDojoKnowledgeDocumentJob("A1", "J1", time.Second)
	noErr(t, err)
	if done.Status != DojoJobStatusSucceeded {
		t.Fatalf("expected SUCCEEDED, got %+v", done)
	}
	if n := f.count("GET", "/v1/dojo/agent/A1/knowledge_document_job/J1"); n != 3 {
		t.Fatalf("expected 3 polls, got %d", n)
	}

	failed, err := c.WaitForDojoKnowledgeDocumentJob("A1", "JBAD", time.Second)
	if err == nil || !strings.Contains(err.Error(), "refused") || failed == nil || failed.ErrorKind != "content_blocked" {
		t.Fatalf("expected a failure carrying the job message, got job=%+v err=%v", failed, err)
	}

	slow, err := c.WaitForDojoKnowledgeDocumentJob("A1", "JSLOW", 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "timeout while waiting") || !strings.Contains(err.Error(), "RUNNING") {
		t.Fatalf("expected a timeout naming the last status, got %v", err)
	}
	if slow == nil || slow.Status != DojoJobStatusRunning {
		t.Fatalf("expected the last job seen to be returned on a timeout, got %+v", slow)
	}
	if _, err := c.WaitForDojoKnowledgeDocumentJob("A1", "JGONE", time.Second); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestDojoSkillAndInstruction(t *testing.T) {
	f := newDojoFakeApi()
	skill := `{"id":"K1","title":"t","description":"d","content":"c","agentId":"A1","origin":"user"}`
	f.on("POST", "/v1/dojo/agent/A1/skill", ok(skill))
	f.on("GET", "/v1/dojo/agent/A1/skills", ok(`{"status":"ok","skills":[`+skill+`]}`))
	f.on("GET", "/v1/dojo/agent/A1/skill/K1", ok(skill))
	f.on("PUT", "/v1/dojo/agent/A1/skill/K1", ok(skill))
	f.on("DELETE", "/v1/dojo/agent/A1/skill/K1", ok(`{"status":"ok","id":"K1"}`))
	f.on("GET", "/v1/dojo/agent/A1/instruction", ok(`{"agentId":"A1","content":""}`))
	f.on("PUT", "/v1/dojo/agent/A1/instruction", ok(`{"agentId":"A1","content":"be nice","updatedAt":"5"}`))
	f.on("POST", "/v1/dojo/agent/A1/knowledge/summarization", dojoFakeRoute{202, `{"conversationId":"C1","questionId":"Q1"}`})
	c := f.client(t)

	_, err := c.CreateDojoSkill("A1", DojoCreateSkillRequest{Title: "t", Description: "d", Content: "c"})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/skill", map[string]string{"title": "t", "description": "d", "content": "c"})
	list, err := c.ListDojoSkills("A1")
	noErr(t, err)
	if len(list) != 1 || list[0].Origin != "user" {
		t.Fatalf("unexpected skills: %+v", list)
	}
	got, err := c.GetDojoSkill("A1", "K1")
	noErr(t, err)
	if got == nil || got.Content != "c" {
		t.Fatalf("unexpected skill: %+v", got)
	}
	_, err = c.UpdateDojoSkill("A1", "K1", DojoUpdateSkillRequest{Description: strPtr("d2")})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/skill/K1", map[string]string{"description": "d2"})
	noErr(t, c.DeleteDojoSkill("A1", "K1"))

	in, err := c.GetDojoInstruction("A1")
	noErr(t, err)
	if in == nil || in.Content != "" {
		t.Fatalf("unexpected instruction: %+v", in)
	}
	in, err = c.UpdateDojoInstruction("A1", "be nice")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/instruction", map[string]string{"content": "be nice"})
	if in.Content != "be nice" {
		t.Fatalf("unexpected instruction: %+v", in)
	}
	// An empty string clears the instruction, so it must still be sent.
	_, err = c.UpdateDojoInstruction("A1", "")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/instruction", map[string]string{"content": ""})

	sum, err := c.SummarizeDojoKnowledge("A1")
	noErr(t, err)
	if sum.ConversationId != "C1" || sum.QuestionId != "Q1" {
		t.Fatalf("unexpected summarization: %+v", sum)
	}
}

func TestDojoIntegrations(t *testing.T) {
	f := newDojoFakeApi()
	connected := `{"id":"int-1","name":"CrowdStrike","type":"mcp","status":"connected","connection":{"id":"conn-1","name":"c"},"toolCount":1,"enabledToolCount":1,
		"toolGroups":[{"name":"Read","toolCount":1,"enabledToolCount":1,"tools":[{"id":"t1","name":"Get","policy":"allow"}]}]}`
	f.on("GET", "/v1/dojo/agents/A1/integrations", ok(`{"owner":{"id":"U1","name":"Maya"},"canEdit":true,"canChangeOwnership":false,"integrations":[`+connected+`,{"id":"int-2","name":"Other","type":"mcp","status":"not_connected"}]}`))
	f.on("GET", "/v1/dojo/agents/A1/integrations/int-1/connections", ok(`{"connections":[{"id":"conn-1","name":"c","isDefault":true}],"configurePath":"/apps/x"}`))
	f.on("PUT", "/v1/dojo/agents/A1/integrations/int-1/connection", ok(connected))
	f.on("DELETE", "/v1/dojo/agents/A1/integrations/int-1/connection", ok(`{"id":"int-1","name":"CrowdStrike","type":"mcp","status":"not_connected"}`))
	f.on("PATCH", "/v1/dojo/agents/A1/integrations/int-1/tools", ok(connected))
	c := f.client(t)

	list, err := c.ListDojoAgentIntegrations("A1")
	noErr(t, err)
	if list == nil || !list.CanEdit || list.Owner == nil || list.Owner.Name != "Maya" || len(list.Integrations) != 2 {
		t.Fatalf("unexpected list: %+v", list)
	}
	one, err := c.GetDojoAgentIntegration("A1", "int-1")
	noErr(t, err)
	if one == nil || one.Connection == nil || one.Connection.Id != "conn-1" || one.ToolGroups[0].Tools[0].Policy != "allow" {
		t.Fatalf("unexpected integration: %+v", one)
	}
	none, err := c.GetDojoAgentIntegration("A1", "int-404")
	noErr(t, err)
	if none != nil {
		t.Fatalf("expected nil for an unknown integration")
	}

	conns, err := c.ListDojoAgentIntegrationConnections("A1", "int-1")
	noErr(t, err)
	if len(conns.Connections) != 1 || !conns.Connections[0].IsDefault {
		t.Fatalf("unexpected connections: %+v", conns)
	}

	_, err = c.SetDojoAgentIntegrationConnection("A1", "int-1", "conn-1")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agents/A1/integrations/int-1/connection", map[string]string{"id": "conn-1"})

	_, err = c.UpdateDojoAgentIntegrationTools("A1", "int-1", []DojoToolPolicyUpdate{{Id: "t1", Policy: "deny"}})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PATCH", "/v1/dojo/agents/A1/integrations/int-1/tools",
		map[string]interface{}{"tools": []map[string]string{{"id": "t1", "policy": "deny"}}})

	off, err := c.DeleteDojoAgentIntegrationConnection("A1", "int-1")
	noErr(t, err)
	if off.Status != "not_connected" {
		t.Fatalf("unexpected integration: %+v", off)
	}
}

func TestDojoTasks(t *testing.T) {
	f := newDojoFakeApi()
	task := `{"id":"T1","agentId":"A1","name":"n","instruction":"i","taskType":"custom","origin":"user","enabled":false,
		"triggers":[{"id":"TR1","eventType":"cron","enabled":true,"condition":{"mode":"include","clauses":[[{"subject":"x","operator":"in","value":["a","b"]}]]}}]}`
	f.on("POST", "/v1/dojo/agent/A1/tasks", ok(task))
	f.on("GET", "/v1/dojo/agent/A1/tasks", ok(`{"status":"ok","tasks":[`+task+`]}`))
	f.on("GET", "/v1/dojo/agent/A1/task/T1", ok(task))
	f.on("PUT", "/v1/dojo/agent/A1/task/T1", ok(task))
	f.on("DELETE", "/v1/dojo/agent/A1/task/T1", ok(`{"status":"ok","id":"T1"}`))
	f.on("PUT", "/v1/dojo/agent/A1/task/T1/toggle", ok(``))
	f.on("GET", "/v1/dojo/tasks?limit=100&q=ab", ok(`{"status":"ok","tasks":[`+task+`],"count":1,"next":"tok"}`))
	f.on("GET", "/v1/dojo/tasks?limit=100&next=tok&q=ab", ok(`{"status":"ok","tasks":[`+task+`],"count":1}`))
	f.on("GET", "/v1/dojo/task-templates", ok(`{"status":"success","tasks":[{"id":"TT1","name":"RCA","description":"d","agentId":"SA","defaultEnabled":true,"defaultTriggers":[],"category":null}]}`))
	f.on("POST", "/v1/dojo/agent/A1/task-templates", ok(task))
	f.on("GET", "/v1/dojo/trigger-schema?eventType=cron", ok(`{"status":"success","events":[{"eventType":"cron","fields":[{"field":"f","fieldType":"string","displayName":"F","description":"d","operators":["eq"],"allowedValues":[{"label":"L","value":"v"}]}]}]}`))
	f.on("POST", "/v1/dojo/agent/A1/task-types/rca/trigger", ok(`{"status":"triggered","conversationId":"C1","questionId":"Q1"}`))
	c := f.client(t)

	trigger := DojoTaskTrigger{EventType: "cron", Enabled: true, Condition: DojoTaskTriggerCondition{
		Mode:    "include",
		Clauses: [][]DojoTaskLeafCondition{{{Subject: "x", Operator: "in", Value: []string{"a", "b"}}}},
	}}
	created, err := c.CreateDojoAgentTask("A1", DojoCreateAgentTaskRequest{Name: "n", Instruction: "i", Enabled: boolPtr(false), Triggers: []DojoTaskTrigger{trigger}})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/tasks", map[string]interface{}{
		"name": "n", "instruction": "i", "enabled": false,
		"triggers": []interface{}{map[string]interface{}{
			"eventType": "cron", "enabled": true,
			"condition": map[string]interface{}{"mode": "include", "clauses": []interface{}{[]interface{}{
				map[string]interface{}{"subject": "x", "operator": "in", "value": []string{"a", "b"}}}}},
		}},
	})
	if cond := created.Triggers[0].Condition; cond.Mode != "include" || cond.Clauses[0][0].Operator != "in" {
		t.Fatalf("unexpected task: %+v", created)
	}

	tasks, err := c.ListDojoAgentTasks("A1")
	noErr(t, err)
	if len(tasks) != 1 {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
	got, err := c.GetDojoAgentTask("A1", "T1")
	noErr(t, err)
	if got == nil || got.Enabled {
		t.Fatalf("unexpected task: %+v", got)
	}
	missing, err := c.GetDojoAgentTask("A1", "NOPE")
	noErr(t, err)
	if missing != nil {
		t.Fatalf("expected nil for a 404")
	}

	// A pointer to an empty slice removes all triggers; a nil pointer leaves them alone.
	_, err = c.UpdateDojoAgentTask("A1", "T1", DojoUpdateAgentTaskRequest{Triggers: &[]DojoTaskTrigger{}})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/task/T1", map[string]interface{}{"triggers": []interface{}{}})
	_, err = c.UpdateDojoAgentTask("A1", "T1", DojoUpdateAgentTaskRequest{Name: strPtr("n2")})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/task/T1", map[string]interface{}{"name": "n2"})

	noErr(t, c.ToggleDojoAgentTask("A1", "T1", true))
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/task/T1/toggle", map[string]bool{"enabled": true})
	noErr(t, c.DeleteDojoAgentTask("A1", "T1"))

	all, err := c.ListAllDojoTasks("ab")
	noErr(t, err)
	if len(all) != 2 {
		t.Fatalf("expected both pages, got %d tasks", len(all))
	}

	templates, err := c.ListDojoTaskTemplates()
	noErr(t, err)
	if len(templates) != 1 || templates[0].Category != nil || !templates[0].DefaultEnabled {
		t.Fatalf("unexpected templates: %+v", templates)
	}
	_, err = c.AttachDojoTaskTemplate("A1", DojoAttachTaskTemplateRequest{TaskTemplateId: "TT1", Enabled: boolPtr(false), RequestId: "r1"})
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/task-templates",
		map[string]interface{}{"taskTemplateId": "TT1", "enabled": false, "requestId": "r1"})

	events, err := c.GetDojoTriggerSchema("cron")
	noErr(t, err)
	if len(events) != 1 || events[0].Fields[0].AllowedValues[0].Value != "v" {
		t.Fatalf("unexpected schema: %+v", events)
	}

	run, err := c.TriggerDojoAgentTaskType("A1", "rca", "ALERT1")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/task-types/rca/trigger", map[string]string{"eventId": "ALERT1"})
	if run.Status != "triggered" || run.ConversationId != "C1" {
		t.Fatalf("unexpected run: %+v", run)
	}
}

func TestDojoPermissionsAndOwner(t *testing.T) {
	f := newDojoFakeApi()
	f.on("GET", "/v1/dojo/agent/A1/permissions?limit=100", ok(`{"data":[{"principalType":"user","principalId":"U1","permission":"manage","name":"Maya"}],"next":"tok","count":1}`))
	f.on("GET", "/v1/dojo/agent/A1/permissions?limit=100&next=tok", ok(`{"data":[{"principalType":"role","principalId":"R1","permission":"use","name":"Analyst"}],"count":1}`))
	f.on("POST", "/v1/dojo/agent/A1/permissions", dojoFakeRoute{204, ``})
	f.on("POST", "/v1/dojo/agent/A1/permissions/revoke", dojoFakeRoute{204, ``})
	f.on("GET", "/v1/dojo/agent/A1/owner", ok(`{"type":"SYSTEM"}`))
	f.on("PUT", "/v1/dojo/agent/A1/owner", ok(`{"type":"USER","userId":"U1","name":"Maya","status":"OK","roles":[{"id":"R1","name":"Analyst","capabilities":["viewDojo"]}]}`))
	c := f.client(t)

	grants, err := c.ListDojoAgentPermissions("A1")
	noErr(t, err)
	if len(grants) != 2 || grants[1].PrincipalType != "role" {
		t.Fatalf("expected both pages, got %+v", grants)
	}

	grant := []DojoAgentGrant{{PrincipalType: "user", PrincipalId: "U2", Permission: "use"}}
	noErr(t, c.GrantDojoAgentPermissions("A1", grant))
	want := map[string]interface{}{"grants": []interface{}{map[string]string{"principalType": "user", "principalId": "U2", "permission": "use"}}}
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/permissions", want)
	noErr(t, c.RevokeDojoAgentPermissions("A1", grant))
	assertRequest(t, f.lastWrite(t), "POST", "/v1/dojo/agent/A1/permissions/revoke", want)

	owner, err := c.GetDojoAgentOwner("A1")
	noErr(t, err)
	if owner == nil || owner.Type != "SYSTEM" {
		t.Fatalf("unexpected owner: %+v", owner)
	}
	owner, err = c.SetDojoAgentOwner("A1", "U1")
	noErr(t, err)
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/owner", map[string]string{"type": "USER", "userId": "U1"})
	if owner.Status != "OK" || len(owner.Roles) != 1 {
		t.Fatalf("unexpected owner: %+v", owner)
	}
}
