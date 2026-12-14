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

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Manual test: a combination of an option that is set and one that is not set and cannot work is refused before the Security Profile is created.
// ValidateConfig cannot see it, because the option that is not set has the value that the API stores, which is the one of a new profile here.
func TestAccSecureAccessSecurityProfile_RuleWithOptionNotSet(t *testing.T) {
	config := func(options string) string {
		config := `resource "secureaccess_security_profile" "test" {` + "\n"
		config += `  name = "my_security_profile_rules"` + "\n"
		config += `  type = "internet"` + "\n"
		config += `  threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
		config += `  notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
		config += options
		config += `}` + "\n"
		return testAccSecureAccessSecurityProfilePrerequisitesConfig + config
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Single Sign-On needs Enable Decryption, which is not set and is Disable Decryption in a new profile
				Config:      config(`  single_sign_on = true` + "\n"),
				ExpectError: regexp.MustCompile(`Decryption\s+must\s+be\s+enabled`),
			},
			{
				// the list only exists with Enable Decryption
				Config:      config(`  do_not_decrypt_list_id = 701` + "\n"),
				ExpectError: regexp.MustCompile(`only\s+exists\s+with\s+Enable\s+Decryption`),
			},
			{
				// Malware Analytics needs File Inspection, which is not set and is off in a new profile
				Config:      config(`  malware_analytics = true` + "\n"),
				ExpectError: regexp.MustCompile(`requires\s+File\s+Inspection`),
			},
		},
	})
}
