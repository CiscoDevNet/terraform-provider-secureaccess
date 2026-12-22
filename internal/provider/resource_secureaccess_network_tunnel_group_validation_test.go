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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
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

func TestNetworkTunnelGroupBgpAsNumberValidator(t *testing.T) {
	attribute, ok := networkTunnelGroupTestSchema(t).Attributes["bgp_as_number"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("bgp_as_number is not an int64 attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("bgp_as_number has no validator")
	}
	check := func(value types.Int64) bool {
		resp := validator.Int64Response{}
		for _, v := range attribute.Validators {
			v.ValidateInt64(context.Background(), validator.Int64Request{Path: path.Root("bgp_as_number"), ConfigValue: value}, &resp)
		}
		return !resp.Diagnostics.HasError()
	}
	for _, n := range []int64{1, 64512, 65000, 65535, 65536} {
		if !check(types.Int64Value(n)) {
			t.Errorf("%d must be accepted", n)
		}
	}
	for _, n := range []int64{0, -1, 65537, 131072, 4294967295} {
		if check(types.Int64Value(n)) {
			t.Errorf("%d must be refused", n)
		}
	}
	if !check(types.Int64Null()) || !check(types.Int64Unknown()) {
		t.Error("null and unknown must not be validated")
	}
}

func TestNetworkTunnelGroupAsNumberIsSentAsString(t *testing.T) {
	ctx := context.Background()
	data := NetworkTunnelGroup{BgpAsNumber: types.Int64Value(65000)}
	body := data.adjustBody(ctx, data.toBody(ctx, NetworkTunnelGroup{}))
	got := gjson.Get(body, "routing.data.asNumber")
	if got.Type != gjson.String || got.String() != "65000" {
		t.Fatalf("asNumber must be the string \"65000\", got %s %q", got.Type, got.Raw)
	}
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

func networkTunnelGroupValidateConfigModel() NetworkTunnelGroup {
	return NetworkTunnelGroup{
		Id:                        types.StringNull(),
		Name:                      types.StringValue("ntg-validate"),
		DeviceType:                types.StringValue("ASA"),
		Region:                    types.StringValue("us-east-1"),
		BackupRegion:              types.StringNull(),
		TunnelIdFormatEmail:       types.StringNull(),
		TunnelIdFormatIpAddresses: types.ListNull(types.StringType),
		PresharedKey:              types.StringValue("Abcdefgh12345678"),
		RoutingType:               types.StringValue("static"),
		StaticNetworkCidrs:        types.SetNull(types.StringType),
		BgpAsNumber:               types.Int64Null(),
		BgpMultihopCount:          types.Int64Null(),
		BgpMultihopIpRanges:       types.SetNull(types.StringType),
		BgpPeeringTypes:           types.SetNull(types.StringType),
		BgpOverrideSummarization:  types.BoolNull(),
		Ipv6Routing:               types.BoolNull(),
		NatSourceCsaToSiteCidr:    types.StringNull(),
		NatDestinationMappings:    nil,
		Hubs:                      types.ListNull(types.ObjectType{AttrTypes: NetworkTunnelGroupHubsAttrTypes}),
	}
}

func networkTunnelGroupValidateConfigDiagnostics(t *testing.T, model NetworkTunnelGroup) diag.Diagnostics {
	t.Helper()
	ctx := context.Background()
	s := networkTunnelGroupTestSchema(t)
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("state.Set: %v", diags)
	}
	resp := resource.ValidateConfigResponse{}
	(&NetworkTunnelGroupResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)
	return resp.Diagnostics
}

func TestNetworkTunnelGroupValidateConfigTunnelIdFormatsMutuallyExclusive(t *testing.T) {
	model := networkTunnelGroupValidateConfigModel()
	model.TunnelIdFormatEmail = types.StringValue("branch-a")
	model.TunnelIdFormatIpAddresses = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.1"), types.StringValue("10.0.0.2")})

	diags := networkTunnelGroupValidateConfigDiagnostics(t, model)
	if !diags.HasError() || len(diags) != 1 {
		t.Fatalf("expected one validation error, got %v", diags)
	}
	if diags[0].Summary() != "Invalid Attribute Combination" {
		t.Errorf("unexpected summary: %q", diags[0].Summary())
	}
	withPath, ok := diags[0].(diag.DiagnosticWithPath)
	if !ok || !withPath.Path().Equal(path.Root("tunnel_id_format_ip_addresses")) {
		t.Errorf("error must be attached to tunnel_id_format_ip_addresses: %#v", diags[0])
	}
}

func TestNetworkTunnelGroupValidateConfigAwsS2SVpnRejectsBackupRegionAndEmailTunnelId(t *testing.T) {
	model := networkTunnelGroupValidateConfigModel()
	model.DeviceType = types.StringValue("AWS S2S VPN")
	model.BackupRegion = types.StringValue("us-west-2")
	model.TunnelIdFormatEmail = types.StringValue("branch-a")

	diags := networkTunnelGroupValidateConfigDiagnostics(t, model)
	if !diags.HasError() || len(diags) != 2 {
		t.Fatalf("expected two validation errors, got %v", diags)
	}

	wantPaths := []path.Path{path.Root("backup_region"), path.Root("tunnel_id_format_email")}
	for i, d := range diags {
		if d.Summary() != "Invalid Attribute Combination" {
			t.Errorf("diagnostic %d summary = %q", i, d.Summary())
		}
		withPath, ok := d.(diag.DiagnosticWithPath)
		if !ok || !withPath.Path().Equal(wantPaths[i]) {
			t.Errorf("diagnostic %d unexpected path: %#v", i, d)
		}
	}
}

func TestNetworkTunnelGroupValidateConfigAwsS2SVpnWithIpTunnelIdPasses(t *testing.T) {
	model := networkTunnelGroupValidateConfigModel()
	model.DeviceType = types.StringValue("AWS S2S VPN")
	model.TunnelIdFormatIpAddresses = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.1"), types.StringValue("10.0.0.2")})

	diags := networkTunnelGroupValidateConfigDiagnostics(t, model)
	if len(diags) != 0 {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}
