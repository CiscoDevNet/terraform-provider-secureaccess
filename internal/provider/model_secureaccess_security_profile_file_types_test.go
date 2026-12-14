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
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
)

// The hardcoded File Types are a catalog of ids that the API knows, so its numbers are checked here: a change of the table has to change these tests too.

func TestSecurityProfileFileTypesStaticCatalog(t *testing.T) {
	if len(securityProfileFileTypesStatic) != 112 {
		t.Fatalf("got %d File Types, want 112", len(securityProfileFileTypesStatic))
	}
	ids := map[int64]string{}
	names := map[string]int64{}
	groupNames := map[int64]string{}
	name := regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9]+)*$`)
	for i, ft := range securityProfileFileTypesStatic {
		if prev, ok := ids[ft.Id]; ok {
			t.Errorf("id %d is used by %q and %q", ft.Id, prev, ft.Name)
		}
		ids[ft.Id] = ft.Name
		if prev, ok := names[ft.Name]; ok {
			t.Errorf("name %q has the ids %d and %d", ft.Name, prev, ft.Id)
		}
		names[ft.Name] = ft.Id
		// The names are the keys of `items`: file extensions in lower case
		if !name.MatchString(ft.Name) {
			t.Errorf("name %q of id %d is not a lower case file extension", ft.Name, ft.Id)
		}
		if ft.Id < 16 || ft.Id > 127 {
			t.Errorf("id %d of %q is outside 16 to 127", ft.Id, ft.Name)
		}
		if i > 0 && ft.Id <= securityProfileFileTypesStatic[i-1].Id {
			t.Errorf("%q (id %d) is not sorted by id after id %d", ft.Name, ft.Id, securityProfileFileTypesStatic[i-1].Id)
		}
		// A File Type Group has one name for all its File Types
		if prev, ok := groupNames[ft.GroupId]; ok && prev != ft.GroupName {
			t.Errorf("group %d is named %q and %q", ft.GroupId, prev, ft.GroupName)
		}
		groupNames[ft.GroupId] = ft.GroupName
	}
	// None of the ids from 16 to 127 is missing
	for id := int64(16); id <= 127; id++ {
		if _, ok := ids[id]; !ok {
			t.Errorf("id %d is missing", id)
		}
	}
	wantGroups := map[int64]string{
		1: "Executables", 2: "Compressed files", 3: "Audio", 4: "Images", 5: "Videos",
		6: "Documents", 7: "Disc and media files", 8: "Data and database", 9: "System related files",
	}
	if len(groupNames) != len(wantGroups) {
		t.Errorf("got %d File Type Groups, want %d: %v", len(groupNames), len(wantGroups), groupNames)
	}
	for id, want := range wantGroups {
		if groupNames[id] != want {
			t.Errorf("group %d is %q, want %q", id, groupNames[id], want)
		}
	}
}

func TestSecurityProfileFileTypesStaticSamples(t *testing.T) {
	// Spot checks of the catalog that the table is taken from: the first and the last id, a name with a dot, and entries of every group,
	// among them the entries that are last in the catalog
	samples := []securityProfileFileTypeStatic{
		{16, "avi", 5, "Videos"},
		{17, "moo", 1, "Executables"},
		{29, "wma", 3, "Audio"},
		{36, "zip", 2, "Compressed files"},
		{45, "exe", 1, "Executables"},
		{57, "xlsx", 6, "Documents"},
		{65, "jpg", 4, "Images"},
		{76, "tar.gz", 2, "Compressed files"},
		{79, "iso", 7, "Disc and media files"},
		{82, "csv", 8, "Data and database"},
		{103, "sh", 1, "Executables"},
		{111, "icns", 9, "System related files"},
		{118, "mp4", 5, "Videos"},
		{123, "ps1", 9, "System related files"},
		{124, "xlsm", 6, "Documents"},
		{127, "potm", 6, "Documents"},
	}
	for _, want := range samples {
		got := slices.IndexFunc(securityProfileFileTypesStatic, func(ft securityProfileFileTypeStatic) bool { return ft.Id == want.Id })
		if got < 0 {
			t.Errorf("id %d (%s) is missing", want.Id, want.Name)
			continue
		}
		if securityProfileFileTypesStatic[got] != want {
			t.Errorf("id %d is %+v, want %+v", want.Id, securityProfileFileTypesStatic[got], want)
		}
	}
}

// TestSecurityProfileFileTypesStaticDigest pins every entry of the table: the invariants of TestSecurityProfileFileTypesStaticCatalog still hold if two names are swapped or an entry
// moves to another File Type Group. The digest is of the lines "id name group_id group_name", sorted by id, of the catalog that the table is taken from.
// If a File Type is changed on purpose, update the digest with the new table.
func TestSecurityProfileFileTypesStaticDigest(t *testing.T) {
	var sb strings.Builder
	for _, ft := range securityProfileFileTypesStatic {
		fmt.Fprintf(&sb, "%d %s %d %s\n", ft.Id, ft.Name, ft.GroupId, ft.GroupName)
	}
	sum := sha256.Sum256([]byte(sb.String()))
	const want = "0d1208e0bbc6f2e4a2b300667fd6b6bd7eb606a71f3a7d3197535520b9761405"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("the digest of securityProfileFileTypesStatic is %s, want %s: the table changed", got, want)
	}
}

func TestSecurityProfileFileTypesStaticBody(t *testing.T) {
	body := gjson.ParseBytes(securityProfileFileTypesStaticBody())
	if !body.IsArray() || len(body.Array()) != len(securityProfileFileTypesStatic) {
		t.Fatalf("body is not a list of %d File Types: %s", len(securityProfileFileTypesStatic), body.Raw)
	}
	zip := body.Get(`#(name=="zip")`)
	if zip.Get("id").Int() != 36 || zip.Get("groupId").Int() != 2 || zip.Get("groupName").String() != "Compressed files" {
		t.Errorf("zip is %s", zip.Raw)
	}
}

