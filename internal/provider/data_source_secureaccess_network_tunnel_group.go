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
	_ datasource.DataSource              = &NetworkTunnelGroupDataSource{}
	_ datasource.DataSourceWithConfigure = &NetworkTunnelGroupDataSource{}
)

func NewNetworkTunnelGroupDataSource() datasource.DataSource {
	return &NetworkTunnelGroupDataSource{}
}

type NetworkTunnelGroupDataSource struct {
	client *secureaccess.Client
}

func (d *NetworkTunnelGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_tunnel_group"
}

func (d *NetworkTunnelGroupDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the Network Tunnel Group.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Network Tunnel Group. It cannot exceed 50 characters, and can only contain alphanumeric characters, spaces, and hyphens.").String,
				Optional:            true,
				Computed:            true,
			},
			"device_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of device that establishes the Network Tunnel Group.").String,
				Computed:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the region that the system uses to obtain the primary and secondary data centers for the Hubs.").String,
				Computed:            true,
			},
			"backup_region": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the backup region.").String,
				Computed:            true,
			},
			"tunnel_id_format_email": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Prefix for the authentication ID in email format (<tunnel_id_format_email>@<org><hub>.sse.cisco.com). The string should not have any special characters besides the period(.), underscore(_), and dash(-) characters.").String,
				Computed:            true,
			},
			"tunnel_id_format_ip_addresses": schema.ListAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of IP addresses for the authentication ID in IP address format. Include exactly two IP addresses for primary region and two for backup region (if used).").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"preshared_key": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Passphrase for the Network Tunnel Group. It must include at least one upper case letter, one lower case letter, one number, and cannot include any special characters.").String,
				Computed:            true,
				Sensitive:           true,
			},
			"routing_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of routing for the Network Tunnel Group.").String,
				Computed:            true,
			},
			"static_network_cidrs": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of network CIDRs for the static routing.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"bgp_as_number": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP Autonomous System (AS) number for the Network Tunnel Group.").String,
				Computed:            true,
			},
			"bgp_multihop_count": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP hop count for the Network Tunnel Group.").String,
				Computed:            true,
			},
			"bgp_multihop_ip_ranges": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Public and private address ranges used internally by your organization for BGP multihop configuration.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"bgp_peering_types": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP peering types for the Network Tunnel Group.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"bgp_override_summarization": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether BGP summarization is overridden.").String,
				Computed:            true,
			},
			"ipv6_routing": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether IPv6 is enabled for the Network Tunnel Group in addition to IPv4.").String,
				Computed:            true,
			},
			"nat_source_csa_to_site_cidr": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Translate All source IP addresses to provided range for CSA to Site communication.").String,
				Computed:            true,
			},
			"nat_destination_mappings": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("NAT destination mappings.").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the routing rule.",
							Computed:            true,
						},
						"direction": schema.StringAttribute{
							MarkdownDescription: "Direction of the routing rule.",
							Computed:            true,
						},
						"original_cidr": schema.StringAttribute{
							MarkdownDescription: "Original CIDR.",
							Computed:            true,
						},
						"translated_cidr": schema.StringAttribute{
							MarkdownDescription: "Translated CIDR.",
							Computed:            true,
						},
					},
				},
			},
			"hubs": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Remote connection endpoints of the Network Tunnel Group.").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "ID of the hub.",
							Computed:            true,
						},
						"is_primary": schema.BoolAttribute{
							MarkdownDescription: "Specifies whether the hub is the primary hub.",
							Computed:            true,
						},
						"tunnel_id": schema.StringAttribute{
							MarkdownDescription: "ID of the tunnel.",
							Computed:            true,
						},
						"datacenter_name": schema.StringAttribute{
							MarkdownDescription: "Name of the datacenter.",
							Computed:            true,
						},
						"datacenter_ip": schema.StringAttribute{
							MarkdownDescription: "IP address of the datacenter.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}
func (d *NetworkTunnelGroupDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *NetworkTunnelGroupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *NetworkTunnelGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config NetworkTunnelGroup

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	// Object found by a query attribute is retrieved again by ID, as the list does not include all attributes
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

	urlPath := config.getPath() + "/" + url.QueryEscape(config.Id.ValueString())
	var err error
	res, err = d.client.Get(ctx, urlPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	config.fromBody(ctx, res.Result)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
