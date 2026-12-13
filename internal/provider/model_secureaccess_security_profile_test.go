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

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// TestSecurityProfileAdjustBody checks the two things that adjustBody decides. A Create (no ID yet) keeps the body, as the POST needs the fixed
// values, and adds the system-provided Content Category List `aupSettingGroupId` 9 if the body has none. An Update removes `id` and the fixed
// values `bundleTypeId` and `priority`, keeps `aupSettingGroupId` if there is one (it is only there if `content_category_list_id` changed) and keeps
// everything else. The bodies are literals, the ids are made up.
func TestSecurityProfileAdjustBody(t *testing.T) {
	const create = `{"bundleTypeId":2,"priority":0,"name":"my_security_profile","securitySettingGroupId":11,"landerSettingGroupId":33}`
	const createWithList = `{"bundleTypeId":2,"priority":0,"aupSettingGroupId":500,"name":"my_security_profile","securitySettingGroupId":11,"landerSettingGroupId":33}`

	tests := []struct {
		name string
		id   types.String
		body string
		want string
	}{
		{"update removes id and the fixed values", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"landerSettingGroupId":44}`, `{"landerSettingGroupId":44}`},
		{"update keeps the attributes that changed", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"securitySettingGroupId":12,"landerSettingGroupId":44}`, `{"securitySettingGroupId":12,"landerSettingGroupId":44}`},
		{"update keeps a name that changed", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"name":"my_security_profile_renamed"}`, `{"name":"my_security_profile_renamed"}`},
		{"update keeps the Content Category List that changed", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"aupSettingGroupId":500}`, `{"aupSettingGroupId":500}`},
		{"update with nothing else is an empty body", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0}`, `{}`},
		{"create without a Content Category List adds the system-provided one", types.StringUnknown(), create, create[:len(create)-1] + `,"aupSettingGroupId":9}`},
		{"create with a null ID adds it too", types.StringNull(), create, create[:len(create)-1] + `,"aupSettingGroupId":9}`},
		{"create with an empty ID adds it too", types.StringValue(""), create, create[:len(create)-1] + `,"aupSettingGroupId":9}`},
		{"create keeps the Content Category List that is set", types.StringUnknown(), createWithList, createWithList},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SecurityProfile{Id: tt.id}.adjustBody(context.Background(), tt.body)
			if got != tt.want {
				t.Errorf("adjustBody() = %s, want %s", got, tt.want)
			}
		})
	}
}

func int64Set(ids ...int64) types.Set {
	elements := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		elements = append(elements, types.Int64Value(id))
	}
	return types.SetValueMust(types.Int64Type, elements)
}

// TestSecurityProfileSettings checks how the options are taken from the model: an option that is null is not managed, the Do Not Decrypt list is
// managed if it is set and with Enable Decryption, a value that is not known yet gives ok = false, the file type ids are a sorted set.
func TestSecurityProfileSettings(t *testing.T) {
	known := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolValue(true), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Value(701), SafeSearch: types.BoolValue(true),
			AiSemanticInspection: types.BoolValue(true), FileInspection: types.BoolValue(true), MalwareAnalytics: types.BoolValue(true), BlockedFileTypeIds: int64Set(18, 16, 22),
			AiSupplyChainProhibitedSuppliers: types.BoolValue(true), AiSupplyChainCodeExecution: types.BoolValue(false), AiSupplyChainCopyleftLicense: types.BoolValue(true)}
	}
	s, m, ok := known().settings()
	want := securityProfileSettings{SingleSignOn: true, Decryption: "enabled", DoNotDecryptListId: idp(701), SafeSearch: true, AiSemanticInspection: true, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18, 22},
		AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCopyleftLicense: true}
	if !ok || !reflect.DeepEqual(s, want) || m != allSecurityProfileOptions {
		t.Errorf("settings() = %+v, %+v, %t, want %+v and every option managed", s, m, ok, want)
	}

	// null options
	nulls := SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
		FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type),
		AiSupplyChainProhibitedSuppliers: types.BoolNull(), AiSupplyChainCodeExecution: types.BoolNull(), AiSupplyChainCopyleftLicense: types.BoolNull()}
	if s, m, ok := nulls.settings(); !ok || !reflect.DeepEqual(s, securityProfileSettings{}) || m != (securityProfileManaged{}) {
		t.Errorf("null options: settings() = %+v, %+v, %t, want nothing managed", s, m, ok)
	}

	// which options are managed
	managedTests := []struct {
		name string
		mod  func(*SecurityProfile)
		want securityProfileManaged
	}{
		{"Enable Decryption without a list manages the list None", func(d *SecurityProfile) { d.Decryption = types.StringValue("enabled") }, securityProfileManaged{Decryption: true, List: true}},
		{"Disable Decryption does not manage the list", func(d *SecurityProfile) { d.Decryption = types.StringValue("disabled") }, securityProfileManaged{Decryption: true}},
		{"a list manages the list", func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Value(701) }, securityProfileManaged{List: true}},
		{"an empty set of file types manages the file types", func(d *SecurityProfile) { d.BlockedFileTypeIds = int64Set() }, securityProfileManaged{BlockedFileTypeIds: true}},
		{"false is managed", func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolValue(false)
			d.SafeSearch = types.BoolValue(false)
			d.FileInspection = types.BoolValue(false)
			d.MalwareAnalytics = types.BoolValue(false)
		}, securityProfileManaged{SingleSignOn: true, SafeSearch: true, FileInspection: true, MalwareAnalytics: true}},
		{"false of an AI Supply Chain Blocking option is managed", func(d *SecurityProfile) { d.AiSupplyChainCodeExecution = types.BoolValue(false) }, securityProfileManaged{AiSupplyChainCodeExecution: true}},
		{"Prohibited Suppliers alone is managed", func(d *SecurityProfile) { d.AiSupplyChainProhibitedSuppliers = types.BoolValue(true) }, securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}},
		{"Copyleft License alone is managed", func(d *SecurityProfile) { d.AiSupplyChainCopyleftLicense = types.BoolValue(true) }, securityProfileManaged{AiSupplyChainCopyleftLicense: true}},
		{"every AI Supply Chain Blocking option", func(d *SecurityProfile) {
			d.AiSupplyChainProhibitedSuppliers = types.BoolValue(true)
			d.AiSupplyChainCodeExecution = types.BoolValue(false)
			d.AiSupplyChainCopyleftLicense = types.BoolValue(true)
		}, securityProfileManaged{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true}},
	}
	for _, tt := range managedTests {
		t.Run(tt.name, func(t *testing.T) {
			d := nulls
			tt.mod(&d)
			if _, m, ok := d.settings(); !ok || m != tt.want {
				t.Errorf("managed = %+v, %t, want %+v", m, ok, tt.want)
			}
		})
	}

	// the value of every AI Supply Chain Blocking option is its own
	for name, mod := range map[string]struct {
		set  func(*SecurityProfile)
		want securityProfileSettings
	}{
		"Prohibited Suppliers": {func(d *SecurityProfile) { d.AiSupplyChainProhibitedSuppliers = types.BoolValue(true) }, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true}},
		"Code Execution":       {func(d *SecurityProfile) { d.AiSupplyChainCodeExecution = types.BoolValue(true) }, securityProfileSettings{AiSupplyChainCodeExecution: true}},
		"Copyleft License":     {func(d *SecurityProfile) { d.AiSupplyChainCopyleftLicense = types.BoolValue(true) }, securityProfileSettings{AiSupplyChainCopyleftLicense: true}},
	} {
		d := nulls
		mod.set(&d)
		if s, _, ok := d.settings(); !ok || !reflect.DeepEqual(s, mod.want) || s.aiSupplyChain() != mod.want.aiSupplyChain() {
			t.Errorf("%s only: settings() = %+v, %t, want %+v", name, s, ok, mod.want)
		}
	}

	// unknown values
	unknowns := map[string]func(*SecurityProfile){
		"single_sign_on":                       func(d *SecurityProfile) { d.SingleSignOn = types.BoolUnknown() },
		"decryption":                           func(d *SecurityProfile) { d.Decryption = types.StringUnknown() },
		"do_not_decrypt_list_id":               func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Unknown() },
		"safe_search":                          func(d *SecurityProfile) { d.SafeSearch = types.BoolUnknown() },
		"file_inspection":                      func(d *SecurityProfile) { d.FileInspection = types.BoolUnknown() },
		"malware_analytics":                    func(d *SecurityProfile) { d.MalwareAnalytics = types.BoolUnknown() },
		"blocked_file_type_ids":                func(d *SecurityProfile) { d.BlockedFileTypeIds = types.SetUnknown(types.Int64Type) },
		"ai_supply_chain_prohibited_suppliers": func(d *SecurityProfile) { d.AiSupplyChainProhibitedSuppliers = types.BoolUnknown() },
		"ai_supply_chain_code_execution":       func(d *SecurityProfile) { d.AiSupplyChainCodeExecution = types.BoolUnknown() },
		"ai_supply_chain_copyleft_license":     func(d *SecurityProfile) { d.AiSupplyChainCopyleftLicense = types.BoolUnknown() },
		"an unknown element": func(d *SecurityProfile) {
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(16), types.Int64Unknown()})
		},
	}
	for name, mod := range unknowns {
		d := known()
		mod(&d)
		if _, _, ok := d.settings(); ok {
			t.Errorf("%s unknown: settings() has ok = true, want false", name)
		}
	}
}

// TestSecurityProfileSettingsToValidate checks that a value that is not known yet cannot cause an error and does not hide an error between
// the values that are known.
func TestSecurityProfileSettingsToValidate(t *testing.T) {
	configured := func(mod func(*SecurityProfile)) SecurityProfile {
		d := SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
			FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
		mod(&d)
		return d
	}
	problems := func(d SecurityProfile) []string {
		var attributes []string
		for _, p := range securityProfileSettingsProblems(d.settingsToValidate()) {
			attributes = append(attributes, p.Attribute)
		}
		return attributes
	}

	tests := []struct {
		name string
		d    SecurityProfile
		want []string
	}{
		{"nothing set", configured(func(*SecurityProfile) {}), nil},
		{"SSO with Decryption not set is checked when the options are applied", configured(func(d *SecurityProfile) { d.SingleSignOn = types.BoolValue(true) }), nil},
		{"SSO with Disable Decryption", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolValue(true)
			d.Decryption = types.StringValue("disabled")
		}), []string{"decryption"}},
		{"SSO with an unknown Decryption", configured(func(d *SecurityProfile) { d.SingleSignOn = types.BoolValue(true); d.Decryption = types.StringUnknown() }), nil},
		{"SSO with SafeSearch unknown", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolValue(true)
			d.Decryption = types.StringValue("disabled")
			d.SafeSearch = types.BoolUnknown()
		}), []string{"decryption"}},
		{"SSO with an unknown file type element", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolValue(true)
			d.Decryption = types.StringValue("end_user_notification_only")
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Unknown()})
		}), []string{"decryption"}},
		{"an unknown SSO with Disable Decryption", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolUnknown()
			d.Decryption = types.StringValue("disabled")
		}), nil},
		{"a list with Decryption not set is checked when the options are applied", configured(func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Value(701) }), nil},
		{"a list with Disable Decryption", configured(func(d *SecurityProfile) {
			d.DoNotDecryptListId = types.Int64Value(701)
			d.Decryption = types.StringValue("disabled")
		}), []string{"do_not_decrypt_list_id"}},
		{"an unknown list", configured(func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Unknown() }), nil},
		{"Malware Analytics with File Inspection not set is checked when the options are applied", configured(func(d *SecurityProfile) { d.MalwareAnalytics = types.BoolValue(true) }), nil},
		{"Malware Analytics without File Inspection", configured(func(d *SecurityProfile) {
			d.MalwareAnalytics = types.BoolValue(true)
			d.FileInspection = types.BoolValue(false)
		}), []string{"malware_analytics"}},
		{"Malware Analytics with an unknown File Inspection", configured(func(d *SecurityProfile) {
			d.MalwareAnalytics = types.BoolValue(true)
			d.FileInspection = types.BoolUnknown()
		}), nil},
		{"an unknown Malware Analytics with File Inspection off", configured(func(d *SecurityProfile) {
			d.MalwareAnalytics = types.BoolUnknown()
			d.FileInspection = types.BoolValue(false)
		}), nil},
		{"a file type id of 0 next to an unknown one", configured(func(d *SecurityProfile) {
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(0), types.Int64Unknown()})
		}), []string{"blocked_file_type_ids"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := problems(tt.d); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSecurityProfileSetSettings checks how the options are put into the model: the file types are null or an empty set as the model has it when the
// API has none, and the ids of the API win.
func TestSecurityProfileSetSettings(t *testing.T) {
	tests := []struct {
		name  string
		start types.Set
		api   []int64
		want  types.Set
	}{
		{"an empty set stays empty without ids from the API", int64Set(), nil, int64Set()},
		{"null stays null without ids from the API", types.SetNull(types.Int64Type), nil, types.SetNull(types.Int64Type)},
		{"unknown becomes null without ids from the API", types.SetUnknown(types.Int64Type), nil, types.SetNull(types.Int64Type)},
		{"ids of the API win over an empty set", int64Set(), []int64{16, 18}, int64Set(16, 18)},
		{"ids of the API win over null", types.SetNull(types.Int64Type), []int64{16}, int64Set(16)},
		{"no ids from the API empty a set with ids into null", int64Set(16), nil, types.SetNull(types.Int64Type)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := SecurityProfile{BlockedFileTypeIds: tt.start}
			d.setSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: tt.api})
			if !d.BlockedFileTypeIds.Equal(tt.want) {
				t.Errorf("blocked_file_type_ids = %s, want %s", d.BlockedFileTypeIds, tt.want)
			}
		})
	}

	// a list that the settings do not have is null
	d := SecurityProfile{DoNotDecryptListId: types.Int64Value(701), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	d.setSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled})
	if !d.DoNotDecryptListId.IsNull() || d.Decryption.ValueString() != securityProfileDecryptionDisabled {
		t.Errorf("list = %s, decryption = %s, want null and disabled", d.DoNotDecryptListId, d.Decryption)
	}

	// every AI Supply Chain Blocking option is set from its own value, also false, from null and from the opposite value
	for _, start := range []types.Bool{types.BoolNull(), types.BoolValue(true), types.BoolValue(false)} {
		for _, api := range []securityProfileSettings{
			{AiSupplyChainProhibitedSuppliers: true},
			{AiSupplyChainCodeExecution: true},
			{AiSupplyChainCopyleftLicense: true},
			{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCopyleftLicense: true},
			{},
		} {
			d = SecurityProfile{BlockedFileTypeIds: types.SetNull(types.Int64Type), AiSupplyChainProhibitedSuppliers: start, AiSupplyChainCodeExecution: start, AiSupplyChainCopyleftLicense: start}
			api.Decryption = securityProfileDecryptionDisabled
			d.setSettings(api)
			if !d.AiSupplyChainProhibitedSuppliers.Equal(types.BoolValue(api.AiSupplyChainProhibitedSuppliers)) || !d.AiSupplyChainCodeExecution.Equal(types.BoolValue(api.AiSupplyChainCodeExecution)) ||
				!d.AiSupplyChainCopyleftLicense.Equal(types.BoolValue(api.AiSupplyChainCopyleftLicense)) {
				t.Errorf("start %s, API %+v: AI Supply Chain Blocking = %s, %s, %s", start, api, d.AiSupplyChainProhibitedSuppliers, d.AiSupplyChainCodeExecution, d.AiSupplyChainCopyleftLicense)
			}
		}
	}
}

// TestSecurityProfileSetManagedSettings checks that only the options that the model manages are set from the API: an option that is null stays
// null, the Do Not Decrypt list is read with Enable Decryption, also if it is null there, and a change of the mode outside of Terraform still reads
// the list that went with the old mode.
func TestSecurityProfileSetManagedSettings(t *testing.T) {
	nulls := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
			FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	}
	api := securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true,
		MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18}, AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCopyleftLicense: true}

	// nothing is managed
	d := nulls()
	d.setManagedSettings(api)
	if !d.sameOptions(nulls()) {
		t.Errorf("options that are not managed were set: %+v", d)
	}

	// every option is managed
	d = SecurityProfile{SingleSignOn: types.BoolValue(false), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Value(702), SafeSearch: types.BoolValue(false),
		FileInspection: types.BoolValue(false), MalwareAnalytics: types.BoolValue(false), BlockedFileTypeIds: int64Set(16),
		AiSupplyChainProhibitedSuppliers: types.BoolValue(false), AiSupplyChainCodeExecution: types.BoolValue(true), AiSupplyChainCopyleftLicense: types.BoolValue(false)}
	d.setManagedSettings(api)
	want := SecurityProfile{SingleSignOn: types.BoolValue(true), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Value(701), SafeSearch: types.BoolValue(true),
		FileInspection: types.BoolValue(true), MalwareAnalytics: types.BoolValue(true), BlockedFileTypeIds: int64Set(16, 18),
		AiSupplyChainProhibitedSuppliers: types.BoolValue(true), AiSupplyChainCodeExecution: types.BoolValue(false), AiSupplyChainCopyleftLicense: types.BoolValue(true)}
	if !d.sameOptions(want) {
		t.Errorf("managed options = %+v, want %+v", d, want)
	}

	// only one option is managed
	d = nulls()
	d.SafeSearch = types.BoolValue(false)
	d.setManagedSettings(api)
	want = nulls()
	want.SafeSearch = types.BoolValue(true)
	if !d.sameOptions(want) {
		t.Errorf("only safe_search is managed: %+v", d)
	}

	// only one AI Supply Chain Blocking option is managed, the others stay null
	d = nulls()
	d.AiSupplyChainCopyleftLicense = types.BoolValue(false)
	d.setManagedSettings(api)
	want = nulls()
	want.AiSupplyChainCopyleftLicense = types.BoolValue(true)
	if !d.sameOptions(want) {
		t.Errorf("only ai_supply_chain_copyleft_license is managed: %+v", d)
	}

	// Enable Decryption manages the list None: a list that was attached outside of Terraform is read
	d = nulls()
	d.Decryption = types.StringValue("enabled")
	d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)})
	if d.DoNotDecryptListId.IsNull() || d.DoNotDecryptListId.ValueInt64() != 701 {
		t.Errorf("list = %s, want 701", d.DoNotDecryptListId)
	}

	// a list that was set is read as None when the API has none
	d = nulls()
	d.Decryption = types.StringValue("enabled")
	d.DoNotDecryptListId = types.Int64Value(701)
	d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionEnabled})
	if !d.DoNotDecryptListId.IsNull() {
		t.Errorf("list = %s, want null", d.DoNotDecryptListId)
	}

	// the mode was changed outside of Terraform: the list that went with Enable Decryption is read as None, and the mode is the new one
	d = nulls()
	d.Decryption = types.StringValue("enabled")
	d.DoNotDecryptListId = types.Int64Value(701)
	d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled})
	if !d.DoNotDecryptListId.IsNull() || d.Decryption.ValueString() != securityProfileDecryptionDisabled {
		t.Errorf("list = %s, decryption = %s, want null and disabled", d.DoNotDecryptListId, d.Decryption)
	}

	// a mode that is not enabled does not manage the list, also if the API has Enable Decryption with a list now
	d = nulls()
	d.Decryption = types.StringValue("disabled")
	d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)})
	if d.Decryption.ValueString() != securityProfileDecryptionEnabled || !d.DoNotDecryptListId.IsNull() {
		t.Errorf("decryption = %s, list = %s, want enabled and null", d.Decryption, d.DoNotDecryptListId)
	}

	// without Decryption and without a list the list is not managed
	d = nulls()
	d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)})
	if !d.DoNotDecryptListId.IsNull() {
		t.Errorf("list = %s, want null", d.DoNotDecryptListId)
	}

	// the file types
	fileTypes := []struct {
		name  string
		start types.Set
		api   []int64
		want  types.Set
	}{
		{"null stays null", types.SetNull(types.Int64Type), []int64{16}, types.SetNull(types.Int64Type)},
		{"an empty set stays empty without ids from the API", int64Set(), nil, int64Set()},
		{"ids of the API win over an empty set", int64Set(), []int64{16}, int64Set(16)},
		{"no ids from the API empty a set with ids into null", int64Set(16), nil, types.SetNull(types.Int64Type)},
	}
	for _, tt := range fileTypes {
		t.Run(tt.name, func(t *testing.T) {
			d := nulls()
			d.BlockedFileTypeIds = tt.start
			d.setManagedSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: tt.api})
			if !d.BlockedFileTypeIds.Equal(tt.want) {
				t.Errorf("blocked_file_type_ids = %s, want %s", d.BlockedFileTypeIds, tt.want)
			}
		})
	}
}

// TestSecurityProfileSameOptions checks that an option that is null in one model and set in the other is a difference, and that the order of the
// file types is not.
func TestSecurityProfileSameOptions(t *testing.T) {
	base := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolValue(true), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolValue(false),
			FileInspection: types.BoolValue(true), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: int64Set(16, 18),
			AiSupplyChainProhibitedSuppliers: types.BoolNull(), AiSupplyChainCodeExecution: types.BoolValue(true), AiSupplyChainCopyleftLicense: types.BoolNull()}
	}
	if !base().sameOptions(base()) {
		t.Errorf("the same options are different")
	}
	reordered := base()
	reordered.BlockedFileTypeIds = int64Set(18, 16)
	if !base().sameOptions(reordered) {
		t.Errorf("the order of the file types is a difference")
	}
	changes := map[string]func(*SecurityProfile){
		"single_sign_on":                       func(d *SecurityProfile) { d.SingleSignOn = types.BoolNull() },
		"decryption":                           func(d *SecurityProfile) { d.Decryption = types.StringValue("disabled") },
		"do_not_decrypt_list_id":               func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Value(701) },
		"safe_search":                          func(d *SecurityProfile) { d.SafeSearch = types.BoolValue(true) },
		"file_inspection":                      func(d *SecurityProfile) { d.FileInspection = types.BoolNull() },
		"malware_analytics":                    func(d *SecurityProfile) { d.MalwareAnalytics = types.BoolValue(false) },
		"blocked_file_type_ids":                func(d *SecurityProfile) { d.BlockedFileTypeIds = types.SetNull(types.Int64Type) },
		"an empty set":                         func(d *SecurityProfile) { d.BlockedFileTypeIds = int64Set() },
		"ai_supply_chain_prohibited_suppliers": func(d *SecurityProfile) { d.AiSupplyChainProhibitedSuppliers = types.BoolValue(true) },
		"ai_supply_chain_code_execution":       func(d *SecurityProfile) { d.AiSupplyChainCodeExecution = types.BoolValue(false) },
		"ai_supply_chain_copyleft_license":     func(d *SecurityProfile) { d.AiSupplyChainCopyleftLicense = types.BoolValue(true) },
	}
	for name, mod := range changes {
		other := base()
		mod(&other)
		if base().sameOptions(other) {
			t.Errorf("a change of %s is not a difference", name)
		}
	}
}

// TestSecurityProfileReadPartialAndFull checks that a partial refresh (Read) reads only the options that the state manages and leaves the others
// null, that a full read (import) reads every option, and that both read the type.
func TestSecurityProfileReadPartialAndFull(t *testing.T) {
	ctx := context.Background()
	res := gjson.Parse(`{"bundleTypeId":2,"settingGroupBypassInspectionGroupId":701,` +
		`"policySetting":{"saml":1,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":true,"mcpSemanticInspection":true,"aiSupplyChainCategories":"A00000000000000000000000000000000000000000000000000000"},` +
		`"fileInspectionSetting":{"fileEngines":true,"tgSandbox":true,"fileTypeControlStatus":true,"fileTypeBlockedForDownload":[16,18],"fileTypeBlockedForUpload":[]}}`)
	nulls := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
			FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	}

	// partial refresh: only safe_search is managed
	d := nulls()
	d.SafeSearch = types.BoolValue(false)
	d.fromBodyPartial(ctx, res)
	want := nulls()
	want.SafeSearch = types.BoolValue(true)
	if !d.sameOptions(want) {
		t.Errorf("partial refresh: options = %+v, want only safe_search set to true", d)
	}
	if d.Type.ValueString() != "internet" {
		t.Errorf("partial refresh: type = %s, want internet", d.Type)
	}

	// partial refresh: only one AI Supply Chain Blocking option is managed, a change that was made outside of Terraform is read
	d = nulls()
	d.AiSupplyChainCodeExecution = types.BoolValue(true)
	d.fromBodyPartial(ctx, res)
	want = nulls()
	want.AiSupplyChainCodeExecution = types.BoolValue(false)
	if !d.sameOptions(want) {
		t.Errorf("partial refresh: options = %+v, want only ai_supply_chain_code_execution set to false", d)
	}

	// full read (import): every option
	var imported SecurityProfile
	imported.fromBody(ctx, res)
	full := SecurityProfile{SingleSignOn: types.BoolValue(true), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Value(701), SafeSearch: types.BoolValue(true),
		AiSemanticInspection: types.BoolValue(true), FileInspection: types.BoolValue(true), MalwareAnalytics: types.BoolValue(true), BlockedFileTypeIds: int64Set(16, 18),
		AiSupplyChainProhibitedSuppliers: types.BoolValue(true), AiSupplyChainCodeExecution: types.BoolValue(false), AiSupplyChainCopyleftLicense: types.BoolValue(true)}
	if !imported.sameOptions(full) {
		t.Errorf("full read: options = %+v, want every option read", imported)
	}
	if imported.Type.ValueString() != "internet" {
		t.Errorf("full read: type = %s, want internet", imported.Type)
	}
}

