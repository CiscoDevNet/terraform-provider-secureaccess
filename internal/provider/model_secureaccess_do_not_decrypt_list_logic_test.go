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

// Manual unit tests (no API needed) of the hand-written decisions that Create(), Read() and Update() make. The functions are
// pure, what the API answers is not simulated: the acceptance tests against the real API confirm the lifecycle.

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

func TestDoNotDecryptListAdjustBodyDestinations(t *testing.T) {
	ctx := context.Background()
	plan := DoNotDecryptList{Name: types.StringValue("n")}

	t.Run("destinations are required on create, also if there are none", func(t *testing.T) {
		if got := plan.adjustBody(ctx, `{"name":"n"}`); got != `{"name":"n","destinations":[]}` {
			t.Errorf("got %s", got)
		}
	})
	t.Run("destinations that the body holds stay", func(t *testing.T) {
		in := `{"name":"n","destinations":[{"destination":"a.com"}]}`
		if got := plan.adjustBody(ctx, in); got != in {
			t.Errorf("got %s", got)
		}
	})
}

// The API takes at most doNotDecryptListMaxItemsPerRequest destinations in one request, the POST takes the first ones and
// the rest is added with PUT requests.
func TestDoNotDecryptListCreateRequest(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		destinations int
		inPost       int
		steps        []int // number of destinations of each PUT
	}{
		{0, 0, nil},
		{1, 1, nil},
		{500, 500, nil},
		{501, 500, []int{1}},
		{1000, 500, []int{500}},
		{1001, 500, []int{500, 1}},
	} {
		plan := DoNotDecryptList{Name: types.StringValue("n"), Destinations: dndDestinations(tc.destinations), Applications: nil}
		body, steps := plan.toCreateRequest(ctx)

		if got := int(gjson.Get(body, "destinations.#").Int()); got != tc.inPost {
			t.Errorf("%d destinations: %d in the POST, want %d", tc.destinations, got, tc.inPost)
		}
		var sizes []int
		var sent []string
		for _, step := range steps {
			sizes = append(sizes, len(gjson.Get(step.body, "addDestinations").Array()))
			if gjson.Get(step.body, "name").String() != "n" {
				t.Errorf("%d destinations: a PUT without the name: %s", tc.destinations, step.body)
			}
			for _, destination := range gjson.Get(step.body, "addDestinations.#.destination").Array() {
				sent = append(sent, destination.String())
			}
		}
		if !slices.Equal(sizes, tc.steps) {
			t.Errorf("%d destinations: PUT sizes %v, want %v", tc.destinations, sizes, tc.steps)
		}
		if len(sent) > 0 && sent[0] != "host500.example.com" {
			t.Errorf("%d destinations: the PUTs must continue where the POST ends, they start with %s", tc.destinations, sent[0])
		}
		if len(plan.Destinations) != tc.destinations {
			t.Errorf("%d destinations: the plan was shortened to %d, it is the state that is set afterwards", tc.destinations, len(plan.Destinations))
		}
	}
}

