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

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Unit test for ValidateConfig of the DLP Email Notification Template: exactly one of `realtime_dlp` and
// `saas_api_dlp` must be `true`. It needs neither a Terraform binary nor an API.
func TestDLPEmailNotificationTemplateValidateConfig(t *testing.T) {
	ctx := context.Background()
	r := &DLPEmailNotificationTemplateResource{}
	schemaResp := resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	unknown := tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)
	null := tftypes.NewValue(tftypes.Bool, nil)
	value := func(v bool) tftypes.Value { return tftypes.NewValue(tftypes.Bool, v) }

	tests := []struct {
		name                    string
		realtimeDlp, saasApiDlp tftypes.Value
		wantError               bool
	}{
		{"realtime only", value(true), null, false},
		{"saas api only", null, value(true), false},
		{"realtime true, saas api false", value(true), value(false), false},
		{"realtime false, saas api true", value(false), value(true), false},
		{"both true", value(true), value(true), true},
		{"both false", value(false), value(false), true},
		{"both null", null, null, true},
		{"realtime false, saas api null", value(false), null, true},
		{"realtime null, saas api false", null, value(false), true},
		{"unknown", unknown, value(true), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attributes := map[string]tftypes.Value{}
			for name, attributeType := range objectType.AttributeTypes {
				attributes[name] = tftypes.NewValue(attributeType, nil)
			}
			attributes["realtime_dlp"] = tt.realtimeDlp
			attributes["saas_api_dlp"] = tt.saasApiDlp
			req := resource.ValidateConfigRequest{Config: tfsdk.Config{
				Schema: schemaResp.Schema,
				Raw:    tftypes.NewValue(objectType, attributes),
			}}
			resp := resource.ValidateConfigResponse{}
			r.ValidateConfig(ctx, req, &resp)
			if got := resp.Diagnostics.HasError(); got != tt.wantError {
				t.Errorf("error = %v, want %v: %v", got, tt.wantError, resp.Diagnostics)
			}
		})
	}
}
