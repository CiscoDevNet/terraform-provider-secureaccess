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
	"strings"

	"github.com/tidwall/gjson"
)

// The `@case:lower` modifier converts a value read from the API response to lowercase,
// e.g. `res.Get("protocol|@case:lower")`. Used to match list elements by key attributes with `case_insensitive: true`.
func init() {
	gjson.AddModifier("case", func(json, arg string) string {
		if arg == "lower" {
			return strings.ToLower(json)
		}
		return json
	})
}
