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
	"fmt"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestZtaProfileSplitPatchOperations(t *testing.T) {
	body := func(n int) string {
		b := ""
		for i := range n {
			b, _ = sjson.Set(b, "operations.-1", map[string]any{"op": "add", "path": "/items", "value": map[string]any{"id": fmt.Sprint(i)}})
		}
		b, _ = sjson.Set(b, "rev", 7)
		return b
	}
	for _, tc := range []struct {
		operations int
		sizes      []int
	}{
		{0, nil},
		{1, []int{1}},
		{100, []int{100}},
		{101, []int{100, 1}},
		{250, []int{100, 100, 50}},
	} {
		chunks := ztaProfileSplitPatchOperations(body(tc.operations), ztaProfilePatchMaxOperations)
		if len(chunks) != len(tc.sizes) {
			t.Fatalf("%d operations: got %d chunks, want %d", tc.operations, len(chunks), len(tc.sizes))
		}
		next := 0
		for i, chunk := range chunks {
			operations := gjson.Parse(chunk).Array()
			if len(operations) != tc.sizes[i] {
				t.Errorf("%d operations: chunk %d has %d operations, want %d", tc.operations, i, len(operations), tc.sizes[i])
			}
			for _, operation := range operations {
				if id := operation.Get("value.id").String(); id != fmt.Sprint(next) {
					t.Errorf("%d operations: got operation %s, want %d", tc.operations, id, next)
				}
				next++
			}
		}
	}
}
