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

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// these tests pin that a CIDR block is a destination like a domain name or an IP address.

func TestDoNotDecryptListCidrBlockIsRemovedLikeAnyDestination(t *testing.T) {
	ctx := context.Background()
	state := DoNotDecryptList{
		Name: types.StringValue("n"),
		Destinations: []DoNotDecryptListDestinations{
			dndDestination("a.com", "x"), dndDestination("10.20.30.40", "y"), dndDestination("192.0.2.0/24", "z"), dndDestination("198.51.100.0/24", ""),
		},
	}

	t.Run("the removal of a block is a removal request with the other removals", func(t *testing.T) {
		plan := state
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("10.20.30.40", "y"), dndDestination("198.51.100.0/24", "")}
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 {
			t.Fatalf("got %d requests, want one removal request: %+v", len(steps), steps)
		}
		if got := gjson.Get(steps[0].body, "removeDestinations.#.destination").Raw; got != `["a.com","192.0.2.0/24"]` {
			t.Errorf("removeDestinations = %s, want the domain and the block together", got)
		}
		if gjson.Get(steps[0].body, "addDestinations").Exists() {
			t.Errorf("nothing is added: %s", steps[0].body)
		}
	})
	t.Run("all destinations removed removes every block", func(t *testing.T) {
		plan := state
		plan.Destinations = nil
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "removeDestinations.#").Int() != 4 {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("a changed description is an addition, not a removal", func(t *testing.T) {
		plan := state
		plan.Destinations = slices.Clone(state.Destinations)
		plan.Destinations[2] = dndDestination("192.0.2.0/24", "new")
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "removeDestinations").Exists() || gjson.Get(steps[0].body, "addDestinations.0.comment").String() != "new" {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("a removed description is an addition, not a removal", func(t *testing.T) {
		plan := state
		plan.Destinations = slices.Clone(state.Destinations)
		plan.Destinations[2] = dndDestination("192.0.2.0/24", "")
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "removeDestinations").Exists() || gjson.Get(steps[0].body, "addDestinations.#.destination").Raw != `["192.0.2.0/24"]` {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("a removal that is applied leaves the block out of the state", func(t *testing.T) {
		plan := state
		plan.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("10.20.30.40", "y"), dndDestination("198.51.100.0/24", "")}
		steps := plan.toUpdateSteps(ctx, state)
		interim := state
		for _, step := range steps {
			interim.applyStep(ctx, plan.Name, step)
		}
		var got []string
		for _, item := range interim.Destinations {
			got = append(got, item.Destination.ValueString())
		}
		if want := []string{"a.com", "10.20.30.40", "198.51.100.0/24"}; !slices.Equal(got, want) {
			t.Errorf("destinations = %v, want %v", got, want)
		}
	})
}

// ModifyPlan has nothing to say about destinations: they can all be removed. It still warns about applications and categories.
func TestDoNotDecryptListModifyPlanDestinationsAreNotRefused(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	stateModel := dndTestModel(nil, nil)
	stateModel.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "x")}
	state := dndTestState(t, s, &stateModel)
	for name, destinations := range map[string][]DoNotDecryptListDestinations{
		"unchanged":                             stateModel.Destinations,
		"a domain is removed":                   {dndDestination("192.0.2.0/24", "x")},
		"a block is removed":                    {dndDestination("a.com", "")},
		"the description of a block is removed": {dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "")},
		"all destinations are removed":          nil,
	} {
		model := dndTestModel(nil, nil)
		model.Destinations = destinations
		plan := dndTestPlan(t, s, &model)
		resp := resource.ModifyPlanResponse{Plan: plan}
		NewDoNotDecryptListResource().(resource.ResourceWithModifyPlan).ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, &resp)
		if len(resp.Diagnostics) != 0 {
			t.Errorf("%s: got %v, want no diagnostics", name, resp.Diagnostics)
		}
	}
}

// Update() does not refuse the removal of a block before it sends anything: a resource without a client panics at the first
// request, so the panic is how the test sees that the request was about to be sent.
func TestDoNotDecryptListUpdateSendsTheRemovalOfACidrBlock(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	state := dndTestModel(nil, nil)
	state.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "x")}
	for name, destinations := range map[string][]DoNotDecryptListDestinations{
		"the block is removed":                    {dndDestination("a.com", "")},
		"the description of the block is removed": {dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "")},
	} {
		t.Run(name, func(t *testing.T) {
			plan := state
			plan.Destinations = destinations
			sent := false
			func() {
				defer func() { sent = recover() != nil }()
				resp := resource.UpdateResponse{State: dndTestState(t, s, &state)}
				(&DoNotDecryptListResource{}).Update(ctx, resource.UpdateRequest{Plan: dndTestPlan(t, s, &plan), State: dndTestState(t, s, &state)}, &resp)
				if resp.Diagnostics.HasError() {
					t.Errorf("refused before the request: %v", resp.Diagnostics)
				}
			}()
			if !sent {
				t.Error("no request was about to be sent")
			}
		})
	}
}
