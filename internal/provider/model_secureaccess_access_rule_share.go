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

import (
	"context"
	"net/url"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Section below is generated&owned by "gen/generator.go". //template:begin types

type AccessRuleShare struct {
	Id           types.String `tfsdk:"id"`
	AccessRuleId types.String `tfsdk:"access_rule_id"`
	TenantIds    types.Set    `tfsdk:"tenant_ids"`
}

// End of section. //template:end types

func (data AccessRuleShare) getPath() string {
	return "/policies/v2/rules/" + url.PathEscape(data.AccessRuleId.ValueString()) + "/tenants"
}

// toBodyShare builds the body to share (action `share`) or unshare (action `unshare`) the rule with the child organizations
func (data AccessRuleShare) toBodyShare(action string, childOrganizationIds []int64) string {
	body := ""
	body, _ = sjson.Set(body, "action", action)
	body, _ = sjson.Set(body, "childOrganisationIds", childOrganizationIds)
	return body
}

// childOrganizationIds returns the configured child organization IDs
func (data AccessRuleShare) childOrganizationIds(ctx context.Context) []int64 {
	var values []int64
	if !data.TenantIds.IsNull() && !data.TenantIds.IsUnknown() {
		data.TenantIds.ElementsAs(ctx, &values, false)
	}
	return values
}

// sharedChildOrganizationIds returns the child organization IDs the rule is shared with, from the list of shares
func (data AccessRuleShare) sharedChildOrganizationIds(res gjson.Result) []int64 {
	var ids []int64
	for _, v := range res.Array() {
		if ruleId := v.Get("ruleId"); ruleId.Exists() && ruleId.String() != data.AccessRuleId.ValueString() {
			continue
		}
		if id := v.Get("childOrgId"); id.Exists() && !slices.Contains(ids, id.Int()) {
			ids = append(ids, id.Int())
		}
	}
	return ids
}

func accessRuleShareIdSet(ids []int64) types.Set {
	if len(ids) == 0 {
		return types.SetNull(types.Int64Type)
	}
	values := make([]attr.Value, len(ids))
	for i, id := range ids {
		values[i] = types.Int64Value(id)
	}
	return types.SetValueMust(types.Int64Type, values)
}

// fromBody reads all child organization IDs the rule is shared with
func (data *AccessRuleShare) fromBody(ctx context.Context, res gjson.Result) {
	data.TenantIds = accessRuleShareIdSet(data.sharedChildOrganizationIds(res))
}

// fromBodyPartial reads only the managed child organization IDs (present in state) the rule is still shared with,
// shares not managed by this resource are ignored
func (data *AccessRuleShare) fromBodyPartial(ctx context.Context, res gjson.Result) {
	shared := data.sharedChildOrganizationIds(res)
	var ids []int64
	for _, id := range data.childOrganizationIds(ctx) {
		if slices.Contains(shared, id) {
			ids = append(ids, id)
		}
	}
	data.TenantIds = accessRuleShareIdSet(ids)
}

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *AccessRuleShare) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