func TestDoNotDecryptListChangeStepsBodies(t *testing.T) {
	t.Run("applications and categories alone make a request without destinations", func(t *testing.T) {
		steps := doNotDecryptListChangeSteps("n", true, nil, []int64{1}, []int64{2})
		if len(steps) != 1 || steps[0].body != `{"name":"n","addApplications":[1],"addDecryptExceptionCategories":[2]}` {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("a removal never carries applications or categories", func(t *testing.T) {
		if steps := doNotDecryptListChangeSteps("n", false, nil, []int64{1}, []int64{2}); steps != nil {
			t.Errorf("got %+v", steps)
		}
		steps := doNotDecryptListChangeSteps("n", false, []DoNotDecryptListDestinations{dndDestination("a.com", "x")}, []int64{1}, []int64{2})
		if len(steps) != 1 || steps[0].body != `{"name":"n","removeDestinations":[{"destination":"a.com"}]}` {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("nothing to change", func(t *testing.T) {
		if steps := doNotDecryptListChangeSteps("n", true, nil, nil, nil); steps != nil {
			t.Errorf("got %+v", steps)
		}
	})
}

// The name is part of every PUT, so the interim state that Update() keeps after a request has the new name whatever the
// request did.
func TestDoNotDecryptListApplyStepSetsTheName(t *testing.T) {
	ctx := context.Background()
	state := DoNotDecryptList{
		Name:         types.StringValue("old"),
		Destinations: []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("10.10.10.10", "")},
		Applications: nil,
	}
	plan := state
	plan.Name = types.StringValue("new")
	plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "")}
	steps := plan.toUpdateSteps(ctx, state)
	if len(steps) != 1 || len(steps[0].removeDestinations) != 1 {
		t.Fatalf("want one removal request, got %+v", steps)
	}
	interim := state
	interim.applyStep(ctx, plan.Name, steps[0])
	if interim.Name.ValueString() != "new" {
		t.Errorf("name = %q after a removal", interim.Name.ValueString())
	}
	if len(interim.Destinations) != 1 || interim.Destinations[0].Destination.ValueString() != "a.com" {
		t.Errorf("destinations = %v", interim.Destinations)
	}
}

func TestDoNotDecryptListWithoutDestinationList(t *testing.T) {
	listErr := errors.New("the object has no destination list")

	body, err := doNotDecryptListWithoutDestinationList(gjson.Parse(`{"id":5,"name":"n","totalDomains":0,"totalIps":0}`), listErr)
	if err != nil || body.Get("destinations").Raw != `[]` || body.Get("name").String() != "n" {
		t.Errorf("an object without destinations: body %s, err %v", body.Raw, err)
	}
	for _, object := range []string{`{"id":5,"totalDomains":1,"totalIps":0}`, `{"id":5,"totalDomains":0,"totalIps":2}`, `{"id":5,"totalDomains":0}`, `{"id":5,"totalIps":0}`, `{"id":5}`} {
		if _, err := doNotDecryptListWithoutDestinationList(gjson.Parse(object), listErr); !errors.Is(err, listErr) {
			t.Errorf("%s: an object that may have destinations but no destination list must be an error, got %v", object, err)
		}
	}
}

func TestDoNotDecryptListAddDestinations(t *testing.T) {
	body, err := doNotDecryptListAddDestinations(gjson.Parse(`{"id":5,"name":"n","destinations":[{"destination":"old.com"}]}`), `[{"id":1,"destination":"a.com"},{"id":2,"destination":"b.com"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if got := body.Get("destinations.#.destination").Raw; got != `["a.com","b.com"]` {
		t.Errorf("destinations = %s in %s", got, body.Raw)
	}
	if body.Get("id").Int() != 5 || body.Get("name").String() != "n" {
		t.Errorf("the rest of the object must stay: %s", body.Raw)
	}
}

func TestDoNotDecryptListIsComplete(t *testing.T) {
	for name, tc := range map[string]struct {
		object string
		want   bool
	}{
		"an object with both lists":                                  {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":9}`, true},
		"an object without a destination list":                       {`{"id":5,"exceptionapplicationlistId":9}`, false},
		"a destination list id of zero":                              {`{"id":5,"exceptiondomainlistId":0,"exceptionapplicationlistId":9}`, false},
		"no object":                                                  {``, false},
		"a destination list id that is null":                         {`{"id":5,"exceptiondomainlistId":null,"exceptionapplicationlistId":9}`, false},
		"no field of the exception application list, no total":       {`{"id":5,"exceptiondomainlistId":777}`, false},
		"no application list but no application either":              {`{"id":5,"exceptiondomainlistId":777,"totalApplications":0}`, true},
		"an application list id of zero, no application":             {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":0,"totalApplications":0}`, true},
		"an application list id that is null, no application":        {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":null,"totalApplications":0}`, true},
		"an application list id of zero but applications (re-read)":  {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":0,"totalApplications":3}`, false},
		"an application list id that is null and no total (re-read)": {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":null}`, false},
		"an application list id and a total that is not a number":    {`{"id":5,"exceptiondomainlistId":777,"exceptionapplicationlistId":9,"totalApplications":"x"}`, true},
	} {
		if got := doNotDecryptListIsComplete(gjson.Parse(tc.object)); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

// After Create() and Update() the object is read again to get the ids of the destinations, the names of the applications
// and the totals. If that read fails the object is kept: one warning, the totals of the last answer, no value left unknown
// (the state may not hold one).
func TestDoNotDecryptListFromReadBack(t *testing.T) {
	ctx := context.Background()
	model := func() DoNotDecryptList {
		return DoNotDecryptList{
			Id:                types.StringValue("5"),
			Name:              types.StringValue("n"),
			Destinations:      []DoNotDecryptListDestinations{{Id: types.Int64Unknown(), Destination: types.StringValue("a.com"), Description: types.StringNull()}},
			Applications:      []DoNotDecryptListApplications{{Id: types.Int64Value(101), Name: types.StringUnknown()}},
			TotalDomains:      types.Int64Unknown(),
			TotalIps:          types.Int64Unknown(),
			TotalApplications: types.Int64Unknown(),
		}
	}
	readBack := `{"id":5,"name":"n","isDefault":false,"totalDomains":1,"totalIps":0,"totalApplications":1,"destinations":[{"id":71,"destination":"a.com"}],"applications":[{"applicationId":101,"applicationName":"Some App"}]}`
	answer := gjson.Parse(`{"id":5,"name":"n","isDefault":false,"totalDomains":1,"totalIps":0,"totalApplications":1}`)
	unknown := func(m DoNotDecryptList) bool {
		return m.Destinations[0].Id.IsUnknown() || m.Applications[0].Name.IsUnknown() || m.TotalDomains.IsUnknown() || m.TotalIps.IsUnknown() || m.TotalApplications.IsUnknown()
	}

	t.Run("the object that was read is used", func(t *testing.T) {
		m := model()
		diags := m.fromReadBack(ctx, readBack, nil, answer)
		if len(diags) != 0 || unknown(m) || m.Destinations[0].Id.ValueInt64() != 71 || m.TotalDomains.ValueInt64() != 1 {
			t.Errorf("diags %v, model %+v", diags, m)
		}
		if m.Applications[0].Name.ValueString() != "Some App" {
			t.Errorf("the name of the application comes from the object that was read: %+v", m.Applications)
		}
	})
	t.Run("a failed read is a warning and the answer of the last request is used", func(t *testing.T) {
		m := model()
		diags := m.fromReadBack(ctx, "", errors.New("boom"), answer)
		if len(diags) != 1 || diags.HasError() || diags[0].Summary() != "Destinations and applications not read back" || !strings.Contains(diags[0].Detail(), "boom") {
			t.Errorf("diags %v", diags)
		}
		if unknown(m) {
			t.Errorf("a value is still unknown: %+v", m)
		}
		if m.TotalDomains.ValueInt64() != 1 {
			t.Errorf("the totals come from the answer of the last request: %+v", m)
		}
		if !m.Destinations[0].Id.IsNull() {
			t.Errorf("the id of a destination stays empty until the next refresh: %+v", m.Destinations[0].Id)
		}
	})
}

func TestDoNotDecryptListUpdateRefusesRemovals(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	state := dndTestModel(dndApplications(1, 2), dndCategories(72, 415))
	categories, applications := "Removing content categories is not supported", "Removing applications is not supported"

	for name, tc := range map[string]struct {
		plan DoNotDecryptList
		want []string
	}{
		"a category is dropped":                 {dndTestModel(dndApplications(1, 2), dndCategories(72)), []string{categories}},
		"an application is dropped":             {dndTestModel(dndApplications(1), dndCategories(72, 415)), []string{applications}},
		"both sets are removed from the file":   {dndTestModel(nil, nil), []string{applications, categories}},
		"one is added while another is dropped": {dndTestModel(dndApplications(1, 2, 3), dndCategories(415)), []string{categories}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("Update() sent a request: %v", recovered)
				}
			}()
			prior := dndTestState(t, s, &state)
			plan := tc.plan
			resp := resource.UpdateResponse{State: dndTestState(t, s, &state)}
			(&DoNotDecryptListResource{}).Update(ctx, resource.UpdateRequest{Plan: dndTestPlan(t, s, &plan), State: prior}, &resp)

			var got []string
			for _, d := range resp.Diagnostics.Errors() {
				got = append(got, d.Summary())
				if !strings.Contains(d.Detail(), "Nothing was changed.") {
					t.Errorf("the error must say that nothing was changed: %s", d.Detail())
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("errors = %v, want %v", got, tc.want)
			}
			if !resp.State.Raw.Equal(prior.Raw) {
				t.Errorf("the state must stay as it was, nothing was applied")
			}
		})
	}
}

// A set cannot express the same destination with two comments, and destinations are removed by their value.
func TestDoNotDecryptListValidateConfig(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	elem := s.Attributes["destinations"].GetType().(types.SetType).ElemType.(types.ObjectType)
	validate := func(t *testing.T, destinations []DoNotDecryptListDestinations, set *types.Set) diag.Diagnostics {
		t.Helper()
		model := dndTestModel(nil, nil)
		model.Destinations = destinations
		state := dndTestState(t, s, &model)
		if set != nil {
			if diags := state.SetAttribute(ctx, path.Root("destinations"), *set); diags.HasError() {
				t.Fatal(diags)
			}
		}
		resp := resource.ValidateConfigResponse{}
		(&DoNotDecryptListResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)
		return resp.Diagnostics
	}
	object := func(destination attr.Value) attr.Value {
		return types.ObjectValueMust(elem.AttrTypes, map[string]attr.Value{"id": types.Int64Unknown(), "destination": destination, "description": types.StringNull()})
	}

	t.Run("different destinations pass", func(t *testing.T) {
		if diags := validate(t, []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("b.com", "x")}, nil); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("the same destination with two comments is rejected", func(t *testing.T) {
		diags := validate(t, []DoNotDecryptListDestinations{dndDestination("a.com", "first"), dndDestination("a.com", "second")}, nil)
		if len(diags) != 1 || diags[0].Summary() != "Duplicate destination" || !strings.Contains(diags[0].Detail(), "a.com") {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("no destinations pass", func(t *testing.T) {
		if diags := validate(t, nil, nil); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("what is not known yet is not checked", func(t *testing.T) {
		unknownSet := types.SetUnknown(elem)
		if diags := validate(t, nil, &unknownSet); len(diags) != 0 {
			t.Errorf("an unknown set: got %v", diags)
		}
		unknownValues := types.SetValueMust(elem, []attr.Value{object(types.StringUnknown()), object(types.StringUnknown()), object(types.StringNull())})
		if diags := validate(t, nil, &unknownValues); len(diags) != 0 {
			t.Errorf("unknown and null values: got %v", diags)
		}
	})
}
