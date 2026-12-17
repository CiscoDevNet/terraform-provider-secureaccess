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
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type DoNotDecryptList struct {
	Id                types.String                        `tfsdk:"id"`
	Name              types.String                        `tfsdk:"name"`
	Destinations      []DoNotDecryptListDestinations      `tfsdk:"destinations"`
	Applications      []DoNotDecryptListApplications      `tfsdk:"applications"`
	ContentCategories []DoNotDecryptListContentCategories `tfsdk:"content_categories"`
	IsDefault         types.Bool                          `tfsdk:"is_default"`
	TotalDomains      types.Int64                         `tfsdk:"total_domains"`
	TotalIps          types.Int64                         `tfsdk:"total_ips"`
	TotalApplications types.Int64                         `tfsdk:"total_applications"`
}

type DoNotDecryptListDestinations struct {
	Id          types.Int64  `tfsdk:"id"`
	Destination types.String `tfsdk:"destination"`
	Description types.String `tfsdk:"description"`
}

type DoNotDecryptListApplications struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type DoNotDecryptListContentCategories struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DoNotDecryptList) getPath() string {
	return "/policies/v2/doNotDecryptLists"
}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginatorDoNotDecryptList = secureaccess.NewOffsetLimitListPagination()

func (data DoNotDecryptList) getPaginator() secureaccess.Paginator {
	return paginatorDoNotDecryptList
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DoNotDecryptList) toBody(ctx context.Context, state DoNotDecryptList) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if len(data.Destinations) > 0 {
		var destinationsBody strings.Builder
		destinationsBody.WriteString("[")
		for _, item := range data.Destinations {
			itemBody := ""
			if !item.Destination.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "destination", item.Destination.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "comment", item.Description.ValueString())
			}
			if itemBody != "" {
				if destinationsBody.Len() > 1 {
					destinationsBody.WriteString(",")
				}
				destinationsBody.WriteString(itemBody)
			}
		}
		destinationsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "destinations", destinationsBody.String())
	}
	if len(data.Applications) > 0 {
		var applicationsBody strings.Builder
		applicationsBody.WriteString("[")
		for _, item := range data.Applications {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "applicationId", item.Id.ValueInt64())
			}
			if itemBody != "" {
				if applicationsBody.Len() > 1 {
					applicationsBody.WriteString(",")
				}
				applicationsBody.WriteString(itemBody)
			}
		}
		applicationsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "applications", applicationsBody.String())
	}
	if len(data.ContentCategories) > 0 {
		var contentCategoriesBody strings.Builder
		contentCategoriesBody.WriteString("[")
		for _, item := range data.ContentCategories {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "categoryId", item.Id.ValueInt64())
			}
			if itemBody != "" {
				if contentCategoriesBody.Len() > 1 {
					contentCategoriesBody.WriteString(",")
				}
				contentCategoriesBody.WriteString(itemBody)
			}
		}
		contentCategoriesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "decryptExceptionCategories", contentCategoriesBody.String())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DoNotDecryptList) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("destinations"); value.Exists() {
		data.Destinations = make([]DoNotDecryptListDestinations, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DoNotDecryptListDestinations{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("destination"); value.Exists() {
				data.Destination = types.StringValue(value.String())
			} else {
				data.Destination = types.StringNull()
			}
			if value := res.Get("comment"); value.Exists() {
				data.Description = types.StringValue(value.String())
			} else {
				data.Description = types.StringNull()
			}
			(*parent).Destinations = append((*parent).Destinations, data)
			return true
		})
	}
	if value := res.Get("applications"); value.Exists() {
		data.Applications = make([]DoNotDecryptListApplications, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DoNotDecryptListApplications{}
			if value := res.Get("applicationId"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("applicationName"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).Applications = append((*parent).Applications, data)
			return true
		})
	}
	if value := res.Get("decryptExceptionCategories"); value.Exists() {
		data.ContentCategories = make([]DoNotDecryptListContentCategories, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DoNotDecryptListContentCategories{}
			if value := res.Get("categoryId"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).ContentCategories = append((*parent).ContentCategories, data)
			return true
		})
	}
	if value := res.Get("isDefault"); value.Exists() {
		data.IsDefault = types.BoolValue(value.Bool())
	} else {
		data.IsDefault = types.BoolNull()
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *DoNotDecryptList) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	destinationsArray := res.Get("destinations")
	for i := 0; i < len(data.Destinations); i++ {
		keys := [...]string{"destination"}
		keyValues := [...]string{data.Destinations[i].Destination.ValueString()}

		parent := &data
		data := (*parent).Destinations[i]
		var res gjson.Result

		destinationsArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing Destinations[%d] = %+v",
				i,
				(*parent).Destinations[i],
			))
			(*parent).Destinations = slices.Delete((*parent).Destinations, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("destination"); value.Exists() && !data.Destination.IsNull() {
			data.Destination = types.StringValue(value.String())
		} else {
			data.Destination = types.StringNull()
		}
		if value := res.Get("comment"); value.Exists() && !data.Description.IsNull() {
			data.Description = types.StringValue(value.String())
		} else {
			data.Description = types.StringNull()
		}
		(*parent).Destinations[i] = data
	}
	applicationsArray := res.Get("applications")
	for i := 0; i < len(data.Applications); i++ {
		keys := [...]string{"applicationId"}
		keyValues := [...]string{strconv.FormatInt(data.Applications[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).Applications[i]
		var res gjson.Result

		applicationsArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing Applications[%d] = %+v",
				i,
				(*parent).Applications[i],
			))
			(*parent).Applications = slices.Delete((*parent).Applications, i, i+1)
			i--

			continue
		}
		if value := res.Get("applicationId"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("applicationName"); value.Exists() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).Applications[i] = data
	}
	contentCategoriesArray := res.Get("decryptExceptionCategories")
	for i := 0; i < len(data.ContentCategories); i++ {
		keys := [...]string{"categoryId"}
		keyValues := [...]string{strconv.FormatInt(data.ContentCategories[i].Id.ValueInt64(), 10)}

		parent := &data
		data := (*parent).ContentCategories[i]
		var res gjson.Result

		contentCategoriesArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing ContentCategories[%d] = %+v",
				i,
				(*parent).ContentCategories[i],
			))
			(*parent).ContentCategories = slices.Delete((*parent).ContentCategories, i, i+1)
			i--

			continue
		}
		if value := res.Get("categoryId"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).ContentCategories[i] = data
	}
	if value := res.Get("isDefault"); value.Exists() && !data.IsDefault.IsNull() {
		data.IsDefault = types.BoolValue(value.Bool())
	} else {
		data.IsDefault = types.BoolNull()
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DoNotDecryptList) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	destinationsArray := res.Get("destinations")
	for i := range data.Destinations {
		keys := [...]string{"destination"}
		keyValues := [...]string{data.Destinations[i].Destination.ValueString()}

		var r gjson.Result
		destinationsArray.ForEach(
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
					r = v
					return false
				}
				return true
			},
		)
		if v := data.Destinations[i]; v.Id.IsUnknown() {
			if value := r.Get("id"); value.Exists() {
				v.Id = types.Int64Value(value.Int())
			} else {
				v.Id = types.Int64Null()
			}
			data.Destinations[i] = v
		}
	}
	applicationsArray := res.Get("applications")
	for i := range data.Applications {
		keys := [...]string{"applicationId"}
		keyValues := [...]string{strconv.FormatInt(data.Applications[i].Id.ValueInt64(), 10)}

		var r gjson.Result
		applicationsArray.ForEach(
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
					r = v
					return false
				}
				return true
			},
		)
		if v := data.Applications[i]; v.Name.IsUnknown() {
			if value := r.Get("applicationName"); value.Exists() {
				v.Name = types.StringValue(value.String())
			} else {
				v.Name = types.StringNull()
			}
			data.Applications[i] = v
		}
	}
	contentCategoriesArray := res.Get("decryptExceptionCategories")
	for i := range data.ContentCategories {
		keys := [...]string{"categoryId"}
		keyValues := [...]string{strconv.FormatInt(data.ContentCategories[i].Id.ValueInt64(), 10)}

		var r gjson.Result
		contentCategoriesArray.ForEach(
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
					r = v
					return false
				}
				return true
			},
		)
		if v := data.ContentCategories[i]; v.Name.IsUnknown() {
			if value := r.Get("name"); value.Exists() {
				v.Name = types.StringValue(value.String())
			} else {
				v.Name = types.StringNull()
			}
			data.ContentCategories[i] = v
		}
	}
	if data.IsDefault.IsUnknown() {
		if value := res.Get("isDefault"); value.Exists() {
			data.IsDefault = types.BoolValue(value.Bool())
		} else {
			data.IsDefault = types.BoolNull()
		}
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// adjustBody makes sure that `destinations` is part of the request, the API requires it also if there are none, and
// writes the applications and the content categories the way the API takes them: a list of ids, while the generated body
// has objects (the API returns objects, see `applications` and `content_categories`).
func (data DoNotDecryptList) adjustBody(ctx context.Context, req string) string {
	if !gjson.Get(req, "destinations").Exists() {
		req, _ = sjson.SetRaw(req, "destinations", "[]")
	}
	req, _ = sjson.Delete(req, "applications")
	if ids := doNotDecryptListApplicationIds(data.Applications); len(ids) > 0 {
		req, _ = sjson.Set(req, "applications", ids)
	}
	req, _ = sjson.Delete(req, "decryptExceptionCategories")
	if ids := doNotDecryptListCategoryIds(data.ContentCategories); len(ids) > 0 {
		req, _ = sjson.Set(req, "decryptExceptionCategories", ids)
	}
	return req
}

// doNotDecryptListApplicationIds returns the ids of the applications, an application without a known id is left out.
func doNotDecryptListApplicationIds(applications []DoNotDecryptListApplications) []int64 {
	var ids []int64
	for _, application := range applications {
		if !application.Id.IsNull() && !application.Id.IsUnknown() {
			ids = append(ids, application.Id.ValueInt64())
		}
	}
	return ids
}

// doNotDecryptListApplicationsAdded returns the ids of the applications of the plan that the state does not hold.
func doNotDecryptListApplicationsAdded(state, plan []DoNotDecryptListApplications) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListApplicationIds(plan), doNotDecryptListApplicationIds(state))
}

