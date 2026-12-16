package sumologic

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccSumologicKinesisLogSource_create(t *testing.T) {
	var kinesisLogSource KinesisLogSource
	var collector Collector
	cName, cDescription, cCategory := getRandomizedParams()
	sName, sDescription, sCategory := getRandomizedParams()
	kinesisLogResourceName := "sumologic_kinesis_log_source.kinesisLog"
	testAwsRoleArn := os.Getenv("SUMOLOGIC_TEST_ROLE_ARN")
	testAwsBucket := os.Getenv("SUMOLOGIC_TEST_BUCKET_NAME")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckWithAWS(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckKinesisLogSourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSumologicKinesisLogSourceConfig(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKinesisLogSourceExists(kinesisLogResourceName, &kinesisLogSource),
					testAccCheckKinesisLogSourceValues(&kinesisLogSource, sName, sDescription, sCategory),
					testAccCheckCollectorExists("sumologic_collector.test", &collector),
					testAccCheckCollectorValues(&collector, cName, cDescription, cCategory, "Etc/UTC", ""),
					resource.TestCheckResourceAttrSet(kinesisLogResourceName, "id"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "name", sName),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "description", sDescription),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "category", sCategory),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "content_type", "KinesisLog"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "path.0.type", "KinesisLogPath"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "path.0.bucket_name", testAwsBucket),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "authentication.0.type", "AWSRoleBasedAuthentication"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "authentication.0.role_arn", testAwsRoleArn),
				),
			},
			{
				// Importing reads everything from the API, so this only passes if Read writes the S3 replay settings
				// (path and authentication) back into the state.
				ResourceName:      kinesisLogResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The importer needs "<collector id>/<source id>"; the default is only the source id.
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[kinesisLogResourceName]
					if !ok {
						return "", fmt.Errorf("resource %s not found in state", kinesisLogResourceName)
					}
					return fmt.Sprintf("%s/%s", rs.Primary.Attributes["collector_id"], rs.Primary.ID), nil
				},
			},
		},
	})
}
func TestAccSumologicKinesisLogSource_update(t *testing.T) {
	var kinesisLogSource KinesisLogSource
	cName, cDescription, cCategory := getRandomizedParams()
	sName, sDescription, sCategory := getRandomizedParams()
	sNameUpdated, sDescriptionUpdated, sCategoryUpdated := getRandomizedParams()
	kinesisLogResourceName := "sumologic_kinesis_log_source.kinesisLog"
	testAwsRoleArn := os.Getenv("SUMOLOGIC_TEST_ROLE_ARN")
	testAwsBucket := os.Getenv("SUMOLOGIC_TEST_BUCKET_NAME")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckWithAWS(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckKinesisLogSourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSumologicKinesisLogSourceConfig(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKinesisLogSourceExists(kinesisLogResourceName, &kinesisLogSource),
					testAccCheckKinesisLogSourceValues(&kinesisLogSource, sName, sDescription, sCategory),
					resource.TestCheckResourceAttrSet(kinesisLogResourceName, "id"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "name", sName),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "description", sDescription),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "category", sCategory),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "content_type", "KinesisLog"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "path.0.type", "KinesisLogPath"),
				),
			},
			{
				Config: testAccSumologicKinesisLogSourceConfig(cName, cDescription, cCategory, sNameUpdated, sDescriptionUpdated, sCategoryUpdated, testAwsRoleArn, testAwsBucket),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKinesisLogSourceExists(kinesisLogResourceName, &kinesisLogSource),
					testAccCheckKinesisLogSourceValues(&kinesisLogSource, sNameUpdated, sDescriptionUpdated, sCategoryUpdated),
					resource.TestCheckResourceAttrSet(kinesisLogResourceName, "id"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "name", sNameUpdated),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "description", sDescriptionUpdated),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "category", sCategoryUpdated),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "content_type", "KinesisLog"),
					resource.TestCheckResourceAttr(kinesisLogResourceName, "path.0.type", "KinesisLogPath"),
				),
			},
		},
	})
}
func testAccCheckKinesisLogSourceDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*Client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sumologic_kinesis_log_source" {
			continue
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("HTTP Source destruction check: HTTP Source ID is not set")
		}
		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Encountered an error: %w", err)
		}
		collectorID, err := strconv.Atoi(rs.Primary.Attributes["collector_id"])
		if err != nil {
			return fmt.Errorf("Encountered an error: %w", err)
		}
		s, err := client.GetKinesisLogSource(collectorID, id)
		if err != nil {
			return fmt.Errorf("Encountered an error: %w", err)
		}
		if s != nil {
			return fmt.Errorf("KinesisLog Source still exists")
		}
	}
	return nil
}
func testAccCheckKinesisLogSourceExists(n string, kinesisLogSource *KinesisLogSource) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("KinesisLog Source ID is not set")
		}
		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("KinesisLog Source id should be int; got %s", rs.Primary.ID)
		}
		collectorID, err := strconv.Atoi(rs.Primary.Attributes["collector_id"])
		if err != nil {
			return fmt.Errorf("Encountered an error: %w", err)
		}
		c := testAccProvider.Meta().(*Client)
		kinesisLogSourceResp, err := c.GetKinesisLogSource(collectorID, id)
		if err != nil {
			return err
		}
		*kinesisLogSource = *kinesisLogSourceResp
		return nil
	}
}
func testAccCheckKinesisLogSourceValues(kinesisLogSource *KinesisLogSource, name, description, category string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if kinesisLogSource.Name != name {
			return fmt.Errorf("bad name, expected \"%s\", got: %#v", name, kinesisLogSource.Name)
		}
		if kinesisLogSource.Description != description {
			return fmt.Errorf("bad description, expected \"%s\", got: %#v", description, kinesisLogSource.Description)
		}
		if kinesisLogSource.Category != category {
			return fmt.Errorf("bad category, expected \"%s\", got: %#v", category, kinesisLogSource.Category)
		}
		return nil
	}
}
func testAccSumologicKinesisLogSourceConfig(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket string) string {
	return fmt.Sprintf(`
resource "sumologic_collector" "test" {
    name = "%s"
    description = "%s"
    category = "%s"
}

resource "sumologic_kinesis_log_source" "kinesisLog" {
    name = "%s"
    description = "%s"
    category = "%s"
    content_type  = "KinesisLog"
    collector_id = "${sumologic_collector.test.id}"
    authentication {
        type = "AWSRoleBasedAuthentication"
        role_arn = "%s"
    }
    path {
        type = "KinesisLogPath"
        bucket_name     = "%s"
        path_expression = "http-endpoint-failed/*"
        scan_interval   = 30000
    }
}
`, cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket)
}

