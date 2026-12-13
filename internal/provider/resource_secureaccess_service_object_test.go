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
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessServiceObject(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object.test", "name", "my_service_object"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object.test", "description", "This is my service object."))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_service_object.test", "protocol", "TCP"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_service_object.test", "ports.*", "8080"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessServiceObjectConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessServiceObjectConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_service_object.test",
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
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessServiceObjectConfig_minimum() string {
	config := `resource "secureaccess_service_object" "test" {` + "\n"
	config += `	name = "my_service_object"` + "\n"
	config += `	protocol = "TCP"` + "\n"
	config += `	ports = ["8443"]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessServiceObjectConfig_all() string {
	config := `resource "secureaccess_service_object" "test" {` + "\n"
	config += `	name = "my_service_object"` + "\n"
	config += `	description = "This is my service object."` + "\n"
	config += `	protocol = "TCP"` + "\n"
	config += `	ports = ["8080"]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual tests of the protocol/ports validation and of ICMP Service Objects, not covered by the generated tests

func TestAccSecureAccessServiceObjectValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "secureaccess_service_object" "test" {
  name     = "my_service_object_validation"
  protocol = "TCP"
}
`,
				PlanOnly: true,
				// Any error that mentions ports, independent of the exact validator wording
				ExpectError: regexp.MustCompile(`ports`),
			},
		},
	})
}

func TestAccSecureAccessServiceObjectICMP(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "secureaccess_service_object" "test" {
  name     = "my_service_object_icmp"
  protocol = "ICMP"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_service_object.test", "name", "my_service_object_icmp"),
					resource.TestCheckResourceAttr("secureaccess_service_object.test", "protocol", "ICMP"),
					resource.TestCheckNoResourceAttr("secureaccess_service_object.test", "ports"),
				),
			},
			{
				ResourceName: "secureaccess_service_object.test",
				ImportState:  true,
			},
		},
	})
}
