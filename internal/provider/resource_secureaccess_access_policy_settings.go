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
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource = &AccessPolicySettingsResource{}
)

func NewAccessPolicySettingsResource() resource.Resource {
	return &AccessPolicySettingsResource{}
}

type AccessPolicySettingsResource struct {
	client *secureaccess.Client
}

func (r *AccessPolicySettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_policy_settings"
}

func (r *AccessPolicySettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages Access Policy Rule Defaults and Global Settings.\n On destroy, the settings are reset to the defaults.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"zta_user_reauthentication": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether ZTA users reauthenticate at regular intervals.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"zta_user_reauthentication_interval": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Frequency in minutes with which ZTA users verify their identity.").AddIntegerRangeDescription(1, 43200).AddDefaultValueDescription("4320").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 43200),
				},
				Default: int64default.StaticInt64(4320),
			},
			"editing_session_duration": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("How long an editing session lasts before it automatically expires.").AddIntegerRangeDescription(1, 60).AddDefaultValueDescription("30").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 60),
				},
				Default: int64default.StaticInt64(30),
			},
			"editing_session_extension": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Allow admins to extend their editing session once it's close to expiring (minutes per extension).").AddIntegerRangeDescription(0, 15).AddDefaultValueDescription("5").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 15),
				},
				Default: int64default.StaticInt64(5),
			},
			"ips_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default IPS profile.").AddDefaultValueDescription("0").String,
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
			},
			"internet_security_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Security Profile for internet access. Defaults to the ID of the `Default Web Policy` Security Profile.").String,
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"private_security_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Security Profile for private access. Defaults to the ID of the `System Provided - Private Access` Security Profile.").String,
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"tenant_control_profile_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the default Tenant Control profile. Defaults to the ID of the `Global Tenant Controls` Tenant Control.").String,
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"microsoft_365_compatibility": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Microsoft 365 compatibility is enabled.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"decryption_global": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether global decryption is enabled.").AddDefaultValueDescription("true").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"decryption_disable_for_sources": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of sources for which decryption is disabled. Accepted formats include IP addresses and CIDR blocks.").AddDefaultValueDescription("[]").String,
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
			},
			"log_decrypted_internet_destinations": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether decrypted traffic to internet destinations is logged.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"log_decrypted_private_resources": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether decrypted traffic to private resources is logged.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

func (r *AccessPolicySettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create

func (r *AccessPolicySettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AccessPolicySettings

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Create object
	body := plan.toBody(ctx, AccessPolicySettings{})
	res, err := r.client.Put(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST/PUT), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue("access_policy_settings")
	plan.fromBodyUnknowns(ctx, res.Result)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (r *AccessPolicySettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AccessPolicySettings

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	urlPath := state.getPath()
	res, err := r.client.Get(ctx, urlPath, reqMods...)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBody(ctx, res.Result)
	} else {
		state.fromBodyPartial(ctx, res.Result)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end read

// Section below is generated&owned by "gen/generator.go". //template:begin update

func (r *AccessPolicySettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state AccessPolicySettings

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Read state
	diags = req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	body := plan.toBody(ctx, state)
	res, err := r.client.Put(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Names of the default profiles of an organization. Their IDs differ between organizations, so they are looked up by name.
const (
	accessPolicySettingsDefaultInternetSecurityProfile = "Default Web Policy"
	accessPolicySettingsDefaultPrivateSecurityProfile  = "System Provided - Private Access"
	accessPolicySettingsDefaultTenantControl           = "Global Tenant Controls"
)

// accessPolicySettingsDefault is a profile ID attribute that defaults to the ID of a default profile
type accessPolicySettingsDefault struct {
	settingName string
	path        string
	paginator   secureaccess.Paginator
	name        string
	value       func(data *AccessPolicySettings) *types.Int64
}

var accessPolicySettingsDefaults = []accessPolicySettingsDefault{
	{"umbrella.posture.webProfileId", SecurityProfile{}.getPath(), SecurityProfile{}.getPaginator(), accessPolicySettingsDefaultInternetSecurityProfile,
		func(data *AccessPolicySettings) *types.Int64 { return &data.InternetSecurityProfileId }},
	{"umbrella.posture.privateSecurityProfileId", SecurityProfile{}.getPath(), SecurityProfile{}.getPaginator(), accessPolicySettingsDefaultPrivateSecurityProfile,
		func(data *AccessPolicySettings) *types.Int64 { return &data.PrivateSecurityProfileId }},
	{"sse.tenantControlProfileId", TenantControl{}.getPath(), TenantControl{}.getPaginator(), accessPolicySettingsDefaultTenantControl,
		func(data *AccessPolicySettings) *types.Int64 { return &data.TenantControlProfileId }},
}

// lookupDefault returns the ID of the only object named d.name in the list at d.path
func (r *AccessPolicySettingsResource) lookupDefault(ctx context.Context, d accessPolicySettingsDefault, diags *diag.Diagnostics) (int64, bool) {
	res, err := r.client.GetAllWithPaginator(ctx, d.path, d.paginator)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Failed to retrieve the default %q (GET), got error: %s, %s", d.name, err, res.String()))
		return 0, false
	}
	ids := res.Get(fmt.Sprintf("#(name==%q)#.id", d.name)).Array()
	if len(ids) != 1 {
		diags.AddError("Client Error", fmt.Sprintf("Failed to retrieve the default %q: expected one object with this name at %s, found %d", d.name, d.path, len(ids)))
		return 0, false
	}
	return ids[0].Int(), true
}

var _ resource.ResourceWithModifyPlan = &AccessPolicySettingsResource{}

// ModifyPlan plans the IDs of the default profiles for the profile IDs that are not configured, so that removing one from the
// configuration restores the default
func (r *AccessPolicySettingsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.client == nil {
		return
	}
	var config, plan AccessPolicySettings
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	for _, d := range accessPolicySettingsDefaults {
		if !d.value(&config).IsNull() {
			continue
		}
		id, ok := r.lookupDefault(ctx, d, &resp.Diagnostics)
		if !ok {
			return
		}
		*d.value(&plan) = types.Int64Value(id)
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// Delete resets the settings to their defaults: toBodyPutDelete() and the IDs of the default profiles
func (r *AccessPolicySettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AccessPolicySettings

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))

	// Settings cannot be deleted, they are reset to their defaults
	body := state.toBodyPutDelete(ctx)
	for _, d := range accessPolicySettingsDefaults {
		id, ok := r.lookupDefault(ctx, d, &resp.Diagnostics)
		if !ok {
			return
		}
		body, _ = sjson.Set(body, "-1", map[string]any{"settingName": d.settingName, "settingValue": id})
	}
	res, err := r.client.Put(ctx, state.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to reset object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// Section below is generated&owned by "gen/generator.go". //template:begin import
// End of section. //template:end import
