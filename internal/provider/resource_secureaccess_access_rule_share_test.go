// Copyright © 2026 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessAccessRuleShare(t *testing.T) {
	if os.Getenv("TF_VAR_child_organization_id") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_child_organization_id")
	}
	var checks []resource.TestCheckFunc

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessAccessRuleSharePrerequisitesConfig + testAccSecureAccessAccessRuleShareConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessAccessRuleSharePrerequisitesConfig + testAccSecureAccessAccessRuleShareConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_access_rule_share.test",
		ImportState:  true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccSecureAccessAccessRuleSharePrerequisitesConfig = `
variable "child_organization_id" { default = null } // tests will set $TF_VAR_child_organization_id

resource "secureaccess_access_rule" "test" {
  name         = "my_access_rule_share"
  action       = "allow"
  log_level    = "LOG_ALL"
  traffic_type = "PUBLIC_INTERNET"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessAccessRuleShareConfig_minimum() string {
	config := `resource "secureaccess_access_rule_share" "test" {` + "\n"
	config += `	access_rule_id = secureaccess_access_rule.test.id` + "\n"
	config += `	tenant_ids = var.child_organization_id` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessAccessRuleShareConfig_all() string {
	config := `resource "secureaccess_access_rule_share" "test" {` + "\n"
	config += `	access_rule_id = secureaccess_access_rule.test.id` + "\n"
	config += `	tenant_ids = var.child_organization_id` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
