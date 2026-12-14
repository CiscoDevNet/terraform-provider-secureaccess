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
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// The applications of a list are not part of the object that the API returns, they are read from the exception application
// list behind it and put into the body as `applications`. The tests below cover what happens to that body, without a server
// (the pages are read by the client).

func TestDoNotDecryptListApplicationListId(t *testing.T) {
	for name, tc := range map[string]struct {
		object string
		want   string
		ok     bool
	}{
		"an id":                    {`{"exceptionapplicationlistId":15823144}`, "15823144", true},
		"the smallest id":          {`{"exceptionapplicationlistId":1}`, "1", true},
		"zero, no application yet": {`{"exceptionapplicationlistId":0}`, "", false},
		"null, no application yet": {`{"exceptionapplicationlistId":null}`, "", false},
		"missing":                  {`{"id":5}`, "", false},
		"a string is not an id":    {`{"exceptionapplicationlistId":"15"}`, "", false},
		"a negative number":        {`{"exceptionapplicationlistId":-3}`, "", false},
	} {
		got, ok := doNotDecryptListApplicationListId(gjson.Parse(tc.object))
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got %q, %v, want %q, %v", name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestDoNotDecryptListWithoutApplicationList(t *testing.T) {
	t.Run("a list without applications is read as one with none", func(t *testing.T) {
		got, err := doNotDecryptListWithoutApplicationList(gjson.Parse(`{"id":5,"totalApplications":0}`))
		if err != nil || got.Get("applications").Raw != `[]` || got.Get("id").Int() != 5 {
			t.Errorf("got %s, %v", got.Raw, err)
		}
	})
	for name, object := range map[string]string{
		"a list that has applications but no exception application list": `{"id":5,"totalApplications":3}`,
		"a total that is missing":      `{"id":5}`,
		"a total that is null":         `{"id":5,"totalApplications":null}`,
		"a total that is not a number": `{"id":5,"totalApplications":"0"}`,
	} {
		t.Run(name+" is an error", func(t *testing.T) {
			got, err := doNotDecryptListWithoutApplicationList(gjson.Parse(object))
			if err == nil || !strings.Contains(err.Error(), "exceptionapplicationlistId") {
				t.Errorf("want an error that names the field, got %v", err)
			}
			if got.Get("applications").Exists() {
				t.Errorf("the object must stay as it was: %s", got.Raw)
			}
		})
	}
	t.Run("the error says that the total is missing", func(t *testing.T) {
		_, err := doNotDecryptListWithoutApplicationList(gjson.Parse(`{"id":5}`))
		if err == nil || !strings.Contains(err.Error(), "totalApplications: missing") {
			t.Errorf("got %v", err)
		}
	})
}

func TestDoNotDecryptListApplicationsFromItems(t *testing.T) {
	object := gjson.Parse(`{"id":5,"name":"n","totalApplications":2}`)

	t.Run("the id and the name of each application are put into the object", func(t *testing.T) {
		items := gjson.Parse(`[{"applicationId":101,"applicationName":"One","selectedAction":"Allow","groupId":4},{"applicationId":202,"applicationName":"Two"}]`)
		got, err := doNotDecryptListApplicationsFromItems(object, items)
		if err != nil {
			t.Fatal(err)
		}
		if want := `[{"applicationId":101,"applicationName":"One"},{"applicationId":202,"applicationName":"Two"}]`; got.Get("applications").Raw != want {
			t.Errorf("got %s, want %s (the other fields of an item are not copied)", got.Get("applications").Raw, want)
		}
		if got.Get("name").String() != "n" || got.Get("totalApplications").Int() != 2 {
			t.Errorf("the rest of the object must stay: %s", got.Raw)
		}
	})
	t.Run("an application without a name has none", func(t *testing.T) {
		got, err := doNotDecryptListApplicationsFromItems(object, gjson.Parse(`[{"applicationId":101},{"applicationId":202,"applicationName":null}]`))
		if err != nil || got.Get("applications").Raw != `[{"applicationId":101},{"applicationId":202}]` {
			t.Errorf("got %s, %v", got.Get("applications").Raw, err)
		}
	})
	t.Run("no items are no applications", func(t *testing.T) {
		got, err := doNotDecryptListApplicationsFromItems(object, gjson.Parse(`[]`))
		if err != nil || got.Get("applications").Raw != `[]` {
			t.Errorf("got %s, %v", got.Raw, err)
		}
	})
	for name, items := range map[string]string{
		"an item without an id":               `[{"applicationName":"One"}]`,
		"an id that is a string":              `[{"applicationId":"101"}]`,
		"an id that is null":                  `[{"applicationId":null}]`,
		"an item that is not an object":       `[101]`,
		"a list that is not a list":           `{"applicationId":101}`,
		"nothing at all":                      ``,
		"an application that is listed twice": `[{"applicationId":101},{"applicationId":202},{"applicationId":101,"applicationName":"again"}]`,
	} {
		t.Run(name+" is an error", func(t *testing.T) {
			got, err := doNotDecryptListApplicationsFromItems(object, gjson.Parse(items))
			if err == nil {
				t.Errorf("want an error, got %s", got.Get("applications").Raw)
			}
			if got.Get("applications").Exists() {
				t.Errorf("the object must stay as it was: %s", got.Raw)
			}
		})
	}
	t.Run("the error for a duplicate names the application", func(t *testing.T) {
		_, err := doNotDecryptListApplicationsFromItems(object, gjson.Parse(`[{"applicationId":101},{"applicationId":101}]`))
		if err == nil || !strings.Contains(err.Error(), "101") {
			t.Errorf("got %v", err)
		}
	})
}

// A body with the applications is read into the model like the destinations are: a refresh keeps what the configuration manages
// and an import reads everything.
func TestDoNotDecryptListApplicationsFromBody(t *testing.T) {
	ctx := context.Background()
	body := gjson.Parse(`{"name":"n","totalApplications":2,"applications":[{"applicationId":101,"applicationName":"One"},{"applicationId":202,"applicationName":"Two"}]}`)

	t.Run("a refresh reads the applications of the configuration, one that was added outside of Terraform is not detected", func(t *testing.T) {
		m := DoNotDecryptList{Name: types.StringValue("n"), Applications: dndApplications(101)}
		m.fromBodyPartial(ctx, body)
		if len(m.Applications) != 1 || m.Applications[0].Id.ValueInt64() != 101 || m.Applications[0].Name.ValueString() != "One" {
			t.Errorf("got %+v", m.Applications)
		}
	})
	t.Run("a refresh detects an application that was removed outside of Terraform", func(t *testing.T) {
		m := DoNotDecryptList{Name: types.StringValue("n"), Applications: dndApplications(101, 303)}
		m.fromBodyPartial(ctx, body)
		if ids := doNotDecryptListApplicationIds(m.Applications); !slices.Equal(ids, []int64{101}) {
			t.Errorf("got %v, want [101], 303 is not in the list any more", ids)
		}
	})
	t.Run("a refresh without applications in the configuration keeps none", func(t *testing.T) {
		m := DoNotDecryptList{Name: types.StringValue("n")}
		m.fromBodyPartial(ctx, body)
		if m.Applications != nil {
			t.Errorf("got %+v", m.Applications)
		}
	})
	t.Run("an import reads all of them", func(t *testing.T) {
		m := DoNotDecryptList{}
		m.fromBodyImport(ctx, body)
		if ids := doNotDecryptListApplicationIds(m.Applications); !slices.Equal(ids, []int64{101, 202}) {
			t.Errorf("got %v", ids)
		}
		if m.Applications[1].Name.ValueString() != "Two" {
			t.Errorf("got %+v", m.Applications)
		}
	})
	t.Run("an import of a list without applications has a null set, like the configuration of such a list", func(t *testing.T) {
		m := DoNotDecryptList{}
		m.fromBodyImport(ctx, gjson.Parse(`{"name":"n","totalApplications":0,"applications":[]}`))
		if m.Applications != nil {
			t.Errorf("got %+v, want nil", m.Applications)
		}
	})
	t.Run("the name that the API does not give is null", func(t *testing.T) {
		m := DoNotDecryptList{Applications: dndApplications(101)}
		m.fromBodyPartial(ctx, gjson.Parse(`{"applications":[{"applicationId":101}]}`))
		if !m.Applications[0].Name.IsNull() {
			t.Errorf("got %+v", m.Applications[0])
		}
	})
	t.Run("the unknown name of a new application is filled, a known one is not changed", func(t *testing.T) {
		m := DoNotDecryptList{Applications: []DoNotDecryptListApplications{
			{Id: types.Int64Value(101), Name: types.StringUnknown()},
			{Id: types.Int64Value(202), Name: types.StringValue("kept")},
			{Id: types.Int64Value(404), Name: types.StringUnknown()},
		}}
		m.fromBodyUnknowns(ctx, body)
		if m.Applications[0].Name.ValueString() != "One" || m.Applications[1].Name.ValueString() != "kept" {
			t.Errorf("got %+v", m.Applications)
		}
		if !m.Applications[2].Name.IsNull() {
			t.Errorf("an application that is not in the answer has no name, it must not stay unknown: %+v", m.Applications[2])
		}
	})
}

// The applications are written as a list of ids, the generated body has objects.
func TestDoNotDecryptListApplicationsInBody(t *testing.T) {
	ctx := context.Background()

	t.Run("the create request has the ids", func(t *testing.T) {
		plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: dndApplications(101, 202), ContentCategories: dndCategories(72)}
		body, steps := plan.toCreateRequest(ctx)
		if got := gjson.Get(body, "applications").Raw; got != `[101,202]` {
			t.Errorf("applications = %s in %s", got, body)
		}
		if got := gjson.Get(body, "decryptExceptionCategories").Raw; got != `[72]` {
			t.Errorf("categories = %s", got)
		}
		if len(steps) != 0 {
			t.Errorf("nothing else to send: %+v", steps)
		}
	})
	t.Run("a create request without applications has none", func(t *testing.T) {
		body, _ := DoNotDecryptList{Name: types.StringValue("n")}.toCreateRequest(ctx)
		if gjson.Get(body, "applications").Exists() {
			t.Errorf("got %s", body)
		}
	})
	t.Run("an application whose id is not known is left out", func(t *testing.T) {
		plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: []DoNotDecryptListApplications{
			{Id: types.Int64Value(101), Name: types.StringUnknown()},
			{Id: types.Int64Unknown(), Name: types.StringUnknown()},
			{Id: types.Int64Null(), Name: types.StringNull()},
		}}
		body, _ := plan.toCreateRequest(ctx)
		if got := gjson.Get(body, "applications").Raw; got != `[101]` {
			t.Errorf("applications = %s in %s", got, body)
		}
	})
	t.Run("applications whose ids are all unknown leave no applications in the request", func(t *testing.T) {
		// the generated body would hold an object with the id 0 for each of them
		plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: []DoNotDecryptListApplications{{Id: types.Int64Unknown(), Name: types.StringUnknown()}}}
		body, _ := plan.toCreateRequest(ctx)
		if gjson.Get(body, "applications").Exists() {
			t.Errorf("got %s", body)
		}
	})
	t.Run("an update adds only the applications that the state does not hold", func(t *testing.T) {
		state := DoNotDecryptList{Name: types.StringValue("n"), Applications: []DoNotDecryptListApplications{{Id: types.Int64Value(101), Name: types.StringValue("One")}}}
		plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: []DoNotDecryptListApplications{
			{Id: types.Int64Value(101), Name: types.StringUnknown()},
			{Id: types.Int64Value(202), Name: types.StringUnknown()},
		}}
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || gjson.Get(steps[0].body, "addApplications").Raw != `[202]` {
			t.Errorf("got %+v", steps)
		}
	})
	t.Run("an update that changes nothing but the names of the applications sends only the name of the list", func(t *testing.T) {
		state := DoNotDecryptList{Name: types.StringValue("n"), Applications: []DoNotDecryptListApplications{{Id: types.Int64Value(101), Name: types.StringValue("One")}}}
		plan := DoNotDecryptList{Name: types.StringValue("n"), Applications: dndApplications(101)}
		steps := plan.toUpdateSteps(ctx, state)
		if len(steps) != 1 || steps[0].body != `{"name":"n"}` {
			t.Errorf("got %+v", steps)
		}
	})
}

