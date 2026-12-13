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
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessPrivateResource(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_private_resource.test", "name", "my private resource"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_private_resource.test", "description", "This is my private resource"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_private_resource.test", "endpoint_connection_methods.0.type", "client"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_private_resource.test", "endpoint_connection_methods.0.client_reachable_addresses.*", "192.168.1.0/24"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_private_resource.test", "addresses.0.addresses.*", "192.168.1.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.0.protocols_and_ports.0.protocol", "HTTP/HTTPS"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.0.protocols_and_ports.0.ports", "443"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessPrivateResourceConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessPrivateResourceConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_private_resource.test",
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

func testAccSecureAccessPrivateResourceConfig_minimum() string {
	config := `resource "secureaccess_private_resource" "test" {` + "\n"
	config += `	name = "my private resource"` + "\n"
	config += `	endpoint_connection_methods = [{` + "\n"
	config += `		type = "client"` + "\n"
	config += `		client_reachable_addresses = ["192.168.1.0/24"]` + "\n"
	config += `	}]` + "\n"
	config += `	addresses = [{` + "\n"
	config += `		addresses = ["192.168.1.0/24"]` + "\n"
	config += `		protocols_and_ports = [{` + "\n"
	config += `			protocol = "HTTP/HTTPS"` + "\n"
	config += `			ports = "443"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessPrivateResourceConfig_all() string {
	config := `resource "secureaccess_private_resource" "test" {` + "\n"
	config += `	name = "my private resource"` + "\n"
	config += `	description = "This is my private resource"` + "\n"
	config += `	endpoint_connection_methods = [{` + "\n"
	config += `		type = "client"` + "\n"
	config += `		client_reachable_addresses = ["192.168.1.0/24"]` + "\n"
	config += `	}]` + "\n"
	config += `	addresses = [{` + "\n"
	config += `		addresses = ["192.168.1.0/24"]` + "\n"
	config += `		protocols_and_ports = [{` + "\n"
	config += `			protocol = "HTTP/HTTPS"` + "\n"
	config += `			ports = "443"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual test: grows the addresses list and then the addresses.addresses sets, not covered by the generated tests

func testAccSecureAccessPrivateResourceConfig_addresses(addresses string) string {
	config := `resource "secureaccess_private_resource" "test" {` + "\n"
	config += `	name = "my private resource addresses seq"` + "\n"
	config += `	description = "This is my private resource"` + "\n"
	config += `	endpoint_connection_methods = [{` + "\n"
	config += `		type = "client"` + "\n"
	config += `		client_reachable_addresses = ["192.168.1.0/24"]` + "\n"
	config += `	}]` + "\n"
	config += `	addresses = [` + "\n"
	config += addresses
	config += `	]` + "\n"
	config += `}` + "\n"
	return config
}

func TestAccSecureAccessPrivateResource_AddressesSequential(t *testing.T) {
	steps := []resource.TestStep{{
		// step 1: single element in the addresses list
		Config: testAccSecureAccessPrivateResourceConfig_addresses(
			`		{` + "\n" +
				`			addresses = ["192.168.1.0/24"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "HTTP/HTTPS", ports = "443" }]` + "\n" +
				`		}` + "\n"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.#", "1"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.0.addresses.#", "1"),
		),
	}, {
		// step 2: add two more elements to the addresses list
		Config: testAccSecureAccessPrivateResourceConfig_addresses(
			`		{` + "\n" +
				`			addresses = ["192.168.1.0/24"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "HTTP/HTTPS", ports = "443" }]` + "\n" +
				`		},` + "\n" +
				`		{` + "\n" +
				`			addresses = ["10.10.10.10"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "TCP", ports = "22" }]` + "\n" +
				`		},` + "\n" +
				`		{` + "\n" +
				`			addresses = ["172.16.0.0/16"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "UDP", ports = "53" }]` + "\n" +
				`		}` + "\n"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.#", "3"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.0.addresses.#", "1"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.1.addresses.#", "1"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.2.addresses.#", "1"),
		),
	}, {
		// step 3: add more IP addresses to the addresses.addresses sets
		Config: testAccSecureAccessPrivateResourceConfig_addresses(
			`		{` + "\n" +
				`			addresses = ["192.168.1.0/24", "192.168.2.0/24", "192.168.3.10"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "HTTP/HTTPS", ports = "443" }]` + "\n" +
				`		},` + "\n" +
				`		{` + "\n" +
				`			addresses = ["10.10.10.10", "10.10.10.11", "10.10.10.12", "10.20.0.0/16"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "TCP", ports = "22" }]` + "\n" +
				`		},` + "\n" +
				`		{` + "\n" +
				`			addresses = ["172.16.0.0/16", "172.17.0.1"]` + "\n" +
				`			protocols_and_ports = [{ protocol = "UDP", ports = "53" }]` + "\n" +
				`		}` + "\n"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.#", "3"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.0.addresses.#", "3"),
			resource.TestCheckTypeSetElemAttr("secureaccess_private_resource.test", "addresses.0.addresses.*", "192.168.3.10"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.1.addresses.#", "4"),
			resource.TestCheckTypeSetElemAttr("secureaccess_private_resource.test", "addresses.1.addresses.*", "10.20.0.0/16"),
			resource.TestCheckResourceAttr("secureaccess_private_resource.test", "addresses.2.addresses.#", "2"),
			resource.TestCheckTypeSetElemAttr("secureaccess_private_resource.test", "addresses.2.addresses.*", "172.17.0.1"),
		),
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// Manual test: browser endpoint connection method, updates browser_external_fqdn_prefix (computed by adjustRead from
// externalFQDN) together with the addresses (a single FQDN, then IP addresses)

func testAccSecureAccessPrivateResourceConfig_browser(prefix, addresses string) string {
	config := `resource "secureaccess_private_resource" "test" {` + "\n"
	config += `	name = "my private resource browser"` + "\n"
	config += `	description = "This is my private resource"` + "\n"
	config += `	endpoint_connection_methods = [{` + "\n"
	config += `		type = "client"` + "\n"
	config += `		client_reachable_addresses = ["10.80.0.0/24"]` + "\n"
	config += `	}, {` + "\n"
	config += `		type = "browser"` + "\n"
	config += `		browser_protocol = "HTTPS"` + "\n"
	config += `		browser_external_fqdn_prefix = "` + prefix + `"` + "\n"
	config += `		browser_ssl_verification = true` + "\n"
	config += `	}]` + "\n"
	config += `	addresses = [{` + "\n"
	config += `		addresses = ` + addresses + "\n"
	config += `		protocols_and_ports = [{ protocol = "HTTP/HTTPS", ports = "443" }]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

func TestAccSecureAccessPrivateResource_Browser(t *testing.T) {
	const name = "secureaccess_private_resource.test"
	steps := []resource.TestStep{{
		// step 1: browser access with a prefix, a single FQDN address
		Config: testAccSecureAccessPrivateResourceConfig_browser("tf-acc-browser-a", `["myurl.example.com"]`),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.#", "2"),
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.1.type", "browser"),
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.1.browser_external_fqdn_prefix", "tf-acc-browser-a"),
			resource.TestMatchResourceAttr(name, "endpoint_connection_methods.1.browser_external_fqdn", regexp.MustCompile(`^https://tf-acc-browser-a-\d+\.`)),
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.1.browser_protocol", "HTTPS"),
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.1.browser_ssl_verification", "true"),
			resource.TestCheckResourceAttr(name, "addresses.0.addresses.#", "1"),
			resource.TestCheckTypeSetElemAttr(name, "addresses.0.addresses.*", "myurl.example.com"),
		),
	}, {
		// step 2: update the prefix, replace the FQDN with IP addresses
		Config: testAccSecureAccessPrivateResourceConfig_browser("tf-acc-browser-b", `["10.80.0.10", "10.80.0.11"]`),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.#", "2"),
			resource.TestCheckResourceAttr(name, "endpoint_connection_methods.1.browser_external_fqdn_prefix", "tf-acc-browser-b"),
			resource.TestMatchResourceAttr(name, "endpoint_connection_methods.1.browser_external_fqdn", regexp.MustCompile(`^https://tf-acc-browser-b-\d+\.`)),
			resource.TestCheckResourceAttr(name, "addresses.0.addresses.#", "2"),
			resource.TestCheckTypeSetElemAttr(name, "addresses.0.addresses.*", "10.80.0.10"),
			resource.TestCheckTypeSetElemAttr(name, "addresses.0.addresses.*", "10.80.0.11"),
		),
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
