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
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/netascode/go-secureaccess"
)

// testAccSecureAccessSecurityProfileImportStep imports the Security Profile of the step before and checks what the API stores. An import reads
// every option, also the ones that the configuration leaves out, so it is the check against the API for an option that is not managed. An attribute
// that is not in the state of an import (no Do Not Decrypt list, no file types) is "". later has attributes whose value is only known when the step
// runs: they point to a value that a check of an earlier step has stored. label says which step this is in the error.
func testAccSecureAccessSecurityProfileImportStep(label string, want map[string]string, later map[string]*string) resource.TestStep {
	return resource.TestStep{
		ResourceName: "secureaccess_security_profile.test",
		ImportState:  true,
		ImportStateCheck: func(states []*terraform.InstanceState) error {
			all := map[string]string{}
			for name, value := range want {
				all[name] = value
			}
			for name, value := range later {
				if *value == "" {
					return fmt.Errorf("%s: the value of %s was not stored by an earlier step", label, name)
				}
				all[name] = *value
			}
			if err := testAccSecureAccessSecurityProfileImportCheck(all)(states); err != nil {
				return fmt.Errorf("%s: %w", label, err)
			}
			return nil
		},
	}
}

// testAccExpectErrorPhrases is the pattern of an error with the phrases one after the other. Terraform wraps the lines of an error, so the words of
// a phrase are matched with white space between them (or the line of a box).
func testAccExpectErrorPhrases(phrases ...string) *regexp.Regexp {
	parts := make([]string, 0, len(phrases))
	for _, phrase := range phrases {
		words := strings.Fields(phrase)
		for i := range words {
			words[i] = regexp.QuoteMeta(words[i])
		}
		parts = append(parts, strings.Join(words, `[\s│]+`))
	}
	return regexp.MustCompile(`(?s)` + strings.Join(parts, `.*`))
}

// testAccSecureAccessSecurityProfileClient is a client of the API for the steps that change a Security Profile outside of Terraform. It is
// configured like the provider, from the same environment variables.
func testAccSecureAccessSecurityProfileClient(t *testing.T) *secureaccess.Client {
	t.Helper()
	apiUrl := os.Getenv("SECUREACCESS_URL")
	if apiUrl == "" {
		apiUrl = "https://api.sse.cisco.com"
	}
	insecure, _ := strconv.ParseBool(os.Getenv("SECUREACCESS_INSECURE"))
	client, err := secureaccess.NewClient(apiUrl, os.Getenv("SECUREACCESS_API_KEY"), os.Getenv("SECUREACCESS_API_KEY_SECRET"), secureaccess.Insecure(insecure))
	if err != nil {
		t.Fatalf("cannot create the client of the API: %s", err)
	}
	return client
}

// Manual tests of what happens when the API does not do what the provider asked for, or something else changed the Security Profile: the error
// is reported, nothing is left half done, and the next apply sets things right.

// The API answers 403 for a Do Not Decrypt list id that is not a list of the organization, but it has applied the rest of the request: Enable
// Decryption is on. The Update puts the options back and says so. The id 999999999 is not a list, so the test needs no Do Not Decrypt list.
func TestAccSecureAccessSecurityProfile_RejectedListOnUpdateSequential(t *testing.T) {
	start := testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only", safeSearch: "true"}
	rejected := testAccSecureAccessSecurityProfileOptions{decryption: "enabled", safeSearch: "true", list: "999999999", listId: "999999999"}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile with End-User Notification Only
			{Config: start.config(""), Check: start.checks()},
			// step 2: Enable Decryption with a list that does not exist: the update fails and says that the options were restored
			{Config: rejected.config(""), ExpectError: testAccExpectErrorPhrases("The API rejected the Do Not Decrypt list", "The previous options were restored")},
			// the API has the options of step 1 again, Decryption is not on
			testAccSecureAccessSecurityProfileImportStep("after step 2", map[string]string{
				"decryption":             "end_user_notification_only",
				"do_not_decrypt_list_id": "",
				"single_sign_on":         "false",
				"safe_search":            "true",
			}, nil),
			// step 3: the state of the failed update is the configuration of step 1, the plan is empty
			{Config: start.config(""), PlanOnly: true},
		},
	})
}

// A new Security Profile with a list that does not exist: the POST works, the request for the options is rejected. The Security Profile stays in
// the state, tainted, and the next apply replaces it.
func TestAccSecureAccessSecurityProfile_RejectedListOnCreateSequential(t *testing.T) {
	rejected := testAccSecureAccessSecurityProfileOptions{decryption: "enabled", list: "999999999", listId: "999999999"}
	valid := testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only"}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: the create fails after the POST
			{Config: rejected.config(""), ExpectError: testAccExpectErrorPhrases("The Security Profile was created", "it is tainted and will be replaced")},
			// step 2: a valid configuration replaces the tainted Security Profile
			{Config: valid.config(""), Check: valid.checks()},
		},
	})
}

// The Security Profile is deleted outside of Terraform: the plan creates it again.
func TestAccSecureAccessSecurityProfile_DeletedOutsideTerraformSequential(t *testing.T) {
	const name = "secureaccess_security_profile.test"
	o := testAccSecureAccessSecurityProfileOptions{safeSearch: "true"}
	var oldId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile, its ID is kept
			{Config: o.config(""), Check: o.checks(resource.TestCheckResourceAttrWith(name, "id", func(value string) error {
				oldId = value
				return nil
			}))},
			// step 2: the API deletes it, the plan creates it again
			{
				PreConfig: func() {
					if oldId == "" {
						t.Fatal("the ID of the Security Profile was not stored by step 1")
					}
					res, err := testAccSecureAccessSecurityProfileClient(t).Delete(context.Background(), SecurityProfile{}.getPath()+"/"+url.QueryEscape(oldId))
					if err != nil {
						t.Fatalf("cannot delete the Security Profile %s outside of Terraform: %s, %s", oldId, err, res.String())
					}
				},
				Config: o.config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate)},
				},
				Check: o.checks(resource.TestCheckResourceAttrWith(name, "id", func(value string) error {
					if value == oldId {
						return fmt.Errorf("the Security Profile %s was not created again", oldId)
					}
					return nil
				})),
			},
		},
	})
}

// An option of the Security Profile is changed outside of Terraform: the plan shows the difference and the apply sets the option back.
func TestAccSecureAccessSecurityProfile_ChangedOutsideTerraformSequential(t *testing.T) {
	const name = "secureaccess_security_profile.test"
	o := testAccSecureAccessSecurityProfileOptions{safeSearch: "true"}
	var id string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile with SafeSearch on, its ID is kept
			{Config: o.config(""), Check: o.checks(resource.TestCheckResourceAttrWith(name, "id", func(value string) error {
				id = value
				return nil
			}))},
			// step 2: the API switches SafeSearch off, the plan changes it in place and the apply switches it on again
			{
				PreConfig: func() {
					if id == "" {
						t.Fatal("the ID of the Security Profile was not stored by step 1")
					}
					res, err := testAccSecureAccessSecurityProfileClient(t).Put(context.Background(), SecurityProfile{}.getPath()+"/"+url.QueryEscape(id), `{"safeSearch":false}`)
					if err != nil {
						t.Fatalf("cannot change the Security Profile %s outside of Terraform: %s, %s", id, err, res.String())
					}
				},
				Config: o.config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: o.checks(),
			},
		},
	})
}
