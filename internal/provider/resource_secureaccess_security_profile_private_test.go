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

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Manual test of a Private Access Security Profile (`type = "private"`): it only has File Inspection, Malware Analytics and File Type Blocking. Every
// step checks the options, the plan after each apply must be empty, and an import reads every option the API stores and must not show an attribute that
// a `private` profile does not have.

// testAccSecureAccessSecurityProfilePrivateConfig is the configuration of one step. An empty option is left out of the configuration (it is not
// managed and not in the state).
func testAccSecureAccessSecurityProfilePrivateConfig(fileInspection, malwareAnalytics, fileTypes string) string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `  name = "my_security_profile_private"` + "\n"
	config += `  type = "private"` + "\n"
	for _, option := range []struct{ name, value string }{
		{"file_inspection", fileInspection},
		{"malware_analytics", malwareAnalytics},
		{"blocked_file_type_ids", fileTypes},
	} {
		if option.value != "" {
			config += `  ` + option.name + ` = ` + option.value + "\n"
		}
	}
	config += `}` + "\n"
	return testAccSecureAccessSecurityProfilePrerequisitesConfig + config
}

// testAccSecureAccessSecurityProfilePrivateChecks checks the options of a step ("" is an option that is left out) and that the attributes that
// only an Internet profile has are not in the state.
func testAccSecureAccessSecurityProfilePrivateChecks(fileInspection, malwareAnalytics, fileTypeCount string, extra ...resource.TestCheckFunc) resource.TestCheckFunc {
	const name = "secureaccess_security_profile.test"
	checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(name, "type", "private")}
	for _, option := range []struct{ name, value string }{
		{"file_inspection", fileInspection},
		{"malware_analytics", malwareAnalytics},
		{"blocked_file_type_ids.#", fileTypeCount},
	} {
		if option.value == "" {
			checks = append(checks, resource.TestCheckNoResourceAttr(name, option.name))
		} else {
			checks = append(checks, resource.TestCheckResourceAttr(name, option.name, option.value))
		}
	}
	for _, internetOnly := range []string{"threat_category_id", "content_category_list_id", "notification_page_id", "single_sign_on", "decryption",
		"do_not_decrypt_list_id", "safe_search", "ai_semantic_inspection"} {
		checks = append(checks, resource.TestCheckNoResourceAttr(name, internetOnly))
	}
	return resource.ComposeTestCheckFunc(append(checks, extra...)...)
}

func TestAccSecureAccessSecurityProfile_PrivateSequential(t *testing.T) {
	const name = "secureaccess_security_profile.test"
	avi, mpa := testAccSecureAccessSecurityProfileFileTypeAvi, testAccSecureAccessSecurityProfileFileTypeMpa
	step := func(fileInspection, malwareAnalytics, fileTypes, fileTypeCount string, extra ...resource.TestCheckFunc) resource.TestStep {
		return resource.TestStep{
			Config: testAccSecureAccessSecurityProfilePrivateConfig(fileInspection, malwareAnalytics, fileTypes),
			Check:  testAccSecureAccessSecurityProfilePrivateChecks(fileInspection, malwareAnalytics, fileTypeCount, extra...),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Private Access Security Profile, everything off
			step("false", "false", "[]", "0"),
			// step 2: File Inspection on
			step("true", "false", "[]", "0"),
			// step 3: Malware Analytics and File Type Blocking on
			step("true", "true", "["+avi+", "+mpa+"]", "2",
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16"),
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "18")),
			// step 4: Malware Analytics off and one file type less
			step("true", "false", "["+avi+"]", "1",
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16")),
			// the API has what the step has, and nothing of the Internet options is read
			testAccSecureAccessSecurityProfileImportStep("after step 4", map[string]string{
				"type":                    "private",
				"file_inspection":         "true",
				"malware_analytics":       "false",
				"blocked_file_type_ids.#": "1",
				"threat_category_id":      "",
				"notification_page_id":    "",
				"decryption":              "",
				"safe_search":             "",
			}, nil),
			// step 5: File Inspection off, no file types
			step("false", "false", "[]", "0"),
			// step 6: no option is set: none is managed and none is in the state
			step("", "", "", ""),
			// the API still has the options of step 5
			testAccSecureAccessSecurityProfileImportStep("after step 6", map[string]string{"file_inspection": "false", "malware_analytics": "false", "blocked_file_type_ids.#": ""}, nil),
		},
	})
}

// Manual test: the attributes that the type does not allow are refused before anything is created.
func TestAccSecureAccessSecurityProfile_TypeAttributes(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecureAccessSecurityProfilePrerequisitesConfig + `resource "secureaccess_security_profile" "test" {
  name = "my_security_profile_private_invalid"
  type = "private"
  safe_search = true
}
`,
				ExpectError: testAccExpectErrorPhrases("`safe_search` is not available for the type `private`"),
			},
			{
				Config: testAccSecureAccessSecurityProfilePrerequisitesConfig + `resource "secureaccess_security_profile" "test" {
  name = "my_security_profile_internet_invalid"
  type = "internet"
}
`,
				ExpectError: testAccExpectErrorPhrases("`threat_category_id` is required for the type `internet`"),
			},
		},
	})
}
