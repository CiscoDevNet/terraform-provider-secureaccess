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

// Manual unit tests (no API needed): the update logic of the Do Not Decrypt List builds the add/remove requests the API expects

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
)

func dndDestinations(n int) []DoNotDecryptListDestinations {
	items := make([]DoNotDecryptListDestinations, n)
	for i := range items {
		items[i] = DoNotDecryptListDestinations{Destination: types.StringValue(fmt.Sprintf("host%d.example.com", i)), Description: types.StringNull()}
	}
	return items
}

func dndDestination(destination, comment string) DoNotDecryptListDestinations {
	item := DoNotDecryptListDestinations{Destination: types.StringValue(destination), Description: types.StringNull()}
	if comment != "" {
		item.Description = types.StringValue(comment)
	}
	return item
}

// dndApplications builds the applications of the model, as the configuration holds them: only the ids, the names are
// computed. Called without ids it returns nil, which is a null set.
func dndApplications(ids ...int64) []DoNotDecryptListApplications {
	var items []DoNotDecryptListApplications
	for _, id := range ids {
		items = append(items, DoNotDecryptListApplications{Id: types.Int64Value(id), Name: types.StringNull()})
	}
	return items
}

// dndCategories builds the content categories of the model, as the configuration holds them: only the ids, the names are
// computed. Called without ids it returns nil, which is a null set.
func dndCategories(ids ...int64) []DoNotDecryptListContentCategories {
	var items []DoNotDecryptListContentCategories
	for _, id := range ids {
		items = append(items, DoNotDecryptListContentCategories{Id: types.Int64Value(id), Name: types.StringNull()})
	}
	return items
}

func TestDoNotDecryptListChangeStepsChunking(t *testing.T) {
	for _, tc := range []struct {
		destinations, applications int
		wantSteps                  []int // number of destinations per request
	}{
		{0, 0, nil},
		{0, 2, []int{0}},
		{1, 0, []int{1}},
		{500, 0, []int{500}},
		{501, 0, []int{500, 1}},
		{1000, 0, []int{500, 500}},
		{1001, 2, []int{500, 500, 1}},
	} {
		for _, add := range []bool{true, false} {
			var applications []int64
			for i := 0; i < tc.applications; i++ {
				applications = append(applications, int64(100+i))
			}
			input := dndDestinations(tc.destinations)
			steps := doNotDecryptListChangeSteps("name", add, input, applications, applications) // the same ids as categories
			// applications are only added, the API cannot remove them: a removal without destinations is no request at all
			wantSteps := tc.wantSteps
			if !add && tc.destinations == 0 {
				wantSteps = nil
			}
			if len(steps) != len(wantSteps) {
				t.Fatalf("destinations=%d applications=%d add=%v: got %d requests, want %d", tc.destinations, tc.applications, add, len(steps), len(wantSteps))
			}
			verb := map[bool]string{true: "add", false: "remove"}[add]
			var sent []string
			for _, step := range steps {
				for _, destination := range gjson.Get(step.body, verb+"Destinations.#.destination").Array() {
					sent = append(sent, destination.String())
				}
			}
			var want []string
			for _, item := range input {
				want = append(want, item.Destination.ValueString())
			}
			if !slices.Equal(sent, want) {
				t.Errorf("destinations=%d add=%v: the requests do not carry every destination exactly once, in order", tc.destinations, add)
			}
			for i, step := range steps {
				if got := len(gjson.Get(step.body, verb+"Destinations").Array()); got != wantSteps[i] {
					t.Errorf("destinations=%d add=%v request %d: got %d destinations, want %d", tc.destinations, add, i, got, wantSteps[i])
				}
				if name := gjson.Get(step.body, "name").String(); name != "name" {
					t.Errorf("request %d: name = %q, every request must carry the name", i, name)
				}
				for _, field := range []string{verb + "Applications", verb + "DecryptExceptionCategories"} {
					if got, want := gjson.Get(step.body, field).Exists(), add && i == 0 && tc.applications > 0; got != want {
						t.Errorf("destinations=%d add=%v request %d: %s present = %v, want %v (only added, and only in the first request)", tc.destinations, add, i, field, got, want)
					}
				}
			}
		}
	}
}

