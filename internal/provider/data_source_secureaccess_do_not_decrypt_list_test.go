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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource

func TestAccDataSourceSecureAccessDoNotDecryptList(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_do_not_decrypt_list.test", "name", "my_do_not_decrypt_list"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_do_not_decrypt_list.test", "destinations.0.destination", "example.com"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_do_not_decrypt_list.test", "destinations.0.description", "This is a description of the destination."))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessDoNotDecryptListPrerequisitesConfig + testAccDataSourceSecureAccessDoNotDecryptListConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSecureAccessDoNotDecryptListPrerequisitesConfig + testAccNamedDataSourceSecureAccessDoNotDecryptListConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccDataSourceSecureAccessDoNotDecryptListPrerequisitesConfig = `
data "secureaccess_content_categories" "test" {
    items = {
        "Adult" = {}
    }
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceSecureAccessDoNotDecryptListConfig() string {
	config := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n"
	config += `	name = "my_do_not_decrypt_list"` + "\n"
	config += `	destinations = [{` + "\n"
	config += `		destination = "example.com"` + "\n"
	config += `		description = "This is a description of the destination."` + "\n"
	config += `	}]` + "\n"
	config += `	content_categories = [{` + "\n"
	config += `		id = data.secureaccess_content_categories.test.items["Adult"].legacyid` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_do_not_decrypt_list" "test" {
			id = secureaccess_do_not_decrypt_list.test.id
		}
	`
	return config
}

func testAccNamedDataSourceSecureAccessDoNotDecryptListConfig() string {
	config := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n"
	config += `	name = "my_do_not_decrypt_list"` + "\n"
	config += `	destinations = [{` + "\n"
	config += `		destination = "example.com"` + "\n"
	config += `		description = "This is a description of the destination."` + "\n"
	config += `	}]` + "\n"
	config += `	content_categories = [{` + "\n"
	config += `		id = data.secureaccess_content_categories.test.items["Adult"].legacyid` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_do_not_decrypt_list" "test" {
			name = secureaccess_do_not_decrypt_list.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
