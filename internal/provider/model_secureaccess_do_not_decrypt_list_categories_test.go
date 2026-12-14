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
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// The content categories are configured by id and read back with their name. The helpers below translate between the
// objects of the model and the plain ids that the API takes.
func TestDoNotDecryptListCategoryIds(t *testing.T) {
	unknown := DoNotDecryptListContentCategories{Id: types.Int64Unknown(), Name: types.StringUnknown()}
	null := DoNotDecryptListContentCategories{Id: types.Int64Null(), Name: types.StringNull()}

	t.Run("a category without a known id is left out", func(t *testing.T) {
		categories := append(dndCategories(12), unknown, null)
		categories = append(categories, dndCategories(13)...)
		if got, want := doNotDecryptListCategoryIds(categories), []int64{12, 13}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		if got := doNotDecryptListCategoryIds(nil); got != nil {
			t.Errorf("got %v for no categories", got)
		}
	})

	t.Run("added and removed are calculated from the ids, the names do not matter", func(t *testing.T) {
		state := []DoNotDecryptListContentCategories{
			{Id: types.Int64Value(1), Name: types.StringValue("One")},
			{Id: types.Int64Value(2), Name: types.StringValue("Two")},
		}
		plan := append(dndCategories(2, 3), unknown)
		if got, want := doNotDecryptListCategoriesAdded(state, plan), []int64{3}; !slices.Equal(got, want) {
			t.Errorf("added = %v, want %v (category 2 is held already, the unknown one is not a value yet)", got, want)
		}
		if got, want := doNotDecryptListCategoriesRemoved(state, plan), []int64{1}; !slices.Equal(got, want) {
			t.Errorf("removed = %v, want %v", got, want)
		}
		if got, want := doNotDecryptListCategoriesRemoved(state, nil), []int64{1, 2}; !slices.Equal(got, want) {
			t.Errorf("removed without a plan = %v, want %v (no categories in the configuration removes all)", got, want)
		}
		if got, want := doNotDecryptListCategoriesAdded(nil, dndCategories(5, 6)), []int64{5, 6}; !slices.Equal(got, want) {
			t.Errorf("added to nothing = %v, want %v", got, want)
		}
	})

	t.Run("adding keeps what is there and does not duplicate", func(t *testing.T) {
		held := []DoNotDecryptListContentCategories{{Id: types.Int64Value(5), Name: types.StringValue("Five")}}
		got := doNotDecryptListAddCategories(held, []int64{5, 6, 6})
		if len(got) != 2 || got[0].Name.ValueString() != "Five" || got[1].Id.ValueInt64() != 6 || !got[1].Name.IsNull() {
			t.Errorf("got %+v, want 5 with its name kept and 6 once with no name yet", got)
		}
		if len(held) != 1 {
			t.Errorf("the categories that were passed in must not change: %+v", held)
		}
		if got := doNotDecryptListAddCategories(nil, nil); got != nil {
			t.Errorf("nothing added to nothing must stay null, got %+v", got)
		}
		if got := doNotDecryptListAddCategories([]DoNotDecryptListContentCategories{}, nil); got != nil {
			t.Errorf("an empty set that stays empty is null, got %+v", got)
		}
		if got := doNotDecryptListAddCategories(nil, []int64{7}); len(got) != 1 || got[0].Id.ValueInt64() != 7 {
			t.Errorf("got %+v", got)
		}
	})
}

// The generated body has the categories as objects, the API takes a list of ids when the list is created: adjustBody() replaces
// whatever the generated body holds. The input is what the generated toBody() writes for a category: an object.
func TestDoNotDecryptListCategoriesInCreateBody(t *testing.T) {
	ctx := context.Background()
	generated := `{"name":"n","destinations":[],"decryptExceptionCategories":[{"categoryId":12},{"categoryId":13}]}`
	body := func(categories []DoNotDecryptListContentCategories) string {
		plan := DoNotDecryptList{Name: types.StringValue("n"), ContentCategories: categories}
		return plan.adjustBody(ctx, generated)
	}

	t.Run("the ids are sent as a list of numbers", func(t *testing.T) {
		got := body(append(dndCategories(12), dndCategories(13)...))
		if gjson.Get(got, "decryptExceptionCategories").Raw != `[12,13]` {
			t.Errorf("got %s", got)
		}
		if strings.Contains(got, "categoryId") {
			t.Errorf("the objects of the generated body must be gone: %s", got)
		}
	})
	t.Run("an id that is not known is not sent", func(t *testing.T) {
		categories := append(dndCategories(12), DoNotDecryptListContentCategories{Id: types.Int64Unknown(), Name: types.StringUnknown()})
		if got := body(categories); gjson.Get(got, "decryptExceptionCategories").Raw != `[12]` {
			t.Errorf("got %s", got)
		}
	})
	t.Run("without categories the field is not sent", func(t *testing.T) {
		if got := body(nil); gjson.Get(got, "decryptExceptionCategories").Exists() {
			t.Errorf("got %s", got)
		}
	})
}

