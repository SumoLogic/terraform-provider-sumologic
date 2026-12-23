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
// everything else lives on that agent and is removed with it. Nothing starts a run and nothing changes grants or
// the Owner. There is no acceptance test for sumologic_dojo_agent_task: custom tasks are switched off for every
// organization for now, so creating one fails with dojo:feature_not_enabled.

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
// feature: the knowledge document API is switched on per organization.
func testAccDojoSkipIfNotEnabled(t *testing.T) func(error) error {
	return func(err error) error {
		if err != nil && strings.Contains(err.Error(), "dojo:feature_not_enabled") {
			t.Skipf("feature not enabled for this organization: %v", err)
		}
		return err
	}
}
