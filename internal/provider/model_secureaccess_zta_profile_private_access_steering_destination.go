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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"context"
	"fmt"
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type ZTAProfilePrivateAccessSteeringDestination struct {
	Id              types.String `tfsdk:"id"`
	ZtaProfileId    types.String `tfsdk:"zta_profile_id"`
	Destination     types.String `tfsdk:"destination"`
	Exclusions      types.Set    `tfsdk:"exclusions"`
	DestinationType types.String `tfsdk:"destination_type"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data ZTAProfilePrivateAccessSteeringDestination) getPath() string {
	return fmt.Sprintf("/deployments/v2/ztna/profiles/%v/privateSteering/destinations", url.QueryEscape(data.ZtaProfileId.ValueString()))
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorZTAProfilePrivateAccessSteeringDestination = secureaccess.NewCursorLimitKeyedPagination(secureaccess.WithItemsPath("items"))

func (data ZTAProfilePrivateAccessSteeringDestination) getPaginator() secureaccess.Paginator {
	return paginatorZTAProfilePrivateAccessSteeringDestination
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data ZTAProfilePrivateAccessSteeringDestination) toBody(ctx context.Context, state ZTAProfilePrivateAccessSteeringDestination) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Destination.IsNull() {
		body, _ = sjson.Set(body, "endpoint", data.Destination.ValueString())
	}
	if !data.Exclusions.IsNull() {
		var values []string
		data.Exclusions.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "exclusions", values)
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *ZTAProfilePrivateAccessSteeringDestination) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("endpoint"); value.Exists() {
		data.Destination = types.StringValue(value.String())
	} else {
		data.Destination = types.StringNull()
	}
	if value := res.Get("exclusions"); value.Exists() {
		data.Exclusions = helpers.GetStringSet(value.Array())
	} else {
		data.Exclusions = types.SetNull(types.StringType)
	}
	if value := res.Get("endpointType"); value.Exists() {
		data.DestinationType = types.StringValue(value.String())
	} else {
		data.DestinationType = types.StringNull()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *ZTAProfilePrivateAccessSteeringDestination) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("endpoint"); value.Exists() && !data.Destination.IsNull() {
		data.Destination = types.StringValue(value.String())
	} else {
		data.Destination = types.StringNull()
	}
	if value := res.Get("exclusions"); value.Exists() && !data.Exclusions.IsNull() {
		data.Exclusions = helpers.GetStringSet(value.Array())
	} else {
		data.Exclusions = types.SetNull(types.StringType)
	}
	if value := res.Get("endpointType"); value.Exists() {
		data.DestinationType = types.StringValue(value.String())
	} else {
		data.DestinationType = types.StringNull()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *ZTAProfilePrivateAccessSteeringDestination) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if value := res.Get("endpointType"); value.Exists() {
		data.DestinationType = types.StringValue(value.String())
	} else {
		data.DestinationType = types.StringNull()
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

func (data ZTAProfilePrivateAccessSteeringDestination) adjustBody(ctx context.Context, req string) string {

	req, _ = sjson.Delete(req, "id")

	return req
}

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
