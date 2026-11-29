package acctest

import (
	"fmt"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	pt "github.com/filipowm/terraform-provider-unifi/internal/provider/testing"
)

var settingNetflowLock = &sync.Mutex{}

const testSettingNetflowResourceName = "unifi_setting_netflow.test"

// TestAccSettingNetflow covers create, import and update of the site NetFlow
// settings against a live controller. No controller version constraint is set:
// the minimum version that exposes the netflow setting was not verified, so the
// test runs in the version-independent ("core") acceptance scope.
func TestAccSettingNetflow(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc-netflow")
	subnet, vlanID := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Lock: settingNetflowLock,
		Steps: []resource.TestStep{
			{
				Config: testAccSettingNetflowConfig(name, subnet.String(), vlanID, "192.168.10.230", 2055, 10, "off", 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(testSettingNetflowResourceName, "id"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "site", "default"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "enabled", "true"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "server", "192.168.10.230"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "port", "2055"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "version", "10"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "sampling_mode", "off"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "network_ids.#", "1"),
				),
				ConfigPlanChecks: pt.CheckResourceActions(testSettingNetflowResourceName, plancheck.ResourceActionCreate),
			},
			pt.ImportStepWithSite(testSettingNetflowResourceName),
			{
				Config: testAccSettingNetflowConfig(name, subnet.String(), vlanID, "192.168.20.30", 4739, 9, "random", 100),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(testSettingNetflowResourceName, "id"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "enabled", "true"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "server", "192.168.20.30"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "port", "4739"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "version", "9"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "sampling_mode", "random"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "sampling_rate", "100"),
					resource.TestCheckResourceAttr(testSettingNetflowResourceName, "network_ids.#", "1"),
				),
				ConfigPlanChecks: pt.CheckResourceActions(testSettingNetflowResourceName, plancheck.ResourceActionUpdate),
			},
			pt.ImportStepWithSite(testSettingNetflowResourceName),
			{
				// Re-applying the same configuration must produce an empty plan:
				// this is the regression guard for Merge nulling controller values.
				Config:           testAccSettingNetflowConfig(name, subnet.String(), vlanID, "192.168.20.30", 4739, 9, "random", 100),
				ConfigPlanChecks: pt.CheckResourceActions(testSettingNetflowResourceName, plancheck.ResourceActionNoop),
			},
		},
	})
}

func testAccSettingNetflowConfig(name, subnet string, vlanID int, server string, port, version int64, samplingMode string, samplingRate int64) string {
	samplingRateLine := ""
	if samplingRate != 0 {
		samplingRateLine = fmt.Sprintf("\tsampling_rate = %d\n", samplingRate)
	}

	return fmt.Sprintf(`
resource "unifi_network" "test" {
	name    = %[1]q
	purpose = "corporate"
	subnet  = %[2]q
	vlan_id = %[3]d
}

resource "unifi_setting_netflow" "test" {
	enabled                = true
	auto_engine_id_enabled = true
	server                 = %[4]q
	port                   = %[5]d
	version                = %[6]d
	sampling_mode          = %[7]q
%[8]s
	network_ids = [unifi_network.test.id]
}
`, name, subnet, vlanID, server, port, version, samplingMode, samplingRateLine)
}
