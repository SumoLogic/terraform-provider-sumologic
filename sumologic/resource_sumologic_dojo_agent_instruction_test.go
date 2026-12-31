package sumologic

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func testAccDojoAgentInstructionConfig(name, content string) string {
	return testAccDojoAgentConfig(name, "instruction", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_instruction" "test" {
  agent_id = sumologic_dojo_agent.test.id
  content  = %q
}
`, content)
}

func TestAccSumologicDojoAgentInstruction_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentInstructionConfig(name, "Answer briefly."),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_instruction.test", "content", "Answer briefly."),
			},
			{
				Config: testAccDojoAgentInstructionConfig(name, "Answer in detail."),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_instruction.test", "content", "Answer in detail."),
			},
			{
				// An empty instruction is valid and clears it.
				Config: testAccDojoAgentInstructionConfig(name, ""),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_instruction.test", "content", ""),
			},
			{ResourceName: "sumologic_dojo_agent_instruction.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