func TestGetKinesisLogAuthentication_S3BucketWithRegion(t *testing.T) {
	r := resourceSumologicKinesisLogSource()
	d := r.Data(nil)
	d.Set("authentication", []interface{}{
		map[string]interface{}{
			"type":       "S3BucketAuthentication",
			"access_key": "myAccessKey",
			"secret_key": "mySecretKey",
			"region":     "us-west-2",
			"role_arn":   "",
		},
	})

	auth, err := getKinesisLogAuthentication(d)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if auth.Type != "S3BucketAuthentication" {
		t.Errorf("expected type S3BucketAuthentication, got %s", auth.Type)
	}
	if auth.Region != "us-west-2" {
		t.Errorf("expected region us-west-2, got %s", auth.Region)
	}
	if auth.AwsID != "myAccessKey" {
		t.Errorf("expected AwsID myAccessKey, got %s", auth.AwsID)
	}
	if auth.AwsKey != "mySecretKey" {
		t.Errorf("expected AwsKey mySecretKey, got %s", auth.AwsKey)
	}
}

func TestGetKinesisLogAuthentication_S3BucketWithoutRegion(t *testing.T) {
	r := resourceSumologicKinesisLogSource()
	d := r.Data(nil)
	d.Set("authentication", []interface{}{
		map[string]interface{}{
			"type":       "S3BucketAuthentication",
			"access_key": "myAccessKey",
			"secret_key": "mySecretKey",
			"region":     "",
			"role_arn":   "",
		},
	})

	auth, err := getKinesisLogAuthentication(d)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if auth.Region != "" {
		t.Errorf("expected empty region, got %s", auth.Region)
	}
}