func TestDoNotDecryptListDestinationChanges(t *testing.T) {
	state := []DoNotDecryptListDestinations{dndDestination("same.com", "x"), dndDestination("changed.com", "x"), dndDestination("cleared.com", "x"), dndDestination("gets-comment.com", ""), dndDestination("gone.com", "x")}
	plan := []DoNotDecryptListDestinations{dndDestination("same.com", "x"), dndDestination("changed.com", "y"), dndDestination("cleared.com", ""), dndDestination("gets-comment.com", "z"), dndDestination("new.com", "")}

	upsert, gone := doNotDecryptListDestinationChanges(state, plan)
	names := func(items []DoNotDecryptListDestinations) []string {
		var out []string
		for _, item := range items {
			out = append(out, item.Destination.ValueString())
		}
		return out
	}
	if got, want := names(upsert), []string{"changed.com", "cleared.com", "gets-comment.com", "new.com"}; !slices.Equal(got, want) {
		t.Errorf("upsert = %v, want %v (a new or a removed comment is set by adding the destination again, without removing it)", got, want)
	}
	if got, want := names(gone), []string{"gone.com"}; !slices.Equal(got, want) {
		t.Errorf("gone = %v, want %v", got, want)
	}
}

func TestDoNotDecryptListToUpdateSteps(t *testing.T) {
	ctx := context.Background()
	state := DoNotDecryptList{
		Name:              types.StringValue("old"),
		Destinations:      []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("b.com", "y"), dndDestination("keep.com", "")},
		Applications:      dndApplications(1, 2),
		ContentCategories: dndCategories(10),
	}

	t.Run("name only", func(t *testing.T) {
		plan := state
		plan.Name = types.StringValue("new")
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || steps[0].body != `{"name":"new"}` {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("additions come first and update comments, removals carry no comment, applications and categories are never removed", func(t *testing.T) {
		plan := state
		plan.Name = types.StringValue("new")
		// a.com: comment changed, b.com: removed, c.com: added, keep.com: unchanged
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "changed"), dndDestination("keep.com", ""), dndDestination("c.com", "z")}
		plan.Applications = dndApplications(2, 3)
		plan.ContentCategories = nil
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 2 {
			t.Fatalf("got %d requests, want 2: %+v", len(steps), steps)
		}
		add, remove := steps[0].body, steps[1].body
		if got := gjson.Get(add, "addDestinations.#.destination").Raw; got != `["a.com","c.com"]` {
			t.Errorf("added destinations = %s", got)
		}
		if got := gjson.Get(add, "addDestinations.0.comment").String(); got != "changed" {
			t.Errorf("added destination description = %q", got)
		}
		if got := gjson.Get(add, "addApplications").Raw; got != `[3]` {
			t.Errorf("added applications = %s", got)
		}
		if gjson.Get(add, "removeDestinations").Exists() || gjson.Get(remove, "addDestinations").Exists() {
			t.Errorf("additions and removals must be in separate requests: %s / %s", add, remove)
		}
		if got := gjson.Get(remove, "removeDestinations.#.destination").Raw; got != `["b.com"]` {
			t.Errorf("removed destinations = %s (a changed comment must not remove the destination)", got)
		}
		if gjson.Get(remove, "removeDestinations.0.comment").Exists() {
			t.Errorf("removal must not carry a comment: %s", remove)
		}
		// the plan drops application 1 and all categories, which the API cannot do: Update() refuses such a plan before it
		// builds any request, so a request must never carry the fields that the API rejects as "not an allowed field"
		for _, step := range steps {
			for _, field := range []string{"removeApplications", "removeDecryptExceptionCategories"} {
				if gjson.Get(step.body, field).Exists() {
					t.Errorf("a request carries %s, which the API rejects: %s", field, step.body)
				}
			}
		}
	})

	t.Run("domain names and IP addresses are removed with one request, after the additions", func(t *testing.T) {
		state := state
		state.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("10.10.10.10", ""), dndDestination("keep.com", "")}
		plan := state
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("keep.com", ""), dndDestination("new.com", "")}
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 2 {
			t.Fatalf("got %d requests, want 2: %+v", len(steps), steps)
		}
		if gjson.Get(steps[0].body, "addDestinations.#.destination").Raw != `["new.com"]` {
			t.Errorf("request 0 must add new.com: %+v", steps[0])
		}
		if gjson.Get(steps[1].body, "removeDestinations.#.destination").Raw != `["a.com","10.10.10.10"]` {
			t.Errorf("request 1 must remove the domain and the IP address, in the order of the state: %+v", steps[1])
		}
	})

	t.Run("a new name is sent with the first request, also if the only other change is a removal", func(t *testing.T) {
		state := state
		state.Destinations = []DoNotDecryptListDestinations{dndDestination("10.10.10.10", "")}
		plan := state
		plan.Name = types.StringValue("new")
		plan.Destinations = nil
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "name").String() != "new" || gjson.Get(steps[0].body, "removeDestinations.#.destination").Raw != `["10.10.10.10"]` {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("null destinations in the plan remove all", func(t *testing.T) {
		state := state
		state.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("b.com", ""), dndDestination("10.10.10.10", "")}
		plan := state
		plan.Destinations = nil
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || len(gjson.Get(steps[0].body, "removeDestinations").Array()) != 3 {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("removals are split into chunks", func(t *testing.T) {
		state := state
		state.Destinations = dndDestinations(501)
		for i := 0; i < 500; i++ {
			state.Destinations = append(state.Destinations, dndDestination(fmt.Sprintf("10.1.%d.%d", i/200, i%200), ""))
		}
		plan := state
		plan.Destinations = nil
		steps := plan.toUpdateSteps(ctx, state)
		var sizes []int
		var sent []string
		for _, step := range steps {
			sizes = append(sizes, len(gjson.Get(step.body, "removeDestinations").Array()))
			for _, destination := range gjson.Get(step.body, "removeDestinations.#.destination").Array() {
				sent = append(sent, destination.String())
			}
		}
		if len(sent) != 1001 || sent[0] != "host0.example.com" || sent[500] != "host500.example.com" || sent[501] != "10.1.0.0" || sent[1000] != "10.1.2.99" {
			t.Errorf("removals do not carry every destination exactly once, in order: %d destinations (%v...%v)", len(sent), sent[:1], sent[len(sent)-1:])
		}
		if !slices.Equal(sizes, []int{500, 500, 1}) {
			t.Errorf("removal request sizes = %v", sizes)
		}
	})
}

func TestDoNotDecryptListApplyStep(t *testing.T) {
	ctx := context.Background()
	state := DoNotDecryptList{
		Name:              types.StringValue("old"),
		Destinations:      []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("b.com", "y"), dndDestination("10.10.10.10", "")},
		Applications:      dndApplications(1, 2),
		ContentCategories: dndCategories(10),
	}
	plan := state
	plan.Name = types.StringValue("new")
	plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "changed"), dndDestination("c.com", "")}
	plan.Applications = dndApplications(1, 2, 3) // applications and categories are only added, never removed
	plan.ContentCategories = dndCategories(10, 11)

	steps := plan.toUpdateSteps(ctx, state) // add, remove (b.com and 10.10.10.10)
	if len(steps) != 2 {
		t.Fatalf("got %d requests, want 2: %+v", len(steps), steps)
	}
	original := slices.Clone(state.Destinations)
	interim := state
	interim.applyStep(ctx, plan.Name, steps[0]) // only the addition request was accepted

	if interim.Name.ValueString() != "new" {
		t.Errorf("name = %q", interim.Name.ValueString())
	}
	var got []string
	for _, item := range interim.Destinations {
		got = append(got, item.Destination.ValueString()+"="+item.Description.ValueString())
	}
	if want := []string{"b.com=y", "10.10.10.10=", "a.com=changed", "c.com="}; !slices.Equal(got, want) {
		t.Errorf("after the addition request destinations = %v, want %v (an existing destination is updated, not duplicated)", got, want)
	}
	if got := doNotDecryptListApplicationIds(interim.Applications); !slices.Equal(got, []int64{1, 2, 3}) {
		t.Errorf("applications = %v, want [1 2 3]", got)
	}
	if got := doNotDecryptListCategoryIds(interim.ContentCategories); !slices.Equal(got, []int64{10, 11}) {
		t.Errorf("categories = %v, want [10 11]", got)
	}
	if !slices.EqualFunc(original, state.Destinations, func(a, b DoNotDecryptListDestinations) bool { return a == b }) {
		t.Errorf("the state the interim copy was made from must not be modified")
	}

	interim.applyStep(ctx, plan.Name, steps[1]) // the removal request removes a destination, nothing else
	if got := doNotDecryptListApplicationIds(interim.Applications); !slices.Equal(got, []int64{1, 2, 3}) {
		t.Errorf("applications = %v, want [1 2 3]", got)
	}
	if got := doNotDecryptListCategoryIds(interim.ContentCategories); !slices.Equal(got, []int64{10, 11}) {
		t.Errorf("categories = %v, want [10 11]", got)
	}

	// a step that carries no applications or categories leaves them null (applications and categories of a list without any)
	imported := DoNotDecryptList{Applications: nil, ContentCategories: nil}
	imported.applyStep(ctx, plan.Name, steps[1])
	if imported.Applications != nil || imported.ContentCategories != nil {
		t.Errorf("null sets must stay null, got %v and %v", imported.Applications, imported.ContentCategories)
	}

	got = nil
	for _, item := range interim.Destinations {
		got = append(got, item.Destination.ValueString())
	}
	if want := []string{"a.com", "c.com"}; !slices.Equal(got, want) {
		t.Errorf("destinations = %v, want %v", got, want)
	}
}

