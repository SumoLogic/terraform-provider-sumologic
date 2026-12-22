package sumologic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// These tests run the sumologic_dojo_* resource functions against the fake from sumologic_dojo_unit_test.go.

func dojoResourceData(t *testing.T, r *schema.Resource, config map[string]interface{}) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, r.Schema, config)
}

const dojoAgentJSON = `{"id":"A1","name":"Bot","description":"d","tags":["b","a"],"enabled":false,"learnings":true,
	"avatar":{"type":"simple","symbolId":3,"bgColor":"#FF5C5D"},
	"configurability":{"core":true,"knowledge":true,"connectedSystem":true,"trigger":true,"skill":true,"instruction":true}}`

func TestDojoAgentResourceCreateAndRead(t *testing.T) {
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agents", ok(dojoAgentJSON))
	f.on("GET", "/v1/dojo/agent/A1", ok(dojoAgentJSON))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgent(), map[string]interface{}{
		"name": "Bot", "description": "d", "tags": []interface{}{"b", "a"},
		"avatar": []interface{}{map[string]interface{}{"type": "simple", "bg_color": "#FF5C5D", "symbol_id": 3}},
	})
	noErr(t, resourceSumologicDojoAgentCreate(d, c))
	if d.Id() != "A1" {
		t.Fatalf("expected id A1, got %q", d.Id())
	}

	// enabled and learnings were not configured, so they must not be sent (the current value is kept).
	body := f.requests[0].Body
	if strings.Contains(body, `"enabled"`) || strings.Contains(body, `"learnings"`) {
		t.Fatalf("unset booleans must not be sent: %s", body)
	}
	if !strings.Contains(body, `"symbolId":3`) || !strings.Contains(body, `"tags":["a","b"]`) {
		t.Fatalf("unexpected create body: %s", body)
	}
	if d.Get("enabled") != false || d.Get("learnings") != true {
		t.Fatalf("expected the values chosen by the API in state")
	}
	avatar := d.Get("avatar").([]interface{})[0].(map[string]interface{})
	if avatar["symbol_id"] != 3 || avatar["bg_color"] != "#FF5C5D" {
		t.Fatalf("unexpected avatar in state: %v", avatar)
	}
}

func TestDojoAgentResourceSendsExplicitFalse(t *testing.T) {
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agents", ok(dojoAgentJSON))
	f.on("GET", "/v1/dojo/agent/A1", ok(dojoAgentJSON))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgent(), map[string]interface{}{
		"name": "Bot", "description": "d", "enabled": false,
		"avatar": []interface{}{map[string]interface{}{"type": "simple", "bg_color": "#FF5C5D", "symbol_id": 3}},
	})
	noErr(t, resourceSumologicDojoAgentCreate(d, c))
	if body := f.requests[0].Body; !strings.Contains(body, `"enabled":false`) {
		t.Fatalf("an explicit false must be sent: %s", body)
	}
}

