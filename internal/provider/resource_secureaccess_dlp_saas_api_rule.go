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
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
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
	_ resource.Resource                = &DLPSaaSAPIRuleResource{}
	_ resource.ResourceWithImportState = &DLPSaaSAPIRuleResource{}
)

func NewDLPSaaSAPIRuleResource() resource.Resource {
	return &DLPSaaSAPIRuleResource{}
}

type DLPSaaSAPIRuleResource struct {
	client *secureaccess.Client
}

func (r *DLPSaaSAPIRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dlp_saas_api_rule"
}

func (r *DLPSaaSAPIRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a DLP SaaS API Rule.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the DLP SaaS API Rule.").String,
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description of the DLP SaaS API Rule.").String,
				Optional:            true,
			},
			"severity": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Severity of the DLP SaaS API Rule.").AddStringEnumDescription("CRITICAL", "ALERT", "WARNING", "INFO").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("CRITICAL", "ALERT", "WARNING", "INFO"),
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the DLP SaaS API Rule is enabled.").String,
				Required:            true,
			},
			"data_classification_scannable_contexts": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Places to search for the data classifications.").AddStringEnumDescription("CONTENT", "FILENAME").String,
				ElementType:         types.StringType,
				Required:            true,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(
						stringvalidator.OneOf("CONTENT", "FILENAME"),
					),
				},
			},
			"data_classifications": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Classifications to scan using OR boolean logic.").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the classification.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the classification.").String,
							Optional:            true,
						},
					},
				},
			},
			"platform": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Platform of the platform instance, see `platform` of the items of the `secureaccess_platform_instances` data source. `spark` is Webex and `gcs` is Google Cloud Storage.").AddStringEnumDescription("office365", "google", "dropbox", "box", "microsoft_teams", "spark", "slack", "servicenow", "salesforce", "salesforce_commerce", "confluence", "jira", "github", "aws_s3", "azure_storage", "gcs").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("office365", "google", "dropbox", "box", "microsoft_teams", "spark", "slack", "servicenow", "salesforce", "salesforce_commerce", "confluence", "jira", "github", "aws_s3", "azure_storage", "gcs"),
				},
			},
			"platform_instance_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the platform instance, see `id` of the items of the `secureaccess_platform_instances` data source.").String,
				Required:            true,
			},
			"platform_instance_application_labels": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Application labels of the platform instance. Allowed labels depend on `platform`: `office365`: `onedrive`, `sharepoint`, `outlook`; `google`: `drive`; any other platform: the platform name itself (e.g. `spark` for `spark`).").AddStringEnumDescription("onedrive", "sharepoint", "outlook", "drive", "dropbox", "box", "microsoft_teams", "spark", "slack", "servicenow", "salesforce", "salesforce_commerce", "confluence", "jira", "github", "aws_s3", "azure_storage", "gcs").String,
				ElementType:         types.StringType,
				Required:            true,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(
						stringvalidator.OneOf("onedrive", "sharepoint", "outlook", "drive", "dropbox", "box", "microsoft_teams", "spark", "slack", "servicenow", "salesforce", "salesforce_commerce", "confluence", "jira", "github", "aws_s3", "azure_storage", "gcs"),
					),
				},
			},
			"file_labels": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Up to 10 labels that the DLP SaaS API Rule will search for when inspecting document properties. Applicable only when `unclassified_files_scan` is not set to `true`.").String,
				ElementType:         types.StringType,
				Optional:            true,
				Validators: []validator.Set{
					setvalidator.SizeAtMost(10),
				},
			},
			"file_size_configuration_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configuration type for file size control. With `RANGE`, all `file_size_*` attributes are required. With `ALL`, none of them can be set.").AddStringEnumDescription("ALL", "RANGE").AddDefaultValueDescription("ALL").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("ALL", "RANGE"),
				},
				Default: stringdefault.StaticString("ALL"),
			},
			"file_size_from": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Minimum file size for file control. Required with `file_size_configuration_type` `RANGE`.").String,
				Optional:            true,
			},
			"file_size_from_unit": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Unit of the minimum file size for file control. Required with `file_size_configuration_type` `RANGE`.").AddStringEnumDescription("KB", "MB").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("KB", "MB"),
				},
			},
			"file_size_to": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Maximum file size for file control. Required with `file_size_configuration_type` `RANGE`.").String,
				Optional:            true,
			},
			"file_size_to_unit": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Unit of the maximum file size for file control. Required with `file_size_configuration_type` `RANGE`.").AddStringEnumDescription("KB", "MB").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("KB", "MB"),
				},
			},
			"file_types_included": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("File types included for file control.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the file type.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the file type.").String,
							Optional:            true,
						},
					},
				},
			},
			"file_type_groups_included": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("File type groups included for file control.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the file type group.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the file type group.").String,
							Optional:            true,
						},
					},
				},
			},
			"file_types_excluded": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("File types excluded from file control.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the file type.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the file type.").String,
							Optional:            true,
						},
					},
				},
			},
			"file_type_groups_excluded": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("File type groups excluded from file control.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the file type group.").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the file type group.").String,
							Optional:            true,
						},
					},
				},
			},
			"unclassified_files_scan": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether files with no labels are scanned and logged. Applicable only when `file_labels` is unset.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"identities_included": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Identities included for scanning.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type_id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Type ID of the identity, `3` for AD Groups or `7` for AD Users.").String,
							Required:            true,
						},
					},
				},
			},
			"identities_excluded": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Identities excluded from scanning.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type_id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Type ID of the identity, `3` for AD Groups or `7` for AD Users.").String,
							Required:            true,
						},
					},
				},
			},
			"user_domain_destinations": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("User domain destinations to scan.").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"file_owner_email_addresses": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Email addresses of the file owners to scan.").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"platform_instance_resource_ids": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("IDs of the resources to scan.").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"exposures_included": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("File sharing exposures to consider in addition to the other settings of the DLP SaaS API Rule.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Type of the exposure.").AddStringEnumDescription("EXTERNAL", "INTERNAL", "SPECIFIC", "PUBLIC", "DOMAIN").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("EXTERNAL", "INTERNAL", "SPECIFIC", "PUBLIC", "DOMAIN"),
							},
						},
						"users": schema.SetAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Users to consider for the exposure.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"domains": schema.SetAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Domains to consider for the exposure.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
					},
				},
			},
			"action": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action of the DLP SaaS API Rule.").AddStringEnumDescription("DELETE", "MONITOR").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("DELETE", "MONITOR"),
				},
			},
			"email_notify_owner": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether email notifications are sent to the file owner.").String,
				Optional:            true,
			},
			"email_notify_actor": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether email notifications are sent to the actor.").String,
				Optional:            true,
			},
			"email_notify_actors_manager": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether email notifications are sent to the actor's manager.").String,
				Optional:            true,
			},
			"email_notify_custom_recipients": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Email addresses of custom recipients of email notifications.").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"email_notification_template_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the email notification template.").String,
				Optional:            true,
			},
		},
	}
}

