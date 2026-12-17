package sumologic

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataSourceFolder_basic(t *testing.T) {
	// The path is needed to build the config, which happens before resource.Test
	// but after testAccPreCheck().
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("Acceptance tests skipped unless env '%s' set", resource.EnvTfAcc)
	}
	testAccPreCheck(t)
	path := getPersonalFolderPath(t)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: folderConfig(path),
				Check: resource.ComposeTestCheckFunc(
					testAccDataSourceFolderCheck("data.sumologic_folder.personal_folder"),
				),
			},
		},
	})
}

func TestAccDataSourceFolder_folder_does_not_exist(t *testing.T) {
	path := "/Library/Users/does-not-exist-" + acctest.RandString(10)
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: folderConfig(path),
				ExpectError: regexp.MustCompile(
					fmt.Sprintf("folder with path '%s' does not exist", regexp.QuoteMeta(path))),
			},
		},
	})
}

func testAccDataSourceFolderCheck(name string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrSet(name, "id"),
		resource.TestCheckResourceAttrSet(name, "name"),
	)
}

func folderConfig(path string) string {
	return fmt.Sprintf(`
		data "sumologic_folder" "personal_folder" {
			path = "%s"
		}
	`, path)
}

// getPersonalFolderPath returns the content path of the personal folder of the
// user running the tests (/Library/Users/<email>), so the test works with any credentials.
func getPersonalFolderPath(t *testing.T) string {
	t.Helper()
	if diags := testAccProvider.Configure(context.Background(), terraform.NewResourceConfigRaw(nil)); diags.HasError() {
		t.Fatalf("failed to configure provider: %v", diags)
	}
	client := testAccProvider.Meta().(*Client)

	folder, err := client.getPersonalFolder()
	if err != nil {
		t.Fatalf("failed to get personal folder: %v", err)
	}
	user, err := client.GetUser(folder.CreatedBy)
	if err != nil {
		t.Fatalf("failed to get owner of personal folder: %v", err)
	}
	if user == nil || user.Email == "" {
		t.Fatalf("owner %q of personal folder not found or has no email", folder.CreatedBy)
	}
	return "/Library/Users/" + user.Email
}
