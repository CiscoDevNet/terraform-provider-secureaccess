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

func TestAccSecureAccessZTAProfileInternetAccessExceptions(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_zta_profile_internet_access_exceptions.test", "revision"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_zta_profile_internet_access_exceptions.test", "exceptions.0.destination", "*.example.com"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_zta_profile_internet_access_exceptions.test", "exceptions.0.description", "My exception"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessZTAProfileInternetAccessExceptionsPrerequisitesConfig + testAccSecureAccessZTAProfileInternetAccessExceptionsConfig_all(),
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

const testAccSecureAccessZTAProfileInternetAccessExceptionsPrerequisitesConfig = `
resource "secureaccess_zta_profile" "test" {
  name                          = "my ztna profile internet exceptions"
  priority                      = 1
  internet_access_steering_mode = 1
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessZTAProfileInternetAccessExceptionsConfig_all() string {
	config := `resource "secureaccess_zta_profile_internet_access_exceptions" "test" {` + "\n"
	config += `	zta_profile_id = secureaccess_zta_profile.test.id` + "\n"
	config += `	exceptions = [{` + "\n"
	config += `		destination = "*.example.com"` + "\n"
	config += `		description = "My exception"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// TestAccSecureAccessZTAProfileInternetAccessExceptions_300exceptions changes more exceptions at once than a single
// PATCH request accepts (100 operations): 150 created, 150 added, the first 150 removed, the last 150 removed on destroy.
// High-volume test, only run with SECUREACCESS_TEST_HIGH_VOLUME set.
func TestAccSecureAccessZTAProfileInternetAccessExceptions_300exceptions(t *testing.T) {
	testAccSkipUnlessHighVolume(t)

	config := func(from, to string) string {
		return testAccSecureAccessZTAProfileInternetAccessExceptionsPrerequisitesConfig +
			`resource "secureaccess_zta_profile_internet_access_exceptions" "test" {` + "\n" +
			`	zta_profile_id = secureaccess_zta_profile.test.id` + "\n" +
			`	exceptions = [for i in range(` + from + `, ` + to + `) : {` + "\n" +
			`		destination = "exception-${i}.example.com"` + "\n" +
			`		description = "Exception ${i}"` + "\n" +
			`	}]` + "\n" +
			`}` + "\n"
	}
	check := func(count, first string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("secureaccess_zta_profile_internet_access_exceptions.test", "exceptions.#", count),
			resource.TestCheckResourceAttr("secureaccess_zta_profile_internet_access_exceptions.test", "exceptions.0.destination", "exception-"+first+".example.com"),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create 150 exceptions
			{Config: config("0", "150"), Check: check("150", "0")},
			// Add 150 exceptions
			{Config: config("0", "300"), Check: check("300", "0")},
			// Remove the first 150 exceptions
			{Config: config("150", "300"), Check: check("150", "150")},
		},
	})
}
