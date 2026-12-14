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
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource

// Step 1 reads all Regions and expects at least one, step 2 reads only the example item
func TestAccDataSourceSecureAccessRegions(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrWith("data.secureaccess_regions.test", "items.%", func(value string) error {
		if n, err := strconv.Atoi(value); err != nil || n < 1 {
			return fmt.Errorf("expected at least one item, got %q", value)
		}
		return nil
	}))
	var checksOne []resource.TestCheckFunc
	checksOne = append(checksOne, resource.TestCheckResourceAttr("data.secureaccess_regions.one", "items.%", "1"))
	checksOne = append(checksOne, resource.TestCheckResourceAttrSet("data.secureaccess_regions.one", "items.US (Virginia).region"))
	checksOne = append(checksOne, resource.TestCheckResourceAttrSet("data.secureaccess_regions.one", "items.US (Virginia).description"))
	checksOne = append(checksOne, resource.TestCheckResourceAttrSet("data.secureaccess_regions.one", "items.US (Virginia).continent"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessRegionsConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSecureAccessRegionsOneConfig(),
				Check:  resource.ComposeTestCheckFunc(checksOne...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceSecureAccessRegionsConfig() string {
	config := `
		data "secureaccess_regions" "test" {
		}
	`
	return config
}

func testAccDataSourceSecureAccessRegionsOneConfig() string {
	config := `
		data "secureaccess_regions" "one" {
			items = {
				"US (Virginia)" = {}
			}
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
