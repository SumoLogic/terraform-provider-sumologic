package sumologic

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// Side effects: every test creates its own agent named tf-acc-test-*, disabled so it can never run, and
// everything else lives on that agent and is removed with it. Tasks are created disabled. Nothing starts a run
// and nothing changes grants or the Owner.

func testAccDojoAgentConfig(name, description string, enabled bool) string {
	return fmt.Sprintf(`
resource "sumologic_dojo_agent" "test" {
  name        = %q
  description = %q
  tags        = ["tf-acc-test"]
  enabled     = %t
  learnings   = false

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#FF5C5D"
  }
}
`, name, description, enabled)
}

func testAccCheckDojoAgentDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*Client)
	for _, r := range s.RootModule().Resources {
		if r.Type != "sumologic_dojo_agent" {
			continue
		}
		profile, err := client.GetDojoAgentProfile(r.Primary.ID)
		if err != nil {
			return fmt.Errorf("could not check agent %s: %w", r.Primary.ID, err)
		}
		if profile != nil {
			return fmt.Errorf("agent %s still exists", r.Primary.ID)
		}
	}
	return nil
}

func TestAccSumologicDojoAgent_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentConfig(name, "created", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "name", name),
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "description", "created"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "enabled", "false"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "avatar.0.symbol_id", "1"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "is_system_profile", "false"),
				),
			},
			{
				Config: testAccDojoAgentConfig(name+"-renamed", "updated", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "name", name+"-renamed"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent.test", "description", "updated"),
				),
			},
			{
				ResourceName:            "sumologic_dojo_agent.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"avatar.0.image_content", "avatar.0.image_content_format"},
			},
		},
	})
}

// testAccDojoSkipIfNotEnabled skips a test whose step failed only because the organization does not have the
// feature: custom tasks and the knowledge document API are switched on per organization.
func testAccDojoSkipIfNotEnabled(t *testing.T) func(error) error {
	return func(err error) error {
		if err != nil && strings.Contains(err.Error(), "dojo:feature_not_enabled") {
			t.Skipf("feature not enabled for this organization: %v", err)
		}
		return err
	}
}

func testAccDojoAgentChildrenConfig(name, instruction, skillContent, sourceContent string) string {
	return testAccDojoAgentConfig(name, "children", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_instruction" "test" {
  agent_id = sumologic_dojo_agent.test.id
  content  = %q
}

resource "sumologic_dojo_agent_skill" "test" {
  agent_id    = sumologic_dojo_agent.test.id
  title       = "tf-acc-test skill"
  description = "Used by the acceptance tests."
  content     = %q
}

resource "sumologic_dojo_agent_knowledge_source" "test" {
  agent_id       = sumologic_dojo_agent.test.id
  title          = "tf-acc-test source"
  content_format = "text"
  content        = %q
}
`, instruction, skillContent, sourceContent)
}

func TestAccSumologicDojoAgentChildren_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentChildrenConfig(name, "Answer briefly.", "skill v1", "source v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_instruction.test", "content", "Answer briefly."),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "content", "skill v1"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "origin", "user"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_knowledge_source.test", "source_id"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_knowledge_source.test", "content", "source v1"),
				),
			},
			{
				Config: testAccDojoAgentChildrenConfig(name, "Answer in detail.", "skill v2", "source v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_instruction.test", "content", "Answer in detail."),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "content", "skill v2"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_knowledge_source.test", "content", "source v2"),
				),
			},
			{ResourceName: "sumologic_dojo_agent_skill.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "sumologic_dojo_agent_knowledge_source.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "sumologic_dojo_agent_instruction.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

// Skipped unless asynchronous indexing is enabled for the organization.
func TestAccSumologicDojoAgentKnowledgeDocument_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	config := func(content string) string {
		return testAccDojoAgentConfig(name, "document", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_knowledge_document" "test" {
  agent_id       = sumologic_dojo_agent.test.id
  title          = "tf-acc-test document"
  content_format = "text"
  content        = %q
}
`, content)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		ErrorCheck:   testAccDojoSkipIfNotEnabled(t),
		Steps: []resource.TestStep{
			{
				Config: config("document v1"),
				Check:  resource.TestCheckResourceAttrSet("sumologic_dojo_agent_knowledge_document.test", "document_id"),
			},
			{Config: config("document v2")},
			{
				ResourceName:            "sumologic_dojo_agent_knowledge_document.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"content"},
			},
		},
	})
}

// Skipped unless custom tasks are enabled for the organization.
func TestAccSumologicDojoAgentTask_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	config := func(enabled bool) string {
		return testAccDojoAgentConfig(name, "task", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_task" "test" {
  agent_id    = sumologic_dojo_agent.test.id
  name        = "tf-acc-test task"
  instruction = "Do nothing."
  enabled     = %t

  trigger {
    event_type = "webhook"
    enabled    = false

    clause {
      condition {
        subject  = "severity"
        operator = "in"
        value    = jsonencode(["HIGH", "CRITICAL"])
      }
      condition {
        subject  = "closed"
        operator = "exists"
      }
    }
  }
}
`, enabled)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		ErrorCheck:   testAccDojoSkipIfNotEnabled(t),
		Steps: []resource.TestStep{
			{
				Config: config(false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "enabled", "false"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.event_type", "webhook"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.clause.0.condition.#", "2"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.clause.0.condition.0.value", `["HIGH","CRITICAL"]`),
				),
			},
			{
				Config: config(true),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "enabled", "true"),
			},
			{ResourceName: "sumologic_dojo_agent_task.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
