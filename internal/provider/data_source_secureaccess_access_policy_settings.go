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

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &AccessPolicySettingsDataSource{}
	_ datasource.DataSourceWithConfigure = &AccessPolicySettingsDataSource{}
)

func NewAccessPolicySettingsDataSource() datasource.DataSource {
	return &AccessPolicySettingsDataSource{}
}

type AccessPolicySettingsDataSource struct {
	client *secureaccess.Client
}

func (d *AccessPolicySettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_policy_settings"
}

func (d *AccessPolicySettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the Access Policy Settings.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"zta_user_reauthentication": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether ZTA users reauthenticate at regular intervals.").String,
				Computed:            true,
			},
			"zta_user_reauthentication_interval": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Frequency in minutes with which ZTA users verify their identity.").String,
				Computed:            true,
			},
			"editing_session_duration": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("How long an editing session lasts before it automatically expires.").String,
				Computed:            true,
			},
			"editing_session_extension": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Allow admins to extend their editing session once it's close to expiring (minutes per extension).").String,
				Computed:            true,
			},
			"ips_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default IPS profile.").String,
				Computed:            true,
			},
			"internet_security_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Security Profile for internet access. Defaults to the ID of the `Default Web Policy` Security Profile.").String,
				Computed:            true,
			},
			"private_security_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Security Profile for private access. Defaults to the ID of the `System Provided - Private Access` Security Profile.").String,
				Computed:            true,
			},
			"tenant_control_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Tenant Control profile. Defaults to the ID of the `Global Tenant Controls` Tenant Control.").String,
				Computed:            true,
			},
			"microsoft_365_compatibility": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Microsoft 365 compatibility is enabled.").String,
				Computed:            true,
			},
			"decryption_global": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether global decryption is enabled.").String,
				Computed:            true,
			},
			"decryption_disable_for_sources": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of sources for which decryption is disabled. Accepted formats include IP addresses and CIDR blocks.").String,
				ElementType:         types.StringType,
				Computed:            true,
			},
			"log_decrypted_internet_destinations": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether decrypted traffic to internet destinations is logged.").String,
				Computed:            true,
			},
			"log_decrypted_private_resources": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether decrypted traffic to private resources is logged.").String,
				Computed:            true,
			},
		},
	}
}

func (d *AccessPolicySettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *AccessPolicySettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AccessPolicySettings

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	urlPath := config.getPath()
	res, err := d.client.Get(ctx, urlPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	config.fromBody(ctx, res.Result)
	config.Id = types.StringValue("access_policy_settings")

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