func TestDojoAgentResourceAvatarValidation(t *testing.T) {
	c := newDojoFakeApi().client(t)
	for name, avatar := range map[string]map[string]interface{}{
		"simple without symbol": {"type": "simple", "bg_color": "#000000"},
		"image without content": {"type": "image", "bg_color": "#000000", "image_content_format": "png"},
	} {
		d := dojoResourceData(t, resourceSumologicDojoAgent(), map[string]interface{}{
			"name": "Bot", "description": "d", "avatar": []interface{}{avatar},
		})
		if err := resourceSumologicDojoAgentCreate(d, c); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}

func TestDojoAgentResourceReadRemovesMissing(t *testing.T) {
	c := newDojoFakeApi().client(t)
	d := dojoResourceData(t, resourceSumologicDojoAgent(), map[string]interface{}{})
	d.SetId("GONE")
	noErr(t, resourceSumologicDojoAgentRead(d, c))
	if d.Id() != "" {
		t.Fatalf("expected the agent to be removed from state")
	}
}

func TestDojoAgentResourceDeleteIgnoresAlreadyGone(t *testing.T) {
	f := newDojoFakeApi()
	f.on("DELETE", "/v1/dojo/agent/A1", dojoFakeRoute{404, `{"errors":[{"code":"not_found"}]}`})
	c := f.client(t)
	d := dojoResourceData(t, resourceSumologicDojoAgent(), map[string]interface{}{})
	d.SetId("A1")
	noErr(t, resourceSumologicDojoAgentDelete(d, c))

	// A failure that is not "gone" must be reported.
	f2 := newDojoFakeApi()
	f2.on("DELETE", "/v1/dojo/agent/A1", dojoFakeRoute{403, `{"errors":[{"code":"forbidden"}]}`})
	f2.on("GET", "/v1/dojo/agent/A1", ok(dojoAgentJSON))
	if err := resourceSumologicDojoAgentDelete(d, f2.client(t)); err == nil {
		t.Fatalf("expected the delete error")
	}
}

func TestDojoCompositeId(t *testing.T) {
	agentId, childId, err := dojoParseCompositeId("A1/int/with/slashes")
	noErr(t, err)
	if agentId != "A1" || childId != "int/with/slashes" {
		t.Fatalf("got %q %q", agentId, childId)
	}
	for _, bad := range []string{"", "A1", "A1/", "/x"} {
		if _, _, err := dojoParseCompositeId(bad); err == nil {
			t.Fatalf("expected an error for %q", bad)
		}
	}
}

func TestDojoInstructionResource(t *testing.T) {
	f := newDojoFakeApi()
	f.on("PUT", "/v1/dojo/agent/A1/instruction",
		ok(`{"agentId":"A1","content":"be nice"}`), ok(`{"agentId":"A1","content":""}`))
	f.on("GET", "/v1/dojo/agent/A1/instruction", ok(`{"agentId":"A1","content":"be nice"}`))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentInstruction(), map[string]interface{}{"agent_id": "A1", "content": "be nice"})
	noErr(t, resourceSumologicDojoAgentInstructionCreate(d, c))
	if d.Id() != "A1" || d.Get("content") != "be nice" {
		t.Fatalf("unexpected state: id=%q content=%q", d.Id(), d.Get("content"))
	}

	noErr(t, resourceSumologicDojoAgentInstructionDelete(d, c))
	assertRequest(t, f.lastWrite(t), "PUT", "/v1/dojo/agent/A1/instruction", map[string]string{"content": ""})
}

func TestDojoSkillResource(t *testing.T) {
	f := newDojoFakeApi()
	skill := `{"id":"K1","title":"t","description":"d","content":"c","agentId":"A1","origin":"user"}`
	f.on("POST", "/v1/dojo/agent/A1/skill", ok(skill))
	f.on("GET", "/v1/dojo/agent/A1/skill/K1", ok(skill))
	f.on("DELETE", "/v1/dojo/agent/A1/skill/K1", ok(`{"status":"ok"}`))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentSkill(), map[string]interface{}{
		"agent_id": "A1", "title": "t", "description": "d", "content": "c",
	})
	noErr(t, resourceSumologicDojoAgentSkillCreate(d, c))
	if d.Id() != "A1/K1" || d.Get("skill_id") != "K1" || d.Get("origin") != "user" {
		t.Fatalf("unexpected state: id=%q", d.Id())
	}
	noErr(t, resourceSumologicDojoAgentSkillDelete(d, c))
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agent/A1/skill/K1", nil)

	d.SetId("A1/missing")
	noErr(t, resourceSumologicDojoAgentSkillRead(d, c))
	if d.Id() != "" {
		t.Fatalf("expected a missing skill to be removed from state")
	}
}

func TestDojoKnowledgeDocumentResourceWaitsForJobs(t *testing.T) {
	old := dojoJobPollInterval
	dojoJobPollInterval = time.Millisecond
	t.Cleanup(func() { dojoJobPollInterval = old })

	job := func(id, op, status string) string {
		return `{"documentId":"D1","jobId":"` + id + `","op":"` + op + `","status":"` + status + `","createdAt":"1"}`
	}
	doc := `{"id":"D1","title":"t","contentFormat":"md","content":"","agentId":"A1","createdAt":"1","updatedAt":"2"}`
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agent/A1/knowledge_document", dojoFakeRoute{202, job("J1", "CREATE", "QUEUED")})
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document_job/J1", ok(job("J1", "CREATE", "RUNNING")), ok(job("J1", "CREATE", "SUCCEEDED")))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document/D1", ok(doc))
	f.on("DELETE", "/v1/dojo/agent/A1/knowledge_document/D1", dojoFakeRoute{202, job("J2", "DELETE", "QUEUED")})
	f.on("GET", "/v1/dojo/agent/A1/knowledge_document_job/J2", ok(job("J2", "DELETE", "FAILED")))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentKnowledgeDocument(), map[string]interface{}{
		"agent_id": "A1", "title": "t", "content_format": "md", "content": "YQ==",
	})
	noErr(t, resourceSumologicDojoAgentKnowledgeDocumentCreate(d, c))
	if d.Id() != "A1/D1" {
		t.Fatalf("unexpected id %q", d.Id())
	}
	if n := f.count("GET", "/v1/dojo/agent/A1/knowledge_document_job/J1"); n != 2 {
		t.Fatalf("expected the create job to be polled until it succeeded, got %d polls", n)
	}
	// The API returns no content for a file document, so the configured content must stay in state.
	if d.Get("content") != "YQ==" {
		t.Fatalf("content was overwritten: %q", d.Get("content"))
	}

	if err := resourceSumologicDojoAgentKnowledgeDocumentDelete(d, c); err == nil {
		t.Fatalf("a failed delete job must be reported")
	}
}

