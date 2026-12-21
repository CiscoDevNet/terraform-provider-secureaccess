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

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type SecurityProfile struct {
	Id                               types.String `tfsdk:"id"`
	Name                             types.String `tfsdk:"name"`
	Type                             types.String `tfsdk:"type"`
	ThreatCategoryId                 types.Int64  `tfsdk:"threat_category_id"`
	ContentCategoryListId            types.Int64  `tfsdk:"content_category_list_id"`
	NotificationPageId               types.Int64  `tfsdk:"notification_page_id"`
	SingleSignOn                     types.Bool   `tfsdk:"single_sign_on"`
	Decryption                       types.String `tfsdk:"decryption"`
	DoNotDecryptListId               types.Int64  `tfsdk:"do_not_decrypt_list_id"`
	SafeSearch                       types.Bool   `tfsdk:"safe_search"`
	FileInspection                   types.Bool   `tfsdk:"file_inspection"`
	MalwareAnalytics                 types.Bool   `tfsdk:"malware_analytics"`
	BlockedFileTypeIds               types.Set    `tfsdk:"blocked_file_type_ids"`
	AiSupplyChainProhibitedSuppliers types.Bool   `tfsdk:"ai_supply_chain_prohibited_suppliers"`
	AiSupplyChainCodeExecution       types.Bool   `tfsdk:"ai_supply_chain_code_execution"`
	AiSupplyChainCopyleftLicense     types.Bool   `tfsdk:"ai_supply_chain_copyleft_license"`
	AiSemanticInspection             types.Bool   `tfsdk:"ai_semantic_inspection"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data SecurityProfile) getPath() string {
	return "/policies/v2/securityProfiles"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorSecurityProfile = secureaccess.NewPageLimitListPagination()

func (data SecurityProfile) getPaginator() secureaccess.Paginator {
	return paginatorSecurityProfile
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data SecurityProfile) toBody(ctx context.Context, state SecurityProfile) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	body, _ = sjson.Set(body, "bundleTypeId", 2)
	body, _ = sjson.Set(body, "priority", 0)
	if !data.Name.IsNull() && data.Name != state.Name {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.ThreatCategoryId.IsNull() && data.ThreatCategoryId != state.ThreatCategoryId {
		body, _ = sjson.Set(body, "securitySettingGroupId", data.ThreatCategoryId.ValueInt64())
	}
	if !data.ContentCategoryListId.IsNull() && data.ContentCategoryListId != state.ContentCategoryListId {
		body, _ = sjson.Set(body, "aupSettingGroupId", data.ContentCategoryListId.ValueInt64())
	}
	if !data.NotificationPageId.IsNull() && data.NotificationPageId != state.NotificationPageId {
		body, _ = sjson.Set(body, "landerSettingGroupId", data.NotificationPageId.ValueInt64())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge

// End of section. //template:end toBodyPatchMerge

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *SecurityProfile) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("securitySettingGroupId"); value.Exists() {
		data.ThreatCategoryId = types.Int64Value(value.Int())
	} else {
		data.ThreatCategoryId = types.Int64Null()
	}
	if value := res.Get("aupSettingGroupId"); value.Exists() {
		data.ContentCategoryListId = types.Int64Value(value.Int())
	} else {
		data.ContentCategoryListId = types.Int64Null()
	}
	if value := res.Get("landerSettingGroupId"); value.Exists() {
		data.NotificationPageId = types.Int64Value(value.Int())
	} else {
		data.NotificationPageId = types.Int64Null()
	}
	data.adjustRead(ctx, res, nil)
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *SecurityProfile) fromBodyPartial(ctx context.Context, res gjson.Result) {
	prior := *data
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("securitySettingGroupId"); value.Exists() && !data.ThreatCategoryId.IsNull() {
		data.ThreatCategoryId = types.Int64Value(value.Int())
	} else {
		data.ThreatCategoryId = types.Int64Null()
	}
	if value := res.Get("aupSettingGroupId"); value.Exists() && !data.ContentCategoryListId.IsNull() {
		data.ContentCategoryListId = types.Int64Value(value.Int())
	} else {
		data.ContentCategoryListId = types.Int64Null()
	}
	if value := res.Get("landerSettingGroupId"); value.Exists() && !data.NotificationPageId.IsNull() {
		data.NotificationPageId = types.Int64Value(value.Int())
	} else {
		data.NotificationPageId = types.Int64Null()
	}
	data.adjustRead(ctx, res, &prior)
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *SecurityProfile) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// adjustBody removes `id` and, in an Update, the fixed values `bundleTypeId` and `priority` from the body. toBody() writes them into every body,
// and the ID is only known once the Security Profile exists, so an empty ID is a Create (POST, which needs the fixed values). An Update must not
// move the profile (`priority`). The POST needs a Content Category List: a Create without `content_category_list_id` sends the system-provided
// one, like the Web UI. An Update only has `aupSettingGroupId` if `content_category_list_id` is set and changed, otherwise the list stays.
// A Create of a `private` profile has the bundle type 5 and the Notification Page of the Web UI. The Threat Category is added by Create, it is
// looked up.
func (data SecurityProfile) adjustBody(ctx context.Context, req string) string {
	if data.Id.ValueString() == "" {
		if !gjson.Get(req, "aupSettingGroupId").Exists() {
			req, _ = sjson.Set(req, "aupSettingGroupId", securityProfileSystemContentCategoryList)
		}
		if data.Type.ValueString() == securityProfileTypePrivate {
			req, _ = sjson.Set(req, "bundleTypeId", securityProfileBundlePrivate)
			req, _ = sjson.Set(req, "landerSettingGroupId", securityProfilePrivateNotificationPage)
		}
		return req
	}
	for _, key := range []string{"id", "bundleTypeId", "priority"} {
		req, _ = sjson.Delete(req, key)
	}
	return req
}

// adjustRead reads Single Sign-On, Decryption, the Do Not Decrypt list, SafeSearch, File Inspection, Malware Analytics, File Type Blocking and AI Supply Chain Blocking from the GET of the profile with `optionalFields`, see
// securityProfileStateFromBody(). They are not flat fields of the profile and Decryption is the Web UI rule getDecryptionMode() applied to
// three of them, so the generated reads do not apply. A full read (`prior` is nil, the import) reads every option. A partial read reads the
// options that the state manages, so a change that was made outside of Terraform is a difference in the plan, and an option that is not set stays
// null.
// The caller makes sure that the response has the embedded `policySetting`, without it the options keep their value.
func (data *SecurityProfile) adjustRead(ctx context.Context, res gjson.Result, prior *SecurityProfile) {
	// `type` is the bundle type, a flat field of every answer
	if bundle := res.Get("bundleTypeId"); bundle.Exists() {
		data.Type = types.StringValue(securityProfileTypeOf(bundle.Int()))
	}
	// A `private` profile has no Threat Category, Content Category List and Notification Page of its own to manage (the Web UI sets them), and
	// only File Inspection, Malware Analytics and File Type Blocking of the options
	private := data.Type.ValueString() == securityProfileTypePrivate
	if private {
		data.ThreatCategoryId = types.Int64Null()
		data.ContentCategoryListId = types.Int64Null()
		data.NotificationPageId = types.Int64Null()
	}
	if st, ok := securityProfileStateFromBody(res); ok {
		if prior == nil {
			data.setSettings(st.options())
			if private {
				data.clearInternetOptions()
			}
		} else {
			data.setManagedSettings(st.options())
		}
	}
}

// clearInternetOptions sets the options that only an Internet profile has to null.
func (data *SecurityProfile) clearInternetOptions() {
	data.SingleSignOn = types.BoolNull()
	data.Decryption = types.StringNull()
	data.DoNotDecryptListId = types.Int64Null()
	data.SafeSearch = types.BoolNull()
	data.AiSemanticInspection = types.BoolNull()
	data.AiSupplyChainProhibitedSuppliers = types.BoolNull()
	data.AiSupplyChainCodeExecution = types.BoolNull()
	data.AiSupplyChainCopyleftLicense = types.BoolNull()
}

// typeProblems returns what the type of the configuration does not allow. An `internet` profile needs the Threat Category and the Notification
// Page, a `private` profile has none of them and none of the options that only an Internet profile has. A value that is not known yet is not
// checked, and without a known type nothing is.
func (data SecurityProfile) typeProblems() []securityProfileProblem {
	if data.Type.IsNull() || data.Type.IsUnknown() {
		return nil
	}
	var problems []securityProfileProblem
	switch data.Type.ValueString() {
	case securityProfileTypeInternet:
		if data.ThreatCategoryId.IsNull() {
			problems = append(problems, securityProfileProblem{"threat_category_id", "`threat_category_id` is required for the type `internet`."})
		}
		if data.NotificationPageId.IsNull() {
			problems = append(problems, securityProfileProblem{"notification_page_id", "`notification_page_id` is required for the type `internet`."})
		}
	case securityProfileTypePrivate:
		for _, attribute := range []struct {
			name  string
			value attr.Value
		}{
			{"threat_category_id", data.ThreatCategoryId},
			{"content_category_list_id", data.ContentCategoryListId},
			{"notification_page_id", data.NotificationPageId},
			{"single_sign_on", data.SingleSignOn},
			{"decryption", data.Decryption},
			{"do_not_decrypt_list_id", data.DoNotDecryptListId},
			{"safe_search", data.SafeSearch},
			{"ai_supply_chain_prohibited_suppliers", data.AiSupplyChainProhibitedSuppliers},
			{"ai_supply_chain_code_execution", data.AiSupplyChainCodeExecution},
			{"ai_supply_chain_copyleft_license", data.AiSupplyChainCopyleftLicense},
			{"ai_semantic_inspection", data.AiSemanticInspection},
		} {
			if !attribute.value.IsNull() && !attribute.value.IsUnknown() {
				problems = append(problems, securityProfileProblem{attribute.name, "`" + attribute.name + "` is not available for the type `private`. A `private` Security Profile only has `name`, `file_inspection`, `malware_analytics` and `blocked_file_type_ids`."})
			}
		}
	}
	return problems
}

// settings returns the options of the model and which of them it manages: an option that is null is not managed, nothing is written for it.
// ok is false if one of them is unknown (the plan of a value that is only known after another resource was applied).
func (data SecurityProfile) settings() (s securityProfileSettings, m securityProfileManaged, ok bool) {
	if data.SingleSignOn.IsUnknown() || data.Decryption.IsUnknown() || data.DoNotDecryptListId.IsUnknown() || data.SafeSearch.IsUnknown() || data.AiSemanticInspection.IsUnknown() ||
		data.FileInspection.IsUnknown() || data.MalwareAnalytics.IsUnknown() || data.BlockedFileTypeIds.IsUnknown() ||
		data.AiSupplyChainProhibitedSuppliers.IsUnknown() || data.AiSupplyChainCodeExecution.IsUnknown() || data.AiSupplyChainCopyleftLicense.IsUnknown() {
		return securityProfileSettings{}, securityProfileManaged{}, false
	}
	m = securityProfileManaged{
		SingleSignOn:         !data.SingleSignOn.IsNull(),
		Decryption:           !data.Decryption.IsNull(),
		SafeSearch:           !data.SafeSearch.IsNull(),
		AiSemanticInspection: !data.AiSemanticInspection.IsNull(),
		FileInspection:       !data.FileInspection.IsNull(),
		MalwareAnalytics:     !data.MalwareAnalytics.IsNull(),
		BlockedFileTypeIds:   !data.BlockedFileTypeIds.IsNull(),

		AiSupplyChainProhibitedSuppliers: !data.AiSupplyChainProhibitedSuppliers.IsNull(),
		AiSupplyChainCodeExecution:       !data.AiSupplyChainCodeExecution.IsNull(),
		AiSupplyChainCopyleftLicense:     !data.AiSupplyChainCopyleftLicense.IsNull(),
	}
	// The list is managed if it is set, and with Enable Decryption, where no list is the list None
	m.List = !data.DoNotDecryptListId.IsNull() || (m.Decryption && data.Decryption.ValueString() == securityProfileDecryptionEnabled)
	s = securityProfileSettings{
		SingleSignOn:         data.SingleSignOn.ValueBool(),
		Decryption:           data.Decryption.ValueString(),
		SafeSearch:           data.SafeSearch.ValueBool(),
		AiSemanticInspection: data.AiSemanticInspection.ValueBool(),
		FileInspection:       data.FileInspection.ValueBool(),
		MalwareAnalytics:     data.MalwareAnalytics.ValueBool(),

		AiSupplyChainProhibitedSuppliers: data.AiSupplyChainProhibitedSuppliers.ValueBool(),
		AiSupplyChainCodeExecution:       data.AiSupplyChainCodeExecution.ValueBool(),
		AiSupplyChainCopyleftLicense:     data.AiSupplyChainCopyleftLicense.ValueBool(),
	}
	if !data.DoNotDecryptListId.IsNull() {
		id := data.DoNotDecryptListId.ValueInt64()
		s.DoNotDecryptListId = &id
	}
	for _, element := range data.BlockedFileTypeIds.Elements() {
		id, isInt := element.(types.Int64)
		if !isInt || id.IsUnknown() || id.IsNull() {
			return securityProfileSettings{}, securityProfileManaged{}, false
		}
		s.BlockedFileTypeIds = append(s.BlockedFileTypeIds, id.ValueInt64())
	}
	s.BlockedFileTypeIds = normalizeFileTypeIds(s.BlockedFileTypeIds)
	return s, m, true
}

// sameOptions is true if the options of both models are the same. An option that is null in one and set in the other is a difference.
func (data SecurityProfile) sameOptions(other SecurityProfile) bool {
	return data.SingleSignOn.Equal(other.SingleSignOn) && data.Decryption.Equal(other.Decryption) && data.DoNotDecryptListId.Equal(other.DoNotDecryptListId) &&
		data.SafeSearch.Equal(other.SafeSearch) && data.AiSemanticInspection.Equal(other.AiSemanticInspection) && data.FileInspection.Equal(other.FileInspection) && data.MalwareAnalytics.Equal(other.MalwareAnalytics) &&
		data.BlockedFileTypeIds.Equal(other.BlockedFileTypeIds) && data.AiSupplyChainProhibitedSuppliers.Equal(other.AiSupplyChainProhibitedSuppliers) &&
		data.AiSupplyChainCodeExecution.Equal(other.AiSupplyChainCodeExecution) && data.AiSupplyChainCopyleftLicense.Equal(other.AiSupplyChainCopyleftLicense)
}

// settingsToValidate returns the options of a configuration for ValidateConfig. A value that is not known yet, and an option that is not set,
// is replaced by one that cannot break any rule (Single Sign-On off, Decryption enabled, no list, File Inspection on, Malware Analytics off, no
// file types), so that a contradiction between known values is found whether or not another option is known or set. A rule between an option
// that is set and one that is not set is checked when the options are applied, against the value that the API stores.
func (data SecurityProfile) settingsToValidate() securityProfileSettings {
	s := securityProfileSettings{
		SingleSignOn:     !data.SingleSignOn.IsNull() && !data.SingleSignOn.IsUnknown() && data.SingleSignOn.ValueBool(),
		Decryption:       securityProfileDecryptionEnabled,
		FileInspection:   data.FileInspection.IsNull() || data.FileInspection.IsUnknown() || data.FileInspection.ValueBool(),
		MalwareAnalytics: !data.MalwareAnalytics.IsNull() && !data.MalwareAnalytics.IsUnknown() && data.MalwareAnalytics.ValueBool(),
	}
	if !data.Decryption.IsNull() && !data.Decryption.IsUnknown() {
		s.Decryption = data.Decryption.ValueString()
	}
	if !data.DoNotDecryptListId.IsNull() && !data.DoNotDecryptListId.IsUnknown() {
		id := data.DoNotDecryptListId.ValueInt64()
		s.DoNotDecryptListId = &id
	}
	if !data.BlockedFileTypeIds.IsNull() && !data.BlockedFileTypeIds.IsUnknown() {
		for _, element := range data.BlockedFileTypeIds.Elements() {
			if id, isInt := element.(types.Int64); isInt && !id.IsUnknown() && !id.IsNull() {
				s.BlockedFileTypeIds = append(s.BlockedFileTypeIds, id.ValueInt64())
			}
		}
	}
	return s
}

// setSettings sets the options of the model. The file types stay an empty set if the model has an empty set and the API has none, and are null
// otherwise, as an Optional set must keep the null or empty value of the configuration.
func (data *SecurityProfile) setSettings(s securityProfileSettings) {
	data.SingleSignOn = types.BoolValue(s.SingleSignOn)
	data.Decryption = types.StringValue(s.Decryption)
	data.DoNotDecryptListId = types.Int64Null()
	if s.DoNotDecryptListId != nil {
		data.DoNotDecryptListId = types.Int64Value(*s.DoNotDecryptListId)
	}
	data.SafeSearch = types.BoolValue(s.SafeSearch)
	data.AiSemanticInspection = types.BoolValue(s.AiSemanticInspection)
	data.FileInspection = types.BoolValue(s.FileInspection)
	data.MalwareAnalytics = types.BoolValue(s.MalwareAnalytics)
	data.AiSupplyChainProhibitedSuppliers = types.BoolValue(s.AiSupplyChainProhibitedSuppliers)
	data.AiSupplyChainCodeExecution = types.BoolValue(s.AiSupplyChainCodeExecution)
	data.AiSupplyChainCopyleftLicense = types.BoolValue(s.AiSupplyChainCopyleftLicense)
	switch {
	case len(s.BlockedFileTypeIds) > 0:
		elements := make([]attr.Value, 0, len(s.BlockedFileTypeIds))
		for _, id := range s.BlockedFileTypeIds {
			elements = append(elements, types.Int64Value(id))
		}
		data.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, elements)
	case !data.BlockedFileTypeIds.IsNull() && !data.BlockedFileTypeIds.IsUnknown() && len(data.BlockedFileTypeIds.Elements()) == 0:
		// an empty set stays an empty set
	default:
		data.BlockedFileTypeIds = types.SetNull(types.Int64Type)
	}
}

// setManagedSettings sets the options that the model manages, the ones that are not null, and leaves the others null. The Do Not Decrypt list is
// managed if it is set and with Enable Decryption, where no list is the list None: it is decided from the values before they are set, so a
// change of the mode outside of Terraform still reads the list that went with the old mode.
func (data *SecurityProfile) setManagedSettings(s securityProfileSettings) {
	listManaged := !data.DoNotDecryptListId.IsNull() || (!data.Decryption.IsNull() && data.Decryption.ValueString() == securityProfileDecryptionEnabled)
	if !data.SingleSignOn.IsNull() {
		data.SingleSignOn = types.BoolValue(s.SingleSignOn)
	}
	if !data.Decryption.IsNull() {
		data.Decryption = types.StringValue(s.Decryption)
	}
	if listManaged {
		data.DoNotDecryptListId = types.Int64Null()
		if s.DoNotDecryptListId != nil {
			data.DoNotDecryptListId = types.Int64Value(*s.DoNotDecryptListId)
		}
	}
	if !data.SafeSearch.IsNull() {
		data.SafeSearch = types.BoolValue(s.SafeSearch)
	}
	if !data.AiSemanticInspection.IsNull() {
		data.AiSemanticInspection = types.BoolValue(s.AiSemanticInspection)
	}
	if !data.FileInspection.IsNull() {
		data.FileInspection = types.BoolValue(s.FileInspection)
	}
	if !data.MalwareAnalytics.IsNull() {
		data.MalwareAnalytics = types.BoolValue(s.MalwareAnalytics)
	}
	if !data.AiSupplyChainProhibitedSuppliers.IsNull() {
		data.AiSupplyChainProhibitedSuppliers = types.BoolValue(s.AiSupplyChainProhibitedSuppliers)
	}
	if !data.AiSupplyChainCodeExecution.IsNull() {
		data.AiSupplyChainCodeExecution = types.BoolValue(s.AiSupplyChainCodeExecution)
	}
	if !data.AiSupplyChainCopyleftLicense.IsNull() {
		data.AiSupplyChainCopyleftLicense = types.BoolValue(s.AiSupplyChainCopyleftLicense)
	}
	if !data.BlockedFileTypeIds.IsNull() {
		switch {
		case len(s.BlockedFileTypeIds) > 0:
			elements := make([]attr.Value, 0, len(s.BlockedFileTypeIds))
			for _, id := range s.BlockedFileTypeIds {
				elements = append(elements, types.Int64Value(id))
			}
			data.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, elements)
		case !data.BlockedFileTypeIds.IsUnknown() && len(data.BlockedFileTypeIds.Elements()) == 0:
			// an empty set stays an empty set
		default:
			data.BlockedFileTypeIds = types.SetNull(types.Int64Type)
		}
	}
}
