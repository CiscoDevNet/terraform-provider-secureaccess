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
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessDoNotDecryptList(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "name", "my_do_not_decrypt_list"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "destinations.0.destination", "example.com"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "destinations.0.description", "This is a description of the destination."))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessDoNotDecryptListPrerequisitesConfig + testAccSecureAccessDoNotDecryptListConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessDoNotDecryptListPrerequisitesConfig + testAccSecureAccessDoNotDecryptListConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_do_not_decrypt_list.test",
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

const testAccSecureAccessDoNotDecryptListPrerequisitesConfig = `
data "secureaccess_content_categories" "test" {
    items = {
        "Adult" = {}
    }
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessDoNotDecryptListConfig_minimum() string {
	config := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n"
	config += `	name = "my_do_not_decrypt_list"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessDoNotDecryptListConfig_all() string {
	config := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n"
	config += `	name = "my_do_not_decrypt_list"` + "\n"
	config += `	destinations = [{` + "\n"
	config += `		destination = "example.com"` + "\n"
	config += `		description = "This is a description of the destination."` + "\n"
	config += `	}]` + "\n"
	config += `	content_categories = [{` + "\n"
	config += `		id = data.secureaccess_content_categories.test.items["Adult"].legacyid` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual test: adding, changing and removing destinations is done with separate add/remove lists in the API, which
// returns only the totals with the object (the destinations are read from the destination list behind it). Domain names
// and IP addresses are removed with the update request (CIDR blocks are covered by
// TestAccSecureAccessDoNotDecryptList_CidrBlock).
func TestAccSecureAccessDoNotDecryptList_Sequential(t *testing.T) {
	config := func(name string, destinations ...string) string {
		cfg := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n" +
			`	name = "` + name + `"` + "\n"
		if len(destinations) > 0 {
			cfg += `	destinations = [` + "\n"
			for i := 0; i+1 < len(destinations); i += 2 {
				cfg += `		{` + "\n" +
					`			destination = "` + destinations[i] + `"` + "\n"
				if destinations[i+1] != "" {
					cfg += `			description = "` + destinations[i+1] + `"` + "\n"
				}
				cfg += `		},` + "\n"
			}
			cfg += `	]` + "\n"
		}
		cfg += `}` + "\n"
		return cfg
	}
	totals := testAccDoNotDecryptListTotals

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// create with and without comments: a domain, a private and a public IP address
				Config: config("my_do_not_decrypt_list_seq", "example.com", "first comment", "10.20.30.40", "", "203.0.113.7", "ip comment"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("secureaccess_do_not_decrypt_list.test", "id"),
					totals("3", "1", "2"),
				),
			},
			{
				// change a comment, set a comment, add a domain, remove an IP address
				Config: config("my_do_not_decrypt_list_seq", "example.com", "changed comment", "example2.com", "second", "10.20.30.40", "now with a comment"),
				Check:  totals("3", "2", "1"),
			},
			{
				// remove an IP address
				Config: config("my_do_not_decrypt_list_seq", "example.com", "changed comment", "example2.com", "second"),
				Check:  totals("2", "2", "0"),
			},
			{
				// rename only
				Config: config("my_do_not_decrypt_list_seq_renamed", "example.com", "changed comment", "example2.com", "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "name", "my_do_not_decrypt_list_seq_renamed"),
					totals("2", "2", "0"),
				),
			},
			{
				// remove all destinations
				Config: config("my_do_not_decrypt_list_seq_renamed"),
				Check:  totals("0", "0", "0"),
			},
		},
	})
}

// Manual test: the same destination cannot be listed twice, the config is rejected before any request is sent
func TestAccSecureAccessDoNotDecryptList_DuplicateDestination(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n" +
					`	name = "my_do_not_decrypt_list_dup"` + "\n" +
					`	destinations = [` + "\n" +
					`		{ destination = "example.com", description = "first" },` + "\n" +
					`		{ destination = "example.com", description = "second" },` + "\n" +
					`	]` + "\n" +
					`}` + "\n",
				ExpectError: regexp.MustCompile(`Duplicate destination`),
			},
		},
	})
}

// Manual test: a CIDR block is a destination like a domain name or an IP address: it can get a description, change it and be
// removed.
func TestAccSecureAccessDoNotDecryptList_CidrBlock(t *testing.T) {
	// a destination is "value" or "value|description"
	config := func(destinations ...string) string {
		cfg := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n" +
			`	name = "my_do_not_decrypt_list_cidr"` + "\n" +
			`	destinations = [` + "\n"
		for _, destination := range destinations {
			value, description, hasDescription := strings.Cut(destination, "|")
			cfg += `		{ destination = "` + value + `"`
			if hasDescription {
				cfg += `, description = "` + description + `"`
			}
			cfg += ` },` + "\n"
		}
		return cfg + `	]` + "\n" + `}` + "\n"
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("example.com", "192.0.2.0/24", "198.51.100.0/24"),
				Check:  testAccDoNotDecryptListTotals("3", "1", "2"),
			},
			// the description of a block is set and changed
			{
				Config: config("example.com", "192.0.2.0/24|first", "198.51.100.0/24"),
				Check: resource.ComposeTestCheckFunc(
					testAccDoNotDecryptListTotals("3", "1", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "destinations.*", map[string]string{"destination": "192.0.2.0/24", "description": "first"}),
				),
			},
			{
				Config: config("example.com", "192.0.2.0/24|second", "198.51.100.0/24"),
				Check:  resource.TestCheckTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "destinations.*", map[string]string{"destination": "192.0.2.0/24", "description": "second"}),
			},
			// a block is removed, then the other one
			{
				Config: config("example.com", "198.51.100.0/24"),
				Check:  testAccDoNotDecryptListTotals("2", "1", "1"),
			},
			{ResourceName: "secureaccess_do_not_decrypt_list.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config("example.com"),
				Check:  testAccDoNotDecryptListTotals("1", "1", "0"),
			},
		},
	})
}