func TestDojoTaskResourceRoundTripsTriggers(t *testing.T) {
	f := newDojoFakeApi()
	task := `{"id":"T1","agentId":"A1","name":"n","instruction":"i","taskType":"custom","origin":"user","enabled":false,
		"triggers":[{"id":"TR1","eventType":"insight","enabled":true,"condition":{"mode":"include","clauses":[[
			{"subject":"severity","operator":"in","value":["HIGH","CRITICAL"]},{"subject":"closed","operator":"exists"}]]}}]}`
	f.on("POST", "/v1/dojo/agent/A1/tasks", ok(task))
	f.on("GET", "/v1/dojo/agent/A1/task/T1", ok(task))
	f.on("PUT", "/v1/dojo/agent/A1/task/T1", ok(task))
	f.on("PUT", "/v1/dojo/agent/A1/task/T1/toggle", ok(``))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentTask(), map[string]interface{}{
		"agent_id": "A1", "name": "n", "instruction": "i", "enabled": false,
		"trigger": []interface{}{map[string]interface{}{
			"event_type": "insight",
			"clause": []interface{}{map[string]interface{}{
				"condition": []interface{}{
					map[string]interface{}{"subject": "severity", "operator": "in", "value": `["HIGH","CRITICAL"]`},
					map[string]interface{}{"subject": "closed", "operator": "exists"},
				},
			}},
		}},
	})
	noErr(t, resourceSumologicDojoAgentTaskCreate(d, c))
	assertRequest(t, f.requests[0], "POST", "/v1/dojo/agent/A1/tasks", map[string]interface{}{
		"name": "n", "instruction": "i", "enabled": false,
		"triggers": []interface{}{map[string]interface{}{
			"eventType": "insight", "enabled": true,
			"condition": map[string]interface{}{"mode": "include", "clauses": []interface{}{[]interface{}{
				map[string]interface{}{"subject": "severity", "operator": "in", "value": []string{"HIGH", "CRITICAL"}},
				map[string]interface{}{"subject": "closed", "operator": "exists"},
			}}},
		}},
	})
	if d.Id() != "A1/T1" {
		t.Fatalf("unexpected id %q", d.Id())
	}
	triggers := d.Get("trigger").([]interface{})
	if len(triggers) != 1 {
		t.Fatalf("unexpected triggers in state: %v", triggers)
	}
	trigger := triggers[0].(map[string]interface{})
	cond := trigger["clause"].([]interface{})[0].(map[string]interface{})["condition"].([]interface{})
	if trigger["id"] != "TR1" || cond[0].(map[string]interface{})["value"] != `["HIGH","CRITICAL"]` || cond[1].(map[string]interface{})["value"] != "" {
		t.Fatalf("triggers did not round trip: %v", triggers)
	}
}

func TestDojoTaskResourceRejectsInvalidValueJSON(t *testing.T) {
	c := newDojoFakeApi().client(t)
	d := dojoResourceData(t, resourceSumologicDojoAgentTask(), map[string]interface{}{
		"agent_id": "A1", "name": "n", "instruction": "i",
		"trigger": []interface{}{map[string]interface{}{
			"event_type": "cron",
			"clause": []interface{}{map[string]interface{}{
				"condition": []interface{}{map[string]interface{}{"subject": "x", "operator": "eq", "value": "not json"}},
			}},
		}},
	})
	err := resourceSumologicDojoAgentTaskCreate(d, c)
	if err == nil || !strings.Contains(err.Error(), "jsonencode") {
		t.Fatalf("expected a hint to use jsonencode, got %v", err)
	}
}