// doNotDecryptListApplicationsRemoved returns the ids of the applications of the state that the plan does not hold.
func doNotDecryptListApplicationsRemoved(state, plan []DoNotDecryptListApplications) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListApplicationIds(state), doNotDecryptListApplicationIds(plan))
}

// doNotDecryptListAddApplications returns the applications with the ones of the given ids added, those that it holds already
// are kept as they are. The name of an added application is not known, it is read at the next refresh. The result is nil (a
// null set) if there are none.
func doNotDecryptListAddApplications(applications []DoNotDecryptListApplications, add []int64) []DoNotDecryptListApplications {
	result := slices.Clone(applications)
	known := doNotDecryptListApplicationIds(applications)
	for _, id := range add {
		if !slices.Contains(known, id) {
			result = append(result, DoNotDecryptListApplications{Id: types.Int64Value(id), Name: types.StringNull()})
			known = append(known, id)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// doNotDecryptListCategoryIds returns the ids of the content categories, a category without a known id is left out.
func doNotDecryptListCategoryIds(categories []DoNotDecryptListContentCategories) []int64 {
	var ids []int64
	for _, category := range categories {
		if !category.Id.IsNull() && !category.Id.IsUnknown() {
			ids = append(ids, category.Id.ValueInt64())
		}
	}
	return ids
}

// doNotDecryptListIdsOfSet returns the ids of the elements of the set `content_categories` or `applications`
// as the plan and the state hold it before they can be read into the model (ModifyPlan() has to cope with unknown values).
func doNotDecryptListIdsOfSet(set types.Set) []int64 {
	var ids []int64
	for _, element := range set.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		if id, ok := object.Attributes()["id"].(types.Int64); ok && !id.IsNull() && !id.IsUnknown() {
			ids = append(ids, id.ValueInt64())
		}
	}
	return ids
}

// doNotDecryptListIdSetKnown reports whether the set `content_categories` or `applications` is completely known: the set,
// all of its elements, and the `id` of each of them. During the plan an id can still be unknown, for instance one
// that comes from another resource.
func doNotDecryptListIdSetKnown(set types.Set) bool {
	if set.IsUnknown() {
		return false
	}
	return !slices.ContainsFunc(set.Elements(), func(element attr.Value) bool {
		object, ok := element.(types.Object)
		if !ok || object.IsUnknown() {
			return true
		}
		if object.IsNull() {
			return false
		}
		id, ok := object.Attributes()["id"].(types.Int64)
		return !ok || id.IsUnknown()
	})
}

// doNotDecryptListCategoriesAdded returns the ids of the content categories of the plan that the state does not hold.
func doNotDecryptListCategoriesAdded(state, plan []DoNotDecryptListContentCategories) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListCategoryIds(plan), doNotDecryptListCategoryIds(state))
}

