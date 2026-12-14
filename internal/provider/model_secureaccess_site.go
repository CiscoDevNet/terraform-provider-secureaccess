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

type Site struct {
	Id                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	InternalNetworkCount   types.Int64  `tfsdk:"internal_network_count"`
	OriginId               types.Int64  `tfsdk:"origin_id"`
	VirtualAppliancesCount types.Int64  `tfsdk:"virtual_appliances_count"`
	Type                   types.String `tfsdk:"type"`
	IsDefault              types.String `tfsdk:"is_default"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data Site) getPath() string {
	return "/deployments/v2/sites"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorSite = secureaccess.NewPageLimitListPagination()

func (data Site) getPaginator() secureaccess.Paginator {
	return paginatorSite
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data Site) toBody(ctx context.Context, state Site) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "siteId", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *Site) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("internalNetworkCount"); value.Exists() {
		data.InternalNetworkCount = types.Int64Value(value.Int())
	} else {
		data.InternalNetworkCount = types.Int64Null()
	}
	if value := res.Get("originId"); value.Exists() {
		data.OriginId = types.Int64Value(value.Int())
	} else {
		data.OriginId = types.Int64Null()
	}
	if value := res.Get("vaCount"); value.Exists() {
		data.VirtualAppliancesCount = types.Int64Value(value.Int())
	} else {
		data.VirtualAppliancesCount = types.Int64Null()
	}
	if value := res.Get("type"); value.Exists() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("isDefault"); value.Exists() {
		data.IsDefault = types.StringValue(value.String())
	} else {
		data.IsDefault = types.StringNull()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *Site) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("internalNetworkCount"); value.Exists() && !data.InternalNetworkCount.IsNull() {
		data.InternalNetworkCount = types.Int64Value(value.Int())
	} else {
		data.InternalNetworkCount = types.Int64Null()
	}
	if value := res.Get("originId"); value.Exists() && !data.OriginId.IsNull() {
		data.OriginId = types.Int64Value(value.Int())
	} else {
		data.OriginId = types.Int64Null()
	}
	if value := res.Get("vaCount"); value.Exists() && !data.VirtualAppliancesCount.IsNull() {
		data.VirtualAppliancesCount = types.Int64Value(value.Int())
	} else {
		data.VirtualAppliancesCount = types.Int64Null()
	}
	if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("isDefault"); value.Exists() && !data.IsDefault.IsNull() {
		data.IsDefault = types.StringValue(value.String())
	} else {
		data.IsDefault = types.StringNull()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *Site) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.InternalNetworkCount.IsUnknown() {
		if value := res.Get("internalNetworkCount"); value.Exists() {
			data.InternalNetworkCount = types.Int64Value(value.Int())
		} else {
			data.InternalNetworkCount = types.Int64Null()
		}
	}
	if data.OriginId.IsUnknown() {
		if value := res.Get("originId"); value.Exists() {
			data.OriginId = types.Int64Value(value.Int())
		} else {
			data.OriginId = types.Int64Null()
		}
	}
	if data.VirtualAppliancesCount.IsUnknown() {
		if value := res.Get("vaCount"); value.Exists() {
			data.VirtualAppliancesCount = types.Int64Value(value.Int())
		} else {
			data.VirtualAppliancesCount = types.Int64Null()
		}
	}
	if data.Type.IsUnknown() {
		if value := res.Get("type"); value.Exists() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
	}
	if data.IsDefault.IsUnknown() {
		if value := res.Get("isDefault"); value.Exists() {
			data.IsDefault = types.StringValue(value.String())
		} else {
			data.IsDefault = types.StringNull()
		}
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

func (data Site) adjustBody(_ context.Context, req string) string {

	req, _ = sjson.Delete(req, "siteId")
	req, _ = sjson.Delete(req, "originId")

	return req
}