func TestDojoIntegrationResource(t *testing.T) {
	f := newDojoFakeApi()
	connected := `{"id":"soar:1/x","name":"CrowdStrike","type":"mcp","status":"connected","connection":{"id":"conn-1","name":"c"},
		"toolGroups":[{"name":"Read","toolCount":2,"enabledToolCount":2,"tools":[{"id":"t1","name":"A","policy":"allow"},{"id":"t2","name":"B","policy":"ask"}]}]}`
	f.on("PUT", "/v1/dojo/agents/A1/integrations/soar:1/x/connection", ok(connected))
	f.on("PATCH", "/v1/dojo/agents/A1/integrations/soar:1/x/tools", ok(connected))
	f.on("GET", "/v1/dojo/agents/A1/integrations", ok(`{"canEdit":true,"canChangeOwnership":false,"integrations":[`+connected+`]}`))
	f.on("DELETE", "/v1/dojo/agents/A1/integrations/soar:1/x/connection", ok(`{"id":"soar:1/x","name":"CrowdStrike","type":"mcp","status":"not_connected"}`))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentIntegration(), map[string]interface{}{
		"agent_id": "A1", "integration_id": "soar:1/x", "connection_id": "conn-1",
		"tool_policy": map[string]interface{}{"t1": "deny"},
	})
	noErr(t, resourceSumologicDojoAgentIntegrationCreate(d, c))
	if d.Id() != "A1/soar:1/x" {
		t.Fatalf("unexpected id %q", d.Id())
	}
	assertRequest(t, f.requests[1], "PUT", "/v1/dojo/agents/A1/integrations/soar:1/x/connection", map[string]string{"id": "conn-1"})
	patch := f.requests[len(f.requests)-2]
	assertRequest(t, patch, "PATCH", "/v1/dojo/agents/A1/integrations/soar:1/x/tools",
		map[string]interface{}{"tools": []map[string]string{{"id": "t1", "policy": "deny"}}})

	// Every tool is exposed, but only the configured ones are tracked in tool_policy.
	if tools := d.Get("tools").(map[string]interface{}); len(tools) != 2 {
		t.Fatalf("unexpected tools: %v", tools)
	}
	if policy := d.Get("tool_policy").(map[string]interface{}); len(policy) != 1 || policy["t1"] != "allow" {
		t.Fatalf("expected only t1 to be tracked, with the policy the API reports: %v", policy)
	}

	noErr(t, resourceSumologicDojoAgentIntegrationDelete(d, c))
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agents/A1/integrations/soar:1/x/connection", nil)
}

func TestDojoIntegrationResourceDisconnectedIsRemovedFromState(t *testing.T) {
	f := newDojoFakeApi()
	f.on("GET", "/v1/dojo/agents/A1/integrations", ok(`{"canEdit":true,"canChangeOwnership":false,"integrations":[{"id":"i1","name":"n","type":"mcp","status":"not_connected"}]}`))
	c := f.client(t)
	d := dojoResourceData(t, resourceSumologicDojoAgentIntegration(), map[string]interface{}{})
	d.SetId("A1/i1")
	noErr(t, resourceSumologicDojoAgentIntegrationRead(d, c))
	if d.Id() != "" {
		t.Fatalf("a disconnected integration must be removed from state")
	}
}

func TestDojoAgentAvatarColorDiffIgnoresCase(t *testing.T) {
	// The API returns the color in lowercase, so a different case alone must not produce a plan.
	avatar := resourceSumologicDojoAgent().Schema["avatar"].Elem.(*schema.Resource)
	suppress := avatar.Schema["bg_color"].DiffSuppressFunc
	if suppress == nil {
		t.Fatalf("bg_color must suppress case-only differences")
	}
	if !suppress("avatar.0.bg_color", "#ff5c5d", "#FF5C5D", nil) {
		t.Fatalf("a case-only difference must be suppressed")
	}
	if suppress("avatar.0.bg_color", "#ff5c5d", "#3366FF", nil) {
		t.Fatalf("a real color change must not be suppressed")
	}
}

func TestDojoKnowledgeSourceResource(t *testing.T) {
	f := newDojoFakeApi()
	src := `{"id":"S1","title":"t","contentFormat":"text","content":"hello","agentId":"A1","createdAt":"1","updatedAt":"2"}`
	f.on("POST", "/v1/dojo/agent/A1/knowledge_source", ok(src))
	f.on("GET", "/v1/dojo/agent/A1/knowledge_source/S1", ok(src))
	f.on("DELETE", "/v1/dojo/agent/A1/knowledge_source/S1", ok(`{"status":"ok","id":"S1"}`))
	c := f.client(t)

	d := dojoResourceData(t, resourceSumologicDojoAgentKnowledgeSource(), map[string]interface{}{
		"agent_id": "A1", "title": "t", "content_format": "text", "content": "hello",
	})
	noErr(t, resourceSumologicDojoAgentKnowledgeSourceCreate(d, c))
	if d.Id() != "A1/S1" || d.Get("source_id") != "S1" || d.Get("content") != "hello" {
		t.Fatalf("unexpected state: id=%q", d.Id())
	}
	noErr(t, resourceSumologicDojoAgentKnowledgeSourceDelete(d, c))
	assertRequest(t, f.lastWrite(t), "DELETE", "/v1/dojo/agent/A1/knowledge_source/S1", nil)

	// A file is not read back, so the configured base64 content stays in state.
	file := `{"id":"S2","title":"t","contentFormat":"md","content":"extracted text","agentId":"A1","createdAt":"1","updatedAt":"2"}`
	f.on("GET", "/v1/dojo/agent/A1/knowledge_source/S2", ok(file))
	d = dojoResourceData(t, resourceSumologicDojoAgentKnowledgeSource(), map[string]interface{}{
		"agent_id": "A1", "title": "t", "content_format": "md", "content": "YQ==",
	})
	d.SetId("A1/S2")
	noErr(t, resourceSumologicDojoAgentKnowledgeSourceRead(d, c))
	if d.Get("content") != "YQ==" {
		t.Fatalf("file content was overwritten: %q", d.Get("content"))
	}
}