// doNotDecryptListCategoriesRemoved returns the ids of the content categories of the state that the plan does not hold.
func doNotDecryptListCategoriesRemoved(state, plan []DoNotDecryptListContentCategories) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListCategoryIds(state), doNotDecryptListCategoryIds(plan))
}

// doNotDecryptListAddCategories returns the content categories with the ones of the given ids added, those that it holds
// already are kept as they are. The name of an added category is not known, it is read at the next refresh. The result is
// nil (a null set) if there are none.
func doNotDecryptListAddCategories(categories []DoNotDecryptListContentCategories, add []int64) []DoNotDecryptListContentCategories {
	result := slices.Clone(categories)
	known := doNotDecryptListCategoryIds(categories)
	for _, id := range add {
		if !slices.Contains(known, id) {
			result = append(result, DoNotDecryptListContentCategories{Id: types.Int64Value(id), Name: types.StringNull()})
			known = append(known, id)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// fromBodyImport reads the object after `terraform import`: all of it, the configuration does not select what is managed.
// A list without applications or content categories is read as an empty set, while the configuration of such a list has
// none (null), which the next plan would show as a change.
func (data *DoNotDecryptList) fromBodyImport(ctx context.Context, res gjson.Result) {
	data.fromBody(ctx, res)
	if len(data.Applications) == 0 {
		data.Applications = nil
	}
	if len(data.ContentCategories) == 0 {
		data.ContentCategories = nil
	}
}

// doNotDecryptListMaxItemsPerRequest is the maximum number of destinations the API accepts in a single request,
// for create as well as for the add and remove lists of an update.
const doNotDecryptListMaxItemsPerRequest = 500

// doNotDecryptListDestinationListId returns the id of the destination list behind a Do Not Decrypt List
// (`exceptiondomainlistId` of the object), the list that holds its domains, IP addresses and CIDR blocks. This is a list
// of the destination lists API (/policies/v2/destinationlists), see destinationListDestinationsPath, it is never the id
// of the Do Not Decrypt List itself. The Do Not Decrypt Lists API has no /destinations path.
func doNotDecryptListDestinationListId(object gjson.Result) (string, error) {
	listId := object.Get("exceptiondomainlistId").String()
	if listId == "" || listId == "0" {
		return "", fmt.Errorf("the object has no destination list (exceptiondomainlistId), got: %s", object.String())
	}
	return listId, nil
}

// doNotDecryptListWithDestinations returns the object with the destinations of the destination list behind it as
// `destinations`. The API returns only their totals with the object. This is how the destination list puts them into its
// body, so that fromBody() and fromBodyPartial() read them together with the rest.
// An object without a destination list is read as one without destinations if its totals say so, otherwise it is an error.
func doNotDecryptListWithDestinations(ctx context.Context, client *secureaccess.Client, object gjson.Result, reqMods ...func(*secureaccess.Req)) (gjson.Result, error) {
	listId, err := doNotDecryptListDestinationListId(object)
	if err != nil {
		return doNotDecryptListWithoutDestinationList(object, err)
	}
	destinations, err := destinationListReadDestinations(ctx, client, listId, reqMods...)
	if err != nil {
		return object, err
	}
	return doNotDecryptListAddDestinations(object, doNotDecryptListWithoutEmptyComments(destinations))
}

// doNotDecryptListWithoutDestinationList is what an object that has no destination list (`listErr` is the error of
// doNotDecryptListDestinationListId) is read as: one without destinations if its totals say that it has none, otherwise the
// error.
func doNotDecryptListWithoutDestinationList(object gjson.Result, listErr error) (gjson.Result, error) {
	domains, ips := object.Get("totalDomains"), object.Get("totalIps")
	if !domains.Exists() || !ips.Exists() || domains.Int()+ips.Int() != 0 {
		return object, listErr
	}
	return doNotDecryptListAddDestinations(object, "[]")
}

// doNotDecryptListAddDestinations puts the destinations (a JSON array) into the object as `destinations`.
func doNotDecryptListAddDestinations(object gjson.Result, destinations string) (gjson.Result, error) {
	body, err := sjson.SetRaw(object.Raw, "destinations", destinations)
	if err != nil {
		return object, fmt.Errorf("failed to add the destinations to the object: %w", err)
	}
	return gjson.Parse(body), nil
}

// doNotDecryptListApplicationListId returns the id of the exception application list behind a Do Not Decrypt List
// (`exceptionapplicationlistId` of the object), the list that holds its applications. It exists from the first application
// on, a null or 0 is not the id of a list. The routes of these lists are
// /policies/v2/exceptionApplicationLists, the application lists API (/policies/v2/applicationLists) does not know them.
func doNotDecryptListApplicationListId(object gjson.Result) (string, bool) {
	listId := object.Get("exceptionapplicationlistId")
	if listId.Type != gjson.Number || listId.Int() < 1 {
		return "", false
	}
	return strconv.FormatInt(listId.Int(), 10), true
}

// doNotDecryptListWithApplications returns the object with the applications of the exception application list behind it as
// `applications` (their `applicationId` and `applicationName`). The API returns only their total with the object. They are
// put into the body for fromBody() and fromBodyPartial() the same way as the destinations. The pages are read by the client:
// a page that cannot be read fails the read, it does not return a part of the applications. The number of items is not
// compared with `totalApplications`, there is no evidence that the two are always equal.
func doNotDecryptListWithApplications(ctx context.Context, client *secureaccess.Client, object gjson.Result, reqMods ...func(*secureaccess.Req)) (gjson.Result, error) {
	listId, ok := doNotDecryptListApplicationListId(object)
	if !ok {
		return doNotDecryptListWithoutApplicationList(object)
	}
	get := func(path string) (secureaccess.Res, error) { return client.Get(ctx, path, reqMods...) }
	items, err := doNotDecryptListReadApplicationItems(get, "/policies/v2/exceptionApplicationLists/"+url.QueryEscape(listId)+"/applications")
	if err != nil {
		return object, fmt.Errorf("failed to retrieve the applications of the exception application list (GET): %w", err)
	}
	return doNotDecryptListApplicationsFromItems(object, items)
}

// doNotDecryptListApplicationsPageSize is the largest `limit` that the applications of an exception application list accept
// (1001 is a 400). The paginator of the client asks for 100, which needs ten times as many requests for a long list.
const doNotDecryptListApplicationsPageSize = 1000

// doNotDecryptListApplicationsMaxPages stops a read that never ends, for instance because the API ignores `page` and
// answers the first one again.
const doNotDecryptListApplicationsMaxPages = 50

// doNotDecryptListReadApplicationItems reads all pages of the applications of an exception application list (`path` is
// the path of the route, `get` sends one GET request) and returns the items of all pages as one JSON array. The route
// answers {"status": ..., "meta": {"page", "limit", "total"}, "data": [...]}, the pages start at 1 and are selected with
// `page` and `limit`. A page that cannot be read fails the read, it does not return a part of the applications: a short
// page before `meta.total` is reached is an error too. An answer with no `data` (missing or null) is an empty list if `meta.total`
// is 0 (that was not observed, it is what the client's paginator would fail on), otherwise an error.
func doNotDecryptListReadApplicationItems(get func(path string) (secureaccess.Res, error), path string) (gjson.Result, error) {
	var items []string
	total := int64(-1)
	for page := 1; ; page++ {
		if page > doNotDecryptListApplicationsMaxPages {
			return gjson.Result{}, fmt.Errorf("read %d applications in %d pages, but the end of the list was not reached", len(items), page-1)
		}
		res, err := get(fmt.Sprintf("%s?page=%d&limit=%d", path, page, doNotDecryptListApplicationsPageSize))
		if err != nil {
			return gjson.Result{}, fmt.Errorf("page %d: %w, %s", page, err, res.String())
		}
		if metaTotal := res.Get("meta.total"); metaTotal.Type == gjson.Number {
			total = metaTotal.Int()
		}
		data := res.Get("data")
		if !data.IsArray() {
			if page == 1 && total == 0 && (!data.Exists() || data.Type == gjson.Null) {
				return gjson.Parse("[]"), nil
			}
			return gjson.Result{}, fmt.Errorf("page %d: expected a list in `data`, got: %s", page, data.Type)
		}
		n := 0
		data.ForEach(func(_, item gjson.Result) bool {
			items = append(items, item.Raw)
			n++
			return true
		})
		switch {
		case total >= 0 && int64(len(items)) >= total:
			return gjson.Parse("[" + strings.Join(items, ",") + "]"), nil
		case n < doNotDecryptListApplicationsPageSize && total >= 0:
			return gjson.Result{}, fmt.Errorf("page %d holds %d applications and is the last one, but only %d of %d were read", page, n, len(items), total)
		case n < doNotDecryptListApplicationsPageSize:
			return gjson.Parse("[" + strings.Join(items, ",") + "]"), nil
		}
	}
}

// doNotDecryptListWithoutApplicationList is what an object that has no exception application list is read as: one without
// applications if its `totalApplications` is 0, otherwise it is an error, the applications cannot be found.
func doNotDecryptListWithoutApplicationList(object gjson.Result) (gjson.Result, error) {
	total := object.Get("totalApplications")
	if total.Type != gjson.Number || total.Int() != 0 {
		return object, fmt.Errorf("the object has no exception application list (exceptionapplicationlistId), but it is not known to have no applications either (totalApplications: %s)", doNotDecryptListRawOrMissing(total))
	}
	return doNotDecryptListSetApplications(object, "[]")
}

// doNotDecryptListRawOrMissing returns the JSON of a value for an error message, or `missing` if there is none.
func doNotDecryptListRawOrMissing(value gjson.Result) string {
	if !value.Exists() {
		return "missing"
	}
	return value.Raw
}

// doNotDecryptListApplicationsFromItems puts the items of the exception application list (a JSON array) into the object as
// `applications`, each with its `applicationId` and its `applicationName` (left out if the item has none). An item without a
// numeric `applicationId` and an application that is listed twice are an error: the set `applications` cannot hold them.
// The `action` of an item is not looked at, the lists were only seen holding applications that are not decrypted.
func doNotDecryptListApplicationsFromItems(object gjson.Result, items gjson.Result) (gjson.Result, error) {
	if !items.IsArray() {
		return object, fmt.Errorf("expected a list of applications of the exception application list, got: %s", items.Type)
	}
	applications := "[]"
	seen := map[int64]struct{}{}
	var invalid error
	items.ForEach(func(_, item gjson.Result) bool {
		id := item.Get("applicationId")
		if !item.IsObject() || id.Type != gjson.Number {
			invalid = fmt.Errorf("expected an application with a number as applicationId in the exception application list, got: %s", id.Type)
			return false
		}
		if _, ok := seen[id.Int()]; ok {
			invalid = fmt.Errorf("the application %d is listed more than once in the exception application list", id.Int())
			return false
		}
		seen[id.Int()] = struct{}{}
		application, _ := sjson.Set("", "applicationId", id.Int())
		if name := item.Get("applicationName"); name.Type == gjson.String {
			application, _ = sjson.Set(application, "applicationName", name.String())
		}
		applications, _ = sjson.SetRaw(applications, "-1", application)
		return true
	})
	if invalid != nil {
		return object, invalid
	}
	return doNotDecryptListSetApplications(object, applications)
}

// doNotDecryptListSetApplications puts the applications (a JSON array) into the object as `applications`.
func doNotDecryptListSetApplications(object gjson.Result, applications string) (gjson.Result, error) {
	body, err := sjson.SetRaw(object.Raw, "applications", applications)
	if err != nil {
		return object, fmt.Errorf("failed to add the applications to the object: %w", err)
	}
	return gjson.Parse(body), nil
}

// doNotDecryptListWithLists returns the object with its destinations and its applications, which the API does not return
// with it, see doNotDecryptListWithDestinations() and doNotDecryptListWithApplications(). It is what Read() of the resource
// and of the data source read, and what is read again after Create() and Update().
func doNotDecryptListWithLists(ctx context.Context, client *secureaccess.Client, object gjson.Result, reqMods ...func(*secureaccess.Req)) (gjson.Result, error) {
	body, err := doNotDecryptListWithDestinations(ctx, client, object, reqMods...)
	if err != nil {
		return object, err
	}
	return doNotDecryptListWithApplications(ctx, client, body, reqMods...)
}

// doNotDecryptListIsComplete reports whether an object that was found in the answer of the list request can be read as it
// is: it exists, has a destination list, and either an exception application list or a `totalApplications` of 0 (it is
// then read as one without applications, see doNotDecryptListWithoutApplicationList). Otherwise it is retrieved by its id
// first, so that a list item that lacks these fields does not make the read fail when the object itself has them.
func doNotDecryptListIsComplete(object gjson.Result) bool {
	_, destinationErr := doNotDecryptListDestinationListId(object)
	_, hasApplicationList := doNotDecryptListApplicationListId(object)
	total := object.Get("totalApplications")
	return object.Exists() && destinationErr == nil && (hasApplicationList || (total.Type == gjson.Number && total.Int() == 0))
}

// toCreateRequest builds the POST body of a create and the PUT requests that add the destinations that the POST cannot
// take, the API accepts at most doNotDecryptListMaxItemsPerRequest destinations in one request. The plan is not changed.
func (data DoNotDecryptList) toCreateRequest(ctx context.Context) (body string, steps []doNotDecryptListStep) {
	createPlan := data
	var remaining []DoNotDecryptListDestinations
	if len(data.Destinations) > doNotDecryptListMaxItemsPerRequest {
		createPlan.Destinations = data.Destinations[:doNotDecryptListMaxItemsPerRequest]
		remaining = data.Destinations[doNotDecryptListMaxItemsPerRequest:]
	}
	body = createPlan.toBody(ctx, DoNotDecryptList{})
	body = createPlan.adjustBody(ctx, body)
	return body, doNotDecryptListChangeSteps(data.Name.ValueString(), true, remaining, nil, nil)
}

// fromReadBack fills the values that are unknown after Create() and Update() (the `id` of every destination, the `name` of
// every application and the totals) from the object that was read again (`readBack`, a JSON object with the destinations and
// the applications). If that read failed (`readErr`), the object is kept anyway: the answer of the last request is used (it has
// neither, so those ids and names stay empty and the next refresh reads them), and the returned diagnostics hold a warning.
func (data *DoNotDecryptList) fromReadBack(ctx context.Context, readBack string, readErr error, answer gjson.Result) diag.Diagnostics {
	var diags diag.Diagnostics
	if readErr != nil {
		diags.AddWarning("Destinations and applications not read back", doNotDecryptListNotReadBack(readErr))
		readBack = answer.Raw
	}
	data.fromBodyUnknowns(ctx, gjson.Parse(readBack))
	return diags
}

// doNotDecryptListNotReadBack is the text of the warning for a read after Create() or Update() that failed. The object is
// configured already, only the ids of the destinations and the names of the applications are missing: the answer of the last
// request has neither, so they stay empty and the next refresh reads them.
func doNotDecryptListNotReadBack(err error) string {
	return fmt.Sprintf("The object is configured, but its destinations and applications could not be read to get their ids and names. They are read at the next refresh: %s", err)
}

// doNotDecryptListWithoutEmptyComments returns the destinations (a JSON array) without the `comment` of those whose
// comment is null or empty. The configuration cannot hold an empty comment (a comment has at least one character), and
// the generated fromBody() reads a null as an empty string, so such a destination would differ from the configuration
// after an import, and the next update would remove it and add it again. How the API returns a missing comment is not
// known, this makes no difference.
func doNotDecryptListWithoutEmptyComments(destinations gjson.Result) string {
	result := destinations.Raw
	destinations.ForEach(func(index, destination gjson.Result) bool {
		if comment := destination.Get("comment"); comment.Exists() && (comment.Type == gjson.Null || comment.String() == "") {
			result, _ = sjson.Delete(result, fmt.Sprintf("%d.comment", index.Int()))
		}
		return true
	})
	return result
}

// doNotDecryptListDestinationsBody builds a JSON array of destinations. Comments are left out if withComment is false,
// the API does not need them to remove a destination.
func doNotDecryptListDestinationsBody(items []DoNotDecryptListDestinations, withComment bool) string {
	body := "[]"
	for _, item := range items {
		itemBody := ""
		itemBody, _ = sjson.Set(itemBody, "destination", item.Destination.ValueString())
		if withComment && !item.Description.IsNull() && !item.Description.IsUnknown() {
			itemBody, _ = sjson.Set(itemBody, "comment", item.Description.ValueString())
		}
		body, _ = sjson.SetRaw(body, "-1", itemBody)
	}
	return body
}

// doNotDecryptListFirstDuplicate returns the first destination that is listed more than once. The `string_patterns` reject
// uppercase letters, so an exact comparison is enough.
func doNotDecryptListFirstDuplicate(destinations []string) (string, bool) {
	seen := make(map[string]struct{}, len(destinations))
	for _, destination := range destinations {
		if _, ok := seen[destination]; ok {
			return destination, true
		}
		seen[destination] = struct{}{}
	}
	return "", false
}

// doNotDecryptListDestinationChanges compares the destinations of the state and of the plan:
//   - upsert: new destinations, and destinations with a changed comment (adding an existing destination updates its comment)
//   - gone: destinations that are not in the plan anymore
func doNotDecryptListDestinationChanges(state, plan []DoNotDecryptListDestinations) (upsert, gone []DoNotDecryptListDestinations) {
	stateComments := make(map[string]types.String, len(state))
	for _, item := range state {
		stateComments[item.Destination.ValueString()] = item.Description
	}
	planned := make(map[string]struct{}, len(plan))
	for _, item := range plan {
		destination := item.Destination.ValueString()
		planned[destination] = struct{}{}
		if old, exists := stateComments[destination]; !exists || !item.Description.Equal(old) {
			upsert = append(upsert, item)
		}
	}
	for _, item := range state {
		if _, ok := planned[item.Destination.ValueString()]; !ok {
			gone = append(gone, item)
		}
	}
	return upsert, gone
}

// doNotDecryptListStep is one request of an update, together with the changes it makes. The changes are kept to be able
// to tell what is applied if a later request of the same update fails.
type doNotDecryptListStep struct {
	// body is the PUT payload.
	body                                string
	removeDestinations, addDestinations []DoNotDecryptListDestinations
	// Applications and categories can only be added, the API cannot remove them (see doNotDecryptListRemovalDiagnostics).
	addApplications, addCategories []int64
}

// doNotDecryptListChangeSteps builds the PUT requests that add (`add` is true) or remove destinations. Destinations are
// split into chunks. Applications and categories are added with the first chunk: the API rejects the fields that remove
// them ("is not an allowed field"), so they are ignored if `add` is false.
// Returns nothing if there is nothing to change.
func doNotDecryptListChangeSteps(name string, add bool, destinations []DoNotDecryptListDestinations, applications, categories []int64) []doNotDecryptListStep {
	if !add {
		applications, categories = nil, nil
	}
	if len(destinations) == 0 && len(applications) == 0 && len(categories) == 0 {
		return nil
	}
	verb := "remove"
	if add {
		verb = "add"
	}
	var steps []doNotDecryptListStep
	for first, i := true, 0; first || i < len(destinations); first, i = false, i+doNotDecryptListMaxItemsPerRequest {
		var step doNotDecryptListStep
		step.body, _ = sjson.Set("", "name", name)
		if first {
			if len(applications) > 0 {
				step.body, _ = sjson.Set(step.body, "addApplications", applications)
			}
			if len(categories) > 0 {
				step.body, _ = sjson.Set(step.body, "addDecryptExceptionCategories", categories)
			}
		}
		var chunk []DoNotDecryptListDestinations
		if end := min(i+doNotDecryptListMaxItemsPerRequest, len(destinations)); end > i {
			chunk = destinations[i:end]
			step.body, _ = sjson.SetRaw(step.body, verb+"Destinations", doNotDecryptListDestinationsBody(chunk, add))
		}
		if add {
			step.addDestinations = chunk
			if first {
				step.addApplications, step.addCategories = applications, categories
			}
		} else {
			step.removeDestinations = chunk
		}
		steps = append(steps, step)
	}
	return steps
}

// toUpdateSteps builds the requests for an update. The API does not take full lists on update, but lists of
// destinations to add and to remove, and of applications and categories to add. Those are calculated from the state and
// the plan. The API cannot remove applications and categories: a plan that would remove them is refused before any request
// is built (see doNotDecryptListRemovalDiagnostics), so applications and categories are only ever added here, while
// destinations (domain names, IP addresses and CIDR blocks) are added and removed alike.
// The requests are ordered so that a failure leaves as much as possible in place:
//  1. additions, which are idempotent (an existing destination only gets its comment updated)
//  2. removal of the destinations that are gone
//
// If nothing but the name changes, a single request with the name is returned.
func (data DoNotDecryptList) toUpdateSteps(ctx context.Context, state DoNotDecryptList) []doNotDecryptListStep {
	name := data.Name.ValueString()

	upsert, gone := doNotDecryptListDestinationChanges(state.Destinations, data.Destinations)

	steps := doNotDecryptListChangeSteps(name, true, upsert,
		doNotDecryptListApplicationsAdded(state.Applications, data.Applications),
		doNotDecryptListCategoriesAdded(state.ContentCategories, data.ContentCategories))
	steps = append(steps, doNotDecryptListChangeSteps(name, false, gone, nil, nil)...)

	// The name is part of every PUT, so a name that changed is sent with the first request.
	if len(steps) == 0 {
		body, _ := sjson.Set("", "name", name)
		steps = append(steps, doNotDecryptListStep{body: body})
	}
	return steps
}

// doNotDecryptListRemovalDiagnostics reports applications and content categories that a change would remove from an
// existing list. The API cannot do that: the update request rejects removeApplications and
// removeDecryptExceptionCategories with 400 "is not an allowed field", also together with other changes, PATCH is not
// routed, and the application list behind the object is not reachable through the application lists API (it is read through
// /policies/v2/exceptionApplicationLists, a removal through that route was not tried, see the YAML). They can only be
// added. This was observed on the int environment of the API.
//
// The plan only gets warnings (`asWarning`), Update() refuses with errors before it sends anything.
func doNotDecryptListRemovalDiagnostics(applications, categories []int64, asWarning bool) diag.Diagnostics {
	var diags diag.Diagnostics
	report := func(attribute, what string, ids []int64) {
		if len(ids) == 0 {
			return
		}
		values := make([]string, len(ids))
		for i, id := range ids {
			values[i] = strconv.FormatInt(id, 10)
		}
		summary := "Removing " + what + " is not supported"
		detail := "The Secure Access API cannot remove " + what + " from an existing Do Not Decrypt List, they can only be added. " +
			"The configuration would remove: " + strings.Join(values, ", ") + ". "
		advice := "Add them back to the configuration."
		if asWarning {
			diags.AddAttributeWarning(path.Root(attribute), summary, detail+"Applying this plan fails. "+advice)
		} else {
			diags.AddAttributeError(path.Root(attribute), summary, detail+advice+" Nothing was changed.")
		}
	}
	report("applications", "applications", applications)
	report("content_categories", "content categories", categories)
	return diags
}

// applyStep applies the changes of a request that the API accepted to the model. It is used to keep track of what the
// API holds if a later request of the same update fails. The next refresh would correct the destinations (they are read
// from the destination list), the applications (from the exception application list) and the names of the categories.
func (data *DoNotDecryptList) applyStep(ctx context.Context, name types.String, step doNotDecryptListStep) {
	data.Name = name
	touched := make(map[string]struct{}, len(step.removeDestinations)+len(step.addDestinations))
	for _, item := range step.removeDestinations {
		touched[item.Destination.ValueString()] = struct{}{}
	}
	for _, item := range step.addDestinations {
		touched[item.Destination.ValueString()] = struct{}{}
	}
	var destinations []DoNotDecryptListDestinations
	for _, item := range data.Destinations {
		if _, ok := touched[item.Destination.ValueString()]; !ok {
			destinations = append(destinations, item)
		}
	}
	data.Destinations = append(destinations, step.addDestinations...)
	data.Applications = doNotDecryptListAddApplications(data.Applications, step.addApplications)
	data.ContentCategories = doNotDecryptListAddCategories(data.ContentCategories, step.addCategories)
}
