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
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/netascode/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type DLPSaaSAPIRule struct {
	Id                                  types.String                           `tfsdk:"id"`
	Name                                types.String                           `tfsdk:"name"`
	Description                         types.String                           `tfsdk:"description"`
	Severity                            types.String                           `tfsdk:"severity"`
	Enabled                             types.Bool                             `tfsdk:"enabled"`
	DataClassificationScannableContexts types.Set                              `tfsdk:"data_classification_scannable_contexts"`
	DataClassifications                 []DLPSaaSAPIRuleDataClassifications    `tfsdk:"data_classifications"`
	Platform                            types.String                           `tfsdk:"platform"`
	PlatformInstanceId                  types.Int64                            `tfsdk:"platform_instance_id"`
	PlatformInstanceApplicationLabels   types.Set                              `tfsdk:"platform_instance_application_labels"`
	FileLabels                          types.Set                              `tfsdk:"file_labels"`
	FileSizeConfigurationType           types.String                           `tfsdk:"file_size_configuration_type"`
	FileSizeFrom                        types.Int64                            `tfsdk:"file_size_from"`
	FileSizeFromUnit                    types.String                           `tfsdk:"file_size_from_unit"`
	FileSizeTo                          types.Int64                            `tfsdk:"file_size_to"`
	FileSizeToUnit                      types.String                           `tfsdk:"file_size_to_unit"`
	FileTypesIncluded                   []DLPSaaSAPIRuleFileTypesIncluded      `tfsdk:"file_types_included"`
	FileTypeGroupsIncluded              []DLPSaaSAPIRuleFileTypeGroupsIncluded `tfsdk:"file_type_groups_included"`
	FileTypesExcluded                   []DLPSaaSAPIRuleFileTypesExcluded      `tfsdk:"file_types_excluded"`
	FileTypeGroupsExcluded              []DLPSaaSAPIRuleFileTypeGroupsExcluded `tfsdk:"file_type_groups_excluded"`
	UnclassifiedFilesScan               types.Bool                             `tfsdk:"unclassified_files_scan"`
	IdentitiesIncluded                  []DLPSaaSAPIRuleIdentitiesIncluded     `tfsdk:"identities_included"`
	IdentitiesExcluded                  []DLPSaaSAPIRuleIdentitiesExcluded     `tfsdk:"identities_excluded"`
	UserDomainDestinations              types.Set                              `tfsdk:"user_domain_destinations"`
	FileOwnerEmailAddresses             types.Set                              `tfsdk:"file_owner_email_addresses"`
	PlatformInstanceResourceIds         types.Set                              `tfsdk:"platform_instance_resource_ids"`
	ExposuresIncluded                   []DLPSaaSAPIRuleExposuresIncluded      `tfsdk:"exposures_included"`
	Action                              types.String                           `tfsdk:"action"`
	EmailNotifyOwner                    types.Bool                             `tfsdk:"email_notify_owner"`
	EmailNotifyActor                    types.Bool                             `tfsdk:"email_notify_actor"`
	EmailNotifyActorsManager            types.Bool                             `tfsdk:"email_notify_actors_manager"`
	EmailNotifyCustomRecipients         types.Set                              `tfsdk:"email_notify_custom_recipients"`
	EmailNotificationTemplateId         types.String                           `tfsdk:"email_notification_template_id"`
}