func TestSecurityProfileFileTypesFromBody(t *testing.T) {
	ctx := context.Background()
	body := gjson.ParseBytes(securityProfileFileTypesStaticBody())

	// Names are matched without regard to case and are kept as typed, a name that is not a File Type is removed
	data := SecurityProfileFileTypes{Items: map[string]SecurityProfileFileTypesItems{"avi": {}, "ZIP": {}, "tar.gz": {}, "avi2": {}}}
	data.fromBody(ctx, body)
	if len(data.Items) != 3 {
		t.Fatalf("got %d items %v, want avi, ZIP and tar.gz", len(data.Items), data.Items)
	}
	check := func(key string, id, groupId int64, group string) {
		t.Helper()
		item, ok := data.Items[key]
		if !ok {
			t.Errorf("item %q is missing", key)
			return
		}
		if item.Id.ValueInt64() != id || item.GroupId.ValueInt64() != groupId || item.Group.ValueString() != group {
			t.Errorf("item %q is id %v, group_id %v, group %v; want %d, %d, %q", key, item.Id, item.GroupId, item.Group, id, groupId, group)
		}
	}
	check("avi", 16, 5, "Videos")
	check("ZIP", 36, 2, "Compressed files")
	check("tar.gz", 76, 2, "Compressed files")
	if _, ok := data.Items["avi2"]; ok {
		t.Errorf("avi2 is not a File Type, it was not removed")
	}
}

// testSecurityProfileFileTypesRead calls the Read of the data source with the given `items` (nil for none) and returns its diagnostics and the state that it sets
func testSecurityProfileFileTypesRead(t *testing.T, items map[string]SecurityProfileFileTypesItems) (diag.Diagnostics, SecurityProfileFileTypes) {
	t.Helper()
	ctx := context.Background()
	d := &SecurityProfileFileTypesDataSource{}
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}
	// A config is built by setting a state, `items` that is not set is null
	typ := schemaResp.Schema.Type().TerraformType(ctx)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(typ, nil)}
	if diags := state.Set(ctx, &SecurityProfileFileTypes{Items: items}); diags.HasError() {
		t.Fatalf("config: %v", diags)
	}
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: state.Raw}}
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(typ, nil)}}
	d.Read(ctx, req, &resp)
	var got SecurityProfileFileTypes
	if !resp.Diagnostics.HasError() {
		if diags := resp.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("state: %v", diags)
		}
	}
	return resp.Diagnostics, got
}