func TestDoNotDecryptListToUpdateStepsEdgeCases(t *testing.T) {
	ctx := context.Background()
	state := DoNotDecryptList{
		Name:              types.StringValue("old"),
		Destinations:      []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("10.10.10.10", "y")},
		Applications:      dndApplications(1),
		ContentCategories: dndCategories(10),
	}

	t.Run("no change sends a single request with the name", func(t *testing.T) {
		steps := state.toUpdateSteps(ctx, state)
		if len(steps) != 1 || steps[0].body != `{"name":"old"}` {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("a category and an application are added in the first request", func(t *testing.T) {
		plan := state
		plan.ContentCategories = dndCategories(10, 11)
		plan.Applications = dndApplications(1, 2)
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "addDecryptExceptionCategories").Raw != `[11]` || gjson.Get(steps[0].body, "addApplications").Raw != `[2]` {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("removing only an IP address is a single request with the name", func(t *testing.T) {
		plan := state
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "x")}
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || steps[0].body != `{"name":"old","removeDestinations":[{"destination":"10.10.10.10"}]}` {
			t.Fatalf("got %+v", steps)
		}
	})

	t.Run("a changed name is sent with the first request and with every other one", func(t *testing.T) {
		plan := state
		plan.Name = types.StringValue("new")
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("b.com", "")} // b.com is added, 10.10.10.10 is removed
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 2 || gjson.Get(steps[0].body, "name").String() != "new" || gjson.Get(steps[1].body, "name").String() != "new" {
			t.Fatalf("got %+v", steps)
		}
	})
}

func TestDoNotDecryptListFirstDuplicate(t *testing.T) {
	for name, tc := range map[string]struct {
		in   []string
		want string
	}{
		"none":                        {[]string{"a.com", "b.com", "10.10.10.10"}, ""},
		"empty":                       {nil, ""},
		"the same one twice":          {[]string{"a.com", "b.com", "a.com"}, "a.com"},
		"an IP address twice":         {[]string{"10.10.10.10", "a.com", "10.10.10.10"}, "10.10.10.10"},
		"a different case is another": {[]string{"a.com", "A.com"}, ""},
	} {
		got, found := doNotDecryptListFirstDuplicate(tc.in)
		if got != tc.want || found != (tc.want != "") {
			t.Errorf("%s: got %q, %v, want %q", name, got, found, tc.want)
		}
	}
}

func TestDoNotDecryptListAddedAndRemoved(t *testing.T) {
	state, plan := dndApplications(1, 2, 3), dndApplications(2, 3, 4)
	if got := doNotDecryptListApplicationsRemoved(state, plan); !slices.Equal(got, []int64{1}) {
		t.Errorf("removed = %v, want [1]", got)
	}
	if got := doNotDecryptListApplicationsAdded(state, plan); !slices.Equal(got, []int64{4}) {
		t.Errorf("added = %v, want [4]", got)
	}
	// a set that is dropped from the configuration is null in the plan: everything in the state is removed
	if got := doNotDecryptListApplicationsRemoved(state, nil); !slices.Equal(got, []int64{1, 2, 3}) {
		t.Errorf("removed with a null plan = %v, want [1 2 3]", got)
	}
	if got := doNotDecryptListApplicationsRemoved(nil, plan); len(got) != 0 {
		t.Errorf("nothing is removed from a null state (create, import), got %v", got)
	}
	if got := doNotDecryptListApplicationsRemoved(state, state); len(got) != 0 {
		t.Errorf("an unchanged set removes nothing, got %v", got)
	}
	// the names are computed: an application is the same one with and without its name
	named := []DoNotDecryptListApplications{{Id: types.Int64Value(1), Name: types.StringValue("one")}}
	if got := doNotDecryptListApplicationsRemoved(named, dndApplications(1)); len(got) != 0 {
		t.Errorf("the name is not part of the identity, got %v", got)
	}
	// an application whose id is not known yet (it comes from another resource) is not an id that is added or removed
	unknown := []DoNotDecryptListApplications{{Id: types.Int64Unknown(), Name: types.StringUnknown()}}
	if got := doNotDecryptListApplicationsAdded(nil, unknown); len(got) != 0 {
		t.Errorf("an unknown id is not added, got %v", got)
	}
}

func TestDoNotDecryptListRemovalDiagnostics(t *testing.T) {
	if diags := doNotDecryptListRemovalDiagnostics(nil, nil, false); len(diags) != 0 {
		t.Fatalf("nothing is removed, got %v", diags)
	}

	for _, asWarning := range []bool{false, true} {
		diags := doNotDecryptListRemovalDiagnostics([]int64{1}, []int64{72, 415}, asWarning)
		if len(diags) != 2 {
			t.Fatalf("asWarning=%v: got %d diagnostics, want one per attribute: %v", asWarning, len(diags), diags)
		}
		if diags.HasError() == asWarning {
			t.Errorf("asWarning=%v: HasError = %v (the plan must only warn)", asWarning, diags.HasError())
		}
		for i, want := range []struct {
			attribute, summary, ids string
		}{
			{"applications", "Removing applications is not supported", "1"},
			{"content_categories", "Removing content categories is not supported", "72, 415"},
		} {
			withPath, ok := diags[i].(diag.DiagnosticWithPath)
			if !ok || !withPath.Path().Equal(path.Root(want.attribute)) {
				t.Errorf("asWarning=%v diagnostic %d: not attached to %s: %#v", asWarning, i, want.attribute, diags[i])
			}
			if diags[i].Summary() != want.summary {
				t.Errorf("asWarning=%v diagnostic %d: summary = %q, want %q", asWarning, i, diags[i].Summary(), want.summary)
			}
			for _, part := range []string{want.ids, "Add them back to the configuration."} {
				if !strings.Contains(diags[i].Detail(), part) {
					t.Errorf("asWarning=%v diagnostic %d: detail lacks %q: %s", asWarning, i, part, diags[i].Detail())
				}
			}
			// the warning announces the failure of the apply, the error is only raised when nothing was sent
			if got := strings.Contains(diags[i].Detail(), "Applying this plan fails."); got != asWarning {
				t.Errorf("asWarning=%v diagnostic %d: conditional failure sentence present = %v: %s", asWarning, i, got, diags[i].Detail())
			}
			if got := strings.Contains(diags[i].Detail(), "Nothing was changed."); got == asWarning {
				t.Errorf("asWarning=%v diagnostic %d: 'Nothing was changed.' present = %v: %s", asWarning, i, got, diags[i].Detail())
			}
		}
	}

	if diags := doNotDecryptListRemovalDiagnostics(nil, []int64{415}, false); len(diags) != 1 || diags[0].Summary() != "Removing content categories is not supported" {
		t.Errorf("only the categories are removed, got %v", diags)
	}
}

// dndTestSchema returns the schema of the resource, the plan and state of the tests below are built from it.
func dndTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var schemaResp resource.SchemaResponse
	NewDoNotDecryptListResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	return schemaResp.Schema
}