type DLPSaaSAPIRuleDataClassifications struct {
	Id   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DLPSaaSAPIRuleFileTypesIncluded struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DLPSaaSAPIRuleFileTypeGroupsIncluded struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DLPSaaSAPIRuleFileTypesExcluded struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DLPSaaSAPIRuleFileTypeGroupsExcluded struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DLPSaaSAPIRuleIdentitiesIncluded struct {
	TypeId types.Int64 `tfsdk:"type_id"`
}

type DLPSaaSAPIRuleIdentitiesExcluded struct {
	TypeId types.Int64 `tfsdk:"type_id"`
}

type DLPSaaSAPIRuleExposuresIncluded struct {
	Type    types.String `tfsdk:"type"`
	Users   types.Set    `tfsdk:"users"`
	Domains types.Set    `tfsdk:"domains"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DLPSaaSAPIRule) getPath() string {
	return "/policies/v2/dlp/saasApi/rules"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorDLPSaaSAPIRule = secureaccess.NewOffsetLimitListPagination()

func (data DLPSaaSAPIRule) getPaginator() secureaccess.Paginator {
	return paginatorDLPSaaSAPIRule
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DLPSaaSAPIRule) toBody(ctx context.Context, state DLPSaaSAPIRule) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.Description.IsNull() {
		body, _ = sjson.Set(body, "description", data.Description.ValueString())
	}
	if !data.Severity.IsNull() {
		body, _ = sjson.Set(body, "severity", data.Severity.ValueString())
	}
	if !data.Enabled.IsNull() {
		body, _ = sjson.Set(body, "enabled", data.Enabled.ValueBool())
	}
	if !data.DataClassificationScannableContexts.IsNull() {
		var values []string
		data.DataClassificationScannableContexts.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "scannableContexts", values)
	}
	if len(data.DataClassifications) > 0 {
		var dataClassificationsBody strings.Builder
		dataClassificationsBody.WriteString("[")
		for _, item := range data.DataClassifications {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if dataClassificationsBody.Len() > 1 {
					dataClassificationsBody.WriteString(",")
				}
				dataClassificationsBody.WriteString(itemBody)
			}
		}
		dataClassificationsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "classifications", dataClassificationsBody.String())
	}
	if !data.Platform.IsNull() {
		body, _ = sjson.Set(body, "incrementalConfig.platforms.0.name", data.Platform.ValueString())
	}
	if !data.PlatformInstanceId.IsNull() {
		body, _ = sjson.Set(body, "incrementalConfig.platforms.0.instances.0.id", data.PlatformInstanceId.ValueInt64())
	}
	if !data.PlatformInstanceApplicationLabels.IsNull() {
		var values []string
		data.PlatformInstanceApplicationLabels.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "incrementalConfig.platforms.0.instances.0.applicationLabels", values)
	}
	if !data.FileLabels.IsNull() {
		var values []string
		data.FileLabels.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "mipTags", values)
	}
	if !data.FileSizeConfigurationType.IsNull() {
		body, _ = sjson.Set(body, "fileSizeConfigType", data.FileSizeConfigurationType.ValueString())
	}
	if !data.FileSizeFrom.IsNull() {
		body, _ = sjson.Set(body, "fileSizeFrom", data.FileSizeFrom.ValueInt64())
	}
	if !data.FileSizeFromUnit.IsNull() {
		body, _ = sjson.Set(body, "fileSizeFromUnit", data.FileSizeFromUnit.ValueString())
	}
	if !data.FileSizeTo.IsNull() {
		body, _ = sjson.Set(body, "fileSizeTo", data.FileSizeTo.ValueInt64())
	}
	if !data.FileSizeToUnit.IsNull() {
		body, _ = sjson.Set(body, "fileSizeToUnit", data.FileSizeToUnit.ValueString())
	}
	if len(data.FileTypesIncluded) > 0 {
		var fileTypesIncludedBody strings.Builder
		fileTypesIncludedBody.WriteString("[")
		for _, item := range data.FileTypesIncluded {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueInt64())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if fileTypesIncludedBody.Len() > 1 {
					fileTypesIncludedBody.WriteString(",")
				}
				fileTypesIncludedBody.WriteString(itemBody)
			}
		}
		fileTypesIncludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "fileTypesIncluded", fileTypesIncludedBody.String())
	}
	if len(data.FileTypeGroupsIncluded) > 0 {
		var fileTypeGroupsIncludedBody strings.Builder
		fileTypeGroupsIncludedBody.WriteString("[")
		for _, item := range data.FileTypeGroupsIncluded {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueInt64())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if fileTypeGroupsIncludedBody.Len() > 1 {
					fileTypeGroupsIncludedBody.WriteString(",")
				}
				fileTypeGroupsIncludedBody.WriteString(itemBody)
			}
		}
		fileTypeGroupsIncludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "fileTypeGroupsIncluded", fileTypeGroupsIncludedBody.String())
	}
	if len(data.FileTypesExcluded) > 0 {
		var fileTypesExcludedBody strings.Builder
		fileTypesExcludedBody.WriteString("[")
		for _, item := range data.FileTypesExcluded {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueInt64())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if fileTypesExcludedBody.Len() > 1 {
					fileTypesExcludedBody.WriteString(",")
				}
				fileTypesExcludedBody.WriteString(itemBody)
			}
		}
		fileTypesExcludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "fileTypesExcluded", fileTypesExcludedBody.String())
	}
	if len(data.FileTypeGroupsExcluded) > 0 {
		var fileTypeGroupsExcludedBody strings.Builder
		fileTypeGroupsExcludedBody.WriteString("[")
		for _, item := range data.FileTypeGroupsExcluded {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueInt64())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if fileTypeGroupsExcludedBody.Len() > 1 {
					fileTypeGroupsExcludedBody.WriteString(",")
				}
				fileTypeGroupsExcludedBody.WriteString(itemBody)
			}
		}
		fileTypeGroupsExcludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "fileTypeGroupsExcluded", fileTypeGroupsExcludedBody.String())
	}
	if !data.UnclassifiedFilesScan.IsNull() {
		body, _ = sjson.Set(body, "detectUnclassifiedFiles", data.UnclassifiedFilesScan.ValueBool())
	}
	if len(data.IdentitiesIncluded) > 0 {
		var identitiesIncludedBody strings.Builder
		identitiesIncludedBody.WriteString("[")
		for _, item := range data.IdentitiesIncluded {
			itemBody := ""
			if !item.TypeId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "originTypeId", item.TypeId.ValueInt64())
			}
			if itemBody != "" {
				if identitiesIncludedBody.Len() > 1 {
					identitiesIncludedBody.WriteString(",")
				}
				identitiesIncludedBody.WriteString(itemBody)
			}
		}
		identitiesIncludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "identities", identitiesIncludedBody.String())
	}
	if len(data.IdentitiesExcluded) > 0 {
		var identitiesExcludedBody strings.Builder
		identitiesExcludedBody.WriteString("[")
		for _, item := range data.IdentitiesExcluded {
			itemBody := ""
			if !item.TypeId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "originTypeId", item.TypeId.ValueInt64())
			}
			if itemBody != "" {
				if identitiesExcludedBody.Len() > 1 {
					identitiesExcludedBody.WriteString(",")
				}
				identitiesExcludedBody.WriteString(itemBody)
			}
		}
		identitiesExcludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "excludedIdentities", identitiesExcludedBody.String())
	}
	if !data.UserDomainDestinations.IsNull() {
		var values []string
		data.UserDomainDestinations.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "incrementalConfig.domains", values)
	}
	if !data.FileOwnerEmailAddresses.IsNull() {
		var values []string
		data.FileOwnerEmailAddresses.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "incrementalConfig.owners", values)
	}
	if !data.PlatformInstanceResourceIds.IsNull() {
		var values []string
		data.PlatformInstanceResourceIds.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "incrementalConfig.resourceIds", values)
	}
	if len(data.ExposuresIncluded) > 0 {
		var exposuresIncludedBody strings.Builder
		exposuresIncludedBody.WriteString("[")
		for _, item := range data.ExposuresIncluded {
			itemBody := ""
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "type", item.Type.ValueString())
			}
			if !item.Users.IsNull() {
				var values []string
				item.Users.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "users", values)
			}
			if !item.Domains.IsNull() {
				var values []string
				item.Domains.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "domains", values)
			}
			if itemBody != "" {
				if exposuresIncludedBody.Len() > 1 {
					exposuresIncludedBody.WriteString(",")
				}
				exposuresIncludedBody.WriteString(itemBody)
			}
		}
		exposuresIncludedBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "incrementalConfig.exposures.0.exposure", exposuresIncludedBody.String())
	}
	if !data.Action.IsNull() {
		body, _ = sjson.Set(body, "action", data.Action.ValueString())
	}
	if !data.EmailNotifyOwner.IsNull() {
		body, _ = sjson.Set(body, "notifyOwner", data.EmailNotifyOwner.ValueBool())
	}
	if !data.EmailNotifyActor.IsNull() {
		body, _ = sjson.Set(body, "notifyActor", data.EmailNotifyActor.ValueBool())
	}
	if !data.EmailNotifyActorsManager.IsNull() {
		body, _ = sjson.Set(body, "notifyManager", data.EmailNotifyActorsManager.ValueBool())
	}
	if !data.EmailNotifyCustomRecipients.IsNull() {
		var values []string
		data.EmailNotifyCustomRecipients.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "customEmailsNotification", values)
	}
	if !data.EmailNotificationTemplateId.IsNull() {
		body, _ = sjson.Set(body, "notificationTemplateUuid", data.EmailNotificationTemplateId.ValueString())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge

// toBodyPatchMerge returns a PATCH body containing only the attributes which differ between data and state.
// Attributes removed from data are set to an empty value of their type, as null is ignored by the API.
// Returns an empty string if there is nothing to update.
func (data DLPSaaSAPIRule) toBodyPatchMerge(ctx context.Context, state DLPSaaSAPIRule) string {
	planBody := data.toBody(ctx, DLPSaaSAPIRule{})
	stateBody := state.toBody(ctx, DLPSaaSAPIRule{})
	planBody = data.adjustBody(ctx, planBody)
	stateBody = state.adjustBody(ctx, stateBody)
	body := ""
	if planValue, stateValue := gjson.Get(planBody, "name"), gjson.Get(stateBody, "name"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "name", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "name", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "description"), gjson.Get(stateBody, "description"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "description", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "description", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "severity"), gjson.Get(stateBody, "severity"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "severity", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "severity", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "enabled"), gjson.Get(stateBody, "enabled"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "enabled", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "enabled", `false`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "scannableContexts"), gjson.Get(stateBody, "scannableContexts"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "scannableContexts", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "scannableContexts", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "classifications"), gjson.Get(stateBody, "classifications"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "classifications", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "classifications", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "incrementalConfig.platforms"), gjson.Get(stateBody, "incrementalConfig.platforms"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "incrementalConfig.platforms", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "incrementalConfig.platforms", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "mipTags"), gjson.Get(stateBody, "mipTags"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "mipTags", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "mipTags", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileSizeConfigType"), gjson.Get(stateBody, "fileSizeConfigType"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileSizeConfigType", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "fileSizeConfigType", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileSizeFrom"), gjson.Get(stateBody, "fileSizeFrom"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileSizeFrom", planValue.Raw)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileSizeFromUnit"), gjson.Get(stateBody, "fileSizeFromUnit"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileSizeFromUnit", planValue.Raw)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileSizeTo"), gjson.Get(stateBody, "fileSizeTo"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileSizeTo", planValue.Raw)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileSizeToUnit"), gjson.Get(stateBody, "fileSizeToUnit"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileSizeToUnit", planValue.Raw)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileTypesIncluded"), gjson.Get(stateBody, "fileTypesIncluded"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileTypesIncluded", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "fileTypesIncluded", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileTypeGroupsIncluded"), gjson.Get(stateBody, "fileTypeGroupsIncluded"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileTypeGroupsIncluded", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "fileTypeGroupsIncluded", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileTypesExcluded"), gjson.Get(stateBody, "fileTypesExcluded"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileTypesExcluded", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "fileTypesExcluded", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "fileTypeGroupsExcluded"), gjson.Get(stateBody, "fileTypeGroupsExcluded"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "fileTypeGroupsExcluded", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "fileTypeGroupsExcluded", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "detectUnclassifiedFiles"), gjson.Get(stateBody, "detectUnclassifiedFiles"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "detectUnclassifiedFiles", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "detectUnclassifiedFiles", `false`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "identities"), gjson.Get(stateBody, "identities"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "identities", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "identities", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "excludedIdentities"), gjson.Get(stateBody, "excludedIdentities"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "excludedIdentities", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "excludedIdentities", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "incrementalConfig.domains"), gjson.Get(stateBody, "incrementalConfig.domains"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "incrementalConfig.domains", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "incrementalConfig.domains", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "incrementalConfig.owners"), gjson.Get(stateBody, "incrementalConfig.owners"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "incrementalConfig.owners", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "incrementalConfig.owners", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "incrementalConfig.resourceIds"), gjson.Get(stateBody, "incrementalConfig.resourceIds"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "incrementalConfig.resourceIds", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "incrementalConfig.resourceIds", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "incrementalConfig.exposures"), gjson.Get(stateBody, "incrementalConfig.exposures"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "incrementalConfig.exposures", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "incrementalConfig.exposures", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "action"), gjson.Get(stateBody, "action"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "action", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "action", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "notifyOwner"), gjson.Get(stateBody, "notifyOwner"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "notifyOwner", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "notifyOwner", `false`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "notifyActor"), gjson.Get(stateBody, "notifyActor"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "notifyActor", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "notifyActor", `false`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "notifyManager"), gjson.Get(stateBody, "notifyManager"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "notifyManager", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "notifyManager", `false`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "customEmailsNotification"), gjson.Get(stateBody, "customEmailsNotification"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "customEmailsNotification", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "customEmailsNotification", `[]`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "notificationTemplateUuid"), gjson.Get(stateBody, "notificationTemplateUuid"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "notificationTemplateUuid", planValue.Raw)
		}
	}
	return body
}

// End of section. //template:end toBodyPatchMerge

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DLPSaaSAPIRule) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() && value.Type != gjson.Null && value.String() != "" {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("severity"); value.Exists() {
		data.Severity = types.StringValue(value.String())
	} else {
		data.Severity = types.StringNull()
	}
	if value := res.Get("enabled"); value.Exists() {
		data.Enabled = types.BoolValue(value.Bool())
	} else {
		data.Enabled = types.BoolNull()
	}
	if value := res.Get("scannableContexts"); value.Exists() {
		data.DataClassificationScannableContexts = helpers.GetStringSet(value.Array())
	} else {
		data.DataClassificationScannableContexts = types.SetNull(types.StringType)
	}
	if value := res.Get("classifications"); value.Exists() {
		data.DataClassifications = make([]DLPSaaSAPIRuleDataClassifications, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleDataClassifications{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).DataClassifications = append((*parent).DataClassifications, data)
			return true
		})
	}
	if value := res.Get("incrementalConfig.platforms.0.name"); value.Exists() {
		data.Platform = types.StringValue(value.String())
	} else {
		data.Platform = types.StringNull()
	}
	if value := res.Get("incrementalConfig.platforms.0.instances.0.id"); value.Exists() {
		data.PlatformInstanceId = types.Int64Value(value.Int())
	} else {
		data.PlatformInstanceId = types.Int64Null()
	}
	if value := res.Get("incrementalConfig.platforms.0.instances.0.applicationLabels"); value.Exists() {
		data.PlatformInstanceApplicationLabels = helpers.GetStringSet(value.Array())
	} else {
		data.PlatformInstanceApplicationLabels = types.SetNull(types.StringType)
	}
	if value := res.Get("mipTags"); value.Exists() && len(value.Array()) > 0 {
		data.FileLabels = helpers.GetStringSet(value.Array())
	} else {
		data.FileLabels = types.SetNull(types.StringType)
	}
	if value := res.Get("fileSizeConfigType"); value.Exists() {
		data.FileSizeConfigurationType = types.StringValue(value.String())
	} else {
		data.FileSizeConfigurationType = types.StringValue("ALL")
	}
	if value := res.Get("fileSizeFrom"); value.Exists() {
		data.FileSizeFrom = types.Int64Value(value.Int())
	} else {
		data.FileSizeFrom = types.Int64Null()
	}
	if value := res.Get("fileSizeFromUnit"); value.Exists() {
		data.FileSizeFromUnit = types.StringValue(value.String())
	} else {
		data.FileSizeFromUnit = types.StringNull()
	}
	if value := res.Get("fileSizeTo"); value.Exists() {
		data.FileSizeTo = types.Int64Value(value.Int())
	} else {
		data.FileSizeTo = types.Int64Null()
	}
	if value := res.Get("fileSizeToUnit"); value.Exists() {
		data.FileSizeToUnit = types.StringValue(value.String())
	} else {
		data.FileSizeToUnit = types.StringNull()
	}
	if value := res.Get("fileTypesIncluded"); value.Exists() && len(value.Array()) > 0 {
		data.FileTypesIncluded = make([]DLPSaaSAPIRuleFileTypesIncluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleFileTypesIncluded{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).FileTypesIncluded = append((*parent).FileTypesIncluded, data)
			return true
		})
	}
	if value := res.Get("fileTypeGroupsIncluded"); value.Exists() && len(value.Array()) > 0 {
		data.FileTypeGroupsIncluded = make([]DLPSaaSAPIRuleFileTypeGroupsIncluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleFileTypeGroupsIncluded{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).FileTypeGroupsIncluded = append((*parent).FileTypeGroupsIncluded, data)
			return true
		})
	}
	if value := res.Get("fileTypesExcluded"); value.Exists() && len(value.Array()) > 0 {
		data.FileTypesExcluded = make([]DLPSaaSAPIRuleFileTypesExcluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleFileTypesExcluded{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).FileTypesExcluded = append((*parent).FileTypesExcluded, data)
			return true
		})
	}
	if value := res.Get("fileTypeGroupsExcluded"); value.Exists() && len(value.Array()) > 0 {
		data.FileTypeGroupsExcluded = make([]DLPSaaSAPIRuleFileTypeGroupsExcluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleFileTypeGroupsExcluded{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).FileTypeGroupsExcluded = append((*parent).FileTypeGroupsExcluded, data)
			return true
		})
	}
	if value := res.Get("detectUnclassifiedFiles"); value.Exists() {
		data.UnclassifiedFilesScan = types.BoolValue(value.Bool())
	} else {
		data.UnclassifiedFilesScan = types.BoolValue(false)
	}
	if value := res.Get("identities"); value.Exists() && len(value.Array()) > 0 {
		data.IdentitiesIncluded = make([]DLPSaaSAPIRuleIdentitiesIncluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleIdentitiesIncluded{}
			if value := res.Get("originTypeId"); value.Exists() {
				data.TypeId = types.Int64Value(value.Int())
			} else {
				data.TypeId = types.Int64Null()
			}
			(*parent).IdentitiesIncluded = append((*parent).IdentitiesIncluded, data)
			return true
		})
	}
	if value := res.Get("excludedIdentities"); value.Exists() && len(value.Array()) > 0 {
		data.IdentitiesExcluded = make([]DLPSaaSAPIRuleIdentitiesExcluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleIdentitiesExcluded{}
			if value := res.Get("originTypeId"); value.Exists() {
				data.TypeId = types.Int64Value(value.Int())
			} else {
				data.TypeId = types.Int64Null()
			}
			(*parent).IdentitiesExcluded = append((*parent).IdentitiesExcluded, data)
			return true
		})
	}
	if value := res.Get("incrementalConfig.domains"); value.Exists() && len(value.Array()) > 0 {
		data.UserDomainDestinations = helpers.GetStringSet(value.Array())
	} else {
		data.UserDomainDestinations = types.SetNull(types.StringType)
	}
	if value := res.Get("incrementalConfig.owners"); value.Exists() && len(value.Array()) > 0 {
		data.FileOwnerEmailAddresses = helpers.GetStringSet(value.Array())
	} else {
		data.FileOwnerEmailAddresses = types.SetNull(types.StringType)
	}
	if value := res.Get("incrementalConfig.resourceIds"); value.Exists() && len(value.Array()) > 0 {
		data.PlatformInstanceResourceIds = helpers.GetStringSet(value.Array())
	} else {
		data.PlatformInstanceResourceIds = types.SetNull(types.StringType)
	}
	if value := res.Get("incrementalConfig.exposures.0.exposure"); value.Exists() && len(value.Array()) > 0 {
		data.ExposuresIncluded = make([]DLPSaaSAPIRuleExposuresIncluded, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DLPSaaSAPIRuleExposuresIncluded{}
			if value := res.Get("type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			if value := res.Get("users"); value.Exists() && len(value.Array()) > 0 {
				data.Users = helpers.GetStringSet(value.Array())
			} else {
				data.Users = types.SetNull(types.StringType)
			}
			if value := res.Get("domains"); value.Exists() && len(value.Array()) > 0 {
				data.Domains = helpers.GetStringSet(value.Array())
			} else {
				data.Domains = types.SetNull(types.StringType)
			}
			(*parent).ExposuresIncluded = append((*parent).ExposuresIncluded, data)
			return true
		})
	}
	if value := res.Get("action"); value.Exists() {
		data.Action = types.StringValue(value.String())
	} else {
		data.Action = types.StringNull()
	}
	if value := res.Get("notifyOwner"); value.Exists() && value.Type != gjson.Null && value.Bool() {
		data.EmailNotifyOwner = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyOwner = types.BoolNull()
	}
	if value := res.Get("notifyActor"); value.Exists() && value.Type != gjson.Null && value.Bool() {
		data.EmailNotifyActor = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyActor = types.BoolNull()
	}
	if value := res.Get("notifyManager"); value.Exists() && value.Type != gjson.Null && value.Bool() {
		data.EmailNotifyActorsManager = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyActorsManager = types.BoolNull()
	}
	if value := res.Get("customEmailsNotification"); value.Exists() && len(value.Array()) > 0 {
		data.EmailNotifyCustomRecipients = helpers.GetStringSet(value.Array())
	} else {
		data.EmailNotifyCustomRecipients = types.SetNull(types.StringType)
	}
	if value := res.Get("notificationTemplateUuid"); value.Exists() && value.Type != gjson.Null && value.String() != "" {
		data.EmailNotificationTemplateId = types.StringValue(value.String())
	} else {
		data.EmailNotificationTemplateId = types.StringNull()
	}
	data.adjustRead(ctx, res, nil)
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *DLPSaaSAPIRule) fromBodyPartial(ctx context.Context, res gjson.Result) {
	prior := *data
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() && !data.Description.IsNull() {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("severity"); value.Exists() && !data.Severity.IsNull() {
		data.Severity = types.StringValue(value.String())
	} else {
		data.Severity = types.StringNull()
	}
	if value := res.Get("enabled"); value.Exists() && !data.Enabled.IsNull() {
		data.Enabled = types.BoolValue(value.Bool())
	} else {
		data.Enabled = types.BoolNull()
	}
	if value := res.Get("scannableContexts"); value.Exists() && !data.DataClassificationScannableContexts.IsNull() {
		data.DataClassificationScannableContexts = helpers.GetStringSet(value.Array())
	} else {
		data.DataClassificationScannableContexts = types.SetNull(types.StringType)
	}
	dataClassificationsArray := res.Get("classifications")
	for i := 0; i < len(data.DataClassifications); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{data.DataClassifications[i].Id.ValueString()}

		parent := &data
		data := (*parent).DataClassifications[i]
		var res gjson.Result

		dataClassificationsArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing DataClassifications[%d] = %+v",
				i,
				(*parent).DataClassifications[i],
			))
			(*parent).DataClassifications = slices.Delete((*parent).DataClassifications, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).DataClassifications[i] = data
	}
	if value := res.Get("incrementalConfig.platforms.0.name"); value.Exists() && !data.Platform.IsNull() {
		data.Platform = types.StringValue(value.String())
	} else {
		data.Platform = types.StringNull()
	}
	if value := res.Get("incrementalConfig.platforms.0.instances.0.id"); value.Exists() && !data.PlatformInstanceId.IsNull() {
		data.PlatformInstanceId = types.Int64Value(value.Int())
	} else {
		data.PlatformInstanceId = types.Int64Null()
	}
	if value := res.Get("incrementalConfig.platforms.0.instances.0.applicationLabels"); value.Exists() && !data.PlatformInstanceApplicationLabels.IsNull() {
		data.PlatformInstanceApplicationLabels = helpers.GetStringSet(value.Array())
	} else {
		data.PlatformInstanceApplicationLabels = types.SetNull(types.StringType)
	}
	if value := res.Get("mipTags"); value.Exists() && !data.FileLabels.IsNull() {
		data.FileLabels = helpers.GetStringSet(value.Array())
	} else {
		data.FileLabels = types.SetNull(types.StringType)
	}
	if value := res.Get("fileSizeConfigType"); value.Exists() && !data.FileSizeConfigurationType.IsNull() {
		data.FileSizeConfigurationType = types.StringValue(value.String())
	} else if data.FileSizeConfigurationType.ValueString() != "ALL" {
		data.FileSizeConfigurationType = types.StringNull()
	}
	if value := res.Get("fileSizeFrom"); value.Exists() && !data.FileSizeFrom.IsNull() {
		data.FileSizeFrom = types.Int64Value(value.Int())
	} else {
		data.FileSizeFrom = types.Int64Null()
	}
	if value := res.Get("fileSizeFromUnit"); value.Exists() && !data.FileSizeFromUnit.IsNull() {
		data.FileSizeFromUnit = types.StringValue(value.String())
	} else {
		data.FileSizeFromUnit = types.StringNull()
	}
	if value := res.Get("fileSizeTo"); value.Exists() && !data.FileSizeTo.IsNull() {
		data.FileSizeTo = types.Int64Value(value.Int())
	} else {
		data.FileSizeTo = types.Int64Null()
	}
	if value := res.Get("fileSizeToUnit"); value.Exists() && !data.FileSizeToUnit.IsNull() {
		data.FileSizeToUnit = types.StringValue(value.String())
	} else {
		data.FileSizeToUnit = types.StringNull()
	}
	fileTypesIncludedArray := res.Get("fileTypesIncluded")
	for i := 0; i < len(data.FileTypesIncluded); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{strconv.FormatInt(data.FileTypesIncluded[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).FileTypesIncluded[i]
		var res gjson.Result

		fileTypesIncludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing FileTypesIncluded[%d] = %+v",
				i,
				(*parent).FileTypesIncluded[i],
			))
			(*parent).FileTypesIncluded = slices.Delete((*parent).FileTypesIncluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).FileTypesIncluded[i] = data
	}
	fileTypeGroupsIncludedArray := res.Get("fileTypeGroupsIncluded")
	for i := 0; i < len(data.FileTypeGroupsIncluded); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{strconv.FormatInt(data.FileTypeGroupsIncluded[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).FileTypeGroupsIncluded[i]
		var res gjson.Result

		fileTypeGroupsIncludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing FileTypeGroupsIncluded[%d] = %+v",
				i,
				(*parent).FileTypeGroupsIncluded[i],
			))
			(*parent).FileTypeGroupsIncluded = slices.Delete((*parent).FileTypeGroupsIncluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).FileTypeGroupsIncluded[i] = data
	}
	fileTypesExcludedArray := res.Get("fileTypesExcluded")
	for i := 0; i < len(data.FileTypesExcluded); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{strconv.FormatInt(data.FileTypesExcluded[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).FileTypesExcluded[i]
		var res gjson.Result

		fileTypesExcludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing FileTypesExcluded[%d] = %+v",
				i,
				(*parent).FileTypesExcluded[i],
			))
			(*parent).FileTypesExcluded = slices.Delete((*parent).FileTypesExcluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).FileTypesExcluded[i] = data
	}
	fileTypeGroupsExcludedArray := res.Get("fileTypeGroupsExcluded")
	for i := 0; i < len(data.FileTypeGroupsExcluded); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{strconv.FormatInt(data.FileTypeGroupsExcluded[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).FileTypeGroupsExcluded[i]
		var res gjson.Result

		fileTypeGroupsExcludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing FileTypeGroupsExcluded[%d] = %+v",
				i,
				(*parent).FileTypeGroupsExcluded[i],
			))
			(*parent).FileTypeGroupsExcluded = slices.Delete((*parent).FileTypeGroupsExcluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).FileTypeGroupsExcluded[i] = data
	}
	if value := res.Get("detectUnclassifiedFiles"); value.Exists() && !data.UnclassifiedFilesScan.IsNull() {
		data.UnclassifiedFilesScan = types.BoolValue(value.Bool())
	} else if data.UnclassifiedFilesScan.ValueBool() != false {
		data.UnclassifiedFilesScan = types.BoolNull()
	}
	identitiesIncludedArray := res.Get("identities")
	for i := 0; i < len(data.IdentitiesIncluded); i++ {
		keys := [...]string{"originTypeId"}
		keyValues := [...]string{strconv.FormatInt(data.IdentitiesIncluded[i].TypeId.ValueInt64(), 10)}

		parent := &data
		data := (*parent).IdentitiesIncluded[i]
		var res gjson.Result

		identitiesIncludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing IdentitiesIncluded[%d] = %+v",
				i,
				(*parent).IdentitiesIncluded[i],
			))
			(*parent).IdentitiesIncluded = slices.Delete((*parent).IdentitiesIncluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("originTypeId"); value.Exists() && !data.TypeId.IsNull() {
			data.TypeId = types.Int64Value(value.Int())
		} else {
			data.TypeId = types.Int64Null()
		}
		(*parent).IdentitiesIncluded[i] = data
	}
	identitiesExcludedArray := res.Get("excludedIdentities")
	for i := 0; i < len(data.IdentitiesExcluded); i++ {
		keys := [...]string{"originTypeId"}
		keyValues := [...]string{strconv.FormatInt(data.IdentitiesExcluded[i].TypeId.ValueInt64(), 10)}

		parent := &data
		data := (*parent).IdentitiesExcluded[i]
		var res gjson.Result

		identitiesExcludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing IdentitiesExcluded[%d] = %+v",
				i,
				(*parent).IdentitiesExcluded[i],
			))
			(*parent).IdentitiesExcluded = slices.Delete((*parent).IdentitiesExcluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("originTypeId"); value.Exists() && !data.TypeId.IsNull() {
			data.TypeId = types.Int64Value(value.Int())
		} else {
			data.TypeId = types.Int64Null()
		}
		(*parent).IdentitiesExcluded[i] = data
	}
	if value := res.Get("incrementalConfig.domains"); value.Exists() && !data.UserDomainDestinations.IsNull() {
		data.UserDomainDestinations = helpers.GetStringSet(value.Array())
	} else {
		data.UserDomainDestinations = types.SetNull(types.StringType)
	}
	if value := res.Get("incrementalConfig.owners"); value.Exists() && !data.FileOwnerEmailAddresses.IsNull() {
		data.FileOwnerEmailAddresses = helpers.GetStringSet(value.Array())
	} else {
		data.FileOwnerEmailAddresses = types.SetNull(types.StringType)
	}
	if value := res.Get("incrementalConfig.resourceIds"); value.Exists() && !data.PlatformInstanceResourceIds.IsNull() {
		data.PlatformInstanceResourceIds = helpers.GetStringSet(value.Array())
	} else {
		data.PlatformInstanceResourceIds = types.SetNull(types.StringType)
	}
	exposuresIncludedArray := res.Get("incrementalConfig.exposures.0.exposure")
	for i := 0; i < len(data.ExposuresIncluded); i++ {
		keys := [...]string{"type"}
		keyValues := [...]string{data.ExposuresIncluded[i].Type.ValueString()}

		parent := &data
		data := (*parent).ExposuresIncluded[i]
		var res gjson.Result

		exposuresIncludedArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing ExposuresIncluded[%d] = %+v",
				i,
				(*parent).ExposuresIncluded[i],
			))
			(*parent).ExposuresIncluded = slices.Delete((*parent).ExposuresIncluded, i, i+1)
			i--

			continue
		}
		if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		if value := res.Get("users"); value.Exists() && !data.Users.IsNull() {
			data.Users = helpers.GetStringSet(value.Array())
		} else {
			data.Users = types.SetNull(types.StringType)
		}
		if value := res.Get("domains"); value.Exists() && !data.Domains.IsNull() {
			data.Domains = helpers.GetStringSet(value.Array())
		} else {
			data.Domains = types.SetNull(types.StringType)
		}
		(*parent).ExposuresIncluded[i] = data
	}
	if value := res.Get("action"); value.Exists() && !data.Action.IsNull() {
		data.Action = types.StringValue(value.String())
	} else {
		data.Action = types.StringNull()
	}
	if value := res.Get("notifyOwner"); value.Exists() && !data.EmailNotifyOwner.IsNull() {
		data.EmailNotifyOwner = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyOwner = types.BoolNull()
	}
	if value := res.Get("notifyActor"); value.Exists() && !data.EmailNotifyActor.IsNull() {
		data.EmailNotifyActor = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyActor = types.BoolNull()
	}
	if value := res.Get("notifyManager"); value.Exists() && !data.EmailNotifyActorsManager.IsNull() {
		data.EmailNotifyActorsManager = types.BoolValue(value.Bool())
	} else {
		data.EmailNotifyActorsManager = types.BoolNull()
	}
	if value := res.Get("customEmailsNotification"); value.Exists() && !data.EmailNotifyCustomRecipients.IsNull() {
		data.EmailNotifyCustomRecipients = helpers.GetStringSet(value.Array())
	} else {
		data.EmailNotifyCustomRecipients = types.SetNull(types.StringType)
	}
	if value := res.Get("notificationTemplateUuid"); value.Exists() && !data.EmailNotificationTemplateId.IsNull() {
		data.EmailNotificationTemplateId = types.StringValue(value.String())
	} else {
		data.EmailNotificationTemplateId = types.StringNull()
	}
	data.adjustRead(ctx, res, &prior)
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DLPSaaSAPIRule) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// dlpSaaSAPIRuleIdentityTypeDetails maps the identity type IDs allowed in `identities_included`/`identities_excluded` to their `details`.
var dlpSaaSAPIRuleIdentityTypeDetails = map[int64]string{
	3: `{"id":3,"name":"directory_group","label":"AD Groups","description":"Active Directory group"}`,
	7: `{"id":7,"name":"directory_user","label":"AD Users","description":"Active Directory user"}`,
}

// identityTypeIds returns the `type_id` values of `identities_included` and `identities_excluded`.
func (data DLPSaaSAPIRule) identityTypeIds() (included, excluded []types.Int64) {
	for _, item := range data.IdentitiesIncluded {
		included = append(included, item.TypeId)
	}
	for _, item := range data.IdentitiesExcluded {
		excluded = append(excluded, item.TypeId)
	}
	return included, excluded
}

func (data DLPSaaSAPIRule) adjustBody(ctx context.Context, req string) string {

	if len(data.ExposuresIncluded) > 0 {
		req, _ = sjson.Set(req, "incrementalConfig.exposures.0.platform", data.Platform.ValueString())
	}

	if (data.EmailNotifyActor.ValueBool() || data.EmailNotifyOwner.ValueBool()) && data.EmailNotificationTemplateId.IsNull() {
		req, _ = sjson.Set(req, "notificationTemplateUuid", "00000000-0000-0000-0000-000000000000")
	}

	// Identities are whole identity types, sent with `originId` 0 and the type `details` JSON string
	included, excluded := data.identityTypeIds()
	for _, identities := range []struct {
		path  string
		items []types.Int64
	}{{"identities", included}, {"excludedIdentities", excluded}} {
		if !gjson.Get(req, identities.path).Exists() {
			continue
		}
		body := "[]"
		for _, typeId := range identities.items {
			item, _ := sjson.Set("", "originId", 0)
			item, _ = sjson.Set(item, "originTypeId", typeId.ValueInt64())
			item, _ = sjson.Set(item, "details", dlpSaaSAPIRuleIdentityTypeDetails[typeId.ValueInt64()])
			body, _ = sjson.SetRaw(body, "-1", item)
		}
		req, _ = sjson.SetRaw(req, identities.path, body)
	}

	req, _ = sjson.Delete(req, "classifications")
	classificationIds := []string{}
	for _, classification := range data.DataClassifications {
		classificationIds = append(classificationIds, classification.Id.ValueString())
	}
	req, _ = sjson.Set(req, "classifications", classificationIds)

	req, _ = sjson.Delete(req, "fileTypesIncluded")
	fileTypeIncludedIds := []int64{}
	for _, fileType := range data.FileTypesIncluded {
		fileTypeIncludedIds = append(fileTypeIncludedIds, fileType.Id.ValueInt64())
	}
	req, _ = sjson.Set(req, "fileTypesIncluded", fileTypeIncludedIds)

	req, _ = sjson.Delete(req, "fileTypeGroupsIncluded")
	fileTypeGroupIncludedIds := []int64{}
	for _, fileTypeGroup := range data.FileTypeGroupsIncluded {
		fileTypeGroupIncludedIds = append(fileTypeGroupIncludedIds, fileTypeGroup.Id.ValueInt64())
	}
	req, _ = sjson.Set(req, "fileTypeGroupsIncluded", fileTypeGroupIncludedIds)

	req, _ = sjson.Delete(req, "fileTypesExcluded")
	fileTypeExcludedIds := []int64{}
	for _, fileType := range data.FileTypesExcluded {
		fileTypeExcludedIds = append(fileTypeExcludedIds, fileType.Id.ValueInt64())
	}
	req, _ = sjson.Set(req, "fileTypesExcluded", fileTypeExcludedIds)

	req, _ = sjson.Delete(req, "fileTypeGroupsExcluded")
	fileTypeGroupExcludedIds := []int64{}
	for _, fileTypeGroup := range data.FileTypeGroupsExcluded {
		fileTypeGroupExcludedIds = append(fileTypeGroupExcludedIds, fileTypeGroup.Id.ValueInt64())
	}
	req, _ = sjson.Set(req, "fileTypeGroupsExcluded", fileTypeGroupExcludedIds)

	return req
}

// adjustRead reads the file size range as null with `ALL`, as the API returns its defaults then.
func (data *DLPSaaSAPIRule) adjustRead(ctx context.Context, res gjson.Result, prior *DLPSaaSAPIRule) {
	if res.Get("fileSizeConfigType").String() == "ALL" {
		data.FileSizeFrom = types.Int64Null()
		data.FileSizeFromUnit = types.StringNull()
		data.FileSizeTo = types.Int64Null()
		data.FileSizeToUnit = types.StringNull()
	}
}