func TestDojoJSONValuesEqual(t *testing.T) {
	same := [][2]string{
		{`["a","b"]`, `["a", "b"]`},
		{`{"a":2,"b":1}`, `{"b":1,"a":2}`},
		{`"a&b"`, `"a&b"`},
		{`1`, `1.0`},
		{``, ``},
		{``, `null`},
	}
	for _, pair := range same {
		if !dojoJSONValuesEqual("", pair[0], pair[1], nil) || !dojoJSONValuesEqual("", pair[1], pair[0], nil) {
			t.Errorf("%s and %s are the same JSON value", pair[0], pair[1])
		}
	}
	different := [][2]string{
		{`["a","b"]`, `["b","a"]`},
		{`"1"`, `1`},
		{`true`, `"true"`},
		{``, `"x"`},
		{`["a"]`, `not json`},
	}
	for _, pair := range different {
		if dojoJSONValuesEqual("", pair[0], pair[1], nil) {
			t.Errorf("%s and %s are different", pair[0], pair[1])
		}
	}
}

// The value must survive being sent and read back, whatever way it was written in the configuration.
func TestDojoTaskValueNeverShowsADiff(t *testing.T) {
	for _, written := range []string{`["a", "b"]`, `{"b":1,"a":2}`, `"a&b"`, `1.0`} {
		var sent interface{}
		leaf := DojoTaskLeafCondition{Subject: "x", Operator: "eq"}
		noErrJSON(t, written, &sent)
		leaf.Value = sent
		flat, err := flattenDojoTriggers([]DojoTaskTrigger{{EventType: "cron", Enabled: true,
			Condition: DojoTaskTriggerCondition{Mode: "include", Clauses: [][]DojoTaskLeafCondition{{leaf}}}}})
		noErr(t, err)
		readBack := flat[0].(map[string]interface{})["clause"].([]interface{})[0].(map[string]interface{})["condition"].([]interface{})[0].(map[string]interface{})["value"].(string)
		if !dojoJSONValuesEqual("", readBack, written, nil) {
			t.Errorf("value %s reads back as %s and would show a diff", written, readBack)
		}
	}
}

func noErrJSON(t *testing.T, raw string, out interface{}) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		t.Fatalf("bad test JSON %q: %v", raw, err)
	}
}

func dojoIntegrationState(priorConnection string, policies map[string]string) *terraform.InstanceState {
	// Like a state written by Read: the computed attributes are there, with every tool listed.
	attrs := map[string]string{
		"agent_id": "A1", "integration_id": "i1", "connection_id": priorConnection, "name": "n", "type": "mcp",
		"tool_policy.%": fmt.Sprint(len(policies)),
		"tools.%":       "2", "tools.t1": "allow", "tools.t2": "ask",
	}
	for k, v := range policies {
		attrs["tool_policy."+k] = v
	}
	return &terraform.InstanceState{ID: "A1/i1", Attributes: attrs}
}

func dojoIntegrationConfig(connection string, policies map[string]interface{}) *terraform.ResourceConfig {
	cfg := map[string]interface{}{"agent_id": "A1", "integration_id": "i1", "connection_id": connection}
	if policies != nil {
		cfg["tool_policy"] = policies
	}
	return terraform.NewResourceConfigRaw(cfg)
}

// dojoIntegrationPlan runs the resource's own diff, including its CustomizeDiff, the way Terraform plans.
func dojoIntegrationPlan(prior *terraform.InstanceState, config *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	return resourceSumologicDojoAgentIntegration().Diff(context.Background(), prior, config, nil)
}

