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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func privateResourceTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var schemaResp resource.SchemaResponse
	NewPrivateResourceResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	return schemaResp.Schema
}

func privateResourceStringSet(values ...string) types.Set {
	elems := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}
	return types.SetValueMust(types.StringType, elems)
}

func privateResourceTestModel(protocols []string, includeBrowser bool) PrivateResource {
	ecm := []PrivateResourceEndpointConnectionMethods{{
		Type:                      types.StringValue("client"),
		ClientReachableAddresses:  privateResourceStringSet("10.80.0.0/24"),
		BrowserExternalFqdnPrefix: types.StringNull(),
		BrowserExternalFqdn:       types.StringNull(),
		BrowserProtocol:           types.StringNull(),
		BrowserSni:                types.StringNull(),
		BrowserSslVerification:    types.BoolNull(),
	}}
	if includeBrowser {
		ecm = append(ecm, PrivateResourceEndpointConnectionMethods{
			Type:                      types.StringValue("browser"),
			ClientReachableAddresses:  types.SetNull(types.StringType),
			BrowserExternalFqdnPrefix: types.StringNull(),
			BrowserExternalFqdn:       types.StringNull(),
			BrowserProtocol:           types.StringValue("HTTPS"),
			BrowserSni:                types.StringNull(),
			BrowserSslVerification:    types.BoolValue(true),
		})
	}

	protocolsAndPorts := make([]PrivateResourceAddressesProtocolsAndPorts, 0, len(protocols))
	for _, p := range protocols {
		port := "443"
		if p == "SSH" {
			port = "22"
		}
		protocolsAndPorts = append(protocolsAndPorts, PrivateResourceAddressesProtocolsAndPorts{
			Protocol: types.StringValue(p),
			Ports:    types.StringValue(port),
		})
	}

	return PrivateResource{
		Id:                        types.StringValue("1"),
		Name:                      types.StringValue("private-resource-test"),
		Description:               types.StringNull(),
		CertificateId:             types.Int64Null(),
		DnsServerId:               types.Int64Null(),
		EndpointConnectionMethods: ecm,
		Addresses: []PrivateResourceAddresses{{
			Addresses:         privateResourceStringSet("192.168.1.0/24"),
			ProtocolsAndPorts: protocolsAndPorts,
		}},
	}
}

func privateResourceTestState(t *testing.T, s schema.Schema, model PrivateResource) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	if diags := state.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return state
}

func privateResourceValidateDiags(t *testing.T, model PrivateResource) diag.Diagnostics {
	t.Helper()
	ctx := context.Background()
	s := privateResourceTestSchema(t)
	state := privateResourceTestState(t, s, model)
	resp := resource.ValidateConfigResponse{}
	(&PrivateResourceResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)
	return resp.Diagnostics
}

func TestPrivateResourceValidateConfigWithoutBrowserAllowsAnyProtocol(t *testing.T) {
	diags := privateResourceValidateDiags(t, privateResourceTestModel([]string{"TCP"}, false))
	if len(diags) != 0 {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestPrivateResourceValidateConfigBrowserAllowsRestrictedProtocols(t *testing.T) {
	diags := privateResourceValidateDiags(t, privateResourceTestModel([]string{"HTTP/HTTPS", "SSH", "RDP-TCP"}, true))
	if len(diags) != 0 {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestPrivateResourceValidateConfigBrowserRejectsOtherProtocols(t *testing.T) {
	diags := privateResourceValidateDiags(t, privateResourceTestModel([]string{"TCP", "UDP"}, true))

	if !diags.HasError() {
		t.Fatalf("expected validation errors, got none")
	}
	if len(diags) != 2 {
		t.Fatalf("expected 2 diagnostics, got %d: %v", len(diags), diags)
	}

	wantPaths := []path.Path{
		path.Root("addresses").AtListIndex(0).AtName("protocols_and_ports").AtListIndex(0).AtName("protocol"),
		path.Root("addresses").AtListIndex(0).AtName("protocols_and_ports").AtListIndex(1).AtName("protocol"),
	}

	for i, d := range diags {
		if d.Summary() != "Invalid Protocol for Browser Endpoint Connection Method" {
			t.Errorf("diagnostic %d summary = %q", i, d.Summary())
		}
		withPath, ok := d.(diag.DiagnosticWithPath)
		if !ok || !withPath.Path().Equal(wantPaths[i]) {
			t.Errorf("diagnostic %d not attached to expected path: %#v", i, d)
		}
	}
}
