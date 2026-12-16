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
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Unit tests for the schema validators of the Network Tunnel Group that were added for CLSESEN-4505 and CLSESEN-4506.
// They are values that passed the plan and were refused by the API on apply. The validators are taken from the resource schema and run
// on their own, so the tests need neither a Terraform binary nor an API.

func networkTunnelGroupTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	resp := resource.SchemaResponse{}
	(&NetworkTunnelGroupResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", resp.Diagnostics)
	}
	return resp.Schema
}

// ---- bgp_as_number (CLSESEN-4505): 1 to 65536, no leading zero, digits only ------------------------------------------------------

func TestNetworkTunnelGroupBgpAsNumberValidator(t *testing.T) {
	attribute, ok := networkTunnelGroupTestSchema(t).Attributes["bgp_as_number"].(schema.StringAttribute)
	if !ok {
		t.Fatal("bgp_as_number is not a string attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("bgp_as_number has no validator")
	}

	validate := func(value types.String) bool {
		resp := validator.StringResponse{}
		for _, v := range attribute.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("bgp_as_number"), ConfigValue: value}, &resp)
		}
		return !resp.Diagnostics.HasError()
	}

	valid := []string{
		"1", "9", "10", "99", "100", "999", "1000", "9999", // one to four digits
		"10000", "19999", "50000", "59999", // five digits starting with 1 to 5
		"60000", "64999", // 6xxxx up to 64999
		"65000", "65499", "65500", "65529", // 65xxx below 65530
		"65530", "65535", "65536", // the upper end
	}
	for _, value := range valid {
		t.Run("valid "+value, func(t *testing.T) {
			if !validate(types.StringValue(value)) {
				t.Errorf("%q must be accepted", value)
			}
		})
	}

	invalid := map[string]string{
		"":           "empty",
		"0":          "zero is not an AS number",
		"00":         "zeros only",
		"01":         "leading zero",
		"0100":       "leading zero",
		"65537":      "just above the upper end",
		"65540":      "above the upper end",
		"65600":      "above the upper end",
		"66000":      "above the upper end",
		"70000":      "above the upper end",
		"99999":      "five digits above the upper end",
		"100000":     "six digits",
		"4200000000": "4 byte AS numbers are not supported",
		"-1":         "negative",
		"+1":         "sign",
		"1.5":        "decimal",
		"64512.1":    "asdot notation",
		"12a":        "letters",
		"AS65000":    "prefix",
		" 65000":     "leading space",
		"65000 ":     "trailing space",
		"65000\n":    "trailing newline",
		"6 5000":     "inner space",
	}
	for value, why := range invalid {
		t.Run(fmt.Sprintf("invalid %q (%s)", value, why), func(t *testing.T) {
			if validate(types.StringValue(value)) {
				t.Errorf("%q must be refused: %s", value, why)
			}
		})
	}

	t.Run("null and unknown are not validated", func(t *testing.T) {
		if !validate(types.StringNull()) {
			t.Error("a value that is not set must pass")
		}
		if !validate(types.StringUnknown()) {
			t.Error("a value that is not known yet must pass")
		}
	})
}

// ---- bgp_multihop_ip_ranges (CLSESEN-4506): at least 1 and at most 20 entries ----------------------------------------------------

func TestNetworkTunnelGroupBgpMultihopIpRangesValidator(t *testing.T) {
	attribute, ok := networkTunnelGroupTestSchema(t).Attributes["bgp_multihop_ip_ranges"].(schema.SetAttribute)
	if !ok {
		t.Fatal("bgp_multihop_ip_ranges is not a set attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("bgp_multihop_ip_ranges has no validator")
	}

	ranges := func(count int) types.Set {
		elements := make([]attr.Value, count)
		for i := range elements {
			elements[i] = types.StringValue(fmt.Sprintf("10.%d.0.0/16", i))
		}
		return types.SetValueMust(types.StringType, elements)
	}
	validate := func(value types.Set) (valid bool, diagnostics string) {
		resp := validator.SetResponse{}
		for _, v := range attribute.Validators {
			v.ValidateSet(context.Background(), validator.SetRequest{Path: path.Root("bgp_multihop_ip_ranges"), ConfigValue: value}, &resp)
		}
		return !resp.Diagnostics.HasError(), fmt.Sprint(resp.Diagnostics)
	}

	for _, count := range []int{1, 2, 10, 19, 20} {
		t.Run(fmt.Sprintf("%d entries are accepted", count), func(t *testing.T) {
			if ok, diagnostics := validate(ranges(count)); !ok {
				t.Errorf("%d entries must be accepted: %s", count, diagnostics)
			}
		})
	}

	for _, count := range []int{0, 21, 22, 50} {
		t.Run(fmt.Sprintf("%d entries are refused", count), func(t *testing.T) {
			if ok, _ := validate(ranges(count)); ok {
				t.Errorf("%d entries must be refused", count)
			}
		})
	}

	t.Run("an empty set is refused on its own, not only through the size", func(t *testing.T) {
		resp := validator.SetResponse{}
		attribute.Validators[0].ValidateSet(context.Background(), validator.SetRequest{Path: path.Root("bgp_multihop_ip_ranges"), ConfigValue: ranges(0)}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Error("the minimum of 1 must refuse an empty set")
		}
	})

	t.Run("null and unknown are not validated", func(t *testing.T) {
		if ok, diagnostics := validate(types.SetNull(types.StringType)); !ok {
			t.Errorf("a value that is not set must pass: %s", diagnostics)
		}
		if ok, diagnostics := validate(types.SetUnknown(types.StringType)); !ok {
			t.Errorf("a value that is not known yet must pass: %s", diagnostics)
		}
	})
}
