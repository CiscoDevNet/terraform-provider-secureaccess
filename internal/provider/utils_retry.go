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
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
)

// Retries of the definitions with `eventually_consistent: true`, called from the generated Create()
//
// APIBEHAVIOUR: after a DELETE (204) of a Network Object, Service Object or one of their groups, a GET by its ID returns
// 404 at once, but a POST with the same name is rejected for some seconds (seen 0 to 13, once over a minute) with 400
// `failed to create object|group record because unique key constraint violated`.

// nameReservedMessage is the part of the 400 `details` returned for a name that is still reserved
const nameReservedMessage = "unique key constraint violated"

// nameReservedRetries is the number of retries of a POST rejected for a reserved name. Together with nameReservedDelay
// they cover the longest reservation observed. An object that really exists with the same name fails after them.
const nameReservedRetries = 8

// nameReservedDelay is the delay before each retry
var nameReservedDelay = 3 * time.Second

// isNameReservedError returns true if the API rejected a POST because the name is (still) in use
func isNameReservedError(res secureaccess.Res) bool {
	return res.StatusCode == 400 && strings.Contains(res.Get("details").String(), nameReservedMessage)
}

// retryNameReserved calls `post` (a create) and retries it while the API rejects the name as in use,
// as the name of an object deleted shortly before stays reserved for some seconds
func retryNameReserved(ctx context.Context, post func() (secureaccess.Res, error)) (secureaccess.Res, error) {
	for attempt := 1; ; attempt++ {
		res, err := post()
		if err == nil || attempt > nameReservedRetries || !isNameReservedError(res) {
			return res, err
		}
		tflog.Warn(ctx, fmt.Sprintf("Name in use, possibly by an object deleted shortly before, retry %d/%d in %v: %s", attempt, nameReservedRetries, nameReservedDelay, res.Get("details").String()))
		select {
		case <-ctx.Done():
			return res, err
		case <-time.After(nameReservedDelay):
		}
	}
}

// readableRetries is the number of retries of a GET of a created object that returns 404
const readableRetries = 15

// readableDelay is the delay before each retry
var readableDelay = 2 * time.Second

// waitUntilReadable calls `get` (a GET of the object just created by ID) and retries it while the API returns 404,
// as a created object may not be known to the API (and other objects referencing it) right away
func waitUntilReadable(ctx context.Context, get func() (secureaccess.Res, error)) (secureaccess.Res, error) {
	for attempt := 1; ; attempt++ {
		res, err := get()
		if err == nil || attempt > readableRetries || res.StatusCode != 404 {
			return res, err
		}
		tflog.Warn(ctx, fmt.Sprintf("Created object not found yet, retry %d/%d in %v", attempt, readableRetries, readableDelay))
		select {
		case <-ctx.Done():
			return res, err
		case <-time.After(readableDelay):
		}
	}
}
