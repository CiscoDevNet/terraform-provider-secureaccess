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
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// ---- ChangeSteps: applications / categories alone, first chunk only -----------------------------------------------------

func TestDoNotDecryptListEdgeChangeStepsAlone(t *testing.T) {
	t.Run("a category alone is a request", func(t *testing.T) {
		steps := doNotDecryptListChangeSteps("n", true, nil, nil, []int64{2})
		if len(steps) != 1 || steps[0].body != `{"name":"n","addDecryptExceptionCategories":[2]}` || !slices.Equal(steps[0].addCategories, []int64{2}) {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("an application alone is a request", func(t *testing.T) {
		steps := doNotDecryptListChangeSteps("n", true, nil, []int64{1}, nil)
		if len(steps) != 1 || steps[0].body != `{"name":"n","addApplications":[1]}` || !slices.Equal(steps[0].addApplications, []int64{1}) {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("an update that only adds a category is a request, not a rename", func(t *testing.T) {
		state := DoNotDecryptList{Name: types.StringValue("n"), Applications: nil, ContentCategories: dndCategories(10)}
		plan := state
		plan.ContentCategories = dndCategories(10, 11)
		steps := plan.toUpdateSteps(context.Background(), state)
		if len(steps) != 1 || steps[0].body != `{"name":"n","addDecryptExceptionCategories":[11]}` {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("applications and categories belong to the first request only", func(t *testing.T) {
		steps := doNotDecryptListChangeSteps("n", true, dndDestinations(501), []int64{1}, []int64{2})
		if len(steps) != 2 {
			t.Fatalf("got %d requests", len(steps))
		}
		if !slices.Equal(steps[0].addApplications, []int64{1}) || !slices.Equal(steps[0].addCategories, []int64{2}) {
			t.Errorf("first request: %+v %+v", steps[0].addApplications, steps[0].addCategories)
		}
		if steps[1].addApplications != nil || steps[1].addCategories != nil {
			t.Errorf("second request: %+v %+v", steps[1].addApplications, steps[1].addCategories)
		}
	})
}

// ---- toCreateRequest: the POST body is adjusted ---------------------------------------------------------------------------

func TestDoNotDecryptListEdgeCreateRequestBody(t *testing.T) {
	plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: nil, ContentCategories: dndCategories(72, 415)}
	body, steps := plan.toCreateRequest(context.Background())
	if got := gjson.Get(body, "destinations").Raw; got != `[]` {
		t.Errorf("the API requires destinations, also if there are none: %s", body)
	}
	if got := gjson.Get(body, "decryptExceptionCategories").Raw; got != `[72,415]` || len(steps) != 0 {
		t.Errorf("categories are sent as ids: %s (steps %d)", body, len(steps))
	}
}

// ---- ValidateConfig: severity and attribute ---------------------------------------------------------------------------

func TestDoNotDecryptListEdgeValidateConfigDiagnostic(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	model := dndTestModel(nil, nil)
	model.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "first"), dndDestination("a.com", "second")}
	state := dndTestState(t, s, &model)
	resp := resource.ValidateConfigResponse{}
	(&DoNotDecryptListResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)
	if !resp.Diagnostics.HasError() || len(resp.Diagnostics) != 1 {
		t.Fatalf("a duplicate must be an error: %v", resp.Diagnostics)
	}
	if withPath, ok := resp.Diagnostics[0].(diag.DiagnosticWithPath); !ok || !withPath.Path().Equal(path.Root("destinations")) {
		t.Errorf("not attached to destinations: %#v", resp.Diagnostics[0])
	}
}

func TestDoNotDecryptListEdgeValidateConfigNullDestinations(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	elem := s.Attributes["destinations"].GetType().(types.SetType).ElemType.(types.ObjectType)
	object := func(comment string) attr.Value {
		return types.ObjectValueMust(elem.AttrTypes, map[string]attr.Value{"id": types.Int64Unknown(), "destination": types.StringNull(), "description": types.StringValue(comment)})
	}
	model := dndTestModel(nil, nil)
	state := dndTestState(t, s, &model)
	set := types.SetValueMust(elem, []attr.Value{object("a"), object("b")})
	if diags := state.SetAttribute(ctx, path.Root("destinations"), set); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ValidateConfigResponse{}
	(&DoNotDecryptListResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)
	if len(resp.Diagnostics) != 0 {
		t.Errorf("two null destinations are not a duplicate of each other: %v", resp.Diagnostics)
	}
}

// ---- WithDestinations without a destination list (no client is used on this path) -------------------------------------------

func TestDoNotDecryptListEdgeWithDestinationsWithoutList(t *testing.T) {
	ctx := context.Background()
	body, err := doNotDecryptListWithDestinations(ctx, nil, gjson.Parse(`{"id":5,"name":"n","totalDomains":0,"totalIps":0}`))
	if err != nil || body.Get("destinations").Raw != `[]` || body.Get("name").String() != "n" {
		t.Errorf("an empty object without a destination list: %s, %v", body.Raw, err)
	}
	if _, err := doNotDecryptListWithDestinations(ctx, nil, gjson.Parse(`{"id":5,"name":"n","totalDomains":2,"totalIps":0}`)); err == nil || !strings.Contains(err.Error(), "no destination list") {
		t.Errorf("an object that has destinations but no destination list is an error, got %v", err)
	}
}

// ---- small helpers ----------------------------------------------------------------------------------------------------------

func TestDoNotDecryptListEdgeAddApplications(t *testing.T) {
	existing := []DoNotDecryptListApplications{{Id: types.Int64Value(1), Name: types.StringValue("one")}, {Id: types.Int64Value(2), Name: types.StringNull()}}
	got := doNotDecryptListAddApplications(existing, []int64{2, 3})
	if ids := doNotDecryptListApplicationIds(got); !slices.Equal(ids, []int64{1, 2, 3}) {
		t.Errorf("got %v, want 1, 2, 3 once each", ids)
	}
	if got[0].Name.ValueString() != "one" {
		t.Errorf("an application that is held already is kept as it is, got %+v", got[0])
	}
	if !got[2].Name.IsNull() {
		t.Errorf("the name of an added application is not known, got %+v", got[2])
	}
	if got := doNotDecryptListAddApplications(nil, nil); got != nil {
		t.Errorf("no applications is a null set, got %v", got)
	}
}

func TestDoNotDecryptListEdgeDestinationsBody(t *testing.T) {
	items := []DoNotDecryptListDestinations{
		{Destination: types.StringValue("a.com"), Description: types.StringUnknown()},
		{Destination: types.StringValue("b.com"), Description: types.StringNull()},
		dndDestination("c.com", "x"),
	}
	if got := doNotDecryptListDestinationsBody(items, true); got != `[{"destination":"a.com"},{"destination":"b.com"},{"destination":"c.com","comment":"x"}]` {
		t.Errorf("with comments: %s", got)
	}
	if got := doNotDecryptListDestinationsBody(items, false); got != `[{"destination":"a.com"},{"destination":"b.com"},{"destination":"c.com"}]` {
		t.Errorf("without comments: %s", got)
	}
}

// A destination list that cannot be read must fail the read, not read as an empty list: the refresh would drop every
// destination from the state, and the next plan would add them all again. A client for a port that nothing listens on stands
// in for the failing request (no server, no fake API).
func TestDoNotDecryptListEdgeWithDestinationsFailingRead(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	client, err := secureaccess.NewClient("http://"+addr, "key", "secret", secureaccess.MaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if body, err := doNotDecryptListWithDestinations(context.Background(), client, gjson.Parse(`{"id":5,"exceptiondomainlistId":777,"totalDomains":2}`)); err == nil {
		t.Errorf("a destination list that cannot be read must be an error, got %s", body.Raw)
	}
}
