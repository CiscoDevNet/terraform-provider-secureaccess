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
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type ZTANetworkLocation struct {
	Id                     types.String                               `tfsdk:"id"`
	Name                   types.String                               `tfsdk:"name"`
	Revision               types.Int64                                `tfsdk:"revision"`
	EgressAddresses        []ZTANetworkLocationEgressAddresses        `tfsdk:"egress_addresses"`
	EgressExclusions       []ZTANetworkLocationEgressExclusions       `tfsdk:"egress_exclusions"`
	PrivateSubnetAddresses []ZTANetworkLocationPrivateSubnetAddresses `tfsdk:"private_subnet_addresses"`
}

type ZTANetworkLocationEgressAddresses struct {
	SourceType           types.String `tfsdk:"source_type"`
	ManualAddress        types.String `tfsdk:"manual_address"`
	NetworkObjectId      types.String `tfsdk:"network_object_id"`
	NetworkObjectGroupId types.String `tfsdk:"network_object_group_id"`
}

type ZTANetworkLocationEgressExclusions struct {
	SourceType           types.String `tfsdk:"source_type"`
	ManualAddress        types.String `tfsdk:"manual_address"`
	NetworkObjectId      types.String `tfsdk:"network_object_id"`
	NetworkObjectGroupId types.String `tfsdk:"network_object_group_id"`
}