// dndApplicationPages answers the requests for the pages of an exception application list from a list of `total` applications
// (the ids are 1..total), with the envelope of the API. It records the paths that were requested. `declaredTotal` is what
// `meta.total` says, -1 leaves it out.
func dndApplicationPages(total, declaredTotal int, requested *[]string) func(path string) (secureaccess.Res, error) {
	return func(path string) (secureaccess.Res, error) {
		*requested = append(*requested, path)
		var page, limit int
		if _, err := fmt.Sscanf(path[strings.Index(path, "?"):], "?page=%d&limit=%d", &page, &limit); err != nil {
			return secureaccess.Res{}, err
		}
		var items []string
		for id := (page-1)*limit + 1; id <= min(page*limit, total); id++ {
			items = append(items, fmt.Sprintf(`{"applicationId":%d,"applicationName":"App %d"}`, id, id))
		}
		meta := `{"page":` + fmt.Sprint(page) + `,"limit":` + fmt.Sprint(limit) + `}`
		if declaredTotal >= 0 {
			meta = `{"page":` + fmt.Sprint(page) + `,"limit":` + fmt.Sprint(limit) + `,"total":` + fmt.Sprint(declaredTotal) + `}`
		}
		return secureaccess.Res{Result: gjson.Parse(`{"status":{"code":200},"meta":` + meta + `,"data":[` + strings.Join(items, ",") + `]}`)}, nil
	}
}

