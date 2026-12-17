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
	_ datasource.DataSource              = &ThreatCategoryDataSource{}
	_ datasource.DataSourceWithConfigure = &ThreatCategoryDataSource{}
)

func NewThreatCategoryDataSource() datasource.DataSource {
	return &ThreatCategoryDataSource{}
}

type ThreatCategoryDataSource struct {
	client *secureaccess.Client
}

func (d *ThreatCategoryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_threat_category"
}

func (d *ThreatCategoryDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads a Threat Category, found by its `id` or by its `name`.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Threat Category. The one that comes with the system is named `Default Web Settings`, the Web UI shows it as `System Provided`.").String,
				Optional:            true,
				Computed:            true,
			},
			"malware": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Malware is enabled (Web UI Threat Categories, Malware).").String,
				Computed:            true,
			},
			"command_and_control_callbacks": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Command and Control Callbacks are enabled (Web UI Threat Categories, Command and Control Callbacks).").String,
				Computed:            true,
			},
			"phishing_attacks": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Phishing Attacks are enabled (Web UI Threat Categories, Phishing Attacks).").String,
				Computed:            true,
			},
			"potentially_harmful_domains": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Potentially Harmful Domains are enabled (Web UI Threat Categories, Potentially Harmful Domains).").String,
				Computed:            true,
			},
			"newly_seen_domains": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Newly Seen Domains are enabled (Web UI Threat Categories, Newly Seen Domains).").String,
				Computed:            true,
			},
			"dynamic_dns": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Dynamic DNS is enabled (Web UI Threat Categories, Dynamic DNS).").String,
				Computed:            true,
			},
			"dns_tunneling_vpn": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether DNS Tunneling VPN is enabled (Web UI Threat Categories, DNS Tunneling VPN).").String,
				Computed:            true,
			},
			"cryptomining": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Cryptomining is enabled (Web UI Threat Categories, Cryptomining).").String,
				Computed:            true,
			},
		},
	}
}
func (d *ThreatCategoryDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *ThreatCategoryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *ThreatCategoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ThreatCategory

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
			if config.Name.ValueString() == v.Get("name").String() {
				config.Id = types.StringValue(v.Get("id").String())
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
