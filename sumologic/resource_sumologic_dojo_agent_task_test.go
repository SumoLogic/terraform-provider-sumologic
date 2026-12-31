package sumologic

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func testAccDojoAgentTaskConfig(name, instruction, severities string) string {
	return testAccDojoAgentConfig(name, "task", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_task" "test" {
  agent_id    = sumologic_dojo_agent.test.id
  name        = "tf-acc-test task"
  instruction = %q
  enabled     = false

  trigger {
    event_type = "webhook"

    clause {
      condition {
        subject  = "severity"
        operator = "in"
        value    = jsonencode(%s)
      }
      condition {
        subject  = "closed"
        operator = "exists"
      }
    }
  }
}
`, instruction, severities)
}

// Skipped when custom tasks are not enabled for the organization. The task and its agent are both disabled, so
// nothing can fire.
func TestAccSumologicDojoAgentTask_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		ErrorCheck:   testAccDojoSkipIfNotEnabled(t),
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentTaskConfig(name, "Investigate task v1.", `["HIGH", "CRITICAL"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "instruction", "Investigate task v1."),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "enabled", "false"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.event_type", "webhook"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.clause.0.condition.0.value", `["HIGH","CRITICAL"]`),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.clause.0.condition.1.operator", "exists"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_task.test", "task_id"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_task.test", "trigger.0.id"),
				),
			},
			{
				Config: testAccDojoAgentTaskConfig(name, "Investigate task v2.", `["CRITICAL"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "instruction", "Investigate task v2."),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_task.test", "trigger.0.clause.0.condition.0.value", `["CRITICAL"]`),
				),
			},
			{ResourceName: "sumologic_dojo_agent_task.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
