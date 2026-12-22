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
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
)

// Section below is generated&owned by "gen/generator.go". //template:begin types

type Identities struct {
	IdentityType   types.String               `tfsdk:"identity_type"`
	Search         types.String               `tfsdk:"search"`
	IncludeDeleted types.Bool                 `tfsdk:"include_deleted"`
	Items          map[string]IdentitiesItems `tfsdk:"items"`
}

type IdentitiesItems struct {
	Id      types.Int64  `tfsdk:"id"`
	Label   types.String `tfsdk:"label"`
	TypeId  types.Int64  `tfsdk:"type_id"`
	Deleted types.Bool   `tfsdk:"deleted"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data Identities) getPath() string {
	return fmt.Sprintf("/reports/v2/identities?identitytypes=%v", url.QueryEscape(data.IdentityType.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge

// End of section. //template:end toBodyPatchMerge

// identityUserEmailRegex matches a trailing `(<email>)` of a user label, e.g.
// `Jane Smith (jsmith) (jane.smith@example.com)` or `Jane Smith (jane.smith@example.com)`.
var identityUserEmailRegex = regexp.MustCompile(`\(([^()\s]+@[^()\s]+)\)\s*$`)

// identityADGroupRegex matches a trailing `(<domain>\<name>)` of an Active Directory group
// label, e.g. `MyGroup (corp\MyGroup)`.
var identityADGroupRegex = regexp.MustCompile(`\(([^()\\\s]+\\[^()\\]+)\)\s*$`)

// identityKey returns the `items` key of an identity: the email address of a
// `directory_user`, `<domain>\<name>` of an Active Directory `directory_group`,
// otherwise (and if these cannot be determined) the label itself.
func identityKey(identityType, label string) string {
	switch identityType {
	case "directory_user":
		if m := identityUserEmailRegex.FindStringSubmatch(label); m != nil {
			return m[1]
		}
	case "directory_group":
		if m := identityADGroupRegex.FindStringSubmatch(label); m != nil {
			return m[1]
		}
	}
	return label
}

// fromBody fills the configured `items`. Keys are matched case-insensitively
// against the identity key (see identityKey), then against the label.
// Items not found are removed.
func (data *Identities) fromBody(ctx context.Context, res gjson.Result) {
	data.IncludeDeleted = types.BoolValue(false)
	identityType := data.IdentityType.ValueString()
	// Build lookup maps for O(1) access, the first identity is kept
	itemsByKey := make(map[string]gjson.Result)
	itemsByLabel := make(map[string]gjson.Result)
	res.ForEach(func(_, v gjson.Result) bool {
		label := v.Get("label").String()
		if label == "" {
			return true
		}
		if key := strings.ToLower(identityKey(identityType, label)); !itemsByKey[key].Exists() {
			itemsByKey[key] = v
		}
		if key := strings.ToLower(label); !itemsByLabel[key].Exists() {
			itemsByLabel[key] = v
		}
		return true
	})
	for k := range data.Items {
		parent := &data
		data := (*parent).Items[k]
		res, found := itemsByKey[strings.ToLower(k)]
		if !found {
			res, found = itemsByLabel[strings.ToLower(k)]
		}
		if !found {
			tflog.Debug(ctx, fmt.Sprintf("subresource not found, removing: name=%v", k))
			delete((*parent).Items, k)
			continue
		}
		if value := res.Get("id"); value.Exists() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("label"); value.Exists() {
			data.Label = types.StringValue(value.String())
		} else {
			data.Label = types.StringNull()
		}
		if value := res.Get("type.id"); value.Exists() {
			data.TypeId = types.Int64Value(value.Int())
		} else {
			data.TypeId = types.Int64Null()
		}
		if value := res.Get("deleted"); value.Exists() {
			data.Deleted = types.BoolValue(value.Bool())
		} else {
			data.Deleted = types.BoolNull()
		}
		(*parent).Items[k] = data
	}
}

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
