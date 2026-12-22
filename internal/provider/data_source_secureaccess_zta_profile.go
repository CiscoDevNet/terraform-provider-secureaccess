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
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &ZTAProfileDataSource{}
	_ datasource.DataSourceWithConfigure = &ZTAProfileDataSource{}
)

func NewZTAProfileDataSource() datasource.DataSource {
	return &ZTAProfileDataSource{}
}

type ZTAProfileDataSource struct {
	client *secureaccess.Client
}

func (d *ZTAProfileDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zta_profile"
}

func (d *ZTAProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the ZTA Profile.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the ZTA Profile. Must be unique within the organization. Must be alphanumeric or space. The name `Default ZTA Profile` manages the existing default profile, which is updated instead of created, and reset instead of deleted.").String,
				Optional:            true,
				Computed:            true,
			},
			"revision": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Revision of the configuration.").String,
				Computed:            true,
			},
			"priority": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Priority of the ZTA Profile. Profiles should have contiguous priority values starting from 1. The default profile, named `Default ZTA Profile`, always has priority `0`.").String,
				Computed:            true,
			},
			"operating_system_macos": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for macOS clients.").String,
				Computed:            true,
			},
			"operating_system_windows": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for Windows clients.").String,
				Computed:            true,
			},
			"operating_system_linux": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for Linux clients.").String,
				Computed:            true,
			},
			"operating_system_ios": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for iOS clients.").String,
				Computed:            true,
			},
			"operating_system_android": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for generic Android clients.").String,
				Computed:            true,
			},
			"operating_system_android_knox": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for Samsung Knox Android clients.").String,
				Computed:            true,
			},
			"all_users": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for all users of the organization.").String,
				Computed:            true,
			},
			"all_groups": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the ZTA Profile is enabled for all groups of the organization.").String,
				Computed:            true,
			},
			"network_location_ids": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("IDs of the Network Locations associated with the ZTA Profile.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"private_access_dns_steering_destinations": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("DNS steering destinations for secure private access.").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "ID of the DNS steering destination.",
							Computed:            true,
						},
					},
				},
			},
			"private_access_use_trusted_networks": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Trusted Network Detection is enabled for secure private access.").String,
				Computed:            true,
			},
			"private_access_end_user_pause": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether ZTA enforcement pause is enabled for secure private access.").String,
				Computed:            true,
			},
			"private_access_end_user_pause_duration": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Enforcement pause duration in minutes for secure private access. When not set while the pause is enabled, the pause is indefinite.").String,
				Computed:            true,
			},
			"internet_access_steering_mode": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Internet steering mode: `0` - no internet destinations, `1` - all internet destinations, `2` - selected internet destinations.").String,
				Computed:            true,
			},
			"internet_access_use_trusted_networks": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Trusted Network Detection is enabled for secure internet access.").String,
				Computed:            true,
			},
			"internet_access_end_user_pause": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether ZTA enforcement pause is enabled for secure internet access.").String,
				Computed:            true,
			},
			"internet_access_end_user_pause_duration": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Enforcement pause duration in minutes for secure internet access. When not set while the pause is enabled, the pause is indefinite.").String,
				Computed:            true,
			},
		},
	}
}
func (d *ZTAProfileDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *ZTAProfileDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *ZTAProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ZTAProfile

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	// Object found by a query attribute, it is not retrieved again by ID
	var res secureaccess.Res
	if config.Id.IsNull() && !config.Name.IsNull() {
		// Client handles pagination and returns all items merged into a single list
		items, err := d.client.GetAllWithPaginator(ctx, config.getPath(), config.getPaginator(), reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, got error: %s", err))
			return
		}
		if !items.IsArray() {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, expected a list, got: %s", items.Type))
			return
		}
		items.ForEach(func(k, v gjson.Result) bool {
			if config.Name.ValueString() == v.Get("profileName").String() {
				config.Id = types.StringValue(v.Get("profileId").String())
				res.Result = v
				tflog.Debug(ctx, fmt.Sprintf("%s: Found object with name '%v', id: %v", config.Id.ValueString(), config.Name.ValueString(), config.Id.ValueString()))
				return false
			}
			return true
		})

		if config.Id.IsNull() {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to find object with name: %v", config.Name.ValueString()))
			return
		}
	}

	if !res.Exists() {
		urlPath := config.getPath() + "/" + url.QueryEscape(config.Id.ValueString())
		var err error
		res, err = d.client.Get(ctx, urlPath, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
			return
		}
	}

	config.fromBody(ctx, res.Result)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
