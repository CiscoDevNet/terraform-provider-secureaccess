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

func TestAccSecureAccessSecurityProfile(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "name", "my_security_profile"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "safe_search", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "file_inspection", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "ai_semantic_inspection", "true"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessSecurityProfilePrerequisitesConfig + testAccSecureAccessSecurityProfileConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_security_profile.test",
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

const testAccSecureAccessSecurityProfilePrerequisitesConfig = `
data "secureaccess_threat_category" "test" {
  name = "Default Web Settings"
}

data "secureaccess_content_category_list" "test" {
  name = "Default Web Settings"
}

data "secureaccess_notification_page" "test" {
  name = "Default Settings"
}

data "secureaccess_security_profile_file_types" "test" {
  items = {
    "avi" = {}
    "mpa" = {}
  }
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessSecurityProfileConfig_all() string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `	name = "my_security_profile"` + "\n"
	config += `	type = "internet"` + "\n"
	config += `	threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
	config += `	content_category_list_id = data.secureaccess_content_category_list.test.id` + "\n"
	config += `	notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
	config += `	single_sign_on = false` + "\n"
	config += `	decryption = "end_user_notification_only"` + "\n"
	config += `	safe_search = true` + "\n"
	config += `	file_inspection = true` + "\n"
	config += `	blocked_file_type_ids = [data.secureaccess_security_profile_file_types.test.items["avi"].id, data.secureaccess_security_profile_file_types.test.items["mpa"].id]` + "\n"
	config += `	ai_semantic_inspection = true` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual tests: change the options of a Security Profile step by step through the Decryption modes, Single Sign-On, SafeSearch, File Inspection,
// Malware Analytics, File Type Blocking and AI Supply Chain Blocking, not covered by the generated tests. The API stores the options in several places and some changes
// need more than one request, so every step checks the options, and the plan after each apply must be empty. An import step reads every option from
// the API, also the ones that the configuration leaves out, so it is the check for an option that is not managed.

// The IDs of the file types that the tests block come from the secureaccess_security_profile_file_types data source of the prerequisites. The checks
// expect the IDs of the file types in the data source: 16 for avi and 18 for mpa.
const (
	testAccSecureAccessSecurityProfileFileTypeAvi = `data.secureaccess_security_profile_file_types.test.items["avi"].id`
	testAccSecureAccessSecurityProfileFileTypeMpa = `data.secureaccess_security_profile_file_types.test.items["mpa"].id`
)

// testAccSecureAccessSecurityProfileOptions is the configuration of one step. An empty field is the value of a new Security Profile: Disable
// Decryption, everything off, no file types and no Do Not Decrypt list. "-" leaves the option out of the configuration, so that it is not managed.
// The three AI Supply Chain Blocking options are the other way round: an empty field leaves the option out and there is no "-".
type testAccSecureAccessSecurityProfileOptions struct {
	decryption       string
	singleSignOn     string
	safeSearch       string
	fileInspection   string
	malwareAnalytics string
	fileTypes        string // list of IDs from the data source, for example [avi, mpa]
	fileTypeCount    string // number of IDs in fileTypes
	list             string // expression of the Do Not Decrypt list, empty for none and "-" to leave it out
	listId           string // value of the expression, to check

	// Content Category List: "default" sets the one of the data source, an empty field leaves it out of the configuration (it is not managed and not in the state)
	contentCategory string

	// AI Supply Chain Blocking: "true" or "false", an empty field leaves the option out of the configuration (it is not managed and not in the state)
	aiProhibitedSuppliers string
	aiCodeExecution       string
	aiCopyleftLicense     string

	// AI Semantic Inspection: "true" or "false", an empty field leaves the option out of the configuration (it is not managed and not in the state)
	aiSemanticInspection string
}

// attribute is the line of the configuration for an option, or nothing if the option is left out.
func (o testAccSecureAccessSecurityProfileOptions) attribute(name, value, def string, quoted bool) string {
	if value == "-" {
		return ""
	}
	if value == "" {
		value = def
	}
	if quoted {
		value = `"` + value + `"`
	}
	return `  ` + name + ` = ` + value + "\n"
}

// check is the check of an option: the value, or that the option is not in the state if it is left out of the configuration.
func (o testAccSecureAccessSecurityProfileOptions) check(name, value, def string) resource.TestCheckFunc {
	const resourceName = "secureaccess_security_profile.test"
	if value == "-" {
		return resource.TestCheckNoResourceAttr(resourceName, name)
	}
	if value == "" {
		value = def
	}
	return resource.TestCheckResourceAttr(resourceName, name, value)
}

func (o testAccSecureAccessSecurityProfileOptions) config(prerequisites string) string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `  name = "my_security_profile_seq"` + "\n"
	config += `  type = "internet"` + "\n"
	config += `  threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
	config += `  notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
	config += o.attribute("decryption", o.decryption, "disabled", true)
	config += o.attribute("single_sign_on", o.singleSignOn, "false", false)
	config += o.attribute("safe_search", o.safeSearch, "false", false)
	config += o.attribute("file_inspection", o.fileInspection, "false", false)
	config += o.attribute("malware_analytics", o.malwareAnalytics, "false", false)
	config += o.attribute("blocked_file_type_ids", o.fileTypes, "[]", false)
	if o.list != "" && o.list != "-" {
		config += `  do_not_decrypt_list_id = ` + o.list + "\n"
	}
	if o.contentCategory == "default" {
		config += `  content_category_list_id = data.secureaccess_content_category_list.test.id` + "\n"
	}
	for _, ai := range []struct{ name, value string }{
		{"ai_supply_chain_prohibited_suppliers", o.aiProhibitedSuppliers},
		{"ai_supply_chain_code_execution", o.aiCodeExecution},
		{"ai_supply_chain_copyleft_license", o.aiCopyleftLicense},
		{"ai_semantic_inspection", o.aiSemanticInspection},
	} {
		if ai.value != "" {
			config += `  ` + ai.name + ` = ` + ai.value + "\n"
		}
	}
	config += `}` + "\n"
	return testAccSecureAccessSecurityProfilePrerequisitesConfig + prerequisites + config
}

func (o testAccSecureAccessSecurityProfileOptions) checks(extra ...resource.TestCheckFunc) resource.TestCheckFunc {
	const name = "secureaccess_security_profile.test"
	fileTypeCount := o.fileTypeCount
	if o.fileTypes == "-" {
		fileTypeCount = "-"
	}
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, "type", "internet"),
		o.check("decryption", o.decryption, "disabled"),
		o.check("single_sign_on", o.singleSignOn, "false"),
		o.check("safe_search", o.safeSearch, "false"),
		o.check("file_inspection", o.fileInspection, "false"),
		o.check("malware_analytics", o.malwareAnalytics, "false"),
		o.check("blocked_file_type_ids.#", fileTypeCount, "0"),
	}
	for _, ai := range []struct{ name, value string }{
		{"ai_supply_chain_prohibited_suppliers", o.aiProhibitedSuppliers},
		{"ai_supply_chain_code_execution", o.aiCodeExecution},
		{"ai_supply_chain_copyleft_license", o.aiCopyleftLicense},
		{"ai_semantic_inspection", o.aiSemanticInspection},
	} {
		if ai.value == "" {
			checks = append(checks, resource.TestCheckNoResourceAttr(name, ai.name))
		} else {
			checks = append(checks, resource.TestCheckResourceAttr(name, ai.name, ai.value))
		}
	}
	if o.listId == "" || o.list == "-" {
		checks = append(checks, resource.TestCheckNoResourceAttr(name, "do_not_decrypt_list_id"))
	} else {
		checks = append(checks, resource.TestCheckResourceAttr(name, "do_not_decrypt_list_id", o.listId))
	}
	if o.contentCategory == "default" {
		checks = append(checks, resource.TestCheckResourceAttrPair(name, "content_category_list_id", "data.secureaccess_content_category_list.test", "id"))
	} else {
		checks = append(checks, resource.TestCheckNoResourceAttr(name, "content_category_list_id"))
	}
	return resource.ComposeTestCheckFunc(append(checks, extra...)...)
}

func TestAccSecureAccessSecurityProfile_Sequential(t *testing.T) {
	step := func(o testAccSecureAccessSecurityProfileOptions, extra ...resource.TestCheckFunc) resource.TestStep {
		return resource.TestStep{Config: o.config(""), Check: o.checks(extra...)}
	}
	const name = "secureaccess_security_profile.test"
	var contentCategoryListId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile, everything off
			step(testAccSecureAccessSecurityProfileOptions{}),
			// step 2: Enable Decryption with the list None and Single Sign-On go in one request, SafeSearch in a request of its own
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", safeSearch: "true"}),
			// step 3: End-User Notification Only, Single Sign-On off
			step(testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only", safeSearch: "true"}),
			// step 4: Disable Decryption
			step(testAccSecureAccessSecurityProfileOptions{safeSearch: "true"}),
			// step 5: Enable Decryption with the list None again, SafeSearch off
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled"}),
			// step 6: Single Sign-On on, Enable Decryption stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true"}),
			// step 7: Single Sign-On off and Disable Decryption from Enable Decryption, which takes more than one request
			step(testAccSecureAccessSecurityProfileOptions{}),
			// step 8: File Inspection, Malware Analytics and File Type Blocking on
			step(testAccSecureAccessSecurityProfileOptions{fileInspection: "true", malwareAnalytics: "true", fileTypes: "[" + testAccSecureAccessSecurityProfileFileTypeAvi + ", " + testAccSecureAccessSecurityProfileFileTypeMpa + "]", fileTypeCount: "2"},
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16"),
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "18")),
			// step 9: Malware Analytics off and one file type less, File Inspection stays
			step(testAccSecureAccessSecurityProfileOptions{fileInspection: "true", fileTypes: "[" + testAccSecureAccessSecurityProfileFileTypeAvi + "]", fileTypeCount: "1"},
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16")),
			// step 10: File Inspection off, no file types
			step(testAccSecureAccessSecurityProfileOptions{}),
			// step 11: only SafeSearch is set, the other options are left out and are not managed: they are not in the state, nothing is written for them
			step(testAccSecureAccessSecurityProfileOptions{decryption: "-", singleSignOn: "-", safeSearch: "true", fileInspection: "-", malwareAnalytics: "-", fileTypes: "-"}),
			// step 12: no option is set, SafeSearch is not managed any more and keeps its value in the API
			step(testAccSecureAccessSecurityProfileOptions{decryption: "-", singleSignOn: "-", safeSearch: "-", fileInspection: "-", malwareAnalytics: "-", fileTypes: "-"}),
			// the API has SafeSearch on
			testAccSecureAccessSecurityProfileImportStep("after step 12", map[string]string{"decryption": "disabled", "single_sign_on": "false", "safe_search": "true"}, nil),
			// step 13: the Content Category List is set to the one of the data source: a PUT changes it from the system-provided one that the Create sent
			step(testAccSecureAccessSecurityProfileOptions{decryption: "-", singleSignOn: "-", safeSearch: "-", fileInspection: "-", malwareAnalytics: "-", fileTypes: "-", contentCategory: "default"},
				resource.TestCheckResourceAttrWith(name, "content_category_list_id", func(value string) error {
					contentCategoryListId = value
					return nil
				})),
			// step 14: the Content Category List is not set any more: it is not managed, nothing is written and it is not in the state
			step(testAccSecureAccessSecurityProfileOptions{decryption: "-", singleSignOn: "-", safeSearch: "-", fileInspection: "-", malwareAnalytics: "-", fileTypes: "-"}),
			// the API has the list of step 13 and SafeSearch on
			testAccSecureAccessSecurityProfileImportStep("after step 14", map[string]string{"safe_search": "true"}, map[string]*string{"content_category_list_id": &contentCategoryListId}),
			// step 15: Decryption, Single Sign-On, File Inspection, Malware Analytics and File Type Blocking are set to values that a new profile does not have, from a
			// profile where none of them is managed
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", safeSearch: "true", fileInspection: "true", malwareAnalytics: "true", fileTypes: "[16, 18]", fileTypeCount: "2"},
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16"),
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "18")),
			// step 16: only SafeSearch is set and changes, every other option is not managed and is not written
			step(testAccSecureAccessSecurityProfileOptions{decryption: "-", singleSignOn: "-", safeSearch: "false", fileInspection: "-", malwareAnalytics: "-", fileTypes: "-"}),
			// the API has SafeSearch off and still has the values of step 15 for the other options
			testAccSecureAccessSecurityProfileImportStep("after step 16", map[string]string{
				"decryption":              "enabled",
				"do_not_decrypt_list_id":  "",
				"single_sign_on":          "true",
				"safe_search":             "false",
				"file_inspection":         "true",
				"malware_analytics":       "true",
				"blocked_file_type_ids.#": "2",
			}, nil),
		},
	})
}

// Manual test with a Do Not Decrypt list: it needs the ID of an existing list, set the environment variable TF_VAR_do_not_decrypt_list_id.
//
// TODO: the test is skipped while no list ID is given, because the resource `secureaccess_do_not_decrypt_list` is not merged yet. Once it is, add
// the list to the prerequisites of this test, so that it creates its own list, and drop the environment variable.
func TestAccSecureAccessSecurityProfile_DoNotDecryptListSequential(t *testing.T) {
	listId := os.Getenv("TF_VAR_do_not_decrypt_list_id")
	if listId == "" {
		t.Skip("skipping test, set environment variable TF_VAR_do_not_decrypt_list_id (to be replaced by a list created in the test once the secureaccess_do_not_decrypt_list resource is merged)")
	}
	const prerequisites = `
