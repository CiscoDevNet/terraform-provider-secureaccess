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
	"fmt"
	"slices"
	"strings"

	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// ztaProfileGetMappings reads all mappings of a ZTA profile mapping endpoint, and the revision, which is not part of
// the merged pages, from a single page. The result has the shape of a single page response: {"items": [...], "rev": ...}.
func ztaProfileGetMappings(ctx context.Context, client *secureaccess.Client, path string, paginator secureaccess.Paginator) (gjson.Result, error) {
	// Client handles pagination and returns all items merged into a single list
	items, err := client.GetAllWithPaginator(ctx, path, paginator)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("%w, %s", err, items.String())
	}
	res, err := client.Get(ctx, path+"?limit=1")
	if err != nil {
		return gjson.Result{}, fmt.Errorf("%w, %s", err, res.String())
	}
	body := ""
	body, _ = sjson.SetRaw(body, "items", items.Raw)
	body, _ = sjson.Set(body, "rev", res.Get("rev").Int())
	return gjson.Parse(body), nil
}

// ztaProfileIdMappingsPatchBody builds the PATCH body with the add/remove operations which change the current
// mappings, given as IDs, into the desired ones, and the revision the current mappings are based on. Returns an empty
// string if there is nothing to change.
func ztaProfileIdMappingsPatchBody(current, desired []string, rev int64) string {
	body := ""
	for _, id := range desired {
		if !slices.Contains(current, id) {
			body, _ = sjson.Set(body, "operations.-1", map[string]any{"op": "add", "path": "/items", "value": map[string]any{"id": id}})
		}
	}
	for _, id := range current {
		if !slices.Contains(desired, id) {
			body, _ = sjson.Set(body, "operations.-1", map[string]any{"op": "remove", "path": "/items", "value": map[string]any{"id": id}})
		}
	}
	if body == "" {
		return ""
	}
	body, _ = sjson.Set(body, "rev", rev)
	return body
}

// ztaProfileSetIdMappings changes the current mappings, identified by ID, into the desired ones. The API rejects
// adding an already mapped and removing a not mapped item, so the operations are built from the current mappings,
// read with their revision right before the change. Returns the resulting mappings.
func ztaProfileSetIdMappings(ctx context.Context, client *secureaccess.Client, path string, paginator secureaccess.Paginator, desired []string) (gjson.Result, error) {
	current, err := ztaProfileGetMappings(ctx, client, path, paginator)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to retrieve current mappings (GET): %w", err)
	}
	var currentIds []string
	for _, id := range current.Get("items.#.id").Array() {
		currentIds = append(currentIds, id.String())
	}

	body := ztaProfileIdMappingsPatchBody(currentIds, desired, current.Get("rev").Int())
	if body == "" {
		return current, nil
	}
	res, err := ztaProfilePatchOperations(ctx, client, path, body)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to change mappings (PATCH): %w, %s", err, res.String())
	}
	return res.Result, nil
}

// ztaProfileDeleteIdMappings removes the managed mappings, identified by ID, which are still mapped. Other mappings
// are kept. The revision in state can be outdated, so the current mappings are read with their revision right before
// the change. A missing profile is not an error.
func ztaProfileDeleteIdMappings(ctx context.Context, client *secureaccess.Client, path string, paginator secureaccess.Paginator, managed []string) error {
	current, err := ztaProfileGetMappings(ctx, client, path, paginator)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to retrieve current mappings (GET): %w", err)
	}
	var currentIds, desiredIds []string
	for _, id := range current.Get("items.#.id").Array() {
		currentIds = append(currentIds, id.String())
		if !slices.Contains(managed, id.String()) {
			desiredIds = append(desiredIds, id.String())
		}
	}

	body := ztaProfileIdMappingsPatchBody(currentIds, desiredIds, current.Get("rev").Int())
	if body == "" {
		return nil
	}
	res, err := ztaProfilePatchOperations(ctx, client, path, body)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		return fmt.Errorf("failed to remove mappings (PATCH): %w, %s", err, res.String())
	}
	return nil
}

// ztaProfilePatchMaxOperations is the maximum number of operations the API accepts in a single PATCH request
// of the ZTA profile mapping endpoints.
const ztaProfilePatchMaxOperations = 100

// ztaProfileSplitPatchOperations splits the operations of a PATCH body ({"operations": [...], "rev": ...}) into chunks of
// at most size operations, each as a raw JSON array.
func ztaProfileSplitPatchOperations(body string, size int) []string {
	operations := gjson.Get(body, "operations").Array()
	var chunks []string
	for start := 0; start < len(operations); start += size {
		end := min(start+size, len(operations))
		chunk := "[]"
		for _, operation := range operations[start:end] {
			chunk, _ = sjson.SetRaw(chunk, "-1", operation.Raw)
		}
		chunks = append(chunks, chunk)
	}
	return chunks
}

// ztaProfilePatchOperations sends the operations of a PATCH body ({"operations": [...], "rev": ...}) in chunks the
// API accepts. The first chunk is based on the revision of the body, every following one on the revision returned
// by the previous request. Returns the response of the last request, or of the failed one.
func ztaProfilePatchOperations(ctx context.Context, client *secureaccess.Client, path, body string) (secureaccess.Res, error) {
	rev := gjson.Get(body, "rev").Int()
	chunks := ztaProfileSplitPatchOperations(body, ztaProfilePatchMaxOperations)
	var res secureaccess.Res
	for i, chunk := range chunks {
		chunkBody, _ := sjson.SetRaw("", "operations", chunk)
		chunkBody, _ = sjson.Set(chunkBody, "rev", rev)
		var err error
		res, err = client.Patch(ctx, path, chunkBody)
		if err != nil {
			if len(chunks) > 1 {
				err = fmt.Errorf("request %d of %d: %w", i+1, len(chunks), err)
			}
			return res, err
		}
		rev = res.Get("rev").Int()
	}
	return res, nil
}
