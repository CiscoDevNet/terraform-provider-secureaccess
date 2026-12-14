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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type RegisteredNetwork struct {
	Id               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Status           types.String `tfsdk:"status"`
	IsDynamic        types.Bool   `tfsdk:"is_dynamic"`
	IsVerified       types.Bool   `tfsdk:"is_verified"`
	Ipv4Prefix       types.String `tfsdk:"ipv4_prefix"`
	Ipv4PrefixLength types.Int64  `tfsdk:"ipv4_prefix_length"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data RegisteredNetwork) getPath() string {
	return "/deployments/v2/networks"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorRegisteredNetwork = secureaccess.NewPageLimitListPagination()

func (data RegisteredNetwork) getPaginator() secureaccess.Paginator {
	return paginatorRegisteredNetwork
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data RegisteredNetwork) toBody(ctx context.Context, state RegisteredNetwork) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "originId", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.Status.IsNull() {
		body, _ = sjson.Set(body, "status", data.Status.ValueString())
	}
	if !data.IsDynamic.IsNull() {
		body, _ = sjson.Set(body, "isDynamic", data.IsDynamic.ValueBool())
	}
	if !data.Ipv4Prefix.IsNull() {
		body, _ = sjson.Set(body, "ipAddress", data.Ipv4Prefix.ValueString())
	}
	if !data.Ipv4PrefixLength.IsNull() {
		body, _ = sjson.Set(body, "prefixLength", data.Ipv4PrefixLength.ValueInt64())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *RegisteredNetwork) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("status"); value.Exists() {
		data.Status = types.StringValue(value.String())
	} else {
		data.Status = types.StringNull()
	}
	if value := res.Get("isDynamic"); value.Exists() {
		data.IsDynamic = types.BoolValue(value.Bool())
	} else {
		data.IsDynamic = types.BoolNull()
	}
	if value := res.Get("isVerified"); value.Exists() {
		data.IsVerified = types.BoolValue(value.Bool())
	} else {
		data.IsVerified = types.BoolNull()
	}
	if value := res.Get("ipAddress"); value.Exists() {
		data.Ipv4Prefix = types.StringValue(value.String())
	} else {
		data.Ipv4Prefix = types.StringNull()
	}
	if value := res.Get("prefixLength"); value.Exists() {
		data.Ipv4PrefixLength = types.Int64Value(value.Int())
	} else {
		data.Ipv4PrefixLength = types.Int64Null()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *RegisteredNetwork) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("status"); value.Exists() && !data.Status.IsNull() {
		data.Status = types.StringValue(value.String())
	} else {
		data.Status = types.StringNull()
	}
	if value := res.Get("isDynamic"); value.Exists() && !data.IsDynamic.IsNull() {
		data.IsDynamic = types.BoolValue(value.Bool())
	} else {
		data.IsDynamic = types.BoolNull()
	}
	if value := res.Get("isVerified"); value.Exists() && !data.IsVerified.IsNull() {
		data.IsVerified = types.BoolValue(value.Bool())
	} else {
		data.IsVerified = types.BoolNull()
	}
	if value := res.Get("ipAddress"); value.Exists() && !data.Ipv4Prefix.IsNull() {
		data.Ipv4Prefix = types.StringValue(value.String())
	} else {
		data.Ipv4Prefix = types.StringNull()
	}
	if value := res.Get("prefixLength"); value.Exists() && !data.Ipv4PrefixLength.IsNull() {
		data.Ipv4PrefixLength = types.Int64Value(value.Int())
	} else {
		data.Ipv4PrefixLength = types.Int64Null()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *RegisteredNetwork) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.IsVerified.IsUnknown() {
		if value := res.Get("isVerified"); value.Exists() {
			data.IsVerified = types.BoolValue(value.Bool())
		} else {
			data.IsVerified = types.BoolNull()
		}
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody
