package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMonitorDataSourceResource(t *testing.T) {
	edgeClusterName := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_EDGE_CLUSTER_NAME")
	address := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DATASOURCE_ADDRESS")
	payload := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DATASOURCE_PAYLOAD")
	rName := acctest.RandomWithPrefix("tf-test-monitor-ds")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitorDataSourceResourceConfig(rName, edgeClusterName, address, payload),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_monitor_datasource.test", "name", rName),
					resource.TestCheckResourceAttr("flashduty_monitor_datasource.test", "type_ident", "prometheus"),
					resource.TestCheckResourceAttr("flashduty_monitor_datasource.test", "edge_cluster_name", edgeClusterName),
					resource.TestCheckResourceAttrSet("flashduty_monitor_datasource.test", "id"),
				),
			},
			{
				ResourceName:      "flashduty_monitor_datasource.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccMonitorDataSourceResourceConfig(rName+"-updated", edgeClusterName, address, payload),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("flashduty_monitor_datasource.test", "name", rName+"-updated"),
				),
			},
		},
	})
}

func TestAccMonitorDataSourceDataSources(t *testing.T) {
	edgeClusterName := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_EDGE_CLUSTER_NAME")
	address := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DATASOURCE_ADDRESS")
	payload := testAccGetEnv(t, "FLASHDUTY_TEST_MONITOR_DATASOURCE_PAYLOAD")
	rName := acctest.RandomWithPrefix("tf-test-monitor-ds")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitorDataSourceDataSourcesConfig(rName, edgeClusterName, address, payload),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.flashduty_monitor_datasource.test", "name", rName),
					resource.TestCheckResourceAttrSet("data.flashduty_monitor_datasources.all", "datasources.#"),
				),
			},
		},
	})
}

func testAccMonitorDataSourceResourceConfig(name, edgeClusterName, address, payload string) string {
	return fmt.Sprintf(`
resource "flashduty_monitor_datasource" "test" {
  type_ident        = "prometheus"
  name              = %[1]q
  note              = "managed by terraform acceptance test"
  address           = %[2]q
  edge_cluster_name = %[3]q
  payload           = jsonencode(jsondecode(%[4]q))
}
`, name, address, edgeClusterName, payload)
}

func testAccMonitorDataSourceDataSourcesConfig(name, edgeClusterName, address, payload string) string {
	return fmt.Sprintf(`
%s

data "flashduty_monitor_datasource" "test" {
  id = flashduty_monitor_datasource.test.id
}

data "flashduty_monitor_datasources" "all" {
  type_ident = "prometheus"
}
`, testAccMonitorDataSourceResourceConfig(name, edgeClusterName, address, payload))
}