// dojoIntegrationUpdate plans and then runs Update, so the failure paths run with a real diff.
func dojoIntegrationUpdate(t *testing.T, c *Client, prior *terraform.InstanceState, config *terraform.ResourceConfig) error {
	t.Helper()
	diff, err := dojoIntegrationPlan(prior, config)
	noErr(t, err)
	if diff == nil {
		return nil
	}
	d, err := schema.InternalMap(resourceSumologicDojoAgentIntegration().Schema).Data(prior, diff)
	noErr(t, err)
	return resourceSumologicDojoAgentIntegrationUpdate(d, c)
}

func TestDojoIntegrationRemovedToolPolicyReconnects(t *testing.T) {
	connected := func(policy string) string {
		return `{"id":"i1","name":"n","type":"mcp","status":"connected","connection":{"id":"c1","name":"c"},
			"toolGroups":[{"name":"Read","toolCount":2,"enabledToolCount":2,"tools":[{"id":"t1","name":"A","policy":"` + policy + `"},{"id":"t2","name":"B","policy":"ask"}]}]}`
	}
	setup := func() (*dojoFakeApi, *Client) {
		f := newDojoFakeApi()
		f.on("PUT", "/v1/dojo/agents/A1/integrations/i1/connection", ok(connected("allow")))
		f.on("DELETE", "/v1/dojo/agents/A1/integrations/i1/connection", ok(`{"id":"i1","name":"n","type":"mcp","status":"not_connected"}`))
		f.on("PATCH", "/v1/dojo/agents/A1/integrations/i1/tools", ok(connected("deny")))
		f.on("GET", "/v1/dojo/agents/A1/integrations", ok(`{"canEdit":true,"canChangeOwnership":false,"integrations":[`+connected("allow")+`]}`))
		return f, f.client(t)
	}
	update := func(c *Client, prior map[string]string, config map[string]interface{}) error {
		policies, _ := config["tool_policy"].(map[string]interface{})
		return dojoIntegrationUpdate(t, c, dojoIntegrationState("c1", prior), dojoIntegrationConfig("c1", policies))
	}

	// A tool removed from tool_policy: reconnect, then apply the policies that are left.
	f, c := setup()
	noErr(t, update(c, map[string]string{"t1": "deny", "t2": "ask"}, map[string]interface{}{"tool_policy": map[string]interface{}{"t2": "ask"}}))
	if f.count("DELETE", "/v1/dojo/agents/A1/integrations/i1/connection") != 1 || f.count("PUT", "/v1/dojo/agents/A1/integrations/i1/connection") != 1 {
		t.Fatalf("removing a tool must disconnect and connect again, requests: %v", f.requests)
	}
	assertRequest(t, f.lastWrite(t), "PATCH", "/v1/dojo/agents/A1/integrations/i1/tools",
		map[string]interface{}{"tools": []map[string]string{{"id": "t2", "policy": "ask"}}})

	// The whole argument removed: reconnect, and nothing left to apply.
	f, c = setup()
	noErr(t, update(c, map[string]string{"t1": "deny"}, nil))
	if f.count("DELETE", "/v1/dojo/agents/A1/integrations/i1/connection") != 1 {
		t.Fatalf("removing tool_policy must disconnect, requests: %v", f.requests)
	}
	if f.count("PATCH", "/v1/dojo/agents/A1/integrations/i1/tools") != 0 {
		t.Fatalf("there is no policy left to apply")
	}

	// Changing or adding a policy must not disconnect.
	f, c = setup()
	noErr(t, update(c, map[string]string{"t1": "allow"}, map[string]interface{}{"tool_policy": map[string]interface{}{"t1": "deny", "t2": "ask"}}))
	if f.count("DELETE", "/v1/dojo/agents/A1/integrations/i1/connection") != 0 {
		t.Fatalf("changing a policy must not disconnect, requests: %v", f.requests)
	}
	if f.count("PATCH", "/v1/dojo/agents/A1/integrations/i1/tools") != 1 {
		t.Fatalf("expected the policies to be patched")
	}
}

func TestDojoTaskConditionValueMustBeJSON(t *testing.T) {
	value := resourceSumologicDojoAgentTask().Schema["trigger"].Elem.(*schema.Resource).
		Schema["clause"].Elem.(*schema.Resource).
		Schema["condition"].Elem.(*schema.Resource).
		Schema["value"]
	if value.ValidateFunc == nil {
		t.Fatalf("value must be validated at plan time")
	}
	for _, good := range []string{`"a"`, `["a","b"]`, `5`, `true`} {
		if _, errs := value.ValidateFunc(good, "value"); len(errs) != 0 {
			t.Errorf("%s is valid JSON: %v", good, errs)
		}
	}
	for _, bad := range []string{`abc`, `["a",`} {
		if _, errs := value.ValidateFunc(bad, "value"); len(errs) == 0 {
			t.Errorf("%s is not valid JSON", bad)
		}
	}
}

