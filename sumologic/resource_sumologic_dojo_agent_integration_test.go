package sumologic

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

const (
	testAccDojoIntegrationIdEnv = "SUMOLOGIC_TEST_DOJO_INTEGRATION_ID"
	testAccDojoConnectionIdEnv  = "SUMOLOGIC_TEST_DOJO_CONNECTION_ID"
)

// The integrations and connections of an organization are set up outside Terraform, so this test needs the ID of
// an integration and of one of its connections. It connects them to a throwaway, disabled agent and leaves
// every tool at its default policy; the connection is removed with the agent.
func TestAccSumologicDojoAgentIntegration_basic(t *testing.T) {
	integrationId := os.Getenv(testAccDojoIntegrationIdEnv)
	connectionId := os.Getenv(testAccDojoConnectionIdEnv)
	name := acctest.RandomWithPrefix("tf-acc-test")
	config := testAccDojoAgentConfig(name, "integration", false) + fmt.Sprintf(`
resource "sumologic_dojo_agent_integration" "test" {
  agent_id       = sumologic_dojo_agent.test.id
  integration_id = %q
  connection_id  = %q
}
`, integrationId, connectionId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			if integrationId == "" || connectionId == "" {
				t.Skipf("set %s and %s to run this test", testAccDojoIntegrationIdEnv, testAccDojoConnectionIdEnv)
			}
		},
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckDojoAgentDestroy,
		ErrorCheck:   testAccDojoSkipIfNotEnabled(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_dojo_agent_integration.test", "integration_id", integrationId),
					resource.TestCheckResourceAttr("sumologic_dojo_agent_integration.test", "connection_id", connectionId),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_integration.test", "name"),
					resource.TestCheckResourceAttrSet("sumologic_dojo_agent_integration.test", "type"),
				),
			},
			{ResourceName: "sumologic_dojo_agent_integration.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
