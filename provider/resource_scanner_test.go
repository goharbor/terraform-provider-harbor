package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const harborScannerMain = "harbor_scanner.main"

// Harbor doesn't connect to the scanner adapter when a scanner is updated, the URL only has to be unique.
const scannerUpdatedURL = "http://my-release-harbor-trivy.default.svc.cluster.local:8080"

// getScannerURL returns the URL of a scanner adapter reachable from Harbor (inside Kind cluster).
// Harbor connects to the adapter when a scanner is created and accepts every URL only once, so by
// default the Trivy adapter of the Harbor Helm release is addressed by its namespaced service name,
// which differs from the URL of the Trivy scanner that Harbor registers itself.
func getScannerURL() string {
	if v := os.Getenv("HARBOR_SCANNER_URL"); v != "" {
		return v
	}
	return "http://my-release-harbor-trivy.default.svc:8080"
}

func testAccCheckScannerDestroy(s *terraform.State) error {
	apiClient := testAccProvider.Meta().(*client.Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "harbor_scanner" {
			continue
		}

		resp, _, _, err := apiClient.SendRequest("GET", rs.Primary.ID, nil, 404)
		if err != nil {
			return fmt.Errorf("Resource was not deleted \n %s", resp)
		}
	}

	return nil
}

func TestAccScannerUpdate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckScannerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckScannerBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttrSet(
						harborScannerMain, "uuid"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "name", "test-scanner"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "url", getScannerURL()),
					resource.TestCheckResourceAttr(
						harborScannerMain, "description", ""),
					resource.TestCheckResourceAttr(
						harborScannerMain, "auth", ""),
					resource.TestCheckResourceAttr(
						harborScannerMain, "skip_certificate_verify", "false"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "use_internal_addr", "false"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "disabled", "false"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "is_default", "false"),
				),
			},
			{
				Config: testAccCheckScannerUpdate(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttr(
						harborScannerMain, "name", "test-scanner-updated"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "url", scannerUpdatedURL),
					resource.TestCheckResourceAttr(
						harborScannerMain, "description", "test scanner"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "auth", "APIKey"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "access_credential", "test-api-key"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "skip_certificate_verify", "true"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "use_internal_addr", "true"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "disabled", "true"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "is_default", "false"),
				),
			},
			{
				ResourceName:      harborScannerMain,
				ImportState:       true,
				ImportStateVerify: true,
				// Harbor doesn't return the access credential.
				ImportStateVerifyIgnore: []string{"access_credential"},
			},
			{
				Config: testAccCheckScannerBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttr(
						harborScannerMain, "name", "test-scanner"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "url", getScannerURL()),
					resource.TestCheckResourceAttr(
						harborScannerMain, "description", ""),
					resource.TestCheckResourceAttr(
						harborScannerMain, "auth", ""),
					resource.TestCheckResourceAttr(
						harborScannerMain, "skip_certificate_verify", "false"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "use_internal_addr", "false"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "disabled", "false"),
				),
			},
		},
	})
}

func TestAccScannerDefault(t *testing.T) {
	var previousDefault string
	t.Cleanup(func() {
		testAccRestoreDefaultScanner(t, previousDefault)
	})

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckScannerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckScannerDefault(""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttr(
						harborScannerMain, "is_default", "false"),
					testAccCheckScannerRememberDefault(&previousDefault),
				),
			},
			{
				Config: testAccCheckScannerDefault("is_default = true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						harborScannerMain, "is_default", "true"),
					testAccCheckScannerIsTheOnlyDefault(harborScannerMain),
				),
			},
			{
				// Without is_default in the configuration, the scanner stays the default.
				Config: testAccCheckScannerDefault(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						harborScannerMain, "is_default", "true"),
				),
			},
			{
				Config:      testAccCheckScannerDefault("disabled = true"),
				ExpectError: regexp.MustCompile("is_default and disabled can't both be true"),
			},
			{
				Config:      testAccCheckScannerDefault("is_default = false"),
				ExpectError: regexp.MustCompile("is still the default scanner"),
			},
		},
	})
}

