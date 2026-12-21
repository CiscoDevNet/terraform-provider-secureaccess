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

type DLPEmailNotificationTemplate struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Subject     types.String `tfsdk:"subject"`
	BodyHtml    types.String `tfsdk:"body_html"`
	RealtimeDlp types.Bool   `tfsdk:"realtime_dlp"`
	SaasApiDlp  types.Bool   `tfsdk:"saas_api_dlp"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DLPEmailNotificationTemplate) getPath() string {
	return "/policies/v2/dlpNotification/templates"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorDLPEmailNotificationTemplate = secureaccess.NewKeyedNoPagination(secureaccess.WithItemsPath("items"))

func (data DLPEmailNotificationTemplate) getPaginator() secureaccess.Paginator {
	return paginatorDLPEmailNotificationTemplate
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DLPEmailNotificationTemplate) toBody(ctx context.Context, state DLPEmailNotificationTemplate) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "uuid", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.Subject.IsNull() {
		body, _ = sjson.Set(body, "content.subject", data.Subject.ValueString())
	}
	if !data.BodyHtml.IsNull() {
		body, _ = sjson.Set(body, "content.body.html", data.BodyHtml.ValueString())
	}
	if !data.RealtimeDlp.IsNull() {
		body, _ = sjson.Set(body, "supportedFeatures.realtimeDlp", data.RealtimeDlp.ValueBool())
	}
	if !data.SaasApiDlp.IsNull() {
		body, _ = sjson.Set(body, "supportedFeatures.saasApiDlp", data.SaasApiDlp.ValueBool())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge

// toBodyPatchMerge returns a PATCH body containing only the attributes which differ between data and state.
// Attributes removed from data are set to an empty value of their type, as null is ignored by the API.
// Returns an empty string if there is nothing to update.
func (data DLPEmailNotificationTemplate) toBodyPatchMerge(ctx context.Context, state DLPEmailNotificationTemplate) string {
	planBody := data.toBody(ctx, DLPEmailNotificationTemplate{})
	stateBody := state.toBody(ctx, DLPEmailNotificationTemplate{})
	body := ""
	if planValue, stateValue := gjson.Get(planBody, "name"), gjson.Get(stateBody, "name"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "name", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "name", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "content"), gjson.Get(stateBody, "content"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "content", planValue.Raw)
		}
		if !gjson.Get(planBody, "content.subject").Exists() {
			body, _ = sjson.SetRaw(body, "content.subject", `""`)
		}
		if !gjson.Get(planBody, "content.body.html").Exists() {
			body, _ = sjson.SetRaw(body, "content.body.html", `""`)
		}
	}
	if planValue, stateValue := gjson.Get(planBody, "supportedFeatures"), gjson.Get(stateBody, "supportedFeatures"); planValue.Raw != stateValue.Raw {
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "supportedFeatures", planValue.Raw)
		}
		if !gjson.Get(planBody, "supportedFeatures.realtimeDlp").Exists() {
			body, _ = sjson.SetRaw(body, "supportedFeatures.realtimeDlp", `false`)
		}
		if !gjson.Get(planBody, "supportedFeatures.saasApiDlp").Exists() {
			body, _ = sjson.SetRaw(body, "supportedFeatures.saasApiDlp", `false`)
		}
	}
	return body
}

// End of section. //template:end toBodyPatchMerge

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DLPEmailNotificationTemplate) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("content.subject"); value.Exists() {
		data.Subject = types.StringValue(value.String())
	} else {
		data.Subject = types.StringNull()
	}
	if value := res.Get("content.body.html"); value.Exists() {
		data.BodyHtml = types.StringValue(value.String())
	} else {
		data.BodyHtml = types.StringNull()
	}
	if value := res.Get("supportedFeatures.realtimeDlp"); value.Exists() {
		data.RealtimeDlp = types.BoolValue(value.Bool())
	} else {
		data.RealtimeDlp = types.BoolNull()
	}
	if value := res.Get("supportedFeatures.saasApiDlp"); value.Exists() {
		data.SaasApiDlp = types.BoolValue(value.Bool())
	} else {
		data.SaasApiDlp = types.BoolNull()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *DLPEmailNotificationTemplate) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("content.subject"); value.Exists() && !data.Subject.IsNull() {
		data.Subject = types.StringValue(value.String())
	} else {
		data.Subject = types.StringNull()
	}
	if value := res.Get("content.body.html"); value.Exists() && !data.BodyHtml.IsNull() {
		data.BodyHtml = types.StringValue(value.String())
	} else {
		data.BodyHtml = types.StringNull()
	}
	if value := res.Get("supportedFeatures.realtimeDlp"); value.Exists() && !data.RealtimeDlp.IsNull() {
		data.RealtimeDlp = types.BoolValue(value.Bool())
	} else {
		data.RealtimeDlp = types.BoolNull()
	}
	if value := res.Get("supportedFeatures.saasApiDlp"); value.Exists() && !data.SaasApiDlp.IsNull() {
		data.SaasApiDlp = types.BoolValue(value.Bool())
	} else {
		data.SaasApiDlp = types.BoolNull()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DLPEmailNotificationTemplate) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