// TestSecurityProfileSameOptionsAiValueChange checks that sameOptions sees a change of the value of an AI Supply Chain Blocking option that is set in
// both models, true to false: Update would otherwise skip the plan and the PUT.
func TestSecurityProfileSameOptionsAiValueChange(t *testing.T) {
	blank := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
			FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type),
			AiSupplyChainProhibitedSuppliers: types.BoolNull(), AiSupplyChainCodeExecution: types.BoolNull(), AiSupplyChainCopyleftLicense: types.BoolNull()}
	}
	for name, set := range map[string]func(*SecurityProfile, types.Bool){
		"prohibited": func(d *SecurityProfile, v types.Bool) { d.AiSupplyChainProhibitedSuppliers = v },
		"code":       func(d *SecurityProfile, v types.Bool) { d.AiSupplyChainCodeExecution = v },
		"copyleft":   func(d *SecurityProfile, v types.Bool) { d.AiSupplyChainCopyleftLicense = v },
	} {
		a, b := blank(), blank()
		set(&a, types.BoolValue(true))
		set(&b, types.BoolValue(false))
		if !a.sameOptions(a) || a.sameOptions(b) || b.sameOptions(a) {
			t.Errorf("%s: true and false are the same options, or an option is not the same as itself", name)
		}
	}
}