func TestDojoKnowledgeDocumentCreateNeedsADocumentId(t *testing.T) {
	f := newDojoFakeApi()
	f.on("POST", "/v1/dojo/agent/A1/knowledge_document", dojoFakeRoute{202, `{"jobId":"J1","op":"CREATE","status":"QUEUED","createdAt":"1"}`})
	c := f.client(t)
	d := dojoResourceData(t, resourceSumologicDojoAgentKnowledgeDocument(), map[string]interface{}{
		"agent_id": "A1", "title": "t", "content_format": "text", "content": "x",
	})
	err := resourceSumologicDojoAgentKnowledgeDocumentCreate(d, c)
	if err == nil || !strings.Contains(err.Error(), "did not return its ID") {
		t.Fatalf("expected an error about the missing ID, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("a document without an ID must not be tracked, id=%q", d.Id())
	}
}

func TestDojoAgentAvatarFieldsMustMatchType(t *testing.T) {
	cases := []struct {
		name    string
		avatar  map[string]interface{}
		wantErr string
	}{
		{"simple", map[string]interface{}{"type": "simple", "bg_color": "#000000", "symbol_id": 3}, ""},
		{"image", map[string]interface{}{"type": "image", "bg_color": "#000000", "image_content_format": "png", "image_content": "YQ=="}, ""},
		{"simple without symbol", map[string]interface{}{"type": "simple", "bg_color": "#000000"}, "symbol_id is required"},
		{"simple with image", map[string]interface{}{"type": "simple", "bg_color": "#000000", "symbol_id": 3, "image_content": "YQ=="}, "can only be set when"},
		{"image with symbol", map[string]interface{}{"type": "image", "bg_color": "#000000", "symbol_id": 3, "image_content_format": "png", "image_content": "YQ=="}, "symbol_id can only be set"},
		{"image without content", map[string]interface{}{"type": "image", "bg_color": "#000000", "image_content_format": "png"}, "are required"},
	}
	r := resourceSumologicDojoAgent()
	for _, tc := range cases {
		cfg := terraform.NewResourceConfigRaw(map[string]interface{}{
			"name": "n", "description": "d", "avatar": []interface{}{tc.avatar},
		})
		_, err := r.Diff(context.Background(), nil, cfg, nil)
		switch {
		case tc.wantErr == "" && err != nil:
			t.Errorf("%s: unexpected error: %v", tc.name, err)
		case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
			t.Errorf("%s: expected an error containing %q, got %v", tc.name, tc.wantErr, err)
		}
	}
}

func TestDojoIntegrationToolPolicyValuesAreValidatedAtPlanTime(t *testing.T) {
	prior := dojoIntegrationState("c1", map[string]string{"t1": "allow"})
	for _, bad := range []string{"permit", "Allow", ""} {
		_, err := dojoIntegrationPlan(prior, dojoIntegrationConfig("c1", map[string]interface{}{"t1": bad}))
		if err == nil || !strings.Contains(err.Error(), `tool_policy["t1"]`) || !strings.Contains(err.Error(), "allow, ask, deny") {
			t.Errorf("%q must be rejected naming the tool and the allowed values, got %v", bad, err)
		}
	}
	for _, good := range []string{"allow", "ask", "deny"} {
		if _, err := dojoIntegrationPlan(prior, dojoIntegrationConfig("c1", map[string]interface{}{"t1": good})); err != nil {
			t.Errorf("%q must be accepted, got %v", good, err)
		}
	}
	// A value that is only known at apply time must not fail the plan.
	if _, err := dojoIntegrationPlan(prior, dojoIntegrationConfig("c1", map[string]interface{}{"t1": dojoUnknownValue})); err != nil {
		t.Errorf("an unknown value must not fail the plan, got %v", err)
	}
	// Validation also applies to a resource that does not exist yet.
	if _, err := dojoIntegrationPlan(nil, dojoIntegrationConfig("c1", map[string]interface{}{"t1": "permit"})); err == nil {
		t.Errorf("an invalid value must be rejected on create too")
	}
}

// The plan has to tell the reader that tool policies will be recomputed whenever the apply reconnects.
func TestDojoIntegrationPlanShowsWhenToolsAreRecomputed(t *testing.T) {
	toolsRecomputed := func(prior *terraform.InstanceState, config *terraform.ResourceConfig) bool {
		diff, err := dojoIntegrationPlan(prior, config)
		noErr(t, err)
		if diff == nil {
			return false
		}
		for key, attr := range diff.Attributes {
			if (key == "tools" || strings.HasPrefix(key, "tools.")) && attr.NewComputed {
				return true
			}
		}
		return false
	}
	prior := dojoIntegrationState("c1", map[string]string{"t1": "deny", "t2": "ask"})

	if !toolsRecomputed(prior, dojoIntegrationConfig("c1", map[string]interface{}{"t2": "ask"})) {
		t.Errorf("removing a tool from tool_policy reconnects, so tools must be shown as recomputed")
	}
	if !toolsRecomputed(prior, dojoIntegrationConfig("c2", map[string]interface{}{"t1": "deny", "t2": "ask"})) {
		t.Errorf("a different connection_id reconnects, so tools must be shown as recomputed")
	}
	if toolsRecomputed(prior, dojoIntegrationConfig("c1", map[string]interface{}{"t1": "allow", "t2": "ask"})) {
		t.Errorf("changing a policy does not reconnect, so tools must not be shown as recomputed")
	}
}

func TestDojoIntegrationUpdateFailureMessagesSayWhatStateItWasLeftIn(t *testing.T) {
	const base = "/v1/dojo/agents/A1/integrations/i1"
	connected := `{"id":"i1","name":"n","type":"mcp","status":"connected","connection":{"id":"c1","name":"c"},"toolGroups":[]}`
	refused := dojoFakeRoute{409, `{"errors":[{"code":"dojo:conflict","message":"nope"}]}`}
	prior := dojoIntegrationState("c1", map[string]string{"t1": "deny"})
	changeConnection := dojoIntegrationConfig("c2", map[string]interface{}{"t1": "deny"})

	// The new connection is refused: the integration is connected through the previous one again.
	f := newDojoFakeApi()
	f.on("DELETE", base+"/connection", ok(connected))
	f.on("PUT", base+"/connection", refused, ok(connected))
	err := dojoIntegrationUpdate(t, f.client(t), prior, changeConnection)
	if err == nil || !strings.Contains(err.Error(), `connected through the previous connection "c1" again`) {
		t.Fatalf("expected the error to say the previous connection was restored, got %v", err)
	}
	if f.count("PUT", base+"/connection") != 2 {
		t.Fatalf("expected a second PUT with the previous connection, requests: %v", f.requests)
	}
	assertRequest(t, f.lastWrite(t), "PUT", base+"/connection", map[string]string{"id": "c1"})

	// Neither connection can be set: the integration is left disconnected, and the error says how to fix it.
	f = newDojoFakeApi()
	f.on("DELETE", base+"/connection", ok(connected))
	f.on("PUT", base+"/connection", refused)
	err = dojoIntegrationUpdate(t, f.client(t), prior, changeConnection)
	if err == nil || !strings.Contains(err.Error(), "It is now disconnected") || !strings.Contains(err.Error(), "terraform apply again") {
		t.Fatalf("expected the error to say the integration is disconnected, got %v", err)
	}

	// The same connection is refused (a removed tool): there is no previous connection to go back to.
	f = newDojoFakeApi()
	f.on("DELETE", base+"/connection", ok(connected))
	f.on("PUT", base+"/connection", refused)
	err = dojoIntegrationUpdate(t, f.client(t), prior, dojoIntegrationConfig("c1", nil))
	if err == nil || !strings.Contains(err.Error(), "It is now disconnected") {
		t.Fatalf("expected the error to say the integration is disconnected, got %v", err)
	}
	if f.count("PUT", base+"/connection") != 1 {
		t.Fatalf("there is no different connection to restore, requests: %v", f.requests)
	}

	// Reconnected, but the policies could not be applied.
	f = newDojoFakeApi()
	f.on("DELETE", base+"/connection", ok(connected))
	f.on("PUT", base+"/connection", ok(connected))
	f.on("PATCH", base+"/tools", dojoFakeRoute{400, `{"errors":[{"code":"dojo:bad_policy"}]}`})
	err = dojoIntegrationUpdate(t, f.client(t), prior, changeConnection)
	if err == nil || !strings.Contains(err.Error(), "was reconnected") || !strings.Contains(err.Error(), "default policy") {
		t.Fatalf("expected the error to say the integration was reconnected with default policies, got %v", err)
	}

	// The disconnect itself fails: nothing changed, so the plain error is returned.
	f = newDojoFakeApi()
	f.on("DELETE", base+"/connection", dojoFakeRoute{403, `{"errors":[{"code":"forbidden"}]}`})
	err = dojoIntegrationUpdate(t, f.client(t), prior, changeConnection)
	if err == nil || strings.Contains(err.Error(), "disconnected") {
		t.Fatalf("expected the plain API error, got %v", err)
	}
}
