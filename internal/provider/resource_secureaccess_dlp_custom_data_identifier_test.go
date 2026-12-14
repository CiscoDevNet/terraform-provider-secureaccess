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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessDLPCustomDataIdentifier(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "name", "my_dlp_custom_data_identifier"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "description", "This is my DLP data classification."))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "unique_threshold", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "threshold_ranges.0.minimum", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "threshold_ranges.0.maximum", "10"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_custom_data_identifier.test", "threshold_ranges.0.severity", "low"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_custom_data_identifier.test", "terms.*", "hello_term"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_custom_data_identifier.test", "patterns.*", "pattern"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_custom_data_identifier.test", "proximity.*", "hello_proximity"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessDLPCustomDataIdentifierConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDLPCustomDataIdentifierConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	// Update to minimum config and verify with a full import read that removed attributes were cleared
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDLPCustomDataIdentifierConfig_minimum(),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      "secureaccess_dlp_custom_data_identifier.test",
		ImportState:       true,
		ImportStateVerify: true,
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

func testAccSecureAccessDLPCustomDataIdentifierConfig_minimum() string {
	config := `resource "secureaccess_dlp_custom_data_identifier" "test" {` + "\n"
	config += `	name = "my_dlp_custom_data_identifier"` + "\n"
	config += `	threshold_ranges = [{` + "\n"
	config += `		minimum = 1` + "\n"
	config += `		maximum = 10` + "\n"
	config += `	}]` + "\n"
	config += `	patterns = ["pattern"]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessDLPCustomDataIdentifierConfig_all() string {
	config := `resource "secureaccess_dlp_custom_data_identifier" "test" {` + "\n"
	config += `	name = "my_dlp_custom_data_identifier"` + "\n"
	config += `	description = "This is my DLP data classification."` + "\n"
	config += `	unique_threshold = true` + "\n"
	config += `	threshold_ranges = [{` + "\n"
	config += `		minimum = 1` + "\n"
	config += `		maximum = 10` + "\n"
	config += `		severity = "low"` + "\n"
	config += `	}]` + "\n"
	config += `	terms = ["hello_term"]` + "\n"
	config += `	patterns = ["pattern"]` + "\n"
	config += `	proximity = ["hello_proximity"]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
