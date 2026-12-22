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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessAccessRule(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "name", "my_access_rule"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "description", "Allows access to internal network"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "action", "allow"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "enabled", "true"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_access_rule.test", "source_private_literals.*", "192.168.0.1"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_operator", "OR"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator", "AND"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator_network_service", "AND"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "log_level", "LOG_ALL"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "traffic_type", "PRIVATE_NETWORK"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "zta_user_reauthentication", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_rule.test", "zta_user_reauthentication_interval", "485"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessAccessRulePrerequisitesConfig + testAccSecureAccessAccessRuleConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessAccessRulePrerequisitesConfig + testAccSecureAccessAccessRuleConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_access_rule.test",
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

const testAccSecureAccessAccessRulePrerequisitesConfig = `
resource "secureaccess_network_object" test {
  name  = "my_access_rule_network_object"
  type  = "network"
  value = "192.168.1.0/24"
}

resource "secureaccess_service_object" test {
  name     = "my_access_rule_service_object"
  protocol = "TCP"
  ports    = ["8080"]
}

resource "secureaccess_security_profile" private {
  name = "my_access_rule_private_security_profile"
  type = "private"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessAccessRuleConfig_minimum() string {
	config := `resource "secureaccess_access_rule" "test" {` + "\n"
	config += `	name = "my_access_rule"` + "\n"
	config += `	action = "allow"` + "\n"
	config += `	log_level = "LOG_ALL"` + "\n"
	config += `	traffic_type = "PRIVATE_NETWORK"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessAccessRuleConfig_all() string {
	config := `resource "secureaccess_access_rule" "test" {` + "\n"
	config += `	name = "my_access_rule"` + "\n"
	config += `	description = "Allows access to internal network"` + "\n"
	config += `	action = "allow"` + "\n"
	config += `	priority = 1` + "\n"
	config += `	enabled = true` + "\n"
	config += `	source_network_object_ids = [secureaccess_network_object.test.id]` + "\n"
	config += `	source_private_literals = ["192.168.0.1"]` + "\n"
	config += `	source_operator = "OR"` + "\n"
	config += `	destination_network_object_ids = [secureaccess_network_object.test.id]` + "\n"
	config += `	destination_service_object_ids = [secureaccess_service_object.test.id]` + "\n"
	config += `	destination_operator = "AND"` + "\n"
	config += `	destination_operator_network_service = "AND"` + "\n"
	config += `	log_level = "LOG_ALL"` + "\n"
	config += `	traffic_type = "PRIVATE_NETWORK"` + "\n"
	config += `	zta_user_reauthentication = true` + "\n"
	config += `	zta_user_reauthentication_interval = 485` + "\n"
	config += `	private_security_profile_id = secureaccess_security_profile.private.id` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual test of an internet (`PUBLIC_INTERNET`) Access Rule, the generated test covers a private one.
// The configurations follow the examples of the "Managing Access Rules" guide.
// It reuses the Network Object and Service Object of testAccSecureAccessAccessRulePrerequisitesConfig.

const testAccSecureAccessAccessRuleInternetPrerequisitesConfig = `
data "secureaccess_identity_types" "test" {
  items = {
    "AD Users" = {}
  }
}

data "secureaccess_content_categories" "test" {
  items = {
    "Social Networking" = {}
    "Gambling"          = {}
  }
}

data "secureaccess_applications" "test" {
  items = {
    "Cisco Webex Assistant" = {}
  }
}

data "secureaccess_application_categories" "test" {
  items = {
    "Anonymizer" = {}
  }
}

data "secureaccess_content_category_list" "test" {
  name = "Default Web Settings"
}

data "secureaccess_tenant_control" "test" {
  name = "Global Tenant Controls"
}

data "secureaccess_threat_category" "test" {
  name = "Default Web Settings"
}

data "secureaccess_notification_page" "test" {
  name = "Default Settings"
}

resource "secureaccess_security_profile" "test" {
  name                 = "my_access_rule_internet_security_profile"
  type                 = "internet"
  threat_category_id   = data.secureaccess_threat_category.test.id
  notification_page_id = data.secureaccess_notification_page.test.id
}

resource "secureaccess_destination_list" "test" {
  name = "my_access_rule_internet_blocked"
  destinations = [
    {
      destination = "example.com"
      type        = "domain"
    }
  ]
}

resource "secureaccess_application_list" "test" {
  name                     = "my_access_rule_internet_application_list"
  application_ids          = [tonumber(data.secureaccess_applications.test.items["Cisco Webex Assistant"].id)]
  application_category_ids = [tonumber(data.secureaccess_application_categories.test.items["Anonymizer"].id)]
}
`

func TestAccSecureAccessAccessRuleInternet(t *testing.T) {
	prerequisites := testAccSecureAccessAccessRulePrerequisitesConfig + testAccSecureAccessAccessRuleInternetPrerequisitesConfig
	importStep := resource.TestStep{
		ResourceName:            "secureaccess_access_rule.test",
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"priority"},
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Block rule, sources and destinations ORed, with the internet security settings
			{
				Config: prerequisites + `
resource "secureaccess_access_rule" "test" {
  name         = "my_access_rule_internet"
  description  = "Block social networks, gambling and anonymizers"
  action       = "block"
  enabled      = true
  log_level    = "LOG_ALL"
  traffic_type = "PUBLIC_INTERNET"

  source_identity_type_ids  = [data.secureaccess_identity_types.test.items["AD Users"].id]
  source_network_object_ids = [secureaccess_network_object.test.id]

  destination_content_category_ids = [
    data.secureaccess_content_categories.test.items["Social Networking"].id,
    data.secureaccess_content_categories.test.items["Gambling"].id,
  ]
  destination_application_ids          = [tonumber(data.secureaccess_applications.test.items["Cisco Webex Assistant"].id)]
  destination_application_category_ids = [tonumber(data.secureaccess_application_categories.test.items["Anonymizer"].id)]
  destination_list_ids                 = [secureaccess_destination_list.test.id]
  destination_network_object_ids       = [secureaccess_network_object.test.id]
  destination_service_object_ids       = [secureaccess_service_object.test.id]
  destination_literals = [
    { ips = ["203.0.113.10", "203.0.113.0/28"], ports = ["443", "8000-8010"], protocol = "TCP" },
  ]

  internet_security_profile_id = secureaccess_security_profile.test.id
  tenant_control_profile_id    = data.secureaccess_tenant_control.test.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "action", "block"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "traffic_type", "PUBLIC_INTERNET"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_operator", "OR"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_identity_type_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_network_object_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator", "OR"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_content_category_ids.#", "2"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_application_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_application_category_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_list_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_network_object_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_service_object_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_literals.#", "1"),
					resource.TestCheckResourceAttrPair("secureaccess_access_rule.test", "internet_security_profile_id", "secureaccess_security_profile.test", "id"),
					resource.TestCheckResourceAttrPair("secureaccess_access_rule.test", "tenant_control_profile_id", "data.secureaccess_tenant_control.test", "id"),
				),
			},
			importStep,
			// Warn rule: gambling AND (network OR service objects), updated in place
			{
				Config: prerequisites + `
resource "secureaccess_access_rule" "test" {
  name         = "my_access_rule_internet"
  description  = "Warn about gambling via a network or service object"
  action       = "warn"
  enabled      = true
  log_level    = "LOG_SECURITY"
  traffic_type = "PUBLIC_INTERNET"

  source_identity_type_ids = [data.secureaccess_identity_types.test.items["AD Users"].id]

  destination_content_category_ids     = [data.secureaccess_content_categories.test.items["Gambling"].id]
  destination_network_object_ids       = [secureaccess_network_object.test.id]
  destination_service_object_ids       = [secureaccess_service_object.test.id]
  destination_operator                 = "AND"
  destination_operator_network_service = "OR"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "action", "warn"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "log_level", "LOG_SECURITY"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator", "AND"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator_network_service", "OR"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_content_category_ids.#", "1"),
					resource.TestCheckNoResourceAttr("secureaccess_access_rule.test", "destination_list_ids"),
					resource.TestCheckNoResourceAttr("secureaccess_access_rule.test", "internet_security_profile_id"),
				),
			},
			importStep,
			// Isolate rule: AD users AND one source IP item, content category list AND application list, updated in place
			{
				Config: prerequisites + `
resource "secureaccess_access_rule" "test" {
  name         = "my_access_rule_internet"
  description  = "Isolate allowed applications for AD users from one network"
  action       = "isolate"
  enabled      = false
  log_level    = "LOG_ALL"
  traffic_type = "PUBLIC_INTERNET"

  source_identity_type_ids = [data.secureaccess_identity_types.test.items["AD Users"].id]
  source_internet_literals = [{ ips = ["198.51.100.0/24"], ports = ["443"] }]
  source_operator          = "AND"

  destination_content_category_list_ids = [data.secureaccess_content_category_list.test.id]
  destination_application_list_ids      = [secureaccess_application_list.test.id]
  destination_operator                  = "AND"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "action", "isolate"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "enabled", "false"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_operator", "AND"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "source_internet_literals.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_operator", "AND"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_content_category_list_ids.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_access_rule.test", "destination_application_list_ids.#", "1"),
				),
			},
			importStep,
		},
	})
}

// Internet rule with a Site created in the same apply: the API accepts a new Site's `origin_id` only after up to ~2.5
// minutes, the rule POST is retried meanwhile (retryAccessRuleInvalidIds)
func TestAccSecureAccessAccessRuleNewSite(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "secureaccess_site" "test" {
  name = "my_access_rule_new_site"
}

resource "secureaccess_access_rule" "test" {
  name                = "my_access_rule_new_site"
  action              = "block"
  log_level           = "LOG_ALL"
  traffic_type        = "PUBLIC_INTERNET"
  source_identity_ids = [secureaccess_site.test.origin_id]
}
`,
				Check: resource.TestCheckTypeSetElemAttrPair("secureaccess_access_rule.test", "source_identity_ids.*", "secureaccess_site.test", "origin_id"),
			},
		},
	})
}