func testAccSumologicKinesisLogSourceNoAuthConfig(cName, cDescription, cCategory, sName, sDescription, sCategory string) string {
	return fmt.Sprintf(`
resource "sumologic_collector" "test" {
    name = "%s"
    description = "%s"
    category = "%s"
}

resource "sumologic_kinesis_log_source" "kinesisLog" {
    name = "%s"
    description = "%s"
    category = "%s"
    content_type  = "KinesisLog"
    collector_id = "${sumologic_collector.test.id}"
    authentication {
        type = "NoAuthentication"
    }
    path {
        type = "NoPathExpression"
    }
}
`, cName, cDescription, cCategory, sName, sDescription, sCategory)
}

func TestFlattenKinesisLogPath_S3Replay(t *testing.T) {
	resources := []KinesisLogResource{{
		ServiceType: "KinesisLog",
		Path: KinesisLogPath{
			Type:           "KinesisLogPath",
			BucketName:     "my-bucket",
			PathExpression: "http-endpoint-failed/*",
			ScanInterval:   300000,
		},
	}}

	// The settings come back from the API even when the configuration has no block (drift or import).
	for _, configHasBlock := range []bool{true, false} {
		got := flattenKinesisLogPath(resources, configHasBlock)
		if len(got) != 1 {
			t.Fatalf("configHasBlock=%v: expected one path block, got %d", configHasBlock, len(got))
		}
		if got[0]["type"] != "KinesisLogPath" || got[0]["bucket_name"] != "my-bucket" ||
			got[0]["path_expression"] != "http-endpoint-failed/*" || got[0]["scan_interval"] != 300000 {
			t.Errorf("configHasBlock=%v: unexpected path block %v", configHasBlock, got[0])
		}
	}
}

func TestFlattenKinesisLogPath_NoReplayProducesNoBlockUnlessConfigured(t *testing.T) {
	for _, pathType := range []string{"", "NoPathExpression"} {
		resources := []KinesisLogResource{{ServiceType: "KinesisLog", Path: KinesisLogPath{Type: pathType}}}

		// Without a block in the configuration there must be no block in state, otherwise users who never
		// configured replay would see a permanent diff.
		if got := flattenKinesisLogPath(resources, false); got != nil {
			t.Errorf("type %q without configured block: expected no block, got %v", pathType, got)
		}
		// With a block in the configuration the block is kept. An empty type means the same as
		// "NoPathExpression", which is what the schema defaults to, so that is what is written.
		got := flattenKinesisLogPath(resources, true)
		if len(got) != 1 || got[0]["type"] != "NoPathExpression" {
			t.Errorf("type %q with configured block: expected a NoPathExpression block, got %v", pathType, got)
		}
	}

	// The API returns a source without S3 replay without any third party resource.
	if got := flattenKinesisLogPath(nil, false); got != nil {
		t.Errorf("no resources and no configured block: expected no block, got %v", got)
	}
	got := flattenKinesisLogPath(nil, true)
	if len(got) != 1 || got[0]["type"] != "NoPathExpression" {
		t.Errorf("no resources with a configured block: expected the NoPathExpression block to be kept, got %v", got)
	}
}

func TestFlattenKinesisLogAuthentication_RoleBased(t *testing.T) {
	resources := []KinesisLogResource{{
		ServiceType:    "KinesisLog",
		Authentication: PollingAuthentication{Type: "AWSRoleBasedAuthentication", RoleARN: "arn:aws:iam::1:role/r", Region: "us-east-1"},
	}}

	for _, current := range [][]interface{}{nil, {map[string]interface{}{"type": "AWSRoleBasedAuthentication"}}} {
		got := flattenKinesisLogAuthentication(resources, current)
		if len(got) != 1 {
			t.Fatalf("expected one authentication block, got %d", len(got))
		}
		if got[0]["type"] != "AWSRoleBasedAuthentication" || got[0]["role_arn"] != "arn:aws:iam::1:role/r" || got[0]["region"] != "us-east-1" {
			t.Errorf("unexpected authentication block %v", got[0])
		}
	}
}