func dndTestModel(applications []DoNotDecryptListApplications, categories []DoNotDecryptListContentCategories) DoNotDecryptList {
	return DoNotDecryptList{
		Id:                types.StringValue("1"),
		Name:              types.StringValue("n"),
		Applications:      applications,
		ContentCategories: categories,
		IsDefault:         types.BoolValue(false),
		TotalDomains:      types.Int64Value(0),
		TotalIps:          types.Int64Value(0),
		TotalApplications: types.Int64Value(0),
	}
}

func dndTestState(t *testing.T, s schema.Schema, model *DoNotDecryptList) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	if model != nil {
		if diags := state.Set(context.Background(), model); diags.HasError() {
			t.Fatal(diags)
		}
	}
	return state
}

func dndTestPlan(t *testing.T, s schema.Schema, model *DoNotDecryptList) tfsdk.Plan {
	t.Helper()
	state := dndTestState(t, s, model)
	return tfsdk.Plan{Schema: s, Raw: state.Raw}
}

// ModifyPlan only warns, Update() refuses the change.
func TestDoNotDecryptListModifyPlan(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	stateModel := dndTestModel(dndApplications(1, 2), dndCategories(72, 415))
	state := dndTestState(t, s, &stateModel)
	plan := func(applications []DoNotDecryptListApplications, categories []DoNotDecryptListContentCategories) tfsdk.Plan {
		model := dndTestModel(applications, categories)
		return dndTestPlan(t, s, &model)
	}
	run := func(state tfsdk.State, plan tfsdk.Plan) diag.Diagnostics {
		resp := resource.ModifyPlanResponse{Plan: plan}
		NewDoNotDecryptListResource().(resource.ResourceWithModifyPlan).ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, &resp)
		return resp.Diagnostics
	}
	summaries := func(diags diag.Diagnostics) []string {
		var out []string
		for _, d := range diags {
			out = append(out, d.Summary())
		}
		return out
	}
	categories, applications := "Removing content categories is not supported", "Removing applications is not supported"

	t.Run("nothing is checked on create", func(t *testing.T) {
		if diags := run(dndTestState(t, s, nil), plan(dndApplications(1), dndCategories(72))); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("nothing is checked on destroy", func(t *testing.T) {
		if diags := run(state, dndTestPlan(t, s, nil)); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("unchanged and added values do not warn", func(t *testing.T) {
		if diags := run(state, plan(dndApplications(1, 2), dndCategories(72, 415))); len(diags) != 0 {
			t.Errorf("unchanged: got %v", diags)
		}
		if diags := run(state, plan(dndApplications(1, 2, 3), dndCategories(72, 415, 7))); len(diags) != 0 {
			t.Errorf("added: got %v", diags)
		}
	})
	t.Run("removals warn and never fail", func(t *testing.T) {
		diags := run(state, plan(dndApplications(1), dndCategories(72, 415)))
		if got := summaries(diags); !slices.Equal(got, []string{applications}) || diags.HasError() {
			t.Errorf("application dropped: got %v (HasError %v)", got, diags.HasError())
		}
		diags = run(state, plan(dndApplications(1, 2), dndCategories(72)))
		if got := summaries(diags); !slices.Equal(got, []string{categories}) || diags.HasError() {
			t.Errorf("category dropped: got %v (HasError %v)", got, diags.HasError())
		}
		diags = run(state, plan(nil, nil))
		if got := summaries(diags); !slices.Equal(got, []string{applications, categories}) || diags.HasError() {
			t.Errorf("both dropped: got %v (HasError %v)", got, diags.HasError())
		}
	})
	t.Run("a category with an unknown id is left to Update", func(t *testing.T) {
		// content_categories = [{ id = <id of another resource> }]: the unknown id cannot be read, which
		// must not look like the removal of 72 and 415
		partlyUnknown := plan(dndApplications(1, 2), dndCategories(72, 415))
		objectType := s.Attributes["content_categories"].GetType().(types.SetType).ElemType.(types.ObjectType)
		set := types.SetValueMust(objectType, []attr.Value{
			types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{"id": types.Int64Unknown(), "name": types.StringUnknown()}),
		})
		if diags := partlyUnknown.SetAttribute(ctx, path.Root("content_categories"), set); diags.HasError() {
			t.Fatal(diags)
		}
		if diags := run(state, partlyUnknown); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("values that are not known yet are left to Update", func(t *testing.T) {
		unknownPlan := plan(dndApplications(1, 2), dndCategories(72, 415))
		if diags := unknownPlan.SetAttribute(ctx, path.Root("content_categories"), types.SetUnknown(s.Attributes["content_categories"].GetType().(types.SetType).ElemType)); diags.HasError() {
			t.Fatal(diags)
		}
		if diags := run(state, unknownPlan); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("an application with an unknown id is left to Update", func(t *testing.T) {
		// applications = [{ id = <id of another resource> }]: the unknown id cannot be read, which must not look like
		// the removal of 1 and 2
		partlyUnknown := plan(dndApplications(1, 2), dndCategories(72, 415))
		objectType := s.Attributes["applications"].GetType().(types.SetType).ElemType.(types.ObjectType)
		set := types.SetValueMust(objectType, []attr.Value{
			types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{"id": types.Int64Value(1), "name": types.StringUnknown()}),
			types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{"id": types.Int64Unknown(), "name": types.StringUnknown()}),
		})
		if diags := partlyUnknown.SetAttribute(ctx, path.Root("applications"), set); diags.HasError() {
			t.Fatal(diags)
		}
		if diags := run(state, partlyUnknown); len(diags) != 0 {
			t.Errorf("got %v", diags)
		}
	})
	t.Run("unknown destinations do not break the check", func(t *testing.T) {
		// the whole model cannot be read while destinations are unknown, which is why only the two sets are read
		unknownPlan := plan(dndApplications(1), dndCategories(72, 415))
		destinations := s.Attributes["destinations"].GetType().(types.SetType)
		if diags := unknownPlan.SetAttribute(ctx, path.Root("destinations"), types.SetUnknown(destinations.ElemType)); diags.HasError() {
			t.Fatal(diags)
		}
		diags := run(state, unknownPlan)
		if got := summaries(diags); !slices.Equal(got, []string{applications}) || diags.HasError() {
			t.Errorf("got %v (HasError %v)", got, diags.HasError())
		}
	})
}

func TestDoNotDecryptListWithoutEmptyComments(t *testing.T) {
	in := gjson.Parse(`[{"id":1,"destination":"a.com","comment":"x"},{"id":2,"destination":"b.com","comment":null},{"id":3,"destination":"c.com","comment":""},{"id":4,"destination":"d.com"}]`)
	got := gjson.Parse(doNotDecryptListWithoutEmptyComments(in))
	if n := len(got.Array()); n != 4 {
		t.Fatalf("got %d destinations, want 4: %s", n, got.Raw)
	}
	if got.Get("0.comment").String() != "x" {
		t.Errorf("a comment must stay: %s", got.Raw)
	}
	for _, i := range []string{"1", "2", "3"} {
		if got.Get(i + ".comment").Exists() {
			t.Errorf("destination %s: a null, empty or missing comment must not be there: %s", i, got.Raw)
		}
	}
	if got.Get("#.destination").Raw != `["a.com","b.com","c.com","d.com"]` || got.Get("#.id").Raw != `[1,2,3,4]` {
		t.Errorf("the other fields must stay: %s", got.Raw)
	}
	if empty := doNotDecryptListWithoutEmptyComments(gjson.Parse(`[]`)); empty != `[]` {
		t.Errorf("an empty list stays empty, got %s", empty)
	}
}
