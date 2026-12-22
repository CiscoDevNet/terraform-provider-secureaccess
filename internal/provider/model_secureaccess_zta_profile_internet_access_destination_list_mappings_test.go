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
	"encoding/json"
	"reflect"
	"testing"
)

func TestZTAProfileInternetAccessDestinationListMappingsToBodyPatch(t *testing.T) {
	for _, tc := range []struct {
		name     string
		current  map[string][]string
		desired  map[string][]string
		expected string
	}{
		{
			name:     "no change",
			current:  map[string][]string{"1": {"a.example.com", "b.example.com"}, "2": nil},
			desired:  map[string][]string{"1": {"b.example.com", "a.example.com"}, "2": nil},
			expected: "",
		},
		{
			name:    "add with and without exclusions",
			current: map[string][]string{},
			desired: map[string][]string{"2": nil, "1": {"a.example.com"}},
			expected: `{"operations": [
				{"op": "add", "path": "/items", "value": {"id": "1", "exclusions": ["a.example.com"]}},
				{"op": "add", "path": "/items", "value": {"id": "2"}}
			], "rev": 7}`,
		},
		{
			name:    "replace changed and cleared exclusions",
			current: map[string][]string{"1": {"a.example.com"}, "2": {"b.example.com"}},
			desired: map[string][]string{"1": {"a.example.com", "c.example.com"}, "2": nil},
			expected: `{"operations": [
				{"op": "replace", "path": "/items/1", "value": {"exclusions": ["a.example.com", "c.example.com"]}},
				{"op": "replace", "path": "/items/2", "value": {"exclusions": []}}
			], "rev": 7}`,
		},
		{
			name:    "remove",
			current: map[string][]string{"1": nil, "2": {"b.example.com"}, "3": nil},
			desired: map[string][]string{"2": {"b.example.com"}},
			expected: `{"operations": [
				{"op": "remove", "path": "/items", "value": {"id": "1"}},
				{"op": "remove", "path": "/items", "value": {"id": "3"}}
			], "rev": 7}`,
		},
		{
			name:    "add, replace and remove",
			current: map[string][]string{"1": {"a.example.com"}, "2": nil},
			desired: map[string][]string{"1": nil, "3": nil},
			expected: `{"operations": [
				{"op": "replace", "path": "/items/1", "value": {"exclusions": []}},
				{"op": "add", "path": "/items", "value": {"id": "3"}},
				{"op": "remove", "path": "/items", "value": {"id": "2"}}
			], "rev": 7}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := ZTAProfileInternetAccessDestinationListMappings{}.toBodyPatch(tc.current, tc.desired, 7)
			if tc.expected == "" || body == "" {
				if body != tc.expected {
					t.Fatalf("got %s, want %s", body, tc.expected)
				}
				return
			}
			var got, want any
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("invalid body %s: %v", body, err)
			}
			if err := json.Unmarshal([]byte(tc.expected), &want); err != nil {
				t.Fatalf("invalid expected body: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %s", body, tc.expected)
			}
		})
	}
}
