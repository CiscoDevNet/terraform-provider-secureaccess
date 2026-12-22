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

// Manual unit tests (no API needed) of the `items` keys of the Identities data source,
// derived from the identity labels by identityKey() and matched by fromBody().

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

func TestIdentityKey(t *testing.T) {
	tests := []struct {
		name         string
		identityType string
		label        string
		want         string
	}{
		{"user with username and email", "directory_user", "Jane Smith (jsmith) (jane.smith@example.com)", "jane.smith@example.com"},
		{"user with email", "directory_user", "Jane Smith (jane.smith@example.com)", "jane.smith@example.com"},
		{"user with UPN", "directory_user", "Jane Smith (jsmith@corp.example.com)", "jsmith@corp.example.com"},
		{"user without email", "directory_user", "Jane Smith (jsmith)", "Jane Smith (jsmith)"},
		{"user plain name", "directory_user", "Jane Smith", "Jane Smith"},
		{"deleted user keeps label", "directory_user", "Jane Smith (jane.smith@example.com) (deleted)", "Jane Smith (jane.smith@example.com) (deleted)"},
		{"AD group", "directory_group", `MyGroup (corp\MyGroup)`, `corp\MyGroup`},
		{"AD group with spaces", "directory_group", `Domain Users (corp\Domain Users)`, `corp\Domain Users`},
		{"plain group", "directory_group", "rchrabas-01", "rchrabas-01"},
		{"plain group with brackets", "directory_group", "Sales (EMEA)", "Sales (EMEA)"},
		{"plain group with email in brackets", "directory_group", "Sales (sales@example.com)", "Sales (sales@example.com)"},
		{"other type with email", "saml_user", "Jane Smith (jane.smith@example.com)", "Jane Smith (jane.smith@example.com)"},
		{"other type with domain", "gsuite_group", `MyGroup (corp\MyGroup)`, `MyGroup (corp\MyGroup)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := identityKey(tt.identityType, tt.label); got != tt.want {
				t.Errorf("identityKey(%q, %q) = %q, want %q", tt.identityType, tt.label, got, tt.want)
			}
		})
	}
}

func TestIdentitiesFromBody(t *testing.T) {
	res := gjson.Parse(`[
		{"id": 1, "type": {"id": 7}, "label": "Jane Smith (jsmith) (jane.smith@example.com)", "deleted": false},
		{"id": 2, "type": {"id": 7}, "label": "John Doe (john.doe@example.com)", "deleted": false},
		{"id": 3, "type": {"id": 7}, "label": "No Email (noemail)", "deleted": false}
	]`)
	data := Identities{
		IdentityType: types.StringValue("directory_user"),
		Items: map[string]IdentitiesItems{
			"JANE.SMITH@example.com":          {}, // key, case-insensitive
			"John Doe (john.doe@example.com)": {}, // full label
			"No Email (noemail)":              {}, // key falls back to label
			"Jane Smith":                      {}, // display name only, not found
			"missing@example.com":             {}, // not found
		},
	}
	data.fromBody(context.Background(), res)

	want := map[string]int64{"JANE.SMITH@example.com": 1, "John Doe (john.doe@example.com)": 2, "No Email (noemail)": 3}
	if len(data.Items) != len(want) {
		t.Fatalf("got %d items %v, want %d", len(data.Items), data.Items, len(want))
	}
	for k, id := range want {
		item, ok := data.Items[k]
		if !ok {
			t.Errorf("item %q missing", k)
			continue
		}
		if item.Id.ValueInt64() != id {
			t.Errorf("item %q: id = %d, want %d", k, item.Id.ValueInt64(), id)
		}
		if item.Label.IsNull() || item.Label.ValueString() == "" {
			t.Errorf("item %q: label not set", k)
		}
	}
	if got := data.Items["JANE.SMITH@example.com"].Label.ValueString(); got != "Jane Smith (jsmith) (jane.smith@example.com)" {
		t.Errorf("label = %q", got)
	}
}
