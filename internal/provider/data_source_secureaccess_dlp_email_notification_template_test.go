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

func TestAccDataSourceSecureAccessDLPEmailNotificationTemplate(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_dlp_email_notification_template.test", "name", "my_dlp_email_notification_template"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_dlp_email_notification_template.test", "subject", "ATTENTION REQUIRED: Data security violation"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_dlp_email_notification_template.test", "body_html", "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_dlp_email_notification_template.test", "realtime_dlp", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("data.secureaccess_dlp_email_notification_template.test", "saas_api_dlp", "false"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessDLPEmailNotificationTemplateConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccNamedDataSourceSecureAccessDLPEmailNotificationTemplateConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceSecureAccessDLPEmailNotificationTemplateConfig() string {
	config := `resource "secureaccess_dlp_email_notification_template" "test" {` + "\n"
	config += `	name = "my_dlp_email_notification_template"` + "\n"
	config += `	subject = "ATTENTION REQUIRED: Data security violation"` + "\n"
	config += `	body_html = "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"` + "\n"
	config += `	realtime_dlp = true` + "\n"
	config += `	saas_api_dlp = false` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_dlp_email_notification_template" "test" {
			id = secureaccess_dlp_email_notification_template.test.id
		}
	`
	return config
}

func testAccNamedDataSourceSecureAccessDLPEmailNotificationTemplateConfig() string {
	config := `resource "secureaccess_dlp_email_notification_template" "test" {` + "\n"
	config += `	name = "my_dlp_email_notification_template"` + "\n"
	config += `	subject = "ATTENTION REQUIRED: Data security violation"` + "\n"
	config += `	body_html = "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"` + "\n"
	config += `	realtime_dlp = true` + "\n"
	config += `	saas_api_dlp = false` + "\n"
	config += `}` + "\n"

	config += `
		data "secureaccess_dlp_email_notification_template" "test" {
			name = secureaccess_dlp_email_notification_template.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
