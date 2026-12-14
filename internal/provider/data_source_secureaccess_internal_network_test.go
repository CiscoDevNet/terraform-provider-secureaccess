// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource

func TestAccDataSourceSecureAccessInternalNetwork(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_internal_network.test", "name", "my_internal_network"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_internal_network.test", "prefix", "10.1.1.0"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_internal_network.test", "prefix_length", "24"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessInternalNetworkPrerequisitesConfig + testAccDataSourceSecureAccessInternalNetworkConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSecureAccessInternalNetworkPrerequisitesConfig + testAccNamedDataSourceSecureAccessInternalNetworkConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccDataSourceSecureAccessInternalNetworkPrerequisitesConfig = `
resource "secureaccess_site" "test" {
  name = "my_internal_network"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceSecureAccessInternalNetworkConfig() string {
	config := `resource "secureaccess_internal_network" "test" {` + "\n"
	config += `	name = "my_internal_network"` + "\n"
	config += `	prefix = "10.1.1.0"` + "\n"
	config += `	prefix_length = 24` + "\n"
	config += `	site_id = secureaccess_site.test.id` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_internal_network" "test" {
			id = secureaccess_internal_network.test.id
		}
	`
	return config
}

func testAccNamedDataSourceSecureAccessInternalNetworkConfig() string {
	config := `resource "secureaccess_internal_network" "test" {` + "\n"
	config += `	name = "my_internal_network"` + "\n"
	config += `	prefix = "10.1.1.0"` + "\n"
	config += `	prefix_length = 24` + "\n"
	config += `	site_id = secureaccess_site.test.id` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_internal_network" "test" {
			name = secureaccess_internal_network.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
