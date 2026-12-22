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
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessServiceObjectGroup(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object_group.test", "name", "my_service_object_group"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object_group.test", "description", "This is my service object group."))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object_group.test", "literals.0.protocol", "TCP"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_service_object_group.test", "literals.0.ports.*", "8443"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessServiceObjectGroupPrerequisitesConfig + testAccSecureAccessServiceObjectGroupConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessServiceObjectGroupPrerequisitesConfig + testAccSecureAccessServiceObjectGroupConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_service_object_group.test",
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

const testAccSecureAccessServiceObjectGroupPrerequisitesConfig = `
resource "secureaccess_service_object" test {
  name     = "my_service_object_group"
  protocol = "TCP"
  ports    = ["8080"]
}

resource "secureaccess_service_object_group" test_prereq {
  name = "my_service_object_group_prereq"
  literals = [
    {
      protocol = "TCP"
      ports    = ["9090"]
    }
  ]
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessServiceObjectGroupConfig_minimum() string {
	config := `resource "secureaccess_service_object_group" "test" {` + "\n"
	config += `	name = "my_service_object_group"` + "\n"
	config += `	literals = [{` + "\n"
	config += `		protocol = "UDP"` + "\n"
	config += `		ports = ["53"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessServiceObjectGroupConfig_all() string {
	config := `resource "secureaccess_service_object_group" "test" {` + "\n"
	config += `	name = "my_service_object_group"` + "\n"
	config += `	description = "This is my service object group."` + "\n"
	config += `	service_object_groups = [{` + "\n"
	config += `		id = secureaccess_service_object_group.test_prereq.id` + "\n"
	config += `	}]` + "\n"
	config += `	service_objects = [{` + "\n"
	config += `		id = secureaccess_service_object.test.id` + "\n"
	config += `	}]` + "\n"
	config += `	literals = [{` + "\n"
	config += `		protocol = "TCP"` + "\n"
	config += `		ports = ["8443"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual test: the description rejects angle brackets and dash variants (em dash, en dash). Like the other validation tests it only has steps that are
// refused at plan, so nothing is created and there is nothing to destroy or to leave behind.
func TestAccSecureAccessServiceObjectGroup_InvalidDescription(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccSecureAccessServiceObjectGroupDescriptionConfig("description <invalid>"), PlanOnly: true, ExpectError: regexp.MustCompile(`must match regular expression`)},
			{Config: testAccSecureAccessServiceObjectGroupDescriptionConfig("description — invalid"), PlanOnly: true, ExpectError: regexp.MustCompile(`must match regular expression`)},
			{Config: testAccSecureAccessServiceObjectGroupDescriptionConfig("description – invalid"), PlanOnly: true, ExpectError: regexp.MustCompile(`must match regular expression`)},
		},
	})
}

// Manual test: the description accepts parentheses and the ASCII hyphen '-'. It ends with a valid configuration, so the destroy after the test works.
func TestAccSecureAccessServiceObjectGroup_ValidDescription(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecureAccessServiceObjectGroupDescriptionConfig("description - valid"),
				Check:  resource.TestCheckResourceAttr("secureaccess_service_object_group.test", "description", "description - valid"),
			},
			{
				Config: testAccSecureAccessServiceObjectGroupDescriptionConfig("description (valid)"),
				Check:  resource.TestCheckResourceAttr("secureaccess_service_object_group.test", "description", "description (valid)"),
			},
		},
	})
}

// The group only has literals, so the test needs no prerequisites (their fixed names collide with the other tests of the resource).
func testAccSecureAccessServiceObjectGroupDescriptionConfig(description string) string {
	config := `resource "secureaccess_service_object_group" "test" {` + "\n"
	config += `	name = "my_service_object_group_description"` + "\n"
	config += `	description = "` + description + `"` + "\n"
	config += `	literals = [{` + "\n"
	config += `		protocol = "TCP"` + "\n"
	config += `		ports = ["443"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}
