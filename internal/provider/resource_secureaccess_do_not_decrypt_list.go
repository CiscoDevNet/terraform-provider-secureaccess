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
	"regexp"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &DoNotDecryptListResource{}
	_ resource.ResourceWithImportState = &DoNotDecryptListResource{}
)

func NewDoNotDecryptListResource() resource.Resource {
	return &DoNotDecryptListResource{}
}

type DoNotDecryptListResource struct {
	client *secureaccess.Client
}

func (r *DoNotDecryptListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_do_not_decrypt_list"
}

func (r *DoNotDecryptListResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a Do Not Decrypt List. **Applications and content categories can only be added to an existing list, never removed: the update request of the API rejects it.** A configuration that removes one of them shows a warning in the plan and is rejected on apply. The destinations are read from the destination list behind it, the applications from the exception application list behind it. Only the destinations, applications and content categories of the configuration are managed: one that is removed outside of Terraform is detected, one that is added outside of it is not. `terraform import` reads all applications and content categories of the list, so the configuration of an imported list has to contain all of them, as they cannot be removed.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Do Not Decrypt List.").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(0, 1024),
				},
			},
			"destinations": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Destinations that are excluded from decryption, domain names (in lowercase), IPv4 addresses or CIDR blocks. URLs are not supported. Large lists are split into multiple requests automatically.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Unique identifier for the destination.").String,
							Computed:            true,
						},
						"destination": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("The destination value, a domain name in lowercase, an IPv4 address or an IPv4 CIDR block. URLs, whitespace and a trailing dot are not allowed. A block of one address (`/32`) is written as the plain address, which is how the API stores it.").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^\s\v\p{Z}\x{85}]+$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`^\P{Lu}+$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^/]+$|^[0-9.]+/[0-9]{1,2}$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`[^.]$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`[^0-9./]|^(?:(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])\.){3}(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:/(?:3[01]|[12]?[0-9]))?$`), ""),
							},
						},
						"description": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Description of the destination. The API calls it a comment.").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 255),
							},
						},
					},
				},
			},
			"applications": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Applications that are excluded from decryption. They can be added to an existing list, but not removed.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the application, the `id` of an item of the `secureaccess_applications` data source whose `type` is `AVC`, converted with `tonumber()`, for example `tonumber(data.secureaccess_applications.example.items[\"Slack\"].id)` for the application that is called Slack. The ids of the other types are not unique.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the application.").String,
							Computed:            true,
						},
					},
				},
			},
			"content_categories": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Content categories that are excluded from decryption. They can be added to an existing list, but not removed.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the content category, for example 72 for Academic Fraud. It is the `legacyid` of the `secureaccess_content_categories` data source, not its `id`.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the content category.").String,
							Computed:            true,
						},
					},
				},
			},
			"is_default": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether this is the default Do Not Decrypt List.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"total_domains": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of domains in the Do Not Decrypt List.").String,
				Computed:            true,
			},
			"total_ips": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of IP addresses in the Do Not Decrypt List.").String,
				Computed:            true,
			},
			"total_applications": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of applications in the Do Not Decrypt List.").String,
				Computed:            true,
			},
		},
	}
}

func (r *DoNotDecryptListResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (r *DoNotDecryptListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DoNotDecryptList

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Create object, the API accepts at most 500 destinations here, the rest is added with updates afterwards
	body, steps := plan.toCreateRequest(ctx)
	res, err := r.client.Post(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	if res.Get("id").String() == "" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), the response has no id: %s", res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())

	for i, step := range steps {
		res, err = r.client.Put(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), step.body, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to add remaining destinations (PUT %d), got error: %s, %s", i+1, err, res.String()))
			// Persist the id so the object is tracked (and tainted) rather than orphaned
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), plan.Name)...)
			return
		}
	}
	current, err := r.readBack(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), reqMods...)
	resp.Diagnostics.Append(plan.fromReadBack(ctx, current, err, res.Result)...)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// Read reads the object, the destinations of the destination list behind it and the applications of the exception application