func TestFlattenKinesisLogAuthentication_NeverTakesCredentialsFromTheAPI(t *testing.T) {
	// Even if the API echoed credential fields, they must not reach state. The configured values are kept.
	resources := []KinesisLogResource{{
		ServiceType:    "KinesisLog",
		Authentication: PollingAuthentication{Type: "S3BucketAuthentication", AwsID: "FROM_API_ID", AwsKey: "FROM_API_KEY"},
	}}
	current := []interface{}{map[string]interface{}{"type": "S3BucketAuthentication", "access_key": "cfgId", "secret_key": "cfgKey"}}

	got := flattenKinesisLogAuthentication(resources, current)
	if len(got) != 1 {
		t.Fatalf("expected one authentication block, got %d", len(got))
	}
	if got[0]["access_key"] != "cfgId" || got[0]["secret_key"] != "cfgKey" {
		t.Errorf("credentials must come from the configuration, got %v / %v", got[0]["access_key"], got[0]["secret_key"])
	}

	// Without a configured block the credentials are empty, never the API values.
	got = flattenKinesisLogAuthentication(resources, nil)
	if len(got) != 1 || got[0]["access_key"] != "" || got[0]["secret_key"] != "" {
		t.Errorf("expected empty credentials without configuration, got %v", got)
	}
}

func TestFlattenKinesisLogAuthentication_NoAuthenticationProducesNoBlockUnlessConfigured(t *testing.T) {
	for _, authType := range []string{"", "NoAuthentication"} {
		resources := []KinesisLogResource{{ServiceType: "KinesisLog", Authentication: PollingAuthentication{Type: authType}}}
		if got := flattenKinesisLogAuthentication(resources, nil); got != nil {
			t.Errorf("type %q without configured block: expected no block, got %v", authType, got)
		}
		current := []interface{}{map[string]interface{}{"type": "NoAuthentication"}}
		got := flattenKinesisLogAuthentication(resources, current)
		if len(got) != 1 || got[0]["type"] != "NoAuthentication" {
			t.Errorf("type %q with configured block: expected a NoAuthentication block, got %v", authType, got)
		}
	}

	// The API returns a source without S3 replay without any third party resource.
	if got := flattenKinesisLogAuthentication(nil, nil); got != nil {
		t.Errorf("no resources and no configured block: expected no block, got %v", got)
	}
	current := []interface{}{map[string]interface{}{"type": "NoAuthentication"}}
	got := flattenKinesisLogAuthentication(nil, current)
	if len(got) != 1 || got[0]["type"] != "NoAuthentication" {
		t.Errorf("no resources with a configured block: expected the NoAuthentication block to be kept, got %v", got)
	}
}

// The Read function writes the flattened values into state; make sure the schema accepts exactly this shape.
func TestKinesisLogSourceRead_StateAcceptsFlattenedBlocks(t *testing.T) {
	r := resourceSumologicKinesisLogSource()
	d := r.Data(nil)
	resources := []KinesisLogResource{{
		ServiceType:    "KinesisLog",
		Authentication: PollingAuthentication{Type: "AWSRoleBasedAuthentication", RoleARN: "arn:aws:iam::1:role/r"},
		Path:           KinesisLogPath{Type: "KinesisLogPath", BucketName: "b", PathExpression: "http-endpoint-failed/*", ScanInterval: 300000},
	}}

	if err := d.Set("path", flattenKinesisLogPath(resources, false)); err != nil {
		t.Fatalf("path rejected by the schema: %s", err)
	}
	if err := d.Set("authentication", flattenKinesisLogAuthentication(resources, nil)); err != nil {
		t.Fatalf("authentication rejected by the schema: %s", err)
	}
	if got := d.Get("path.0.bucket_name"); got != "b" {
		t.Errorf("expected path.0.bucket_name b, got %v", got)
	}
	if got := d.Get("path.0.scan_interval"); got != 300000 {
		t.Errorf("expected path.0.scan_interval 300000, got %v", got)
	}
	if got := d.Get("authentication.0.role_arn"); got != "arn:aws:iam::1:role/r" {
		t.Errorf("expected authentication.0.role_arn, got %v", got)
	}
}