// TestSecurityProfileSetManagedSettingsAiValuesDiffer checks that every AI Supply Chain Blocking option is read from its own value, with values that
// differ between the options (a swap of two options that are always the same would not show).
func TestSecurityProfileSetManagedSettingsAiValuesDiffer(t *testing.T) {
	for _, api := range []securityProfileSettings{
		{AiSupplyChainProhibitedSuppliers: true},
		{AiSupplyChainCopyleftLicense: true},
		{AiSupplyChainCodeExecution: true},
		{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true},
		{AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true},
	} {
		api.Decryption = securityProfileDecryptionDisabled
		d := SecurityProfile{BlockedFileTypeIds: types.SetNull(types.Int64Type), AiSupplyChainProhibitedSuppliers: types.BoolValue(!api.AiSupplyChainProhibitedSuppliers),
			AiSupplyChainCodeExecution: types.BoolValue(!api.AiSupplyChainCodeExecution), AiSupplyChainCopyleftLicense: types.BoolValue(!api.AiSupplyChainCopyleftLicense)}
		d.setManagedSettings(api)
		if d.AiSupplyChainProhibitedSuppliers.ValueBool() != api.AiSupplyChainProhibitedSuppliers || d.AiSupplyChainCodeExecution.ValueBool() != api.AiSupplyChainCodeExecution ||
			d.AiSupplyChainCopyleftLicense.ValueBool() != api.AiSupplyChainCopyleftLicense {
			t.Errorf("API %+v: got %s, %s, %s", api, d.AiSupplyChainProhibitedSuppliers, d.AiSupplyChainCodeExecution, d.AiSupplyChainCopyleftLicense)
		}
	}
}

