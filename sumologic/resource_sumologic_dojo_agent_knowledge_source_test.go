package sumologic

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func testAccDojoAgentKnowledgeSourceConfig(name, content string) string {
	return testAccDojoAgentConfig(name, "knowledge source", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_knowledge_source" "test" {
  agent_id       = sumologic_dojo_agent.test.id
  title          = "tf-acc-test source"
  content_format = "text"
  content        = %q
}
`, content)
}

func TestAccSumologicDojoAgentKnowledgeSource_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDojoAgentKnowledgeSourceConfig(name, "source v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_knowledge_source.test", "content", "source v1"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_knowledge_source.test", "source_id"),
				),
			},
			{
				Config: testAccDojoAgentKnowledgeSourceConfig(name, "source v2"),
				Check:  resource.TestCheckResourceAttr("sumologic_dojo_agent_knowledge_source.test", "content", "source v2"),
			},
			{ResourceName: "sumologic_dojo_agent_knowledge_source.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