// ModifyPlan reads the plan and the state before they fit into the model (a value can be unknown), so the categories are
// read from the set itself.
func TestDoNotDecryptListCategorySet(t *testing.T) {
	elemType := types.ObjectType{AttrTypes: map[string]attr.Type{"id": types.Int64Type, "name": types.StringType}}
	category := func(id attr.Value) attr.Value {
		return types.ObjectValueMust(elemType.AttrTypes, map[string]attr.Value{"id": id, "name": types.StringUnknown()})
	}
	set := func(elements ...attr.Value) types.Set { return types.SetValueMust(elemType, elements) }

	t.Run("ids of a set", func(t *testing.T) {
		got := doNotDecryptListIdsOfSet(set(category(types.Int64Value(12)), category(types.Int64Value(13)), category(types.Int64Unknown()), category(types.Int64Null())))
		slices.Sort(got)
		if want := []int64{12, 13}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		if got := doNotDecryptListIdsOfSet(types.SetNull(elemType)); got != nil {
			t.Errorf("a null set has no ids, got %v", got)
		}
		if got := doNotDecryptListIdsOfSet(types.SetUnknown(elemType)); got != nil {
			t.Errorf("an unknown set has no ids, got %v", got)
		}
	})

	t.Run("known", func(t *testing.T) {
		for name, tc := range map[string]struct {
			set  types.Set
			want bool
		}{
			"ids are known":                        {set(category(types.Int64Value(12))), true},
			"no categories at all":                 {types.SetNull(elemType), true},
			"an empty set":                         {set(), true},
			"the whole set is unknown":             {types.SetUnknown(elemType), false},
			"an element is unknown":                {set(category(types.Int64Value(12)), types.ObjectUnknown(elemType.AttrTypes)), false},
			"the id of an element is unknown":      {set(category(types.Int64Value(12)), category(types.Int64Unknown())), false},
			"a null element has no id to wait for": {set(types.ObjectNull(elemType.AttrTypes)), true},
		} {
			if got := doNotDecryptListIdSetKnown(tc.set); got != tc.want {
				t.Errorf("%s: got %v, want %v", name, got, tc.want)
			}
		}
	})
}

// adjustBody must never let the objects of the generated body reach the API, also if none of the categories has a usable
// id: the generated toBody() writes an unknown id as {"categoryId":0} and a null one as an empty object.
func TestDoNotDecryptListCategoriesInCreateBodyWithoutIds(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		categories []DoNotDecryptListContentCategories
		generated  string
	}{
		"only an unknown id": {[]DoNotDecryptListContentCategories{{Id: types.Int64Unknown(), Name: types.StringUnknown()}}, `{"name":"n","decryptExceptionCategories":[{"categoryId":0}]}`},
		"only a null id":     {[]DoNotDecryptListContentCategories{{Id: types.Int64Null(), Name: types.StringNull()}}, `{"name":"n","decryptExceptionCategories":[{}]}`},
	} {
		plan := DoNotDecryptList{Name: types.StringValue("n"), ContentCategories: tc.categories}
		got := plan.adjustBody(ctx, tc.generated)
		if gjson.Get(got, "decryptExceptionCategories").Exists() {
			t.Errorf("%s: the field must not be sent, got %s", name, got)
		}
	}
}

// The categories that Update() tracks in the interim state are built from the state it was copied from (`interim := state`
// shares the backing array), so adding must not write into the array of the slice that is passed in.
func TestDoNotDecryptListAddCategoriesDoesNotWriteIntoItsInput(t *testing.T) {
	held := make([]DoNotDecryptListContentCategories, 1, 4) // spare capacity: an append would not reallocate
	held[0] = DoNotDecryptListContentCategories{Id: types.Int64Value(5), Name: types.StringValue("Five")}

	got := doNotDecryptListAddCategories(held, []int64{6})
	if len(got) != 2 || got[1].Id.ValueInt64() != 6 {
		t.Fatalf("got %+v", got)
	}
	if spare := held[:cap(held)][1]; !spare.Id.IsNull() || !spare.Name.IsNull() {
		t.Errorf("the array of the input slice was written into: %+v", spare)
	}

	// two results from the same input must not influence each other
	other := doNotDecryptListAddCategories(held, []int64{7})
	if got[1].Id.ValueInt64() != 6 || other[1].Id.ValueInt64() != 7 {
		t.Errorf("results share memory: %+v and %+v", got, other)
	}
}

// After an import the categories of the object are all read, and a list without any is null, like the configuration of
// such a list (an empty set would be a difference that the next plan wants to remove).
func TestDoNotDecryptListFromBodyImportCategories(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		body string
		want []int64
	}{
		"the object has no categories field": {`{"name":"n"}`, nil},
		"an empty list":                      {`{"name":"n","decryptExceptionCategories":[]}`, nil},
		"one category":                       {`{"name":"n","decryptExceptionCategories":[{"categoryId":72,"name":"Academic Fraud"}]}`, []int64{72}},
		"two categories":                     {`{"name":"n","decryptExceptionCategories":[{"categoryId":72,"name":"A"},{"categoryId":415,"name":"B"}]}`, []int64{72, 415}},
	} {
		var imported DoNotDecryptList
		imported.fromBodyImport(ctx, gjson.Parse(tc.body))
		if tc.want == nil {
			if imported.ContentCategories != nil {
				t.Errorf("%s: want a nil slice (a null set), got %+v", name, imported.ContentCategories)
			}
			continue
		}
		if got := doNotDecryptListCategoryIds(imported.ContentCategories); !slices.Equal(got, tc.want) {
			t.Errorf("%s: ids = %v, want %v", name, got, tc.want)
		}
	}
}
