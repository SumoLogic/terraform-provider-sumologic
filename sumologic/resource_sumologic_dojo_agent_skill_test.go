package sumologic

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func testAccDojoAgentSkillConfig(name, content string) string {
	return testAccDojoAgentConfig(name, "skill", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_skill" "test" {
  agent_id    = sumologic_dojo_agent.test.id
  title       = "tf-acc-test skill"
  description = "Used by the acceptance tests."
  content     = %q
}
`, content)
}

func TestAccSumologicDojoAgentSkill_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentSkillConfig(name, "skill v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "content", "skill v1"),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "origin", "user"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_skill.test", "skill_id"),
				),
			},
			{
				Config: testAccDojoAgentSkillConfig(name, "skill v2"),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_skill.test", "content", "skill v2"),
			},
			{ResourceName: "sumologic_dojo_agent_skill.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
