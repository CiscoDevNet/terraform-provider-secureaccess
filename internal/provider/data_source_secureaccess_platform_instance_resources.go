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

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &PlatformInstanceResourcesDataSource{}
	_ datasource.DataSourceWithConfigure = &PlatformInstanceResourcesDataSource{}
)

func NewPlatformInstanceResourcesDataSource() datasource.DataSource {
	return &PlatformInstanceResourcesDataSource{}
}

type PlatformInstanceResourcesDataSource struct {
	client *secureaccess.Client
}

func (d *PlatformInstanceResourcesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_platform_instance_resources"
}

func (d *PlatformInstanceResourcesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads container resources (e.g. storage buckets) of a SaaS platform instance.\n If `items` is empty, all resources of the platform instance are returned, otherwise only the listed ones.\n").String,

		Attributes: map[string]schema.Attribute{
			"platform_instance_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the platform instance.").String,
				Required:            true,
			},
			"items": schema.MapNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Map of platform instance resources. The key of the map is the name of the individual resource.").String,
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "ID of the resource.",
							Computed:            true,
						},
						"resource_id": schema.StringAttribute{
							MarkdownDescription: "Platform ID of the resource, e.g. the ARN of an AWS S3 bucket.",
							Computed:            true,
						},
						"resource_type": schema.StringAttribute{
							MarkdownDescription: "Type of the resource.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *PlatformInstanceResourcesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *PlatformInstanceResourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config PlatformInstanceResources

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", "Platform Instance Resources"))

	urlPath := config.getPath()
	// Client handles pagination and returns all items merged into a single list
	res, err := d.client.GetAllWithPaginator(ctx, urlPath, config.getPaginator(), reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}
	if !res.IsArray() {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, expected a list, got: %s", res.Type))
		return
	}

	// Item names requested in config, used to warn about the ones not found
	requestedNames := make([]string, 0, len(config.Items))
	for name := range config.Items {
		requestedNames = append(requestedNames, name)
	}
	sort.Strings(requestedNames)

	// Read all items if user did not provide any specific item names in the config
	if len(config.Items) == 0 {
		config.Items = map[string]PlatformInstanceResourcesItems{}
		res.ForEach(func(_, v gjson.Result) bool {
			if name := v.Get("resourceName").String(); name != "" {
				config.Items[name] = PlatformInstanceResourcesItems{}
			}
			return true
		})
	}

	config.fromBody(ctx, res.Result)
	for _, name := range requestedNames {
		if _, ok := config.Items[name]; !ok {
			resp.Diagnostics.AddWarning("Item not found", fmt.Sprintf("Platform Instance Resources: %q not found, removed from `items`.", name))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", "Platform Instance Resources"))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
