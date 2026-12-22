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
	_ datasource.DataSource              = &PrivateResourceDataSource{}
	_ datasource.DataSourceWithConfigure = &PrivateResourceDataSource{}
)

func NewPrivateResourceDataSource() datasource.DataSource {
	return &PrivateResourceDataSource{}
}

type PrivateResourceDataSource struct {
	client *secureaccess.Client
}

func (d *PrivateResourceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_resource"
}

func (d *PrivateResourceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the Private Resource.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Private Resource.").String,
				Optional:            true,
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description of the Private Resource.").String,
				Computed:            true,
			},
			"certificate_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the certificate you use to decrypt traffic to the Private Resource.").String,
				Computed:            true,
			},
			"dns_server_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the DNS server you use to resolve IP addresses.").String,
				Computed:            true,
			},
			"endpoint_connection_methods": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Connection properties that describe how end users can access private resources in the organization.").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							MarkdownDescription: "Type of access for the private resource. Each type can be listed once only.",
							Computed:            true,
						},
						"client_reachable_addresses": schema.SetAttribute{
							MarkdownDescription: "IP address, CIDRs, FQDN, or wildcard FQDN destinations.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"browser_external_fqdn_prefix": schema.StringAttribute{
							MarkdownDescription: "External fully qualified domain name (FQDN) prefix.",
							Computed:            true,
						},
						"browser_external_fqdn": schema.StringAttribute{
							MarkdownDescription: "External fully qualified domain name (FQDN).",
							Computed:            true,
						},
						"browser_protocol": schema.StringAttribute{
							MarkdownDescription: "Protocol that is used for the communication between the proxy and the Private Resource.",
							Computed:            true,
						},
						"browser_sni": schema.StringAttribute{
							MarkdownDescription: "Server Name Indication (SNI) domain name.",
							Computed:            true,
						},
						"browser_ssl_verification": schema.BoolAttribute{
							MarkdownDescription: "Specifies whether upstream SSL verification is enabled for the URL hosted internally by the customer.",
							Computed:            true,
						},
					},
				},
			},
			"addresses": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Resource addresses for the Private Resources.").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"addresses": schema.SetAttribute{
							MarkdownDescription: "IPv4 addresses, CIDRs, FQDNs, or wildcard FQDN destinations.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"protocols_and_ports": schema.ListNestedAttribute{
							MarkdownDescription: "Protocols and ports for the IP address destinations. The protocols must be unique.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"protocol": schema.StringAttribute{
										MarkdownDescription: "Protocol for the IP address destination.",
										Computed:            true,
									},
									"ports": schema.StringAttribute{
										MarkdownDescription: "Port number or list of comma-separated port numbers that you can use to connect to the Private Resource.",
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
func (d *PrivateResourceDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *PrivateResourceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *PrivateResourceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config PrivateResource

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
				config.Id = types.StringValue(v.Get("resourceId").String())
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
