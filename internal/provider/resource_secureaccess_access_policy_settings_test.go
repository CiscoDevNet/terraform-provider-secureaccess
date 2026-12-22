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
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessAccessPolicySettings(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "zta_user_reauthentication", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "zta_user_reauthentication_interval", "485"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "editing_session_duration", "55"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "editing_session_extension", "6"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_access_policy_settings.test", "internet_security_profile_id"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_access_policy_settings.test", "private_security_profile_id"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "microsoft_365_compatibility", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "decryption_global", "false"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_access_policy_settings.test", "decryption_disable_for_sources.*", "10.10.0.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "log_decrypted_internet_destinations", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_access_policy_settings.test", "log_decrypted_private_resources", "true"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessAccessPolicySettingsPrerequisitesConfig + testAccSecureAccessAccessPolicySettingsConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessAccessPolicySettingsPrerequisitesConfig + testAccSecureAccessAccessPolicySettingsConfig_all(),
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

const testAccSecureAccessAccessPolicySettingsPrerequisitesConfig = `
data "secureaccess_threat_category" "test" {
  name = "Default Web Settings"
}

data "secureaccess_notification_page" "test" {
  name = "Default Settings"
}

resource "secureaccess_security_profile" "internet" {
  name                 = "my_access_policy_settings_internet"
  type                 = "internet"
  threat_category_id   = data.secureaccess_threat_category.test.id
  notification_page_id = data.secureaccess_notification_page.test.id
}

resource "secureaccess_security_profile" "private" {
  name = "my_access_policy_settings_private"
  type = "private"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessAccessPolicySettingsConfig_minimum() string {
	config := `resource "secureaccess_access_policy_settings" "test" {` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessAccessPolicySettingsConfig_all() string {
	config := `resource "secureaccess_access_policy_settings" "test" {` + "\n"
	config += `	zta_user_reauthentication = true` + "\n"
	config += `	zta_user_reauthentication_interval = 485` + "\n"
	config += `	editing_session_duration = 55` + "\n"
	config += `	editing_session_extension = 6` + "\n"
	config += `	internet_security_profile_id = secureaccess_security_profile.internet.id` + "\n"
	config += `	private_security_profile_id = secureaccess_security_profile.private.id` + "\n"
	config += `	microsoft_365_compatibility = true` + "\n"
	config += `	decryption_global = false` + "\n"
	config += `	decryption_disable_for_sources = ["10.10.0.0/24"]` + "\n"
	config += `	log_decrypted_internet_destinations = true` + "\n"
	config += `	log_decrypted_private_resources = true` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual test of the defaults: the Security Profiles of the prerequisites are set as the defaults for internet and private access, removing
// every setting from the configuration restores the defaults, and so does destroy. The default profiles are looked up by name like
// ModifyPlan() and Delete() do.

// testAccSecureAccessAccessPolicySettingsGet returns the settings stored by the API, by setting name.
func testAccSecureAccessAccessPolicySettingsGet(t *testing.T) (map[string]gjson.Result, error) {
	client := testAccSecureAccessSecurityProfileClient(t)
	res, err := client.Get(context.Background(), AccessPolicySettings{}.getPath())
	if err != nil {
		return nil, fmt.Errorf("cannot read the settings: %s", err)
	}
	settings := map[string]gjson.Result{}
	for _, setting := range res.Array() {
		settings[setting.Get("settingName").String()] = setting.Get("settingValue")
	}
	return settings, nil
}

// testAccSecureAccessAccessPolicySettingsLookup returns the ID of the only object named name in the list at path.
func testAccSecureAccessAccessPolicySettingsLookup(t *testing.T, path string, paginator secureaccess.Paginator, name string) (string, error) {
	client := testAccSecureAccessSecurityProfileClient(t)
	res, err := client.GetAllWithPaginator(context.Background(), path, paginator)
	if err != nil {
		return "", fmt.Errorf("cannot read %s: %s", path, err)
	}
	ids := res.Get(fmt.Sprintf("#(name==%q)#.id", name)).Array()
	if len(ids) != 1 {
		return "", fmt.Errorf("expected one object named %q at %s, found %d", name, path, len(ids))
	}
	return ids[0].String(), nil
}

// testAccSecureAccessAccessPolicySettingsCheckProfiles checks that the API stores the IDs of the Security Profiles of the prerequisites.
func testAccSecureAccessAccessPolicySettingsCheckProfiles(t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		settings, err := testAccSecureAccessAccessPolicySettingsGet(t)
		if err != nil {
			return err
		}
		for setting, profile := range map[string]string{
			"umbrella.posture.webProfileId":             "secureaccess_security_profile.internet",
			"umbrella.posture.privateSecurityProfileId": "secureaccess_security_profile.private",
		} {
			id := s.RootModule().Resources[profile].Primary.ID
			if got := settings[setting].String(); got != id {
				return fmt.Errorf("%s: expected the ID of %s (%s), got %q", setting, profile, id, got)
			}
		}
		return nil
	}
}

// testAccSecureAccessAccessPolicySettingsCheckDefaults checks that the API stores the defaults of the organization. With inState, the
// state of the resource must have the same values.
func testAccSecureAccessAccessPolicySettingsCheckDefaults(t *testing.T, inState bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		want := map[string]string{
			"sse.ztaAuthnTimeoutEnabled":             "false",
			"sse.ztaAuthnTimeoutMinutes":             "4320",
			"sse.policyEditSessionTimeoutMinutes":    "30",
			"sse.policyEditSessionExtensionMinutes":  "5",
			"umbrella.posture.ipsProfileId":          "0",
			"umbrella.m365Compatibility":             "false",
			"sse.globalIPSEnabled":                   "true",
			"global.setting.disableDecryptionSource": "[]",
			"sse.decryption.logInternet":             "false",
			"sse.decryption.logPrivate":              "false",
		}
		attributes := map[string]string{
			"umbrella.posture.webProfileId":             "internet_security_profile_id",
			"umbrella.posture.privateSecurityProfileId": "private_security_profile_id",
			"sse.tenantControlProfileId":                "tenant_control_profile_id",
		}
		for _, d := range accessPolicySettingsDefaults {
			id, err := testAccSecureAccessAccessPolicySettingsLookup(t, d.path, d.paginator, d.name)
			if err != nil {
				return err
			}
			want[d.settingName] = id
		}
		settings, err := testAccSecureAccessAccessPolicySettingsGet(t)
		if err != nil {
			return err
		}
		for setting, value := range want {
			if got := settings[setting].Raw; got != value {
				return fmt.Errorf("%s: expected the default %s, got %s", setting, value, got)
			}
		}
		if inState {
			state := s.RootModule().Resources["secureaccess_access_policy_settings.test"].Primary.Attributes
			for setting, attribute := range attributes {
				if got := state[attribute]; got != want[setting] {
					return fmt.Errorf("%s: expected the default %s in the state, got %q", attribute, want[setting], got)
				}
			}
		}
		return nil
	}
}

func TestAccSecureAccessAccessPolicySettings_Defaults(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSecureAccessAccessPolicySettingsCheckDefaults(t, false),
		Steps: []resource.TestStep{
			// step 1: every setting is configured, the Security Profiles of the prerequisites are the defaults for internet and private access
			{
				Config: testAccSecureAccessAccessPolicySettingsPrerequisitesConfig + testAccSecureAccessAccessPolicySettingsConfig_all(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("secureaccess_access_policy_settings.test", "internet_security_profile_id", "secureaccess_security_profile.internet", "id"),
					resource.TestCheckResourceAttrPair("secureaccess_access_policy_settings.test", "private_security_profile_id", "secureaccess_security_profile.private", "id"),
					testAccSecureAccessAccessPolicySettingsCheckProfiles(t),
				),
			},
			// step 2: every setting is removed from the configuration, the defaults are restored
			{
				Config: testAccSecureAccessAccessPolicySettingsPrerequisitesConfig + testAccSecureAccessAccessPolicySettingsConfig_minimum(),
				Check:  testAccSecureAccessAccessPolicySettingsCheckDefaults(t, true),
			},
			// step 1 again, then destroy restores the defaults (CheckDestroy)
			{
				Config: testAccSecureAccessAccessPolicySettingsPrerequisitesConfig + testAccSecureAccessAccessPolicySettingsConfig_all(),
				Check:  testAccSecureAccessAccessPolicySettingsCheckProfiles(t),
			},
		},
	})
}