// The tests below make sure that reading the S3 replay settings back into the state does not introduce a diff for
// configurations that worked before: after an apply, a plan must be empty.

func testAccSumologicKinesisLogSourceConfigNoReplay(cName, cDescription, cCategory, sName, sDescription, sCategory string) string {
	return fmt.Sprintf(`
resource "sumologic_collector" "test" {
    name = "%s"
    description = "%s"
    category = "%s"
}

resource "sumologic_kinesis_log_source" "kinesisLog" {
    name = "%s"
    description = "%s"
    category = "%s"
    content_type  = "KinesisLog"
    collector_id = "${sumologic_collector.test.id}"
}
`, cName, cDescription, cCategory, sName, sDescription, sCategory)
}

func testAccSumologicKinesisLogSourceConfigReplayWithoutScanInterval(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket string) string {
	return fmt.Sprintf(`
resource "sumologic_collector" "test" {
    name = "%s"
    description = "%s"
    category = "%s"
}

resource "sumologic_kinesis_log_source" "kinesisLog" {
    name = "%s"
    description = "%s"
    category = "%s"
    content_type  = "KinesisLog"
    collector_id = "${sumologic_collector.test.id}"
    authentication {
        type = "AWSRoleBasedAuthentication"
        role_arn = "%s"
    }
    path {
        type = "KinesisLogPath"
        bucket_name     = "%s"
        path_expression = "http-endpoint-failed/*"
    }
}
`, cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket)
}

func TestAccSumologicKinesisLogSource_noReplayHasNoDiff(t *testing.T) {
	cName, cDescription, cCategory := getRandomizedParams()
	sName, sDescription, sCategory := getRandomizedParams()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckKinesisLogSourceDestroy,
		Steps: []resource.TestStep{
			{
				// A source without any S3 replay settings: no path/authentication block, none must appear in the state.
				Config: testAccSumologicKinesisLogSourceConfigNoReplay(cName, cDescription, cCategory, sName, sDescription, sCategory),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("sumologic_kinesis_log_source.kinesisLog", "path.#", "0"),
					resource.TestCheckResourceAttr("sumologic_kinesis_log_source.kinesisLog", "authentication.#", "0"),
				),
			},
			{
				// Same configuration again: the plan must be empty.
				Config:   testAccSumologicKinesisLogSourceConfigNoReplay(cName, cDescription, cCategory, sName, sDescription, sCategory),
				PlanOnly: true,
			},
		},
	})
}

func TestAccSumologicKinesisLogSource_explicitNoReplayHasNoDiff(t *testing.T) {
	cName, cDescription, cCategory := getRandomizedParams()
	sName, sDescription, sCategory := getRandomizedParams()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckKinesisLogSourceDestroy,
		Steps: []resource.TestStep{
			{
				// "off" written explicitly, as NoAuthentication / NoPathExpression blocks.
				Config: testAccSumologicKinesisLogSourceNoAuthConfig(cName, cDescription, cCategory, sName, sDescription, sCategory),
			},
			{
				Config:   testAccSumologicKinesisLogSourceNoAuthConfig(cName, cDescription, cCategory, sName, sDescription, sCategory),
				PlanOnly: true,
			},
		},
	})
}

func TestAccSumologicKinesisLogSource_replayWithoutScanIntervalHasNoDiff(t *testing.T) {
	cName, cDescription, cCategory := getRandomizedParams()
	sName, sDescription, sCategory := getRandomizedParams()
	testAwsRoleArn := os.Getenv("SUMOLOGIC_TEST_ROLE_ARN")
	testAwsBucket := os.Getenv("SUMOLOGIC_TEST_BUCKET_NAME")
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckWithAWS(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckKinesisLogSourceDestroy,
		Steps: []resource.TestStep{
			{
				// scan_interval is not set: the API fills in its own value, which must not show up as a diff.
				Config: testAccSumologicKinesisLogSourceConfigReplayWithoutScanInterval(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket),
			},
			{
				Config:   testAccSumologicKinesisLogSourceConfigReplayWithoutScanInterval(cName, cDescription, cCategory, sName, sDescription, sCategory, testAwsRoleArn, testAwsBucket),
				PlanOnly: true,
			},
		},
	})
}