// The pages are read with the largest page size of the API, so that a list of some thousand applications is a few requests
// (the int organization allows 14 a minute).
func TestDoNotDecryptListReadApplicationItems(t *testing.T) {
	const path = "/policies/v2/exceptionApplicationLists/9/applications"
	ids := func(items gjson.Result) []int64 {
		var result []int64
		items.ForEach(func(_, item gjson.Result) bool { result = append(result, item.Get("applicationId").Int()); return true })
		return result
	}

	t.Run("a list that fits one page is one request, with the largest limit", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(8, 8, &requested), path)
		if err != nil || len(ids(items)) != 8 || !slices.Equal(requested, []string{path + "?page=1&limit=1000"}) {
			t.Errorf("err %v, %d items, requests %v", err, len(ids(items)), requested)
		}
	})
	t.Run("a list of 1960 applications is two requests, in order", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(1960, 1960, &requested), path)
		got := ids(items)
		if err != nil || len(got) != 1960 || got[0] != 1 || got[999] != 1000 || got[1000] != 1001 || got[1959] != 1960 {
			t.Fatalf("err %v, %d items", err, len(got))
		}
		if want := []string{path + "?page=1&limit=1000", path + "?page=2&limit=1000"}; !slices.Equal(requested, want) {
			t.Errorf("requests %v, want %v", requested, want)
		}
	})
	t.Run("a full page that reaches the total is the last one", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(1000, 1000, &requested), path)
		if err != nil || len(ids(items)) != 1000 || len(requested) != 1 {
			t.Errorf("err %v, %d items, %d requests", err, len(ids(items)), len(requested))
		}
	})
	t.Run("without a total a full page is followed by the next one, a short page ends the list", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(1000, -1, &requested), path)
		if err != nil || len(ids(items)) != 1000 || len(requested) != 2 {
			t.Errorf("err %v, %d items, %d requests", err, len(ids(items)), len(requested))
		}
		requested = nil
		items, err = doNotDecryptListReadApplicationItems(dndApplicationPages(3, -1, &requested), path)
		if err != nil || len(ids(items)) != 3 || len(requested) != 1 {
			t.Errorf("err %v, %d items, %d requests", err, len(ids(items)), len(requested))
		}
	})
	t.Run("an empty list is an empty list", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(0, 0, &requested), path)
		if err != nil || items.Raw != "[]" || len(requested) != 1 {
			t.Errorf("err %v, items %s, %d requests", err, items.Raw, len(requested))
		}
	})
	t.Run("an answer without a list in data (missing or null) is empty if the total is 0, otherwise an error", func(t *testing.T) {
		answer := func(body string) func(string) (secureaccess.Res, error) {
			return func(string) (secureaccess.Res, error) { return secureaccess.Res{Result: gjson.Parse(body)}, nil }
		}
		items, err := doNotDecryptListReadApplicationItems(answer(`{"status":{"code":200},"meta":{"total":0}}`), path)
		if err != nil || items.Raw != "[]" {
			t.Errorf("total 0: err %v, items %s", err, items.Raw)
		}
		items, err = doNotDecryptListReadApplicationItems(answer(`{"meta":{"total":0},"data":null}`), path)
		if err != nil || items.Raw != "[]" {
			t.Errorf("data null, total 0: err %v, items %s", err, items.Raw)
		}
		for name, body := range map[string]string{
			"total 5":        `{"meta":{"total":5}}`,
			"no total":       `{"status":{"code":200}}`,
			"data an object": `{"meta":{"total":0},"data":{"applicationId":1}}`,
		} {
			if _, err := doNotDecryptListReadApplicationItems(answer(body), path); err == nil {
				t.Errorf("%s: want an error", name)
			}
		}
	})
	t.Run("a failed request fails the read with the answer of the API", func(t *testing.T) {
		get := func(string) (secureaccess.Res, error) {
			return secureaccess.Res{Result: gjson.Parse(`{"data":{"error":"object_not_found"}}`)}, errors.New("HTTP Request failed: StatusCode 404")
		}
		items, err := doNotDecryptListReadApplicationItems(get, path)
		if err == nil || !strings.Contains(err.Error(), "StatusCode 404") || !strings.Contains(err.Error(), "object_not_found") || items.Exists() {
			t.Errorf("err %v, items %s", err, items.Raw)
		}
	})
	t.Run("a failure on the second page does not return the first one", func(t *testing.T) {
		pages := dndApplicationPages(1960, 1960, new([]string))
		get := func(path string) (secureaccess.Res, error) {
			if strings.Contains(path, "page=2") {
				return secureaccess.Res{}, errors.New("boom")
			}
			return pages(path)
		}
		items, err := doNotDecryptListReadApplicationItems(get, path)
		if err == nil || !strings.Contains(err.Error(), "page 2") || items.Exists() {
			t.Errorf("err %v, items %s", err, items.Raw)
		}
	})
	t.Run("a short page before the total is reached is an error, not a part of the list", func(t *testing.T) {
		var requested []string
		items, err := doNotDecryptListReadApplicationItems(dndApplicationPages(3, 10, &requested), path)
		if err == nil || !strings.Contains(err.Error(), "3 of 10") || items.Exists() {
			t.Errorf("err %v, items %s", err, items.Raw)
		}
	})
	t.Run("an API that ignores the page never ends the read", func(t *testing.T) {
		requests := 0
		get := func(string) (secureaccess.Res, error) {
			requests++
			var items []string
			for id := 1; id <= doNotDecryptListApplicationsPageSize; id++ {
				items = append(items, fmt.Sprintf(`{"applicationId":%d}`, id))
			}
			return secureaccess.Res{Result: gjson.Parse(`{"data":[` + strings.Join(items, ",") + `]}`)}, nil
		}
		_, err := doNotDecryptListReadApplicationItems(get, path)
		if err == nil || requests != doNotDecryptListApplicationsMaxPages {
			t.Errorf("err %v after %d requests, want an error after %d", err, requests, doNotDecryptListApplicationsMaxPages)
		}
	})
}
