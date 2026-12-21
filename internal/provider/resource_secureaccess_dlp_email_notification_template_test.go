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

func TestAccSecureAccessDLPEmailNotificationTemplate(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_email_notification_template.test", "name", "my_dlp_email_notification_template"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_email_notification_template.test", "subject", "ATTENTION REQUIRED: Data security violation"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_email_notification_template.test", "body_html", "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_email_notification_template.test", "realtime_dlp", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_email_notification_template.test", "saas_api_dlp", "false"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDLPEmailNotificationTemplateConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_dlp_email_notification_template.test",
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
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessDLPEmailNotificationTemplateConfig_all() string {
	config := `resource "secureaccess_dlp_email_notification_template" "test" {` + "\n"
	config += `	name = "my_dlp_email_notification_template"` + "\n"
	config += `	subject = "ATTENTION REQUIRED: Data security violation"` + "\n"
	config += `	body_html = "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"` + "\n"
	config += `	realtime_dlp = true` + "\n"
	config += `	saas_api_dlp = false` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// TestAccSecureAccessDLPEmailNotificationTemplateUpdate changes all attributes in place, including switching
// between `realtime_dlp` and `saas_api_dlp`, and verifies the result with an import read from the API.
func TestAccSecureAccessDLPEmailNotificationTemplateUpdate(t *testing.T) {
	const name = "secureaccess_dlp_email_notification_template.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecureAccessDLPEmailNotificationTemplateConfig_all(),
			},
			{
				Config: `resource "secureaccess_dlp_email_notification_template" "test" {
	name         = "my_dlp_email_notification_template_updated"
	subject      = "Updated subject"
	body_html    = "<p>Updated body, violation ID: {eventId}.</p>"
	saas_api_dlp = true
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "my_dlp_email_notification_template_updated"),
					resource.TestCheckResourceAttr(name, "subject", "Updated subject"),
					resource.TestCheckResourceAttr(name, "body_html", "<p>Updated body, violation ID: {eventId}.</p>"),
					resource.TestCheckNoResourceAttr(name, "realtime_dlp"),
					resource.TestCheckResourceAttr(name, "saas_api_dlp", "true"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
