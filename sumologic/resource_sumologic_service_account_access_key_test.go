package sumologic

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func testAccServiceAccountAccessKeyConfig(suffix string, label string, scopes string, extra string) string {
	return fmt.Sprintf(`
resource "sumologic_role" "foo" {
  name         = "tf-acc-%[1]s"
  description  = "Role for an access key acceptance test"
  capabilities = ["viewCollectors", "manageCollectors"]
}

resource "sumologic_service_account" "foo" {
  name     = "tf-acc-%[1]s"
  email    = "tf-acc-%[1]s@example.com"
  role_ids = [sumologic_role.foo.id]
}

resource "sumologic_service_account_access_key" "foo" {
  service_account_id = sumologic_service_account.foo.id
  label              = "%[2]s"
  scopes             = %[3]s
  %[4]s
}
`, suffix, label, scopes, extra)
}

func testAccCheckServiceAccountAccessKeyDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*Client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sumologic_service_account_access_key" {
			continue
		}
		serviceAccountId, accessId, err := splitAccessKeyResourceId(rs.Primary.ID)
		if err != nil {
			return err
		}
		key, err := client.GetServiceAccountAccessKey(serviceAccountId, accessId)
		if err != nil {
			return fmt.Errorf("error checking access key %s: %v", rs.Primary.ID, err)
		}
		if key != nil {
			return fmt.Errorf("access key %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCheckServiceAccountAccessKeyOnServer compares an attribute of the key as the API reports it.
func testAccCheckServiceAccountAccessKeyOnServer(resourceName string, check func(*ServiceAccountAccessKey) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		serviceAccountId, accessId, err := splitAccessKeyResourceId(rs.Primary.ID)
		if err != nil {
			return err
		}
		key, err := testAccProvider.Meta().(*Client).GetServiceAccountAccessKey(serviceAccountId, accessId)
		if err != nil {
			return err
		}
		if key == nil {
			return fmt.Errorf("access key %s does not exist in the org", rs.Primary.ID)
		}
		return check(key)
	}
}

// testAccRotationEnabled reports whether the organization allows rotating access keys. The rotate call answers
// "not implemented" before it looks at the access id, so a call with an unknown id tells the two cases apart.
func testAccRotationEnabled(t *testing.T) bool {
	t.Helper()
	testAccPreCheck(t)
	client, err := NewClient(
		os.Getenv("SUMOLOGIC_ACCESSID"), os.Getenv("SUMOLOGIC_ACCESSKEY"), "",
		os.Getenv("SUMOLOGIC_ENVIRONMENT"), os.Getenv("SUMOLOGIC_BASE_URL"), false)
	if err != nil {
		t.Fatalf("could not create a client: %v", err)
	}
	_, err = client.RotateAccessKey("suTfAccProbe0000")
	if err == nil {
		return true
	}
	return !strings.Contains(err.Error(), "not_implemented")
}

func TestAccSumologicServiceAccountAccessKey_basic(t *testing.T) {
	suffix := uuid.New().String()[:8]
	var firstSecret string

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "label", "tf-acc-"+suffix),
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "disabled", "false"),
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "scopes.#", "1"),
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "effective_scopes.#", "1"),
					resource.TestCheckResourceAttrSet("sumologic_service_account_access_key.foo", "access_id"),
					resource.TestCheckResourceAttrSet("sumologic_service_account_access_key.foo", "key"),
					resource.TestCheckResourceAttrSet("sumologic_service_account_access_key.foo", "created_at"),
					func(s *terraform.State) error {
						firstSecret = s.RootModule().Resources["sumologic_service_account_access_key.foo"].Primary.Attributes["key"]
						return nil
					},
				),
			},
			{
				// A refresh must keep the secret, because the API never returns it again.
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, ""),
				Check: func(s *terraform.State) error {
					got := s.RootModule().Resources["sumologic_service_account_access_key.foo"].Primary.Attributes["key"]
					if got != firstSecret {
						return fmt.Errorf("the secret in state changed without a rotation")
					}
					return nil
				},
			},
			{
				ResourceName:            "sumologic_service_account_access_key.foo",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"key", "rotation_trigger"},
			},
		},
	})
}