func TestAccScannerWriteOnlyAccessCredential(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckScannerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckScannerWriteOnly("test-token", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttr(
						harborScannerMain, "auth", "Bearer"),
					resource.TestCheckResourceAttr(
						harborScannerMain, "access_credential_wo_version", "1"),
					resource.TestCheckNoResourceAttr(
						harborScannerMain, "access_credential_wo"),
				),
			},
			{
				Config: testAccCheckScannerWriteOnly("test-token-rotated", 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborScannerMain),
					resource.TestCheckResourceAttr(
						harborScannerMain, "access_credential_wo_version", "2"),
					resource.TestCheckNoResourceAttr(
						harborScannerMain, "access_credential_wo"),
				),
			},
		},
	})
}

// testAccCheckScannerRememberDefault stores the name of the default scanner, before the test replaces it.
func testAccCheckScannerRememberDefault(name *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[harborScannerMain]
		if !ok {
			return fmt.Errorf("Not found: %s", harborScannerMain)
		}

		scanners, err := testAccListScanners()
		if err != nil {
			return err
		}

		for _, v := range scanners {
			if v.IsDefault && models.PathScanners+"/"+v.UUID != rs.Primary.ID {
				*name = v.Name
			}
		}
		return nil
	}
}

// testAccCheckScannerIsTheOnlyDefault checks that Harbor unmarked the previous default scanner.
func testAccCheckScannerIsTheOnlyDefault(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}

		scanners, err := testAccListScanners()
		if err != nil {
			return err
		}

		for _, v := range scanners {
			if v.IsDefault != (models.PathScanners+"/"+v.UUID == rs.Primary.ID) {
				return fmt.Errorf("scanner %s has is_default %t", v.Name, v.IsDefault)
			}
		}
		return nil
	}
}

// testAccRestoreDefaultScanner marks the previous default scanner as default again, as Harbor has no
// default scanner left once the default harbor_scanner is destroyed.
func testAccRestoreDefaultScanner(t *testing.T, name string) {
	if name == "" {
		return
	}

	apiClient := testAccProvider.Meta().(*client.Client)
	if err := apiClient.SetDefaultScanner(name); err != nil {
		t.Errorf("unable to restore %s as default scanner: %s", name, err)
	}
}

func testAccListScanners() ([]models.ScannerBody, error) {
	apiClient := testAccProvider.Meta().(*client.Client)

	resp, _, _, err := apiClient.SendRequest("GET", models.PathScanners, nil, 200)
	if err != nil {
		return nil, err
	}

	var scanners []models.ScannerBody
	err = json.Unmarshal([]byte(resp), &scanners)
	return scanners, err
}

// The trailing slash of the url is dropped by Harbor and must not show up as a change.
func testAccCheckScannerBasic() string {
	return fmt.Sprintf(`
	resource "harbor_scanner" "main" {
		name = "test-scanner"
		url  = "%s/"
	}
	`, getScannerURL())
}

func testAccCheckScannerUpdate() string {
	return fmt.Sprintf(`
	resource "harbor_scanner" "main" {
		name                    = "test-scanner-updated"
		url                     = "%s"
		description             = "test scanner"
		auth                    = "APIKey"
		access_credential       = "test-api-key"
		skip_certificate_verify = true
		use_internal_addr       = true
		disabled                = true
	}
	`, scannerUpdatedURL)
}

func testAccCheckScannerDefault(attribute string) string {
	return fmt.Sprintf(`
	resource "harbor_scanner" "main" {
		name = "test-default-scanner"
		url  = "%s"
		%s
	}
	`, getScannerURL(), attribute)
}

func testAccCheckScannerWriteOnly(token string, version int) string {
	return fmt.Sprintf(`
	resource "harbor_scanner" "main" {
		name                         = "test-write-only-scanner"
		url                          = "%s"
		auth                         = "Bearer"
		access_credential_wo         = "%s"
		access_credential_wo_version = %d
	}
	`, getScannerURL(), token, version)
}
