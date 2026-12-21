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
	"sort"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &PlatformInstancesDataSource{}
	_ datasource.DataSourceWithConfigure = &PlatformInstancesDataSource{}
)

func NewPlatformInstancesDataSource() datasource.DataSource {
	return &PlatformInstancesDataSource{}
}

type PlatformInstancesDataSource struct {
	client *secureaccess.Client
}

func (d *PlatformInstancesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_platform_instances"
}

func (d *PlatformInstancesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads SaaS platform instances (cloud application instances), e.g. to be used by DLP SaaS API Rules.\n If `items` is empty, all platform instances are returned, otherwise only the listed ones.\n").String,

		Attributes: map[string]schema.Attribute{
			"items": schema.MapNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Map of platform instances. The key of the map is `<platform>:<name>` of the individual platform instance.").String,
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "ID of the platform instance.",
							Computed:            true,
						},
						"platform": schema.StringAttribute{
							MarkdownDescription: "Platform of the platform instance.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the platform instance.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *PlatformInstancesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (d *PlatformInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config PlatformInstances

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", "Platform Instances"))

	urlPath := config.getPath()
	// Endpoint is not paginated, a single request returns all items
	res, err := d.client.Get(ctx, urlPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}
	if !res.IsArray() {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, expected a list, got: %s", res.Type))
		return
	}

	// Instance names are unique only within a platform, so each instance gets the key `<platform>:<name>` as `platformKey`.
	// Duplicate keys (case-insensitive) are skipped, first instance is kept.
	instances := "[]"
	seen := map[string]bool{}
	res.ForEach(func(_, v gjson.Result) bool {
		platform, name := v.Get("platform").String(), v.Get("name").String()
		if platform == "" || name == "" {
			return true
		}
		key := platform + ":" + name
		if seen[strings.ToLower(key)] {
			resp.Diagnostics.AddWarning("Duplicate item", fmt.Sprintf("%s: %q found more than once, keeping the first one.", "Platform Instances", key))
			return true
		}
		seen[strings.ToLower(key)] = true
		item, _ := sjson.Set(v.Raw, "platformKey", key)
		instances, _ = sjson.SetRaw(instances, "-1", item)
		return true
	})
	keyedData := gjson.Parse(instances)

	// Item names requested in config, used to warn about the ones not found
	requestedNames := make([]string, 0, len(config.Items))
	for name := range config.Items {
		requestedNames = append(requestedNames, name)
	}
	sort.Strings(requestedNames)

	// Read all items if user did not provide any specific item names in the config
	if len(config.Items) == 0 {
		config.Items = map[string]PlatformInstancesItems{}
		keyedData.ForEach(func(_, v gjson.Result) bool {
			if name := v.Get("platformKey").String(); name != "" {
				config.Items[name] = PlatformInstancesItems{}
			}
			return true
		})
	}

	config.fromBody(ctx, keyedData)
	for _, name := range requestedNames {
		if _, ok := config.Items[name]; !ok {
			resp.Diagnostics.AddWarning("Item not found", fmt.Sprintf("%s: %q not found, removed from `items`.", "Platform Instances", name))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", "Platform Instances"))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}