// Manual test: the content categories of a list are read back (the name is computed), an import reads them, a category can be
// added, and removing one is refused before anything is sent, as the API cannot remove categories. The ids come from the
// `legacyid` of the content categories data source. The names are checked: the API derives the name from the id, so an id
// that is not the one of the category shows up as another name.
func TestAccSecureAccessDoNotDecryptList_Categories(t *testing.T) {
	config := func(categories ...string) string {
		cfg := `data "secureaccess_content_categories" "test" {
	items = {
		"Academic Fraud" = {}
		"Adult" = {}
	}
}

resource "secureaccess_do_not_decrypt_list" "test" {
	name = "my_do_not_decrypt_list_categories"
	destinations = [{ destination = "example.com" }]
	content_categories = [
`
		for _, name := range categories {
			cfg += `		{ id = data.secureaccess_content_categories.test.items["` + name + `"].legacyid },` + "\n"
		}
		return cfg + `	]` + "\n" + `}` + "\n"
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("Academic Fraud"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "content_categories.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "content_categories.*", map[string]string{"name": "Academic Fraud"}),
				),
			},
			// an import reads all categories of the list, with their names
			{ResourceName: "secureaccess_do_not_decrypt_list.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config("Academic Fraud", "Adult"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "content_categories.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "content_categories.*", map[string]string{"name": "Adult"}),
				),
			},
			{
				Config:      config("Academic Fraud"),
				ExpectError: regexp.MustCompile(`Removing content categories is not supported`),
			},
		},
	})
}

// Manual test: applications are added, read back with their names from the exception application list behind the list, and
// cannot be removed. The ids come from the applications data source (an application of the type AVC), so the test does not
// depend on the applications of an organization.
func TestAccSecureAccessDoNotDecryptList_Applications(t *testing.T) {
	config := func(applications ...string) string {
		cfg := `data "secureaccess_applications" "test" {
	items = {
		"Google Docs" = {}
		"Dropbox" = {}
	}
}

resource "secureaccess_do_not_decrypt_list" "test" {
	name = "my_do_not_decrypt_list_applications"
	destinations = [{ destination = "example.com" }]
	applications = [
`
		for _, name := range applications {
			cfg += `		{ id = tonumber(data.secureaccess_applications.test.items["` + name + `"].id) },` + "\n"
		}
		return cfg + `	]` + "\n" + `}` + "\n"
	}
	named := map[string]*regexp.Regexp{"id": regexp.MustCompile(`^\d+$`), "name": regexp.MustCompile(`.+`)}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("Google Docs"),
				Check: resource.ComposeTestCheckFunc(
					// the ids must be those of applications of the type AVC, which is what the list takes
					resource.TestCheckResourceAttr("data.secureaccess_applications.test", "items.Google Docs.type", "AVC"),
					resource.TestCheckResourceAttr("data.secureaccess_applications.test", "items.Dropbox.type", "AVC"),
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "applications.#", "1"),
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "total_applications", "1"),
					// the name is not part of the configuration, it is read from the exception application list
					resource.TestMatchTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "applications.*", named),
				),
			},
			// an import reads all applications of the list, with their names
			{ResourceName: "secureaccess_do_not_decrypt_list.test", ImportState: true, ImportStateVerify: true},
			// a second application is added, and the data source reads the applications as well (one step, to keep the number
			// of requests low: the API of the int organization allows 14 a minute)
			{
				Config: config("Google Docs", "Dropbox") + `
data "secureaccess_do_not_decrypt_list" "test" {
	id = secureaccess_do_not_decrypt_list.test.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "applications.#", "2"),
					resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "total_applications", "2"),
					resource.TestMatchTypeSetElemNestedAttrs("secureaccess_do_not_decrypt_list.test", "applications.*", named),
					resource.TestCheckResourceAttr("data.secureaccess_do_not_decrypt_list.test", "applications.#", "2"),
					resource.TestMatchTypeSetElemNestedAttrs("data.secureaccess_do_not_decrypt_list.test", "applications.*", named),
				),
			},
			{
				Config:      config("Google Docs"),
				ExpectError: regexp.MustCompile(`Removing applications is not supported`),
			},
		},
	})
}

// Manual test: destinations that the API cannot store as they are are rejected before any request is sent
func TestAccSecureAccessDoNotDecryptList_InvalidDestination(t *testing.T) {
	config := func(destination string) string {
		return `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n" +
			`	name = "my_do_not_decrypt_list_invalid"` + "\n" +
			`	destinations = [{ destination = "` + destination + `" }]` + "\n" +
			`}` + "\n"
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("https://foo.bar/path"), ExpectError: regexp.MustCompile(`must match regular expression`)},
			{Config: config("Example.com"), ExpectError: regexp.MustCompile(`must match regular expression`)},
			// the API stores a block of one address as the plain address, which would plan a change on every refresh
			{Config: config("10.9.9.9/32"), ExpectError: regexp.MustCompile(`must match regular expression`)},
		},
	})
}