// list behind it, which the API does not return with the object, the same way as the destination list does: they are put into
// the body as `destinations` and `applications` before the generated fromBody() and fromBodyPartial() read it. This function
// is not generated (it has no template markers).
func (r *DoNotDecryptListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DoNotDecryptList

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	urlPath := state.getPath() + "/" + url.QueryEscape(state.Id.ValueString())
	res, err := r.client.Get(ctx, urlPath, reqMods...)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	body, err := doNotDecryptListWithLists(ctx, r.client, res.Result, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBodyImport(ctx, body)
	} else {
		state.fromBodyPartial(ctx, body)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *DoNotDecryptListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DoNotDecryptList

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

	// The API cannot remove applications and content categories. Refuse before anything is sent, so that nothing of the
	// update is applied. ModifyPlan() has already warned, but values that were unknown during the plan are only checked
	// here. Destinations (domain names, IP addresses and CIDR blocks) are removed with the update request.
	removals := doNotDecryptListRemovalDiagnostics(
		doNotDecryptListApplicationsRemoved(state.Applications, plan.Applications),
		doNotDecryptListCategoriesRemoved(state.ContentCategories, plan.ContentCategories),
		false)
	if resp.Diagnostics.Append(removals...); removals.HasError() {
		return
	}

	// The API takes lists of items to add and to remove instead of the full lists, which can require multiple requests.
	// If one of them fails after others were accepted, the state is set to what the API holds by then. The next refresh
	// corrects the destinations, the applications and the names of the categories.
	steps := plan.toUpdateSteps(ctx, state)
	interim := state
	objectPath := plan.getPath() + "/" + url.QueryEscape(plan.Id.ValueString())
	var res secureaccess.Res
	for i, step := range steps {
		var err error
		res, err = r.client.Put(ctx, objectPath, step.body, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (request %d of %d), got error: %s, %s", i+1, len(steps), err, res.String()))
			if i > 0 {
				resp.Diagnostics.Append(resp.State.Set(ctx, &interim)...)
			}
			return
		}
		interim.applyStep(ctx, plan.Name, step)
		interim.fromBodyUnknowns(ctx, res.Result)
	}
	current, err := r.readBack(ctx, objectPath, reqMods...)
	resp.Diagnostics.Append(plan.fromReadBack(ctx, current, err, res.Result)...)

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *DoNotDecryptListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DoNotDecryptList

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))
	res, err := r.client.Delete(ctx, state.getPath()+"/"+url.QueryEscape(state.Id.ValueString()), reqMods...)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *DoNotDecryptListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Parse import ID
	var inputPattern = regexp.MustCompile(`^(?P<id>[^\s,]+?)$`)
	match := inputPattern.FindStringSubmatch(req.ID)
	if match == nil {
		errMsg := "Failed to parse import parameters.\nPlease provide import string in the following format: <id>\n" + fmt.Sprintf("Got: %q", req.ID)
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), match[inputPattern.SubexpIndex("id")])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import

var (
	_ resource.ResourceWithValidateConfig = &DoNotDecryptListResource{}
	_ resource.ResourceWithModifyPlan     = &DoNotDecryptListResource{}
)

// readBack reads the object, the destinations of the destination list behind it and the applications of the exception
// application list behind it again, like Read() does, to fill the values that are unknown after Create() and Update(): the
// `id` of every destination and the `name` of every application, which neither the POST nor the PUT answer has, and the totals.
// It returns the object with the destinations and the applications as JSON.
func (r *DoNotDecryptListResource) readBack(ctx context.Context, objectPath string, reqMods ...func(*secureaccess.Req)) (string, error) {
	object, err := r.client.Get(ctx, objectPath, reqMods...)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve object (GET): %w, %s", err, object.String())
	}
	body, err := doNotDecryptListWithLists(ctx, r.client, object.Result, reqMods...)
	if err != nil {
		return "", err
	}
	return body.Raw, nil
}

// ValidateConfig rejects a destination that is listed more than once. A set only removes elements that are identical, so
// the same destination with two different comments would pass, and destinations are removed by their value without the
// comment: the two entries could not be managed independently. The values of the destinations are checked by the
// `string_patterns` of the YAML definition.
func (r *DoNotDecryptListResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var destinations types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("destinations"), &destinations)...)
	if resp.Diagnostics.HasError() || destinations.IsNull() || destinations.IsUnknown() {
		return
	}
	var values []string
	for _, element := range destinations.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		destination, ok := object.Attributes()["destination"].(types.String)
		if !ok || destination.IsNull() || destination.IsUnknown() {
			continue
		}
		values = append(values, destination.ValueString())
	}
	if duplicate, found := doNotDecryptListFirstDuplicate(values); found {
		resp.Diagnostics.AddAttributeError(path.Root("destinations"), "Duplicate destination",
			fmt.Sprintf("The destination %q is listed more than once. A destination can only be listed once, with a single description.", duplicate))
	}
}

// ModifyPlan warns about a plan that removes applications or content categories from an existing list: the API cannot do
// that, so applying the plan as an update fails (see Update()). It is only a warning, Update() refuses the
// change with an error. Nothing is checked on create and on destroy, and a
// set that is not completely known yet (it, one of its elements, or the id of one of its applications or content
// categories is unknown) is checked by Update().
func (r *DoNotDecryptListResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var applicationsState, applicationsPlan, categoriesState, categoriesPlan types.Set
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("applications"), &applicationsState)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("applications"), &applicationsPlan)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("content_categories"), &categoriesState)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("content_categories"), &categoriesPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var applications, categories []int64
	if doNotDecryptListIdSetKnown(applicationsPlan) {
		applications = helpers.DifferenceInt64(doNotDecryptListIdsOfSet(applicationsState), doNotDecryptListIdsOfSet(applicationsPlan))
	}
	if doNotDecryptListIdSetKnown(categoriesPlan) {
		categories = helpers.DifferenceInt64(doNotDecryptListIdsOfSet(categoriesState), doNotDecryptListIdsOfSet(categoriesPlan))
	}
	resp.Diagnostics.Append(doNotDecryptListRemovalDiagnostics(applications, categories, true)...)
}
