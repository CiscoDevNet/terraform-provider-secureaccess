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

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessZTAProfileInternetAccessDestinationListMappings(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_zta_profile_internet_access_destination_list_mappings.test", "revision"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_zta_profile_internet_access_destination_list_mappings.test", "destination_lists.0.exclusions.*", "www.example.com"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessZTAProfileInternetAccessDestinationListMappingsPrerequisitesConfig + testAccSecureAccessZTAProfileInternetAccessDestinationListMappingsConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccSecureAccessZTAProfileInternetAccessDestinationListMappingsPrerequisitesConfig = `
resource "secureaccess_zta_profile" "test" {
  name                          = "my ztna profile internet destination list mappings"
  priority                      = 1
  internet_access_steering_mode = 2
}

resource "secureaccess_destination_list" "test" {
  name = "my ztna profile internet destination list mappings"
  destinations = [
    {
      destination = "example.com"
      type        = "domain"
    }
  ]
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessZTAProfileInternetAccessDestinationListMappingsConfig_all() string {
	config := `resource "secureaccess_zta_profile_internet_access_destination_list_mappings" "test" {` + "\n"
	config += `	zta_profile_id = secureaccess_zta_profile.test.id` + "\n"
	config += `	destination_lists = [{` + "\n"
	config += `		id = secureaccess_destination_list.test.id` + "\n"
	config += `		exclusions = ["www.example.com"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// TestAccSecureAccessZTAProfileInternetAccessDestinationListMappings_changes covers each kind of PATCH operation:
// add with and without exclusions, replace of changed exclusions, replace clearing exclusions, and remove, while
// other destination lists stay mapped.
func TestAccSecureAccessZTAProfileInternetAccessDestinationListMappings_changes(t *testing.T) {
	prerequisites := `
resource "secureaccess_zta_profile" "test" {
  name                          = "my ztna profile internet destination list mapping changes"
  priority                      = 1
  internet_access_steering_mode = 2
}

resource "secureaccess_destination_list" "test_a" {
  name = "my ztna profile internet destination list mapping changes a"
  destinations = [
    {
      destination = "example-a.com"
      type        = "domain"
    }
  ]
}

resource "secureaccess_destination_list" "test_b" {
  name = "my ztna profile internet destination list mapping changes b"
  destinations = [
    {
      destination = "example-b.com"
      type        = "domain"
    }
  ]
}

resource "secureaccess_destination_list" "test_c" {
  name = "my ztna profile internet destination list mapping changes c"
  destinations = [
    {
      destination = "example-c.com"
      type        = "domain"
    }
  ]
}
`
	config := func(lists string) string {
		return prerequisites +
			`resource "secureaccess_zta_profile_internet_access_destination_list_mappings" "test" {` + "\n" +
			`	zta_profile_id    = secureaccess_zta_profile.test.id` + "\n" +
			`	destination_lists = [` + "\n" + lists + `	]` + "\n" +
			`}` + "\n"
	}
	name := "secureaccess_zta_profile_internet_access_destination_list_mappings.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Add a with exclusions, add b without exclusions
			{
				Config: config(`		{ id = secureaccess_destination_list.test_a.id, exclusions = ["www.example-a.com"] },` + "\n" +
					`		{ id = secureaccess_destination_list.test_b.id },` + "\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "destination_lists.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(name, "destination_lists.*", map[string]string{"exclusions.#": "1"}),
					resource.TestCheckTypeSetElemAttr(name, "destination_lists.*.exclusions.*", "www.example-a.com"),
				),
			},
			// Replace the exclusions of a, add exclusions to b
			{
				Config: config(`		{ id = secureaccess_destination_list.test_a.id, exclusions = ["www.example-a.com", "mail.example-a.com"] },` + "\n" +
					`		{ id = secureaccess_destination_list.test_b.id, exclusions = ["www.example-b.com"] },` + "\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "destination_lists.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(name, "destination_lists.*", map[string]string{"exclusions.#": "2"}),
					resource.TestCheckTypeSetElemAttr(name, "destination_lists.*.exclusions.*", "mail.example-a.com"),
					resource.TestCheckTypeSetElemAttr(name, "destination_lists.*.exclusions.*", "www.example-b.com"),
				),
			},
			// Clear the exclusions of a, remove b, add c with exclusions
			{
				Config: config(`		{ id = secureaccess_destination_list.test_a.id },` + "\n" +
					`		{ id = secureaccess_destination_list.test_c.id, exclusions = ["www.example-c.com"] },` + "\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "destination_lists.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "destination_lists.*.exclusions.*", "www.example-c.com"),
				),
			},
		},
	})
}
