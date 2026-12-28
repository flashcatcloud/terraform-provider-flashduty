package provider

import (
	"fmt"
	"testing"
	"time"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestScheduleResourceSchemaWebhookSettingsSensitive(t *testing.T) {
	r := NewScheduleResource()
	var resp fwresource.SchemaResponse
	r.Schema(t.Context(), fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", resp.Diagnostics)
	}

	notifyAttr, ok := resp.Schema.Attributes["notify"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("notify attribute is not a SingleNestedAttribute")
	}
	webhooksAttr, ok := notifyAttr.Attributes["webhooks"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatal("notify.webhooks attribute is not a ListNestedAttribute")
	}
	settingsAttr, ok := webhooksAttr.NestedObject.Attributes["settings"]
	if !ok {
		t.Fatal("notify.webhooks.settings attribute not found")
	}
	if !settingsAttr.IsSensitive() {
		t.Fatal("notify.webhooks[].settings must be marked Sensitive")
	}
}

func TestAccScheduleResource(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-test")
	startTime := time.Now().Unix()
	memberID := testAccGetEnv(t, "FLASHDUTY_TEST_MEMBER_ID")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccScheduleResourceConfig(rName, "Test schedule description", startTime, memberID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_schedule.test", "schedule_name", rName),
					resource.TestCheckResourceAttr("flashduty_schedule.test", "description", "Test schedule description"),
					resource.TestCheckResourceAttrSet("flashduty_schedule.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "flashduty_schedule.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccScheduleResourceConfig(rName, "Updated description", startTime, memberID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_schedule.test", "description", "Updated description"),
				),
			},
		},
	})
}

func testAccScheduleResourceConfig(name, description string, startTime int64, memberID string) string {
	return fmt.Sprintf(`
resource "flashduty_schedule" "test" {
  schedule_name = %[1]q
  description   = %[2]q

  layers = [
    {
      layer_name     = "Primary Layer"
      mode           = 0
      rotation_unit  = "day"
      rotation_value = 1
      layer_start    = %[3]d

      groups = [
        {
          group_name = "Group 1"
          members = [
            {
              role_id    = 0
              person_ids = [%[4]s]
            }
          ]
        }
      ]
    }
  ]
}
`, name, description, startTime, memberID)
}