// TestSecurityProfileAdjustBodyPrivate checks that a Create of a `private` profile has the bundle type 5, the Notification Page of the Web UI and
// the system-provided Content Category List, and that an Update of one only keeps what changed.
func TestSecurityProfileAdjustBodyPrivate(t *testing.T) {
	private := func(id types.String) SecurityProfile {
		return SecurityProfile{Id: id, Type: types.StringValue("private")}
	}
	got := private(types.StringUnknown()).adjustBody(context.Background(), `{"bundleTypeId":2,"priority":0,"name":"my_private_profile"}`)
	want := `{"bundleTypeId":5,"priority":0,"name":"my_private_profile","aupSettingGroupId":9,"landerSettingGroupId":4}`
	if !reflect.DeepEqual(gjson.Parse(got).Value(), gjson.Parse(want).Value()) {
		t.Errorf("create: adjustBody() = %s, want %s", got, want)
	}
	got = private(types.StringValue("77")).adjustBody(context.Background(), `{"id":"77","bundleTypeId":2,"priority":0,"name":"my_private_profile_renamed"}`)
	if want := `{"name":"my_private_profile_renamed"}`; got != want {
		t.Errorf("update: adjustBody() = %s, want %s", got, want)
	}
}

// TestSecurityProfileTypeProblems checks what each type allows: `internet` needs the Threat Category and the Notification Page, `private` has none of
// the Internet attributes, and a value that is not known yet is not checked.
func TestSecurityProfileTypeProblems(t *testing.T) {
	internet := func() SecurityProfile {
		return SecurityProfile{Type: types.StringValue("internet"), ThreatCategoryId: types.Int64Value(1), NotificationPageId: types.Int64Value(2)}
	}
	private := func() SecurityProfile { return SecurityProfile{Type: types.StringValue("private")} }
	with := func(d SecurityProfile, edit func(*SecurityProfile)) SecurityProfile { edit(&d); return d }

	tests := []struct {
		name string
		data SecurityProfile
		want []string // attributes with a problem
	}{
		{"internet with both ids", internet(), nil},
		{"internet without the Threat Category", with(internet(), func(d *SecurityProfile) { d.ThreatCategoryId = types.Int64Null() }), []string{"threat_category_id"}},
		{"internet without the Notification Page", with(internet(), func(d *SecurityProfile) { d.NotificationPageId = types.Int64Null() }), []string{"notification_page_id"}},
		{"internet with an id that is not known yet", with(internet(), func(d *SecurityProfile) { d.ThreatCategoryId = types.Int64Unknown() }), nil},
		{"private with its attributes", with(private(), func(d *SecurityProfile) {
			d.FileInspection, d.MalwareAnalytics, d.BlockedFileTypeIds = types.BoolValue(true), types.BoolValue(true), int64Set(16)
		}), nil},
		{"private with the Internet attributes", with(private(), func(d *SecurityProfile) {
			d.ThreatCategoryId, d.NotificationPageId, d.SafeSearch, d.Decryption = types.Int64Value(1), types.Int64Value(2), types.BoolValue(true), types.StringValue("enabled")
		}), []string{"threat_category_id", "notification_page_id", "decryption", "safe_search"}},
		{"private with a value that is not known yet", with(private(), func(d *SecurityProfile) { d.ContentCategoryListId = types.Int64Unknown() }), nil},
		{"the type is not known yet", SecurityProfile{Type: types.StringUnknown(), SafeSearch: types.BoolValue(true)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, problem := range tt.data.typeProblems() {
				got = append(got, problem.Attribute)
			}
			slices.Sort(got)
			want := slices.Clone(tt.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("typeProblems() attributes = %v, want %v", got, want)
			}
		})
	}
}

