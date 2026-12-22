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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

const accessRuleShareTestResponse = `[
  {"childOrgId": 1, "parentOrgId": 100, "ruleId": 10},
  {"childOrgId": 2, "parentOrgId": 100, "ruleId": 10},
  {"childOrgId": 3, "parentOrgId": 100, "ruleId": 10},
  {"childOrgId": 4, "parentOrgId": 100, "ruleId": 99}
]`

func TestAccessRuleShareFromBody(t *testing.T) {
	ctx := context.Background()
	res := gjson.Parse(accessRuleShareTestResponse)

	data := AccessRuleShare{AccessRuleId: types.StringValue("10")}
	data.fromBody(ctx, res)
	if got := data.childOrganizationIds(ctx); len(got) != 3 {
		t.Errorf("fromBody: expected 3 IDs, got %v", got)
	}

	data = AccessRuleShare{AccessRuleId: types.StringValue("10"), TenantIds: accessRuleShareIdSet([]int64{2, 5})}
	data.fromBodyPartial(ctx, res)
	if got := data.childOrganizationIds(ctx); len(got) != 1 || got[0] != 2 {
		t.Errorf("fromBodyPartial: expected [2], got %v", got)
	}

	data = AccessRuleShare{AccessRuleId: types.StringValue("10"), TenantIds: accessRuleShareIdSet([]int64{4})}
	data.fromBodyPartial(ctx, res)
	if !data.TenantIds.IsNull() {
		t.Errorf("fromBodyPartial: expected null, got %v", data.TenantIds)
	}

	body := data.toBodyShare("unshare", []int64{8359280})
	if body != `{"action":"unshare","childOrganisationIds":[8359280]}` {
		t.Errorf("toBodyShare: got %s", body)
	}
}
