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

// The data source has no corresponding resource, the example of each query attribute identifies an object that exists on every tenant.
// Only the query attributes are known, the other attributes are only checked to be set, as their values depend on the tenant.
func TestAccDataSourceSecureAccessContentCategoryList(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_content_category_list.test", "id"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_content_category_list.test", "name", "Default Web Settings"))
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_content_category_list.test", "type"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccNamedDataSourceSecureAccessContentCategoryListConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			// The API has no route to get one object, so the ID of the object found by the first query attribute is looked up in the list
			{
				Config: testAccNamedByIdDataSourceSecureAccessContentCategoryListConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccNamedDataSourceSecureAccessContentCategoryListConfig() string {
	config := `
		data "secureaccess_content_category_list" "test" {
			name = "Default Web Settings"
		}
	`
	return config
}

func testAccNamedByIdDataSourceSecureAccessContentCategoryListConfig() string {
	config := `
		data "secureaccess_content_category_list" "lookup" {
			name = "Default Web Settings"
		}

		data "secureaccess_content_category_list" "test" {
			id = data.secureaccess_content_category_list.lookup.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