type ZTANetworkLocationPrivateSubnetAddresses struct {
	SourceType           types.String `tfsdk:"source_type"`
	ManualAddress        types.String `tfsdk:"manual_address"`
	NetworkObjectId      types.String `tfsdk:"network_object_id"`
	NetworkObjectGroupId types.String `tfsdk:"network_object_group_id"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data ZTANetworkLocation) getPath() string {
	return "/deployments/v2/ztna/networkLocations"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorZTANetworkLocation = secureaccess.NewCursorLimitKeyedPagination()

func (data ZTANetworkLocation) getPaginator() secureaccess.Paginator {
	return paginatorZTANetworkLocation
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data ZTANetworkLocation) toBody(ctx context.Context, state ZTANetworkLocation) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "networkLocationId", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "networkLocationName", data.Name.ValueString())
	}
	if len(data.EgressAddresses) > 0 {
		var egressAddressesBody strings.Builder
		egressAddressesBody.WriteString("[")
		for _, item := range data.EgressAddresses {
			itemBody := ""
			if !item.SourceType.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "sourceType", item.SourceType.ValueString())
			}
			if !item.ManualAddress.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "address", item.ManualAddress.ValueString())
			}
			if !item.NetworkObjectId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectId", item.NetworkObjectId.ValueString())
			}
			if !item.NetworkObjectGroupId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectGroupId", item.NetworkObjectGroupId.ValueString())
			}
			if itemBody != "" {
				if egressAddressesBody.Len() > 1 {
					egressAddressesBody.WriteString(",")
				}
				egressAddressesBody.WriteString(itemBody)
			}
		}
		egressAddressesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "egressCriteria", egressAddressesBody.String())
	}
	if len(data.EgressExclusions) > 0 {
		var egressExclusionsBody strings.Builder
		egressExclusionsBody.WriteString("[")
		for _, item := range data.EgressExclusions {
			itemBody := ""
			if !item.SourceType.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "sourceType", item.SourceType.ValueString())
			}
			if !item.ManualAddress.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "address", item.ManualAddress.ValueString())
			}
			if !item.NetworkObjectId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectId", item.NetworkObjectId.ValueString())
			}
			if !item.NetworkObjectGroupId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectGroupId", item.NetworkObjectGroupId.ValueString())
			}
			if itemBody != "" {
				if egressExclusionsBody.Len() > 1 {
					egressExclusionsBody.WriteString(",")
				}
				egressExclusionsBody.WriteString(itemBody)
			}
		}
		egressExclusionsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "egressExclusionCriteria", egressExclusionsBody.String())
	}
	if len(data.PrivateSubnetAddresses) > 0 {
		var privateSubnetAddressesBody strings.Builder
		privateSubnetAddressesBody.WriteString("[")
		for _, item := range data.PrivateSubnetAddresses {
			itemBody := ""
			if !item.SourceType.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "sourceType", item.SourceType.ValueString())
			}
			if !item.ManualAddress.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "address", item.ManualAddress.ValueString())
			}
			if !item.NetworkObjectId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectId", item.NetworkObjectId.ValueString())
			}
			if !item.NetworkObjectGroupId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "networkObjectGroupId", item.NetworkObjectGroupId.ValueString())
			}
			if itemBody != "" {
				if privateSubnetAddressesBody.Len() > 1 {
					privateSubnetAddressesBody.WriteString(",")
				}
				privateSubnetAddressesBody.WriteString(itemBody)
			}
		}
		privateSubnetAddressesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "privateSubnetCriteria", privateSubnetAddressesBody.String())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *ZTANetworkLocation) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("networkLocationName"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("rev"); value.Exists() {
		data.Revision = types.Int64Value(value.Int())
	} else {
		data.Revision = types.Int64Null()
	}
	if value := res.Get("egressCriteria"); value.Exists() {
		data.EgressAddresses = make([]ZTANetworkLocationEgressAddresses, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := ZTANetworkLocationEgressAddresses{}
			if value := res.Get("sourceType"); value.Exists() {
				data.SourceType = types.StringValue(value.String())
			} else {
				data.SourceType = types.StringNull()
			}
			if value := res.Get("address"); value.Exists() {
				data.ManualAddress = types.StringValue(value.String())
			} else {
				data.ManualAddress = types.StringNull()
			}
			if value := res.Get("networkObjectId"); value.Exists() {
				data.NetworkObjectId = types.StringValue(value.String())
			} else {
				data.NetworkObjectId = types.StringNull()
			}
			if value := res.Get("networkObjectGroupId"); value.Exists() {
				data.NetworkObjectGroupId = types.StringValue(value.String())
			} else {
				data.NetworkObjectGroupId = types.StringNull()
			}
			(*parent).EgressAddresses = append((*parent).EgressAddresses, data)
			return true
		})
	}
	if value := res.Get("egressExclusionCriteria"); value.Exists() {
		data.EgressExclusions = make([]ZTANetworkLocationEgressExclusions, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := ZTANetworkLocationEgressExclusions{}
			if value := res.Get("sourceType"); value.Exists() {
				data.SourceType = types.StringValue(value.String())
			} else {
				data.SourceType = types.StringNull()
			}
			if value := res.Get("address"); value.Exists() {
				data.ManualAddress = types.StringValue(value.String())
			} else {
				data.ManualAddress = types.StringNull()
			}
			if value := res.Get("networkObjectId"); value.Exists() {
				data.NetworkObjectId = types.StringValue(value.String())
			} else {
				data.NetworkObjectId = types.StringNull()
			}
			if value := res.Get("networkObjectGroupId"); value.Exists() {
				data.NetworkObjectGroupId = types.StringValue(value.String())
			} else {
				data.NetworkObjectGroupId = types.StringNull()
			}
			(*parent).EgressExclusions = append((*parent).EgressExclusions, data)
			return true
		})
	}
	if value := res.Get("privateSubnetCriteria"); value.Exists() {
		data.PrivateSubnetAddresses = make([]ZTANetworkLocationPrivateSubnetAddresses, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := ZTANetworkLocationPrivateSubnetAddresses{}
			if value := res.Get("sourceType"); value.Exists() {
				data.SourceType = types.StringValue(value.String())
			} else {
				data.SourceType = types.StringNull()
			}
			if value := res.Get("address"); value.Exists() {
				data.ManualAddress = types.StringValue(value.String())
			} else {
				data.ManualAddress = types.StringNull()
			}
			if value := res.Get("networkObjectId"); value.Exists() {
				data.NetworkObjectId = types.StringValue(value.String())
			} else {
				data.NetworkObjectId = types.StringNull()
			}
			if value := res.Get("networkObjectGroupId"); value.Exists() {
				data.NetworkObjectGroupId = types.StringValue(value.String())
			} else {
				data.NetworkObjectGroupId = types.StringNull()
			}
			(*parent).PrivateSubnetAddresses = append((*parent).PrivateSubnetAddresses, data)
			return true
		})
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *ZTANetworkLocation) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("networkLocationName"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("rev"); value.Exists() && !data.Revision.IsNull() {
		data.Revision = types.Int64Value(value.Int())
	} else {
		data.Revision = types.Int64Null()
	}
	egressAddressesArray := res.Get("egressCriteria")
	for i := 0; i < len(data.EgressAddresses); i++ {
		keys := [...]string{"sourceType", "address", "networkObjectId", "networkObjectGroupId"}
		keyValues := [...]string{data.EgressAddresses[i].SourceType.ValueString(), data.EgressAddresses[i].ManualAddress.ValueString(), data.EgressAddresses[i].NetworkObjectId.ValueString(), data.EgressAddresses[i].NetworkObjectGroupId.ValueString()}

		parent := &data
		data := (*parent).EgressAddresses[i]
		var res gjson.Result

		egressAddressesArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing EgressAddresses[%d] = %+v",
				i,
				(*parent).EgressAddresses[i],
			))
			(*parent).EgressAddresses = slices.Delete((*parent).EgressAddresses, i, i+1)
			i--

			continue
		}
		if value := res.Get("sourceType"); value.Exists() && !data.SourceType.IsNull() {
			data.SourceType = types.StringValue(value.String())
		} else {
			data.SourceType = types.StringNull()
		}
		if value := res.Get("address"); value.Exists() && !data.ManualAddress.IsNull() {
			data.ManualAddress = types.StringValue(value.String())
		} else {
			data.ManualAddress = types.StringNull()
		}
		if value := res.Get("networkObjectId"); value.Exists() && !data.NetworkObjectId.IsNull() {
			data.NetworkObjectId = types.StringValue(value.String())
		} else {
			data.NetworkObjectId = types.StringNull()
		}
		if value := res.Get("networkObjectGroupId"); value.Exists() && !data.NetworkObjectGroupId.IsNull() {
			data.NetworkObjectGroupId = types.StringValue(value.String())
		} else {
			data.NetworkObjectGroupId = types.StringNull()
		}
		(*parent).EgressAddresses[i] = data
	}
	egressExclusionsArray := res.Get("egressExclusionCriteria")
	for i := 0; i < len(data.EgressExclusions); i++ {
		keys := [...]string{"sourceType", "address", "networkObjectId", "networkObjectGroupId"}
		keyValues := [...]string{data.EgressExclusions[i].SourceType.ValueString(), data.EgressExclusions[i].ManualAddress.ValueString(), data.EgressExclusions[i].NetworkObjectId.ValueString(), data.EgressExclusions[i].NetworkObjectGroupId.ValueString()}

		parent := &data
		data := (*parent).EgressExclusions[i]
		var res gjson.Result

		egressExclusionsArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing EgressExclusions[%d] = %+v",
				i,
				(*parent).EgressExclusions[i],
			))
			(*parent).EgressExclusions = slices.Delete((*parent).EgressExclusions, i, i+1)
			i--

			continue
		}
		if value := res.Get("sourceType"); value.Exists() && !data.SourceType.IsNull() {
			data.SourceType = types.StringValue(value.String())
		} else {
			data.SourceType = types.StringNull()
		}
		if value := res.Get("address"); value.Exists() && !data.ManualAddress.IsNull() {
			data.ManualAddress = types.StringValue(value.String())
		} else {
			data.ManualAddress = types.StringNull()
		}
		if value := res.Get("networkObjectId"); value.Exists() && !data.NetworkObjectId.IsNull() {
			data.NetworkObjectId = types.StringValue(value.String())
		} else {
			data.NetworkObjectId = types.StringNull()
		}
		if value := res.Get("networkObjectGroupId"); value.Exists() && !data.NetworkObjectGroupId.IsNull() {
			data.NetworkObjectGroupId = types.StringValue(value.String())
		} else {
			data.NetworkObjectGroupId = types.StringNull()
		}
		(*parent).EgressExclusions[i] = data
	}
	privateSubnetAddressesArray := res.Get("privateSubnetCriteria")
	for i := 0; i < len(data.PrivateSubnetAddresses); i++ {
		keys := [...]string{"sourceType", "address", "networkObjectId", "networkObjectGroupId"}
		keyValues := [...]string{data.PrivateSubnetAddresses[i].SourceType.ValueString(), data.PrivateSubnetAddresses[i].ManualAddress.ValueString(), data.PrivateSubnetAddresses[i].NetworkObjectId.ValueString(), data.PrivateSubnetAddresses[i].NetworkObjectGroupId.ValueString()}

		parent := &data
		data := (*parent).PrivateSubnetAddresses[i]
		var res gjson.Result

		privateSubnetAddressesArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing PrivateSubnetAddresses[%d] = %+v",
				i,
				(*parent).PrivateSubnetAddresses[i],
			))
			(*parent).PrivateSubnetAddresses = slices.Delete((*parent).PrivateSubnetAddresses, i, i+1)
			i--

			continue
		}
		if value := res.Get("sourceType"); value.Exists() && !data.SourceType.IsNull() {
			data.SourceType = types.StringValue(value.String())
		} else {
			data.SourceType = types.StringNull()
		}
		if value := res.Get("address"); value.Exists() && !data.ManualAddress.IsNull() {
			data.ManualAddress = types.StringValue(value.String())
		} else {
			data.ManualAddress = types.StringNull()
		}
		if value := res.Get("networkObjectId"); value.Exists() && !data.NetworkObjectId.IsNull() {
			data.NetworkObjectId = types.StringValue(value.String())
		} else {
			data.NetworkObjectId = types.StringNull()
		}
		if value := res.Get("networkObjectGroupId"); value.Exists() && !data.NetworkObjectGroupId.IsNull() {
			data.NetworkObjectGroupId = types.StringValue(value.String())
		} else {
			data.NetworkObjectGroupId = types.StringNull()
		}
		(*parent).PrivateSubnetAddresses[i] = data
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *ZTANetworkLocation) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.Revision.IsUnknown() {
		if value := res.Get("rev"); value.Exists() {
			data.Revision = types.Int64Value(value.Int())
		} else {
			data.Revision = types.Int64Null()
		}
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

func (data ZTANetworkLocation) adjustBody(ctx context.Context, req string) string {

	req, _ = sjson.Delete(req, "networkLocationId")
	// Revision is kept from state in the plan (unknown on create), the API requires the current one on update
	if !data.Revision.IsUnknown() && !data.Revision.IsNull() {
		req, _ = sjson.Set(req, "rev", data.Revision.ValueInt64())
	}

	return req
}

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
