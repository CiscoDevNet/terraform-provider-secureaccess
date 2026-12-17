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

func TestAccSecureAccessNetworkTunnelGroup(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_tunnel_group.test", "name", "my network tunnel group"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_tunnel_group.test", "device_type", "ASA"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_tunnel_group.test", "routing_type", "static"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_network_tunnel_group.test", "static_network_cidrs.*", "192.168.0.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_network_tunnel_group.test", "ipv6_routing", "true"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.#"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.0.id"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.0.is_primary"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.0.tunnel_id"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.0.datacenter_name"))
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_network_tunnel_group.test", "hubs.0.datacenter_ip"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + testAccSecureAccessNetworkTunnelGroupConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_network_tunnel_group.test",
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

const testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig = `
data "secureaccess_regions" "test" {}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessNetworkTunnelGroupConfig_all() string {
	config := `resource "secureaccess_network_tunnel_group" "test" {` + "\n"
	config += `	name = "my network tunnel group"` + "\n"
	config += `	device_type = "ASA"` + "\n"
	config += `	region = data.secureaccess_regions.test.items["US (Virginia)"].region` + "\n"
	config += `	backup_region = data.secureaccess_regions.test.items["US (Midwest)"].region` + "\n"
	config += `	tunnel_id_format_email = "my_prefix"` + "\n"
	config += `	preshared_key = "t3stingTunn3lNow"` + "\n"
	config += `	routing_type = "static"` + "\n"
	config += `	static_network_cidrs = ["192.168.0.0/24"]` + "\n"
	config += `	ipv6_routing = true` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

func TestAccSecureAccessNetworkTunnelGroup_Sequential(t *testing.T) {

	step_01 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my network tunnel group seq"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "my_prefix"` + "\n" +
		`	preshared_key = "t3stingTunn3lNow"` + "\n" +
		`	routing_type = "static"` + "\n" +
		`	static_network_cidrs = ["192.168.10.0/24"]` + "\n" +
		`}` + "\n"

	step_02 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my network tunnel group seq rename"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	tunnel_id_format_email = "my_prefix_new"` + "\n" +
		`	preshared_key = "t3stingTunn3lNow2"` + "\n" +
		`	routing_type = "static"` + "\n" +
		`	static_network_cidrs = ["192.168.10.0/24", "192.168.11.0/24"]` + "\n" +
		`}` + "\n"

	steps := []resource.TestStep{{
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_01,
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_02,
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func TestAccSecureAccessNetworkTunnelGroup_SequentialBGP(t *testing.T) {
	const res = "secureaccess_network_tunnel_group.test"

	// Minimal BGP configuration: only the AS number is required.
	step_01 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq bgp"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "bgp"` + "\n" +
		`	bgp_as_number = 65212` + "\n" +
		`}` + "\n"

	// Add IPv4 multihop and summarization override, change the AS number.
	step_02 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq bgp"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "bgp"` + "\n" +
		`	bgp_as_number = 65213` + "\n" +
		`	bgp_multihop_count = 10` + "\n" +
		`	bgp_multihop_ip_ranges = ["192.0.2.0/24", "198.51.100.0/24"]` + "\n" +
		`	bgp_override_summarization = true` + "\n" +
		`}` + "\n"

	// Enable IPv6 with both peering types, add backup region and an IPv6 range, change the hop count.
	step_03 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq bgp"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	backup_region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "bgp"` + "\n" +
		`	bgp_as_number = 65213` + "\n" +
		`	bgp_multihop_count = 15` + "\n" +
		`	bgp_multihop_ip_ranges = ["192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "2001:db8:abcd::/64"]` + "\n" +
		`	bgp_peering_types = ["ipv4", "ipv6"]` + "\n" +
		`	bgp_override_summarization = true` + "\n" +
		`	ipv6_routing = true` + "\n" +
		`}` + "\n"

	// Modify: rename, rotate the key, IPv6 peering only, IPv6-only ranges (the API refuses IPv4 ranges without ipv4 peering), turn off the summarization override.
	step_04 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq bgp rename"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	backup_region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey333"` + "\n" +
		`	routing_type = "bgp"` + "\n" +
		`	bgp_as_number = 65213` + "\n" +
		`	bgp_multihop_count = 15` + "\n" +
		`	bgp_multihop_ip_ranges = ["2001:db8:abcd::/64", "2001:db8:1234::/64"]` + "\n" +
		`	bgp_peering_types = ["ipv6"]` + "\n" +
		`	bgp_override_summarization = false` + "\n" +
		`	ipv6_routing = true` + "\n" +
		`}` + "\n"

	steps := []resource.TestStep{{
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_01,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "routing_type", "bgp"),
			resource.TestCheckResourceAttr(res, "bgp_as_number", "65212"),
			resource.TestCheckResourceAttrSet(res, "hubs.0.id"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_02,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "bgp_as_number", "65213"),
			resource.TestCheckResourceAttr(res, "bgp_multihop_count", "10"),
			resource.TestCheckResourceAttr(res, "bgp_multihop_ip_ranges.#", "2"),
			resource.TestCheckTypeSetElemAttr(res, "bgp_multihop_ip_ranges.*", "198.51.100.0/24"),
			resource.TestCheckResourceAttr(res, "bgp_override_summarization", "true"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_03,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "bgp_multihop_count", "15"),
			resource.TestCheckResourceAttr(res, "bgp_multihop_ip_ranges.#", "4"),
			resource.TestCheckTypeSetElemAttr(res, "bgp_multihop_ip_ranges.*", "2001:db8:abcd::/64"),
			resource.TestCheckResourceAttr(res, "bgp_peering_types.#", "2"),
			resource.TestCheckTypeSetElemAttr(res, "bgp_peering_types.*", "ipv6"),
			resource.TestCheckResourceAttr(res, "ipv6_routing", "true"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_04,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "name", "my ntg seq bgp rename"),
			resource.TestCheckResourceAttr(res, "bgp_multihop_ip_ranges.#", "2"),
			resource.TestCheckResourceAttr(res, "bgp_peering_types.#", "1"),
			resource.TestCheckTypeSetElemAttr(res, "bgp_peering_types.*", "ipv6"),
			resource.TestCheckResourceAttr(res, "bgp_override_summarization", "false"),
		),
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func TestAccSecureAccessNetworkTunnelGroup_SequentialNAT(t *testing.T) {
	const res = "secureaccess_network_tunnel_group.test"

	// Minimal NAT configuration: only the source CIDR is required.
	step_01 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq nat"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "nat"` + "\n" +
		`	nat_source_csa_to_site_cidr = "82.10.0.0/24"` + "\n" +
		`}` + "\n"

	// Add the backup region and one destination mapping.
	step_02 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq nat"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	backup_region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "nat"` + "\n" +
		`	nat_source_csa_to_site_cidr = "82.10.0.0/24"` + "\n" +
		`	nat_destination_mappings = [{` + "\n" +
		`		name = "my_nat_rule_1"` + "\n" +
		`		direction = "cloud-to-branch"` + "\n" +
		`		original_cidr = "192.168.1.0/24"` + "\n" +
		`		translated_cidr = "10.0.0.0/24"` + "\n" +
		`	}]` + "\n" +
		`}` + "\n"

	// Add two more mappings, change the first one and the source CIDR.
	step_03 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq nat"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	backup_region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "nat"` + "\n" +
		`	nat_source_csa_to_site_cidr = "82.20.0.0/24"` + "\n" +
		`	nat_destination_mappings = [{` + "\n" +
		`		name = "my_nat_rule_1"` + "\n" +
		`		direction = "cloud-to-branch"` + "\n" +
		`		original_cidr = "192.168.1.0/24"` + "\n" +
		`		translated_cidr = "10.0.1.0/24"` + "\n" +
		`	}, {` + "\n" +
		`		name = "my_nat_rule_2"` + "\n" +
		`		direction = "branch-to-cloud"` + "\n" +
		`		original_cidr = "192.168.99.0/24"` + "\n" +
		`		translated_cidr = "99.0.0.0/24"` + "\n" +
		`	}, {` + "\n" +
		`		name = "my_nat_rule_3"` + "\n" +
		`		direction = "branch-to-cloud"` + "\n" +
		`		original_cidr = "192.168.199.0/24"` + "\n" +
		`		translated_cidr = "199.0.0.0/24"` + "\n" +
		`	}]` + "\n" +
		`}` + "\n"

	// Modify: rename, drop the middle mapping, rename and redirect the last one.
	step_04 := `resource "secureaccess_network_tunnel_group" "test" {` + "\n" +
		`	name = "my ntg seq nat rename"` + "\n" +
		`	device_type = "ASA"` + "\n" +
		`	region = data.secureaccess_regions.test.items["Europe (France)"].region` + "\n" +
		`	backup_region = data.secureaccess_regions.test.items["Europe (Germany)"].region` + "\n" +
		`	tunnel_id_format_email = "t3stingTunn3lNow"` + "\n" +
		`	preshared_key = "ThisIsMyPreSharedKey222"` + "\n" +
		`	routing_type = "nat"` + "\n" +
		`	nat_source_csa_to_site_cidr = "82.20.0.0/24"` + "\n" +
		`	nat_destination_mappings = [{` + "\n" +
		`		name = "my_nat_rule_1"` + "\n" +
		`		direction = "cloud-to-branch"` + "\n" +
		`		original_cidr = "192.168.1.0/24"` + "\n" +
		`		translated_cidr = "10.0.1.0/24"` + "\n" +
		`	}, {` + "\n" +
		`		name = "my_nat_rule_3_new"` + "\n" +
		`		direction = "cloud-to-branch"` + "\n" +
		`		original_cidr = "192.168.199.0/24"` + "\n" +
		`		translated_cidr = "199.0.0.0/24"` + "\n" +
		`	}]` + "\n" +
		`}` + "\n"

	steps := []resource.TestStep{{
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_01,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "routing_type", "nat"),
			resource.TestCheckResourceAttr(res, "nat_source_csa_to_site_cidr", "82.10.0.0/24"),
			resource.TestCheckResourceAttrSet(res, "hubs.0.id"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_02,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.#", "1"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.0.name", "my_nat_rule_1"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.0.translated_cidr", "10.0.0.0/24"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_03,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "nat_source_csa_to_site_cidr", "82.20.0.0/24"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.#", "3"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.0.translated_cidr", "10.0.1.0/24"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.2.name", "my_nat_rule_3"),
		),
	}, {
		Config: testAccSecureAccessNetworkTunnelGroupPrerequisitesConfig + step_04,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "name", "my ntg seq nat rename"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.#", "2"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.1.name", "my_nat_rule_3_new"),
			resource.TestCheckResourceAttr(res, "nat_destination_mappings.1.direction", "cloud-to-branch"),
		),
	}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
