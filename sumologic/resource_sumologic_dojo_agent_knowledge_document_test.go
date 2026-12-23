package sumologic

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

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
