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
	_ datasource.DataSource              = &ZTAProfilePrivateAccessSteeringDestinationDataSource{}
	_ datasource.DataSourceWithConfigure = &ZTAProfilePrivateAccessSteeringDestinationDataSource{}
)

func NewZTAProfilePrivateAccessSteeringDestinationDataSource() datasource.DataSource {
	return &ZTAProfilePrivateAccessSteeringDestinationDataSource{}
}

type ZTAProfilePrivateAccessSteeringDestinationDataSource struct {
	client *secureaccess.Client
}

func (d *ZTAProfilePrivateAccessSteeringDestinationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zta_profile_private_access_steering_destination"
}

func (d *ZTAProfilePrivateAccessSteeringDestinationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the ZTA Profile Private Access Steering Destination.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"zta_profile_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the ZTA Profile.").String,
				Required:            true,
			},
			"destination": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Endpoint to steer privately. FQDN, wildcard FQDN, IP address and CIDR are allowed.").String,
				Optional:            true,
				Computed:            true,
			},
			"exclusions": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Exclusions when `destination` is a wildcard FQDN or CIDR. For a wildcard FQDN, `exclusions` must be sub-domains of the `destination`. For a CIDR, `exclusions` must be subnets of the `destination`.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"destination_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of the endpoint, `fqdn` for FQDN and wildcard FQDN, `network` for IP address and CIDR.").String,
				Computed:            true,
			},
		},
	}
}
func (d *ZTAProfilePrivateAccessSteeringDestinationDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("destination"),
		),
	}
}

func (d *ZTAProfilePrivateAccessSteeringDestinationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *ZTAProfilePrivateAccessSteeringDestinationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ZTAProfilePrivateAccessSteeringDestination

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
	if config.Id.IsNull() && !config.Destination.IsNull() {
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
			if config.Destination.ValueString() == v.Get("endpoint").String() {
				config.Id = types.StringValue(v.Get("id").String())
				res.Result = v
				tflog.Debug(ctx, fmt.Sprintf("%s: Found object with destination '%v', id: %v", config.Id.ValueString(), config.Destination.ValueString(), config.Id.ValueString()))
				return false
			}
			return true
		})

		if config.Id.IsNull() {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to find object with destination: %v", config.Destination.ValueString()))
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
