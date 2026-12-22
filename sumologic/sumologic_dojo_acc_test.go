package sumologic

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
)

// TestAccDojoAgent_lifecycle exercises the Dojo API wrappers against the real API. It needs credentials
// (SUMOLOGIC_ACCESSID, SUMOLOGIC_ACCESSKEY and SUMOLOGIC_ENVIRONMENT or SUMOLOGIC_BASE_URL) and TF_ACC=1.
//
// Side effects are kept to one throwaway, disabled agent profile named tf-acc-test-*, which is deleted when the
// test ends, even on failure. Everything else is created on that profile and goes away with it. Deliberately not
// exercised, because they affect real people or quota: starting a manual run (TriggerDojoAgentTaskType),
// changing grants and changing the Owner. Those are only read.
func TestAccDojoAgent_lifecycle(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC is set")
	}
	testAccPreCheck(t)

	client, err := NewClient(
		os.Getenv("SUMOLOGIC_ACCESSID"), os.Getenv("SUMOLOGIC_ACCESSKEY"), os.Getenv("SUMOLOGIC_AUTHJWT"),
		os.Getenv("SUMOLOGIC_ENVIRONMENT"), os.Getenv("SUMOLOGIC_BASE_URL"), false)
	noErr(t, err)

	// skipIfNotEnabled turns "this org does not have the feature" into a skip instead of a failure.
	skipIfNotEnabled := func(t *testing.T, err error) {
		t.Helper()
		if err != nil && (strings.Contains(err.Error(), "feature_not_enabled") || strings.Contains(err.Error(), "forbidden")) {
			t.Skipf("feature not available for this org: %v", err)
		}
	}

	name := acctest.RandomWithPrefix("tf-acc-test")
	symbol := 1
	profile, err := client.CreateDojoAgentProfile(DojoCreateAgentProfileRequest{
		Name:        name,
		Description: "Created by the Terraform provider acceptance tests. Safe to delete.",
		Tags:        []string{"tf-acc-test"},
		NewAvatar:   DojoCreateAvatarRequest{Type: "simple", SymbolId: &symbol, BgColor: "#FF5C5D"},
		Enabled:     boolPtr(false), // a disabled agent refuses runs, so nothing can fire on it
		Learnings:   boolPtr(false),
	})
	noErr(t, err)
	agentId := profile.Id
	t.Cleanup(func() {
		if err := client.DeleteDojoAgentProfile(agentId); err != nil {
			t.Errorf("could not delete test profile %s (%s), delete it by hand: %v", agentId, name, err)
		}
	})
	if profile.Name != name || profile.Enabled == nil || *profile.Enabled {
		t.Fatalf("unexpected created profile: %+v", profile)
	}

	t.Run("profile", func(t *testing.T) {
		updated, err := client.UpdateDojoAgentProfile(agentId, DojoUpdateAgentProfileRequest{Description: strPtr("updated")})
		noErr(t, err)
		if updated.Description != "updated" || updated.Name != name {
			t.Fatalf("unexpected profile after update: %+v", updated)
		}
		got, err := client.GetDojoAgentProfile(agentId)
		noErr(t, err)
		if got == nil || got.Description != "updated" {
			t.Fatalf("unexpected profile: %+v", got)
		}
		list, err := client.ListDojoAgentProfiles()
		noErr(t, err)
		found := false
		for _, p := range list {
			found = found || p.Id == agentId
		}
		if !found {
			t.Fatalf("profile %s missing from the list", agentId)
		}
		avatars, err := client.ListDojoAvatars()
		noErr(t, err)
		if len(avatars) == 0 {
			t.Fatalf("expected at least one avatar")
		}
	})

	t.Run("instruction", func(t *testing.T) {
		in, err := client.UpdateDojoInstruction(agentId, "Answer briefly.")
		skipIfNotEnabled(t, err)
		noErr(t, err)
		got, err := client.GetDojoInstruction(agentId)
		noErr(t, err)
		if in.Content != "Answer briefly." || got == nil || got.Content != "Answer briefly." {
			t.Fatalf("unexpected instruction: %+v / %+v", in, got)
		}
	})

	t.Run("skill", func(t *testing.T) {
		skill, err := client.CreateDojoSkill(agentId, DojoCreateSkillRequest{Title: "tf-acc skill", Description: "d", Content: "c"})
		skipIfNotEnabled(t, err)
		noErr(t, err)
		updated, err := client.UpdateDojoSkill(agentId, skill.Id, DojoUpdateSkillRequest{Content: strPtr("c2")})
		noErr(t, err)
		if updated.Content != "c2" || updated.Title != "tf-acc skill" {
			t.Fatalf("unexpected skill after update: %+v", updated)
		}
		noErr(t, client.DeleteDojoSkill(agentId, skill.Id))
		gone, err := client.GetDojoSkill(agentId, skill.Id)
		noErr(t, err)
		if gone != nil {
			t.Fatalf("skill still exists after delete: %+v", gone)
		}
	})

	t.Run("knowledge_source", func(t *testing.T) {
		src, err := client.CreateDojoKnowledgeSource(agentId, DojoCreateKnowledgeRequest{Title: "tf-acc source", ContentFormat: "text", Content: "hello"})
		skipIfNotEnabled(t, err)
		noErr(t, err)
		updated, err := client.UpdateDojoKnowledgeSource(agentId, src.Id, DojoUpdateKnowledgeRequest{Content: strPtr("hello again")})
		noErr(t, err)
		if updated.Content != "hello again" {
			t.Fatalf("unexpected source after update: %+v", updated)
		}
		noErr(t, client.DeleteDojoKnowledgeSource(agentId, src.Id))
		gone, err := client.GetDojoKnowledgeSource(agentId, src.Id)
		noErr(t, err)
		if gone != nil {
			t.Fatalf("source still exists after delete: %+v", gone)
		}
	})

	t.Run("knowledge_document", func(t *testing.T) {
		wait := func(job *DojoKnowledgeDocumentJob) {
			t.Helper()
			_, err := client.WaitForDojoKnowledgeDocumentJob(agentId, job.JobId, 3*time.Minute)
			noErr(t, err)
		}
		job, err := client.CreateDojoKnowledgeDocument(agentId, DojoCreateKnowledgeRequest{Title: "tf-acc document", ContentFormat: "text", Content: "hello"})
		skipIfNotEnabled(t, err)
		noErr(t, err)
		docId := job.DocumentId
		wait(job) // update and delete are refused with 409 while a job is not final

		job, err = client.UpdateDojoKnowledgeDocument(agentId, docId, DojoUpdateKnowledgeRequest{Content: strPtr("hello again")})
		noErr(t, err)
		wait(job)

		doc, err := client.GetDojoKnowledgeDocument(agentId, docId)
		noErr(t, err)
		if doc == nil || doc.Title != "tf-acc document" {
			t.Fatalf("unexpected document: %+v", doc)
		}

		job, err = client.DeleteDojoKnowledgeDocument(agentId, docId)
		noErr(t, err)
		wait(job)
		gone, err := client.GetDojoKnowledgeDocument(agentId, docId)
		noErr(t, err)
		if gone != nil {
			t.Fatalf("document still exists after delete: %+v", gone)
		}
	})

	t.Run("task", func(t *testing.T) {
		// Disabled and without triggers: it can never run.
		task, err := client.CreateDojoAgentTask(agentId, DojoCreateAgentTaskRequest{Name: "tf-acc task", Instruction: "Do nothing.", Enabled: boolPtr(false)})
		skipIfNotEnabled(t, err)
		noErr(t, err)
		if task.Enabled {
			t.Fatalf("task should be disabled: %+v", task)
		}

		// The trigger stays disabled too, and is only added to check that conditions round-trip.
		trigger := DojoTaskTrigger{EventType: "webhook", Enabled: false, Condition: DojoTaskTriggerCondition{
			Mode:    "include",
			Clauses: [][]DojoTaskLeafCondition{{{Subject: "severity", Operator: "exists"}}},
		}}
		updated, err := client.UpdateDojoAgentTask(agentId, task.Id, DojoUpdateAgentTaskRequest{Triggers: &[]DojoTaskTrigger{trigger}})
		noErr(t, err)
		if len(updated.Triggers) != 1 || updated.Triggers[0].EventType != "webhook" || updated.Triggers[0].Enabled {
			t.Fatalf("unexpected triggers: %+v", updated.Triggers)
		}

		noErr(t, client.ToggleDojoAgentTask(agentId, task.Id, false))
		tasks, err := client.ListDojoAgentTasks(agentId)
		noErr(t, err)
		if len(tasks) != 1 || tasks[0].Id != task.Id {
			t.Fatalf("unexpected tasks: %+v", tasks)
		}

		noErr(t, client.DeleteDojoAgentTask(agentId, task.Id))
		gone, err := client.GetDojoAgentTask(agentId, task.Id)
		noErr(t, err)
		if gone != nil {
			t.Fatalf("task still exists after delete: %+v", gone)
		}
	})

	t.Run("read_only", func(t *testing.T) {
		templates, err := client.ListDojoTaskTemplates()
		noErr(t, err)
		t.Logf("%d task templates", len(templates))

		events, err := client.GetDojoTriggerSchema("")
		noErr(t, err)
		if len(events) == 0 {
			t.Fatalf("expected the trigger schema to list event types")
		}

		integrations, err := client.ListDojoAgentIntegrations(agentId)
		skipIfNotEnabled(t, err)
		noErr(t, err)
		t.Logf("%d integrations", len(integrations.Integrations))

		grants, err := client.ListDojoAgentPermissions(agentId)
		noErr(t, err)
		t.Logf("%d grants", len(grants))

		owner, err := client.GetDojoAgentOwner(agentId)
		noErr(t, err)
		if owner == nil || owner.Type == "" {
			t.Fatalf("unexpected owner: %+v", owner)
		}
	})
}
