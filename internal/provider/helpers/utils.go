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

package helpers

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func GetStringList(result []gjson.Result) types.List {
	v := make([]attr.Value, len(result))
	for r := range result {
		v[r] = types.StringValue(result[r].String())
	}
	return types.ListValueMust(types.StringType, v)
}

func GetStringListFromStringSlice(result []string) types.List {
	v := make([]attr.Value, len(result))
	for i, e := range result {
		v[i] = types.StringValue(e)
	}
	return types.ListValueMust(types.StringType, v)
}

func GetInt64List(result []gjson.Result) types.List {
	v := make([]attr.Value, len(result))
	for r := range result {
		v[r] = types.Int64Value(result[r].Int())
	}
	return types.ListValueMust(types.Int64Type, v)
}

func GetStringSet(result []gjson.Result) types.Set {
	v := make([]attr.Value, len(result))
	for r := range result {
		v[r] = types.StringValue(result[r].String())
	}
	return types.SetValueMust(types.StringType, v)
}

func GetInt64Set(result []gjson.Result) types.Set {
	v := make([]attr.Value, len(result))
	for r := range result {
		v[r] = types.Int64Value(result[r].Int())
	}
	return types.SetValueMust(types.Int64Type, v)
}

// ToLower is the same as strings.ToLower, except it cares to not to convert null/unknown strings
// into empty strings.
func ToLower(s basetypes.StringValue) basetypes.StringValue {
	if s.IsUnknown() || s.IsNull() {
		return s
	}

	return types.StringValue(strings.ToLower(s.ValueString()))
}

// IsConfigUpdatingAt checks whether the attribute given by the Path is not Equal() between plan and state.
func IsConfigUpdatingAt(ctx context.Context, tfsdkPlan tfsdk.Plan, tfsdkState tfsdk.State, where path.Path) (bool, diag.Diagnostics) {
	var pv, sv attr.Value

	diags := tfsdkPlan.GetAttribute(ctx, where, &pv)
	if diags.HasError() {
		return false, diags
	}

	diags = tfsdkState.GetAttribute(ctx, where, &sv)
	if diags.HasError() {
		return false, nil
	}

	return !sv.Equal(pv), diags
}

// SetGjson conveniently wraps sjson.SetRaw, so that it acts on gjson.Result directly.
func SetGjson(orig gjson.Result, path string, content gjson.Result) gjson.Result {
	s, err := sjson.SetRaw(orig.String(), path, content.String())
	if err != nil {
		panic(err)
	}

	return gjson.Parse(s)
}

// DifferenceStringSet returns the elements that are present in `b`, but not in `a`.
func DifferenceStringSet(ctx context.Context, a basetypes.SetValue, b basetypes.SetValue) basetypes.SetValue {
	// extract elements from both sets
	var aElements []string
	var bElements []string
	a.ElementsAs(ctx, &aElements, false)
	b.ElementsAs(ctx, &bElements, false)

	diff := []attr.Value{}
	m := map[string]bool{}

	// Mark in `m` all elements from `a`
	for _, v := range aElements {
		m[v] = true
	}

	// Iterate over `b` to find elements not marked in `m`
	for _, v := range bElements {
		// If element is not in `m`, add it to the diff
		if _, ok := m[v]; !ok {
			diff = append(diff, types.StringValue(v))
		}
	}

	return types.SetValueMust(types.StringType, diff)
}

// DifferenceInt64 returns the values that are present in `a`, but not in `b`, in the order of `a`.
// Mind the argument order: DifferenceStringSet returns the elements that are present in its second argument.
func DifferenceInt64(a, b []int64) []int64 {
	var diff []int64
	for _, v := range a {
		if !slices.Contains(b, v) {
			diff = append(diff, v)
		}
	}

	return diff
}

// GetKeyValue returns a canonical string of a gjson value for matching list elements by their id attributes.
// Arrays are converted to a sorted, joined representation so that they can be compared with ListSetKeyValue.
func GetKeyValue(v gjson.Result) string {
	if !v.IsArray() {
		return v.String()
	}
	arr := v.Array()
	elems := make([]string, len(arr))
	for i, e := range arr {
		elems[i] = e.String()
	}
	sort.Strings(elems)
	return strings.Join(elems, "\x00")
}

// ListSetKeyValue returns a canonical string of a List or Set of primitives, comparable with GetKeyValue.
// Element order is ignored.
func ListSetKeyValue(l interface{ Elements() []attr.Value }) string {
	values := l.Elements()
	elems := make([]string, len(values))
	for i, e := range values {
		switch v := e.(type) {
		case types.String:
			elems[i] = v.ValueString()
		case types.Int64:
			elems[i] = strconv.FormatInt(v.ValueInt64(), 10)
		case types.Bool:
			elems[i] = strconv.FormatBool(v.ValueBool())
		default:
			elems[i] = e.String()
		}
	}
	sort.Strings(elems)
	return strings.Join(elems, "\x00")
}

// GetSettings converts a list of `{"settingName": ..., "settingValue": ...}` objects into a map keyed by setting name.
// Settings with a null value are omitted.
func GetSettings(res gjson.Result) map[string]gjson.Result {
	settings := make(map[string]gjson.Result)
	res.ForEach(func(_, v gjson.Result) bool {
		if value := v.Get("settingValue"); value.Exists() && value.Type != gjson.Null {
			settings[v.Get("settingName").String()] = value
		}
		return true
	})
	return settings
}