func TestSecurityProfileFileTypesDataSourceReadAll(t *testing.T) {
	diags, got := testSecurityProfileFileTypesRead(t, nil)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	if len(got.Items) != len(securityProfileFileTypesStatic) {
		t.Fatalf("got %d items, want %d", len(got.Items), len(securityProfileFileTypesStatic))
	}
	for _, ft := range securityProfileFileTypesStatic {
		item, ok := got.Items[ft.Name]
		if !ok {
			t.Errorf("%q is missing", ft.Name)
			continue
		}
		if item.Id.ValueInt64() != ft.Id || item.GroupId.ValueInt64() != ft.GroupId || item.Group.ValueString() != ft.GroupName {
			t.Errorf("%q is %v, want %+v", ft.Name, item, ft)
		}
	}
}

func TestSecurityProfileFileTypesDataSourceReadSome(t *testing.T) {
	diags, got := testSecurityProfileFileTypesRead(t, map[string]SecurityProfileFileTypesItems{"exe": {}, "mp4": {}, "no-such-type": {}})
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
	if len(got.Items) != 2 || got.Items["exe"].Id.ValueInt64() != 45 || got.Items["mp4"].Id.ValueInt64() != 118 {
		t.Errorf("got %v, want exe 45 and mp4 118", got.Items)
	}
	// A name that is not found is a warning, not an error
	if len(diags) != 1 || diags[0].Severity() != diag.SeverityWarning || diags[0].Summary() != "Item not found" {
		t.Errorf("diagnostics: %v, want one warning \"Item not found\"", diags)
	}
}

func TestSecurityProfileFileTypesDataSourceReadEmptyItems(t *testing.T) {
	// `items = {}` is an empty map, not null: it reads all File Types too
	diags, got := testSecurityProfileFileTypesRead(t, map[string]SecurityProfileFileTypesItems{})
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	if len(got.Items) != len(securityProfileFileTypesStatic) {
		t.Errorf("items = {} returned %d items, want %d", len(got.Items), len(securityProfileFileTypesStatic))
	}
}

func TestSecurityProfileFileTypesDataSourceReadSomeMissing(t *testing.T) {
	// Every name that is not found is a warning of its own, in the order of the sorted names (the names come from a map)
	missing := []string{"zz-1", "zz-2", "zz-3", "zz-4", "zz-5", "zz-6"}
	items := map[string]SecurityProfileFileTypesItems{"exe": {}}
	for _, name := range missing {
		items[name] = SecurityProfileFileTypesItems{}
	}
	diags, got := testSecurityProfileFileTypesRead(t, items)
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
	if len(got.Items) != 1 || got.Items["exe"].Id.ValueInt64() != 45 {
		t.Errorf("got %v, want only exe", got.Items)
	}
	if len(diags) != len(missing) {
		t.Fatalf("got %d diagnostics, want %d warnings: %v", len(diags), len(missing), diags)
	}
	for i, d := range diags {
		if d.Severity() != diag.SeverityWarning || !strings.Contains(d.Detail(), `"`+missing[i]+`"`) {
			t.Errorf("diagnostic %d is %v %q, want a warning for %q", i, d.Severity(), d.Detail(), missing[i])
		}
	}
}

func TestSecurityProfileFileTypesDataSourceSchemaAndRegistration(t *testing.T) {
	ctx := context.Background()
	var resp datasource.SchemaResponse
	(&SecurityProfileFileTypesDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &resp)
	if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("schema: %v", diags)
	}
	// `items` is configured to read some File Types and is set to all of them if it is not, everything below it is read only
	items, ok := resp.Schema.Attributes["items"].(schema.MapNestedAttribute)
	if !ok {
		t.Fatalf("items is %T", resp.Schema.Attributes["items"])
	}
	if !items.IsOptional() || !items.IsComputed() || items.IsRequired() {
		t.Errorf("items has to be optional and computed")
	}
	for _, name := range []string{"id", "group_id", "group"} {
		attr, ok := items.NestedObject.Attributes[name]
		if !ok || !attr.IsComputed() || attr.IsOptional() || attr.IsRequired() {
			t.Errorf("items.%s has to exist and be computed only", name)
		}
	}
	var registered bool
	for _, factory := range New("test")().DataSources(ctx) {
		var m datasource.MetadataResponse
		factory().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "secureaccess"}, &m)
		if m.TypeName == "secureaccess_security_profile_file_types" {
			registered = true
		}
	}
	if !registered {
		t.Error("secureaccess_security_profile_file_types is not registered in the provider")
	}
}