func TestAccSumologicServiceAccountAccessKey_updateInPlace(t *testing.T) {
	suffix := uuid.New().String()[:8]
	var id string

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, `cors_headers = ["https://a.example.com"]`),
				Check:  testAccStoreServiceAccountID("sumologic_service_account_access_key.foo", &id),
			},
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors", "manageCollectors"]`, `cors_headers = ["https://a.example.com", "https://b.example.com"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "scopes.#", "2"),
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "cors_headers.#", "2"),
					testAccCheckServiceAccountIDUnchanged("sumologic_service_account_access_key.foo", &id),
					testAccCheckServiceAccountAccessKeyOnServer("sumologic_service_account_access_key.foo", func(k *ServiceAccountAccessKey) error {
						if len(k.Scopes) != 2 || len(k.CorsHeaders) != 2 {
							return fmt.Errorf("expected 2 scopes and 2 cors headers on the server, got %v and %v", k.Scopes, k.CorsHeaders)
						}
						return nil
					}),
				),
			},
			{
				// Disabling must not remove the scopes.
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors", "manageCollectors"]`, `cors_headers = ["https://a.example.com", "https://b.example.com"]
  disabled     = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "disabled", "true"),
					testAccCheckServiceAccountIDUnchanged("sumologic_service_account_access_key.foo", &id),
					testAccCheckServiceAccountAccessKeyOnServer("sumologic_service_account_access_key.foo", func(k *ServiceAccountAccessKey) error {
						if !k.Disabled || len(k.Scopes) != 2 {
							return fmt.Errorf("expected a disabled key with 2 scopes, got disabled=%v scopes=%v", k.Disabled, k.Scopes)
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccSumologicServiceAccountAccessKey_createDisabled(t *testing.T) {
	suffix := uuid.New().String()[:8]

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, `disabled = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_service_account_access_key.foo", "disabled", "true"),
					resource.TestCheckResourceAttrSet("sumologic_service_account_access_key.foo", "key"),
				),
			},
		},
	})
}

func TestAccSumologicServiceAccountAccessKey_labelChangeReplaces(t *testing.T) {
	suffix := uuid.New().String()[:8]
	var id string

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-one-"+suffix, `["viewCollectors"]`, ""),
				Check:  testAccStoreServiceAccountID("sumologic_service_account_access_key.foo", &id),
			},
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-two-"+suffix, `["viewCollectors"]`, ""),
				Check: func(s *terraform.State) error {
					if s.RootModule().Resources["sumologic_service_account_access_key.foo"].Primary.ID == id {
						return fmt.Errorf("a new label must create a new key")
					}
					return nil
				},
			},
		},
	})
}

func TestAccSumologicServiceAccountAccessKey_rotation(t *testing.T) {
	suffix := uuid.New().String()[:8]
	var id, secret string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if !testAccRotationEnabled(t) {
				t.Skip("rotating access keys is not enabled for this organization")
			}
		},
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, `rotation_trigger = "one"
  disabled         = true`),
				Check: func(s *terraform.State) error {
					attrs := s.RootModule().Resources["sumologic_service_account_access_key.foo"].Primary
					id, secret = attrs.ID, attrs.Attributes["key"]
					return nil
				},
			},
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, `rotation_trigger = "two"
  disabled         = true`),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						attrs := s.RootModule().Resources["sumologic_service_account_access_key.foo"].Primary
						if attrs.ID != id {
							return fmt.Errorf("a rotation must keep the access id")
						}
						if attrs.Attributes["key"] == "" || attrs.Attributes["key"] == secret {
							return fmt.Errorf("a rotation must store a new secret")
						}
						return nil
					},
					// Rotating enables the key, so it has to be disabled again in the same apply.
					testAccCheckServiceAccountAccessKeyOnServer("sumologic_service_account_access_key.foo", func(k *ServiceAccountAccessKey) error {
						if !k.Disabled {
							return fmt.Errorf("the key must still be disabled after the rotation")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccSumologicServiceAccountAccessKey_missingScopes(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
resource "sumologic_service_account_access_key" "foo" {
  service_account_id = "0000000000000001"
  label              = "tf-acc"
  scopes             = []
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Not enough list items`),
			},
		},
	})
}

// A key whose service account is deleted outside Terraform is removed from state on the next refresh.
func TestAccSumologicServiceAccountAccessKey_removedWithServiceAccount(t *testing.T) {
	suffix := uuid.New().String()[:8]

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckServiceAccountAccessKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, ""),
			},
			{
				PreConfig: func() {
					client := testAccProvider.Meta().(*Client)
					accounts, err := client.ListServiceAccounts()
					if err != nil {
						t.Fatalf("could not list service accounts: %v", err)
					}
					for _, account := range accounts {
						if account.Email == fmt.Sprintf("tf-acc-%s@example.com", suffix) {
							if err := client.DeleteServiceAccount(account.ID, "", true); err != nil {
								t.Fatalf("could not delete the service account: %v", err)
							}
						}
					}
				},
				Config:             testAccServiceAccountAccessKeyConfig(suffix, "tf-acc-"+suffix, `["viewCollectors"]`, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
