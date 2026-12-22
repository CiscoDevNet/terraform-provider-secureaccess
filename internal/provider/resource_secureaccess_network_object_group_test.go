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

func TestAccSecureAccessNetworkObjectGroup(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_object_group.test", "name", "my_network_object"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_object_group.test", "description", "This is my network object group."))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_object_group.test", "literals.0.type", "network"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_object_group.test", "literals.0.value", "192.168.2.0/24"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessNetworkObjectGroupPrerequisitesConfig + testAccSecureAccessNetworkObjectGroupConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessNetworkObjectGroupPrerequisitesConfig + testAccSecureAccessNetworkObjectGroupConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_network_object_group.test",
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

const testAccSecureAccessNetworkObjectGroupPrerequisitesConfig = `
resource "secureaccess_network_object" test {
  name = "my_network_object_group"
  type = "network"
  value = "192.168.1.0/24"
}

resource "secureaccess_network_object_group" test_prereq {
  name = "my_network_object_group"
  literals = [
    {
      type = "network"
      value = "192.168.10.0/24"
    }
  ]
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessNetworkObjectGroupConfig_minimum() string {
	config := `resource "secureaccess_network_object_group" "test" {` + "\n"
	config += `	name = "my_network_object"` + "\n"
	config += `	literals = [{` + "\n"
	config += `		type = "host"` + "\n"
	config += `		value = "192.168.1.10"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessNetworkObjectGroupConfig_all() string {
	config := `resource "secureaccess_network_object_group" "test" {` + "\n"
	config += `	name = "my_network_object"` + "\n"
	config += `	description = "This is my network object group."` + "\n"
	config += `	network_object_groups = [{` + "\n"
	config += `		id = secureaccess_network_object_group.test_prereq.id` + "\n"
	config += `	}]` + "\n"
	config += `	network_objects = [{` + "\n"
	config += `		id = secureaccess_network_object.test.id` + "\n"
	config += `	}]` + "\n"
	config += `	literals = [{` + "\n"
	config += `		type = "network"` + "\n"
	config += `		value = "192.168.2.0/24"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

const testAccSecureAccessNetworkObjectGroup_SequentialPrerequisitesConfig = `
resource "secureaccess_network_object" test_network {
  name = "my_network_object_group_1_seq"
  type = "network"
  value = "192.168.1.0/24"
}

resource "secureaccess_network_object" test_host {
  name = "my_network_object_group_2_seq"
  type = "host"
  value = "192.168.2.10"
}

resource "secureaccess_network_object" test_range {
  name = "my_network_object_group_3_seq"
  type = "range"
  value = "192.168.3.10-192.168.3.20"
}

resource "secureaccess_network_object" test_fqdn {
  name = "my_network_object_group_4_seq"
  type = "fqdn"
  value = "example.com"
}

resource "secureaccess_network_object_group" test_group {
  name = "my_network_object_group_5_seq"
  literals = [{
    type = "fqdn"
    value = "example.com"
  }]
}
`

func TestAccSecureAccessNetworkObjectGroup_Sequential(t *testing.T) {
	steps := []resource.TestStep{{
		// step 1
		Config: testAccSecureAccessNetworkObjectGroup_SequentialPrerequisitesConfig + "\n" +
			`resource secureaccess_network_object_group test {` + "\n" +
			`	name = "my_network_object_group_seq"` + "\n" +
			`	network_objects = [` + "\n" +
			`		{ id = secureaccess_network_object.test_network.id }` + "\n" +
			`	]` + "\n" +
			`}`,
	}, {
		// step 2
		Config: testAccSecureAccessNetworkObjectGroup_SequentialPrerequisitesConfig + "\n" +
			`resource secureaccess_network_object_group test {` + "\n" +
			`	name = "my_network_object_group_seq"` + "\n" +
			`	network_objects = [` + "\n" +
			`		{ id = secureaccess_network_object.test_network.id },` + "\n" +
			`		{ id = secureaccess_network_object.test_host.id },` + "\n" +
			`		{ id = secureaccess_network_object.test_range.id },` + "\n" +
			`		{ id = secureaccess_network_object.test_fqdn.id }` + "\n" +
			`	]` + "\n" +
			`	network_object_groups = [` + "\n" +
			`		{ id = secureaccess_network_object_group.test_group.id }` + "\n" +
			`	]` + "\n" +
			`}`,
	}, {
		// step 3
		Config: testAccSecureAccessNetworkObjectGroup_SequentialPrerequisitesConfig + "\n" +
			`resource secureaccess_network_object_group test {` + "\n" +
			`	name = "my_network_object_group_seq"` + "\n" +
			`	network_objects = [` + "\n" +
			`		{ id = secureaccess_network_object.test_range.id }` + "\n" +
			`	]` + "\n" +
			`}`,
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