func testAccDoNotDecryptListTotals(destinations, domains, ips string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "destinations.#", destinations),
		resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "total_domains", domains),
		resource.TestCheckResourceAttr("secureaccess_do_not_decrypt_list.test", "total_ips", ips),
	)
}

// removeDestinationsOutsideTerraform removes domain names and IP addresses from a Do Not Decrypt List with the update
// request of the API, without Terraform. The destination list behind the object cannot be used for that anymore: it answers
// 400 "Update linked lists through HTTPS Bypass or Do Not Decrypt.".
func removeDestinationsOutsideTerraform(t *testing.T, listName string, destinations ...string) func() {
	return func() {
		url := os.Getenv("SECUREACCESS_URL")
		if url == "" {
			url = "https://api.sse.cisco.com"
		}
		client, err := secureaccess.NewClient(url, os.Getenv("SECUREACCESS_API_KEY"), os.Getenv("SECUREACCESS_API_KEY_SECRET"))
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		lists, err := client.GetAllWithPaginator(ctx, DoNotDecryptList{}.getPath(), DoNotDecryptList{}.getPaginator())
		if err != nil {
			t.Fatal(err)
		}
		listId := ""
		for _, list := range lists.Array() {
			if list.Get("name").String() == listName {
				listId = list.Get("id").String()
			}
		}
		if listId == "" {
			t.Fatalf("list %q not found", listName)
		}
		body, _ := sjson.Set("", "name", listName)
		for i, destination := range destinations {
			body, _ = sjson.Set(body, fmt.Sprintf("removeDestinations.%d.destination", i), destination)
		}
		if res, err := client.Put(ctx, "/policies/v2/doNotDecryptLists/"+listId, body); err != nil {
			t.Fatalf("%s, %s", err, res.String())
		}
	}
}

// Manual test: destinations that were removed outside of Terraform are seen by the refresh (it reads the destination list
// behind the object), so removing them from the configuration afterwards is a clean plan. Removing a destination that does
// not exist is an error of the API, which Update() checks against the destination list and treats as removed; that
// safeguard only matters if the destination disappears between the refresh and the apply, which is covered by
// TestDoNotDecryptListPutSkippingMissingLoop, TestDoNotDecryptListWithoutGone and TestDoNotDecryptListCanRepeatWithout.
func TestAccSecureAccessDoNotDecryptList_RemovedOutsideTerraform(t *testing.T) {
	config := func(destinations ...string) string {
		cfg := `resource "secureaccess_do_not_decrypt_list" "test" {` + "\n" +
			`	name = "my_do_not_decrypt_list_gone"` + "\n" +
			`	destinations = [` + "\n"
		for _, destination := range destinations {
			cfg += `		{ destination = "` + destination + `" },` + "\n"
		}
		return cfg + `	]` + "\n" + `}` + "\n"
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("a.example.com", "b.example.com", "10.20.30.40"),
				Check:  testAccDoNotDecryptListTotals("3", "2", "1"),
			},
			{
				PreConfig: removeDestinationsOutsideTerraform(t, "my_do_not_decrypt_list_gone", "b.example.com", "10.20.30.40"),
				Config:    config("a.example.com"),
				Check:     testAccDoNotDecryptListTotals("1", "1", "0"),
			},
		},
	})
}

// Manual test: destinations that are removed outside of Terraform are detected by a refresh and restored by the next
// apply, and an import reads the destinations and their comments (a destination without a comment stays without).
func TestAccSecureAccessDoNotDecryptList_ReadBack(t *testing.T) {
	config := `resource "secureaccess_do_not_decrypt_list" "test" {
	name = "my_do_not_decrypt_list_readback"
	destinations = [
		{ destination = "a.example.com", description = "with comment" },
		{ destination = "b.example.com" },
		{ destination = "10.20.30.40" },
	]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config, Check: testAccDoNotDecryptListTotals("3", "2", "1")},
			{
				// the refresh sees that two destinations are gone, so the plan adds them again
				PreConfig:          removeDestinationsOutsideTerraform(t, "my_do_not_decrypt_list_readback", "b.example.com", "10.20.30.40"),
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{Config: config, Check: testAccDoNotDecryptListTotals("3", "2", "1")},
			{ResourceName: "secureaccess_do_not_decrypt_list.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
