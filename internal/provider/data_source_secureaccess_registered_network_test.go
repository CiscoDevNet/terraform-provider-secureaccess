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

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource

func TestAccDataSourceSecureAccessRegisteredNetwork(t *testing.T) {
	if os.Getenv("TF_VAR_registered_network_ipv4_prefix") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_registered_network_ipv4_prefix")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_registered_network.test", "name", "my_network"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_registered_network.test", "status", "OPEN"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_registered_network.test", "is_dynamic", "true"))
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_registered_network.test", "is_verified"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_registered_network.test", "ipv4_prefix_length", "32"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessRegisteredNetworkPrerequisitesConfig + testAccDataSourceSecureAccessRegisteredNetworkConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSecureAccessRegisteredNetworkPrerequisitesConfig + testAccNamedDataSourceSecureAccessRegisteredNetworkConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccDataSourceSecureAccessRegisteredNetworkPrerequisitesConfig = `
variable "registered_network_ipv4_prefix" { default = null } // tests will set $TF_VAR_registered_network_ipv4_prefix
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceSecureAccessRegisteredNetworkConfig() string {
	config := `resource "secureaccess_registered_network" "test" {` + "\n"
	config += `	name = "my_network"` + "\n"
	config += `	status = "OPEN"` + "\n"
	config += `	is_dynamic = true` + "\n"
	config += `	ipv4_prefix = var.registered_network_ipv4_prefix` + "\n"
	config += `	ipv4_prefix_length = 32` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_registered_network" "test" {
			id = secureaccess_registered_network.test.id
		}
	`
	return config
}

func testAccNamedDataSourceSecureAccessRegisteredNetworkConfig() string {
	config := `resource "secureaccess_registered_network" "test" {` + "\n"
	config += `	name = "my_network"` + "\n"
	config += `	status = "OPEN"` + "\n"
	config += `	is_dynamic = true` + "\n"
	config += `	ipv4_prefix = var.registered_network_ipv4_prefix` + "\n"
	config += `	ipv4_prefix_length = 32` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_registered_network" "test" {
			name = secureaccess_registered_network.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
