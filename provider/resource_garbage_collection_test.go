package provider

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const harborGCMain = "harbor_garbage_collection.main"

func testAccCheckGCDestroy(s *terraform.State) error {
	apiClient := testAccProvider.Meta().(*client.Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "harbor_garbage_collection" {
			continue
		}

		resp, _, _, err := apiClient.SendRequest("GET", rs.Primary.ID, nil, 200)
		if err != nil {
			return fmt.Errorf("Resouse was not delete \n %s", resp)
		}
		if resp != "" {
			return fmt.Errorf("Resouse was not delete \n %s", resp)
		}

	}

	return nil
}

func TestAccGCUpdate(t *testing.T) {
	// Harbor supports delete_tag since 2.15.0. Older versions ignore it and
	// never return it, so it is only set from 2.15.0 on and reads back false
	// before.
	deleteTag := compareVersion(getTestHarborVersion(), "2.15.0") >= 0

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckGCDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckGCBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborGCMain),
					resource.TestCheckResourceAttr(
						harborGCMain, "schedule", "Daily"),
				),
			},
			{
				Config: testAccCheckGCUpdate(deleteTag),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborGCMain),
					resource.TestCheckResourceAttr(
						harborGCMain, "schedule", "Hourly"),
					resource.TestCheckResourceAttr(
						harborGCMain, "delete_untagged", "true"),
					resource.TestCheckResourceAttr(
						harborGCMain, "delete_tag", strconv.FormatBool(deleteTag)),
				),
			},
			{
				Config:             testAccCheckGCSchedulePresetLower(deleteTag),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testAccCheckGCSchedulePresetUpper(deleteTag),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testAccCheckGCScheduleCronMatchingPreset(deleteTag),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccCheckGCScheduleCustomCron(deleteTag),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(harborGCMain),
					resource.TestCheckResourceAttr(
						harborGCMain, "schedule", "0 5 4 * * *"),
				),
			},
		},
	})
}

func testAccCheckGCBasic() string {
	return `
	resource "harbor_garbage_collection" "main" {
		schedule        = "Daily"
	}
	`
}

func testAccCheckGCUpdate(deleteTag bool) string {
	return fmt.Sprintf(`
	resource "harbor_garbage_collection" "main" {
		schedule        = "Hourly"
		delete_untagged = true
		workers 			  = 2
		%s
	}
	`, testAccGCDeleteTag(deleteTag))
}

func testAccCheckGCSchedulePresetLower(deleteTag bool) string {
	return fmt.Sprintf(`
	resource "harbor_garbage_collection" "main" {
		schedule        = "hourly"
		delete_untagged = true
		workers         = 2
		%s
	}
	`, testAccGCDeleteTag(deleteTag))
}

func testAccCheckGCSchedulePresetUpper(deleteTag bool) string {
	return fmt.Sprintf(`
	resource "harbor_garbage_collection" "main" {
		schedule        = "HOURLY"
		delete_untagged = true
		workers         = 2
		%s
	}
	`, testAccGCDeleteTag(deleteTag))
}

func testAccCheckGCScheduleCronMatchingPreset(deleteTag bool) string {
	return fmt.Sprintf(`
	resource "harbor_garbage_collection" "main" {
		schedule        = "0 0 * * * *"
		delete_untagged = true
		workers         = 2
		%s
	}
	`, testAccGCDeleteTag(deleteTag))
}

func testAccCheckGCScheduleCustomCron(deleteTag bool) string {
	return fmt.Sprintf(`
	resource "harbor_garbage_collection" "main" {
		schedule        = "0 5 4 * * *"
		delete_untagged = true
		workers         = 2
		%s
	}
	`, testAccGCDeleteTag(deleteTag))
}

// testAccGCDeleteTag returns the delete_tag line of the configs, or nothing
// when the Harbor under test does not support it.
func testAccGCDeleteTag(deleteTag bool) string {
	if !deleteTag {
		return ""
	}
	return "delete_tag      = true"
}