variable "do_not_decrypt_list_id" { type = number } // tests will set $TF_VAR_do_not_decrypt_list_id
`
	list := "var.do_not_decrypt_list_id"
	step := func(o testAccSecureAccessSecurityProfileOptions) resource.TestStep {
		return resource.TestStep{Config: o.config(prerequisites), Check: o.checks()}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile with Enable Decryption and the list
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", list: list, listId: listId}),
			// step 2: Single Sign-On on, the list stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", list: list, listId: listId}),
			// step 3: the list is removed, Enable Decryption stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true"}),
			// step 4: the list and SafeSearch go in the same request
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", safeSearch: "true", list: list, listId: listId}),
			// step 5: End-User Notification Only, the API clears the list
			step(testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only", safeSearch: "true"}),
			// step 6: Enable Decryption with the list, from End-User Notification Only
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", safeSearch: "true", list: list, listId: listId}),
			// step 7: Disable Decryption, the list is gone
			step(testAccSecureAccessSecurityProfileOptions{}),
		},
	})
}

// Manual test of AI Semantic Inspection (`mcpSemanticInspection`): it is written alone, in the request of SafeSearch, and left alone when it is not
// set. The API accepted it on the int environment on 2026-12-12 (a new profile has it off), it was not tried on production.
func TestAccSecureAccessSecurityProfile_AiSemanticInspectionSequential(t *testing.T) {
	step := func(o testAccSecureAccessSecurityProfileOptions) resource.TestStep {
		return resource.TestStep{Config: o.config(""), Check: o.checks()}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new profile with the option on, it goes in a request of its own after the create
			step(testAccSecureAccessSecurityProfileOptions{aiSemanticInspection: "true"}),
			// step 2: off
			step(testAccSecureAccessSecurityProfileOptions{aiSemanticInspection: "false"}),
			// step 3: on together with SafeSearch, which share one request
			step(testAccSecureAccessSecurityProfileOptions{aiSemanticInspection: "true", safeSearch: "true"}),
			// step 4: both off in one request
			step(testAccSecureAccessSecurityProfileOptions{aiSemanticInspection: "false"}),
			// step 5: on, then the option is left out of the configuration: it is not managed any more, it is not in the state and the API keeps its value
			step(testAccSecureAccessSecurityProfileOptions{aiSemanticInspection: "true"}),
			step(testAccSecureAccessSecurityProfileOptions{}),
			// the API still has the option on
			testAccSecureAccessSecurityProfileImportStep("after step 5", map[string]string{"ai_semantic_inspection": "true"}, nil),
		},
	})
}
