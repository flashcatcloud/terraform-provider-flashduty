package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMonitorAlertRuleResource(t *testing.T) {
	folderID := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_FOLDER_ID")
	dsType := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DS_TYPE")
	ruleConfigs := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_RULE_CONFIGS")
	rName := acctest.RandomWithPrefix("tf-test-monitor-rule")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitorAlertRuleResourceConfig(rName, folderID, dsType, ruleConfigs),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_monitor_alert_rule.test", "name", rName),
					resource.TestCheckResourceAttr("flashduty_monitor_alert_rule.test", "ds_type", dsType),
					resource.TestCheckResourceAttr("flashduty_monitor_alert_rule.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("flashduty_monitor_alert_rule.test", "id"),
				),
			},
			{
				ResourceName:      "flashduty_monitor_alert_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccMonitorAlertRuleResourceConfig(rName+"-updated", folderID, dsType, ruleConfigs),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_monitor_alert_rule.test", "name", rName+"-updated"),
				),
			},
		},
	})
}

func TestAccMonitorAlertRuleDataSources(t *testing.T) {
	folderID := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_FOLDER_ID")
	dsType := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DS_TYPE")
	ruleConfigs := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_RULE_CONFIGS")
	rName := acctest.RandomWithPrefix("tf-test-monitor-rule")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitorAlertRuleDataSourcesConfig(rName, folderID, dsType, ruleConfigs),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.flashduty_monitor_alert_rule.test", "name", rName),
					resource.TestCheckResourceAttrSet("data.flashduty_monitor_alert_rules.all", "rules.#"),
				),
			},
		},
	})
}

func testAccMonitorAlertRuleResourceConfig(name, folderID, dsType, ruleConfigs string) string {
	return fmt.Sprintf(`
resource "flashduty_monitor_alert_rule" "test" {
  folder_id         = %[1]s
  name              = %[2]q
  ds_type           = %[3]q
  ds_list           = ["*"]
  enabled           = true
  rule_configs      = jsonencode(jsondecode(%[4]q))
  cron_pattern      = "0 */5 * * * *"
  timezone          = "UTC"
  labels            = jsonencode({})
  annotations       = jsonencode({})
  description_type  = "markdown"
  description       = "managed by terraform acceptance test"
  repeat_interval   = 0
  repeat_total      = 0
}
`, folderID, name, dsType, ruleConfigs)
}

func testAccMonitorAlertRuleDataSourcesConfig(name, folderID, dsType, ruleConfigs string) string {
	return fmt.Sprintf(`
%s

data "flashduty_monitor_alert_rule" "test" {
  id = flashduty_monitor_alert_rule.test.id
}

data "flashduty_monitor_alert_rules" "all" {
  folder_id = %[2]s
}
`, testAccMonitorAlertRuleResourceConfig(name, folderID, dsType, ruleConfigs), folderID)
}
