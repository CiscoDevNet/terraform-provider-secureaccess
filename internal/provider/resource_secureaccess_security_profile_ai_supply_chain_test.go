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
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccSecureAccessSecurityProfileImportCheck checks the attributes of an imported Security Profile. An import reads every option, also the
// ones that the configuration leaves out, so it shows what the API stores for an option that is not managed.
func testAccSecureAccessSecurityProfileImportCheck(want map[string]string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("the import returned %d resources, want 1", len(states))
		}
		for name, value := range want {
			if got := states[0].Attributes[name]; got != value {
				return fmt.Errorf("imported %s = %q, want %q", name, got, value)
			}
		}
		return nil
	}
}

// Manual test of AI Supply Chain Blocking, only for an environment that stores it: the Web UI of the int environment does not offer it and its API
// accepts the options and ignores them, so the test fails there. Set the environment variable SECUREACCESS_TEST_AI_SUPPLY_CHAIN to run it.
// The three options are the bits of one string that is written in a request of its own, an option that is left out keeps its bit: the import steps
// read every option and show it.
func TestAccSecureAccessSecurityProfile_AiSupplyChainSequential(t *testing.T) {
	if os.Getenv("SECUREACCESS_TEST_AI_SUPPLY_CHAIN") == "" {
		t.Skip("skipping test, set environment variable SECUREACCESS_TEST_AI_SUPPLY_CHAIN for an environment that stores AI Supply Chain Blocking")
	}
	const name = "secureaccess_security_profile.test"
	step := func(o testAccSecureAccessSecurityProfileOptions) resource.TestStep {
		return resource.TestStep{Config: o.config(""), Check: o.checks()}
	}
	imported := func(prohibited, code, copyleft string) resource.TestStep {
		return resource.TestStep{
			ResourceName: name,
			ImportState:  true,
			ImportStateCheck: testAccSecureAccessSecurityProfileImportCheck(map[string]string{
				"ai_supply_chain_prohibited_suppliers": prohibited,
				"ai_supply_chain_code_execution":       code,
				"ai_supply_chain_copyleft_license":     copyleft,
			}),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile with Copyleft License, the other two options are not managed and are off
			step(testAccSecureAccessSecurityProfileOptions{aiCopyleftLicense: "true"}),
			imported("false", "false", "true"),
			// step 2: all three options set, the first and the last on
			step(testAccSecureAccessSecurityProfileOptions{aiProhibitedSuppliers: "true", aiCodeExecution: "false", aiCopyleftLicense: "true"}),
			// step 3: Code Execution only
			step(testAccSecureAccessSecurityProfileOptions{aiProhibitedSuppliers: "false", aiCodeExecution: "true", aiCopyleftLicense: "false"}),
			// step 4: Code Execution is not managed any more and keeps its bit, Copyleft License is switched on next to it
			step(testAccSecureAccessSecurityProfileOptions{aiCopyleftLicense: "true"}),
			imported("false", "true", "true"),
			// step 5: everything off, the string is 0, together with a change of another option
			step(testAccSecureAccessSecurityProfileOptions{safeSearch: "true", aiProhibitedSuppliers: "false", aiCodeExecution: "false", aiCopyleftLicense: "false"}),
			imported("false", "false", "false"),
			// step 6: all three options on in one request, the other options are not touched
			step(testAccSecureAccessSecurityProfileOptions{safeSearch: "true", aiProhibitedSuppliers: "true", aiCodeExecution: "true", aiCopyleftLicense: "true"}),
			imported("true", "true", "true"),
		},
	})
}
