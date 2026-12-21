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

func TestAccSecureAccessDLPSaaSAPIRule(t *testing.T) {
	if os.Getenv("TF_VAR_saas_api_platform_and_instance_name") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_saas_api_platform_and_instance_name")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "name", "my_dlp_saas_api_rule"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "description", "My SaaS API rule"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "severity", "CRITICAL"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "enabled", "true"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_saas_api_rule.test", "data_classification_scannable_contexts.*", "CONTENT"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_saas_api_rule.test", "file_labels.*", "Confidential"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_size_configuration_type", "RANGE"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_size_from", "1024"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_size_from_unit", "KB"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_size_to", "10240"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_size_to_unit", "KB"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_types_included.0.name", "cdr"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_types_excluded.0.name", "dbf"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "file_type_groups_excluded.0.name", "Compressed files"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "unclassified_files_scan", "false"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_saas_api_rule.test", "user_domain_destinations.*", "example.com"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_dlp_saas_api_rule.test", "file_owner_email_addresses.*", "owner@example.com"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "exposures_included.0.type", "INTERNAL"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "action", "MONITOR"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "email_notify_owner", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "email_notify_actor", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_dlp_saas_api_rule.test", "email_notify_actors_manager", "true"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessDLPSaaSAPIRulePrerequisitesConfig + testAccSecureAccessDLPSaaSAPIRuleConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDLPSaaSAPIRulePrerequisitesConfig + testAccSecureAccessDLPSaaSAPIRuleConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	// Update to minimum config and verify with a full import read that removed attributes were cleared
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDLPSaaSAPIRulePrerequisitesConfig + testAccSecureAccessDLPSaaSAPIRuleConfig_minimum(),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      "secureaccess_dlp_saas_api_rule.test",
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

const testAccSecureAccessDLPSaaSAPIRulePrerequisitesConfig = `
variable "saas_api_platform_and_instance_name" { default = null } // tests will set $TF_VAR_saas_api_platform_and_instance_name

data "secureaccess_dlp_builtin_classification" "test" {
  name = "Built-in PCI Classification"
}
data "secureaccess_dlp_file_types" "all" {}
data "secureaccess_dlp_file_type_groups" "all" {}

data "secureaccess_platform_instances" "test" {
  items = {
    (var.saas_api_platform_and_instance_name) = {}
  }
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessDLPSaaSAPIRuleConfig_minimum() string {
	config := `resource "secureaccess_dlp_saas_api_rule" "test" {` + "\n"
	config += `	name = "my_dlp_saas_api_rule"` + "\n"
	config += `	severity = "CRITICAL"` + "\n"
	config += `	enabled = true` + "\n"
	config += `	data_classification_scannable_contexts = ["CONTENT"]` + "\n"
	config += `	data_classifications = [{` + "\n"
	config += `		id = data.secureaccess_dlp_builtin_classification.test.id` + "\n"
	config += `		name = data.secureaccess_dlp_builtin_classification.test.name` + "\n"
	config += `	}]` + "\n"
	config += `	platform = data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].platform` + "\n"
	config += `	platform_instance_id = data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].id` + "\n"
	config += `	platform_instance_application_labels = [data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].platform]` + "\n"
	config += `	action = "MONITOR"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessDLPSaaSAPIRuleConfig_all() string {
	config := `resource "secureaccess_dlp_saas_api_rule" "test" {` + "\n"
	config += `	name = "my_dlp_saas_api_rule"` + "\n"
	config += `	description = "My SaaS API rule"` + "\n"
	config += `	severity = "CRITICAL"` + "\n"
	config += `	enabled = true` + "\n"
	config += `	data_classification_scannable_contexts = ["CONTENT"]` + "\n"
	config += `	data_classifications = [{` + "\n"
	config += `		id = data.secureaccess_dlp_builtin_classification.test.id` + "\n"
	config += `		name = data.secureaccess_dlp_builtin_classification.test.name` + "\n"
	config += `	}]` + "\n"
	config += `	platform = data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].platform` + "\n"
	config += `	platform_instance_id = data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].id` + "\n"
	config += `	platform_instance_application_labels = [data.secureaccess_platform_instances.test.items[var.saas_api_platform_and_instance_name].platform]` + "\n"
	config += `	file_labels = ["Confidential"]` + "\n"
	config += `	file_size_configuration_type = "RANGE"` + "\n"
	config += `	file_size_from = 1024` + "\n"
	config += `	file_size_from_unit = "KB"` + "\n"
	config += `	file_size_to = 10240` + "\n"
	config += `	file_size_to_unit = "KB"` + "\n"
	config += `	file_types_included = [{` + "\n"
	config += `		id = data.secureaccess_dlp_file_types.all.items["cdr"].id` + "\n"
	config += `		name = "cdr"` + "\n"
	config += `	}]` + "\n"
	config += `	file_type_groups_included = [{` + "\n"
	config += `		id = data.secureaccess_dlp_file_type_groups.all.items["Documents"].id` + "\n"
	config += `	}]` + "\n"
	config += `	file_types_excluded = [{` + "\n"
	config += `		id = data.secureaccess_dlp_file_types.all.items["dbf"].id` + "\n"
	config += `		name = "dbf"` + "\n"
	config += `	}]` + "\n"
	config += `	file_type_groups_excluded = [{` + "\n"
	config += `		id = data.secureaccess_dlp_file_type_groups.all.items["Compressed files"].id` + "\n"
	config += `		name = "Compressed files"` + "\n"
	config += `	}]` + "\n"
	config += `	unclassified_files_scan = false` + "\n"
	config += `	user_domain_destinations = ["example.com"]` + "\n"
	config += `	file_owner_email_addresses = ["owner@example.com"]` + "\n"
	config += `	exposures_included = [{` + "\n"
	config += `		type = "INTERNAL"` + "\n"
	config += `	}]` + "\n"
	config += `	action = "MONITOR"` + "\n"
	config += `	email_notify_owner = true` + "\n"
	config += `	email_notify_actor = true` + "\n"
	config += `	email_notify_actors_manager = true` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