// TestSecurityProfileReadPrivate checks that a `private` profile reads only its own attributes: the Threat Category, the Content Category List and the
// Notification Page are not attributes of it, and an import does not set the Internet options.
func TestSecurityProfileReadPrivate(t *testing.T) {
	ctx := context.Background()
	res := gjson.Parse(`{"bundleTypeId":5,"securitySettingGroupId":11,"aupSettingGroupId":9,"landerSettingGroupId":4,"settingGroupBypassInspectionGroupId":null,` +
		`"policySetting":{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false,"mcpSemanticInspection":false,"aiSupplyChainCategories":"0"},` +
		`"fileInspectionSetting":{"fileEngines":true,"tgSandbox":false,"fileTypeControlStatus":true,"fileTypeBlockedForDownload":[16,19],"fileTypeBlockedForUpload":[]}}`)

	var imported SecurityProfile
	imported.fromBody(ctx, res)
	if imported.Type.ValueString() != "private" {
		t.Errorf("import: type = %s, want private", imported.Type)
	}
	if !imported.ThreatCategoryId.IsNull() || !imported.ContentCategoryListId.IsNull() || !imported.NotificationPageId.IsNull() {
		t.Errorf("import: the ids of the Web UI must stay null, got %s, %s, %s", imported.ThreatCategoryId, imported.ContentCategoryListId, imported.NotificationPageId)
	}
	if len(imported.typeProblems()) != 0 {
		t.Errorf("import: an imported private profile has attributes that its type does not allow: %v", imported.typeProblems())
	}
	if !imported.FileInspection.ValueBool() || imported.MalwareAnalytics.ValueBool() || !imported.BlockedFileTypeIds.Equal(int64Set(16, 19)) {
		t.Errorf("import: options = %+v, want File Inspection on, Malware Analytics off and the file types 16 and 19", imported)
	}

	// a refresh reads the options that are set and nothing else
	d := SecurityProfile{Type: types.StringValue("private"), Name: types.StringValue("x"), FileInspection: types.BoolValue(false), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	d.fromBodyPartial(ctx, res)
	if !d.FileInspection.ValueBool() || !d.BlockedFileTypeIds.IsNull() || !d.MalwareAnalytics.IsNull() || !d.ThreatCategoryId.IsNull() {
		t.Errorf("refresh: got %+v, want only File Inspection read (true)", d)
	}
}
