package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceScanner_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckScannerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceScannerConfigBasic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.harbor_scanner.test", "id", "harbor_scanner.test", "id"),
					resource.TestCheckResourceAttrPair("data.harbor_scanner.test", "uuid", "harbor_scanner.test", "uuid"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "name", "test-data-source-scanner"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "description", "test data source scanner"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "url", getScannerURL()),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "auth", "APIKey"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "skip_certificate_verify", "false"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "use_internal_addr", "true"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "disabled", "false"),
					resource.TestCheckResourceAttr("data.harbor_scanner.test", "is_default", "false"),
					resource.TestCheckNoResourceAttr("data.harbor_scanner.test", "access_credential"),
				),
			},
		},
	})
}

func TestAccDataSourceScanner_notFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccDataSourceScannerConfigNotFound(),
				ExpectError: regexp.MustCompile("unable to find the scanner named: test-missing-scanner"),
			},
		},
	})
}

func testAccDataSourceScannerConfigBasic() string {
	return fmt.Sprintf(`
resource "harbor_scanner" "test" {
	name              = "test-data-source-scanner"
	description       = "test data source scanner"
	url               = "%s"
	auth              = "APIKey"
	access_credential = "test-api-key"
	use_internal_addr = true
}

data "harbor_scanner" "test" {
	name = harbor_scanner.test.name
}
`, getScannerURL())
}

func testAccDataSourceScannerConfigNotFound() string {
	return `
data "harbor_scanner" "test" {
	name = "test-missing-scanner"
}
`
}
