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
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestResourceConnectorGroupToBodyPatch(t *testing.T) {
	ids := func(values ...int64) types.Set {
		elements := make([]attr.Value, 0, len(values))
		for _, v := range values {
			elements = append(elements, types.Int64Value(v))
		}
		return types.SetValueMust(types.Int64Type, elements)
	}
	base := func() ResourceConnectorGroup {
		return ResourceConnectorGroup{
			Id:                 types.StringValue("123"),
			Name:               types.StringValue("group"),
			Region:             types.StringValue("us-west-2"),
			Environment:        types.StringValue("aws"),
			DnsServers:         []ResourceConnectorGroupDnsServers{{Domains: types.StringValue("example.com"), DnsServerId: types.Int64Value(1)}},
			PrivateResourceIds: ids(10),
		}
	}
	for _, tc := range []struct {
		name     string
		plan     func(*ResourceConnectorGroup)
		state    func(*ResourceConnectorGroup)
		expected string
	}{
		{
			name:     "no change",
			expected: "",
		},
		{
			name:     "changed attribute is replaced",
			plan:     func(d *ResourceConnectorGroup) { d.Name = types.StringValue("renamed") },
			expected: `[{"op":"replace","path":"/name","value":"renamed"}]`,
		},
		{
			name: "requires_replace attributes are never sent",
			plan: func(d *ResourceConnectorGroup) {
				d.Region = types.StringValue("eu-central-1")
				d.Environment = types.StringValue("azure")
			},
			expected: "",
		},
		{
			name:     "attribute added to configuration is replaced",
			state:    func(d *ResourceConnectorGroup) { d.PrivateResourceIds = types.SetNull(types.Int64Type) },
			expected: `[{"op":"replace","path":"/resourceIds","value":[10]}]`,
		},
		{
			name:     "attribute removed from configuration is left unchanged",
			plan:     func(d *ResourceConnectorGroup) { d.PrivateResourceIds = types.SetNull(types.Int64Type) },
			expected: "",
		},
		{
			name: "nested list is replaced as a whole",
			plan: func(d *ResourceConnectorGroup) {
				d.DnsServers = append(d.DnsServers, ResourceConnectorGroupDnsServers{Domains: types.StringValue("example.org"), DnsServerId: types.Int64Value(2)})
			},
			expected: `[{"op":"replace","path":"/forwardDNS","value":[{"domains":"example.com","dnsResourceId":1},{"domains":"example.org","dnsResourceId":2}]}]`,
		},
		{
			name: "several changes are sent in one body",
			plan: func(d *ResourceConnectorGroup) {
				d.Name = types.StringValue("renamed")
				d.PrivateResourceIds = ids(11)
			},
			expected: `[{"op":"replace","path":"/name","value":"renamed"},{"op":"replace","path":"/resourceIds","value":[11]}]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, state := base(), base()
			if tc.plan != nil {
				tc.plan(&plan)
			}
			if tc.state != nil {
				tc.state(&state)
			}
			body := plan.toBodyPatch(context.Background(), state)
			if tc.expected == "" || body == "" {
				if body != tc.expected {
					t.Fatalf("expected %q, got %q", tc.expected, body)
				}
				return
			}
			var got, want any
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("invalid JSON %q: %v", body, err)
			}
			if err := json.Unmarshal([]byte(tc.expected), &want); err != nil {
				t.Fatalf("invalid expected JSON %q: %v", tc.expected, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("expected %s, got %s", tc.expected, body)
			}
		})
	}
}