func (r *DLPSaaSAPIRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

// dlpSaaSAPIPlatformApplications maps each SaaS API platform to its allowed application labels.
var dlpSaaSAPIPlatformApplications = map[string][]string{
	"office365":           {"onedrive", "sharepoint", "outlook"},
	"google":              {"drive"},
	"dropbox":             {"dropbox"},
	"box":                 {"box"},
	"microsoft_teams":     {"microsoft_teams"},
	"spark":               {"spark"},
	"slack":               {"slack"},
	"servicenow":          {"servicenow"},
	"salesforce":          {"salesforce"},
	"salesforce_commerce": {"salesforce_commerce"},
	"confluence":          {"confluence"},
	"jira":                {"jira"},
	"github":              {"github"},
	"aws_s3":              {"aws_s3"},
	"azure_storage":       {"azure_storage"},
	"gcs":                 {"gcs"},
}

var _ resource.ResourceWithValidateConfig = &DLPSaaSAPIRuleResource{}

// ValidateConfig requires all file size attributes with `RANGE` and none of them with `ALL` (the default),
// `platform_instance_application_labels` to be valid application labels of `platform`,
// and identity `type_id` values to be `3` or `7`.
func (r *DLPSaaSAPIRuleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config DLPSaaSAPIRule
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// File size
	if !config.FileSizeConfigurationType.IsUnknown() {
		fileSizes := []struct {
			name   string
			isNull bool
		}{
			{"file_size_from", config.FileSizeFrom.IsNull()},
			{"file_size_from_unit", config.FileSizeFromUnit.IsNull()},
			{"file_size_to", config.FileSizeTo.IsNull()},
			{"file_size_to_unit", config.FileSizeToUnit.IsNull()},
		}
		isRange := config.FileSizeConfigurationType.ValueString() == "RANGE"
		for _, fileSize := range fileSizes {
			name := fileSize.name
			if isRange && fileSize.isNull {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Missing Attribute", fmt.Sprintf("`%s` is required when `file_size_configuration_type` is `RANGE`.", name))
			} else if !isRange && !fileSize.isNull {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Invalid Attribute Combination", fmt.Sprintf("`%s` cannot be set unless `file_size_configuration_type` is `RANGE`.", name))
			}
		}
	}

	// Identity types
	included, excluded := config.identityTypeIds()
	for name, typeIds := range map[string][]types.Int64{"identities_included": included, "identities_excluded": excluded} {
		for _, typeId := range typeIds {
			if typeId.IsNull() || typeId.IsUnknown() {
				continue
			}
			if _, ok := dlpSaaSAPIRuleIdentityTypeDetails[typeId.ValueInt64()]; !ok {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Invalid Attribute Value", fmt.Sprintf("`type_id` must be `3` (AD Groups) or `7` (AD Users), got `%d`.", typeId.ValueInt64()))
			}
		}
	}

	// Platform application labels; unknown platforms are reported by the `platform` attribute validator
	allowed, ok := dlpSaaSAPIPlatformApplications[config.Platform.ValueString()]
	if ok && !config.Platform.IsUnknown() && !config.PlatformInstanceApplicationLabels.IsNull() && !config.PlatformInstanceApplicationLabels.IsUnknown() {
		for _, element := range config.PlatformInstanceApplicationLabels.Elements() {
			label, isString := element.(types.String)
			if !isString || label.IsNull() || label.IsUnknown() {
				continue
			}
			if !slices.Contains(allowed, label.ValueString()) {
				resp.Diagnostics.AddAttributeError(
					path.Root("platform_instance_application_labels"),
					"Invalid Attribute Combination",
					fmt.Sprintf("Application label `%s` is not valid for `platform` `%s`, allowed labels: `%s`.", label.ValueString(), config.Platform.ValueString(), strings.Join(allowed, "`, `")),
				)
			}
		}
	}
}

// Section below is generated&owned by "gen/generator.go". //template:begin create

func (r *DLPSaaSAPIRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DLPSaaSAPIRule

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Create object
	body := plan.toBody(ctx, DLPSaaSAPIRule{})
	body = plan.adjustBody(ctx, body)
	res, err := r.client.Post(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST/PUT), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())
	plan.fromBodyUnknowns(ctx, res.Result)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (r *DLPSaaSAPIRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DLPSaaSAPIRule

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

func (r *DLPSaaSAPIRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DLPSaaSAPIRule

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

	body := plan.toBodyPatchMerge(ctx, state)
	if body != "" {
		res, err := r.client.Patch(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PATCH), got error: %s, %s", err, res.String()))
			return
		}
	} else {
		tflog.Debug(ctx, fmt.Sprintf("%s: No changes to PATCH", plan.Id.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *DLPSaaSAPIRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DLPSaaSAPIRule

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
func (r *DLPSaaSAPIRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
