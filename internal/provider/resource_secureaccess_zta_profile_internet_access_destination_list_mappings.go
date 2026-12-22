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
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &ZTAProfileInternetAccessDestinationListMappingsResource{}
	_ resource.ResourceWithImportState = &ZTAProfileInternetAccessDestinationListMappingsResource{}
)

func NewZTAProfileInternetAccessDestinationListMappingsResource() resource.Resource {
	return &ZTAProfileInternetAccessDestinationListMappingsResource{}
}

type ZTAProfileInternetAccessDestinationListMappingsResource struct {
	client *secureaccess.Client
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zta_profile_internet_access_destination_list_mappings"
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a ZTA Profile Internet Access Destination List Mappings.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"zta_profile_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the ZTA Profile. Mappings are relevant only when `internet_access_steering_mode` of the profile is `2` (by list).").String,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"revision": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Revision of the configuration.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"destination_lists": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of destination lists mapped to the ZTA Profile for internet access.").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the destination list.").String,
							Required:            true,
						},
						"exclusions": schema.SetAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Exclusions from all destinations of the destination list. FQDN, wildcard FQDN, IPv4 address and CIDR are allowed. An FQDN must be a sub-domain, and a CIDR a subnet, of one of the destinations of the destination list.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ZTAProfileInternetAccessDestinationListMappings

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	ztaProfileMu.RLock()
	defer ztaProfileMu.RUnlock()
	defer ztaProfileLocks.Lock(plan.ZtaProfileId.ValueString())()

	plan.Id = plan.ZtaProfileId

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	res, err := r.setMappings(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object, got error: %s", err))
		return
	}
	plan.fromBodyUnknowns(ctx, res)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ZTAProfileInternetAccessDestinationListMappings

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	res, err := ztaProfileGetMappings(ctx, r.client, state.getPath(), state.getPaginator())
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s", err))
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBody(ctx, res)
	} else {
		state.fromBodyPartial(ctx, res)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ZTAProfileInternetAccessDestinationListMappings

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	ztaProfileMu.RLock()
	defer ztaProfileMu.RUnlock()
	defer ztaProfileLocks.Lock(plan.ZtaProfileId.ValueString())()
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	if _, err := r.setMappings(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object, got error: %s", err))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ZTAProfileInternetAccessDestinationListMappings

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	ztaProfileMu.RLock()
	defer ztaProfileMu.RUnlock()
	defer ztaProfileLocks.Lock(state.ZtaProfileId.ValueString())()
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))

	// The revision in state can be outdated, so the current mappings are read with their revision right before the change
	current, err := ztaProfileGetMappings(ctx, r.client, state.getPath(), state.getPaginator())
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s", err))
		return
	}

	// Remove only the mappings managed by this resource, the others are kept with their current exclusions
	managed := state.destinationLists(ctx)
	currentMappings := make(map[string][]string)
	desiredMappings := make(map[string][]string)
	for _, item := range current.Get("items").Array() {
		var exclusions []string
		for _, exclusion := range item.Get("exclusions").Array() {
			exclusions = append(exclusions, exclusion.String())
		}
		id := item.Get("id").String()
		currentMappings[id] = exclusions
		if _, ok := managed[id]; !ok {
			desiredMappings[id] = exclusions
		}
	}
	body := state.toBodyPatch(currentMappings, desiredMappings, current.Get("rev").Int())
	if body != "" {
		res, err := ztaProfilePatchOperations(ctx, r.client, state.getPath(), body)
		if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (PATCH), got error: %s, %s", err, res.String()))
			return
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

func (r *ZTAProfileInternetAccessDestinationListMappingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zta_profile_id"), req.ID)...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// setMappings changes the current mappings into the ones in data. The API rejects adding an already mapped
// and removing a not mapped destination list, so the operations are built from the current mappings, read with their
// revision right before the change. Exclusions of mapped destination lists are replaced when they differ. Returns the resulting mappings.
func (r *ZTAProfileInternetAccessDestinationListMappingsResource) setMappings(ctx context.Context, data ZTAProfileInternetAccessDestinationListMappings) (gjson.Result, error) {
	current, err := ztaProfileGetMappings(ctx, r.client, data.getPath(), data.getPaginator())
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to retrieve current mappings (GET): %w", err)
	}
	currentMappings := make(map[string][]string)
	for _, item := range current.Get("items").Array() {
		var exclusions []string
		for _, exclusion := range item.Get("exclusions").Array() {
			exclusions = append(exclusions, exclusion.String())
		}
		currentMappings[item.Get("id").String()] = exclusions
	}

	body := data.toBodyPatch(currentMappings, data.destinationLists(ctx), current.Get("rev").Int())
	if body == "" {
		return current, nil
	}
	res, err := ztaProfilePatchOperations(ctx, r.client, data.getPath(), body)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to change mappings (PATCH): %w, %s", err, res.String())
	}
	return res.Result, nil
}
