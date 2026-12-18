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
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

func TestRetryNameReserved(t *testing.T) {
	defer func(d time.Duration) { nameReservedDelay = d }(nameReservedDelay)
	nameReservedDelay = time.Millisecond
	response := func(status int, details string) secureaccess.Res {
		return secureaccess.Res{Result: gjson.Parse(`{"message":"Bad Request","code":400,"details":"` + details + `"}`), StatusCode: status}
	}
	reserved := response(400, "failed to create object record because unique key constraint violated")
	exhausted := make([]secureaccess.Res, nameReservedRetries+2)
	for i := range exhausted {
		exhausted[i] = reserved
	}
	cases := []struct {
		name     string
		failures []secureaccess.Res
		calls    int
		fails    bool
	}{
		{"success", nil, 1, false},
		{"reserved then success", []secureaccess.Res{reserved, reserved}, 3, false},
		{"reserved exhausted", exhausted, nameReservedRetries + 1, true},
		{"other 400 not retried", []secureaccess.Res{response(400, "invalid value")}, 1, true},
		{"other status not retried", []secureaccess.Res{response(409, "failed to create object record because unique key constraint violated")}, 1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			_, err := retryNameReserved(context.Background(), func() (secureaccess.Res, error) {
				calls++
				if calls <= len(c.failures) {
					return c.failures[calls-1], errors.New("HTTP Request failed")
				}
				return response(201, ""), nil
			})
			if calls != c.calls || (err != nil) != c.fails {
				t.Errorf("got %d calls, error %v, expected %d calls, error %v", calls, err, c.calls, c.fails)
			}
		})
	}
}

func TestWaitUntilReadable(t *testing.T) {
	defer func(d time.Duration) { readableDelay = d }(readableDelay)
	readableDelay = time.Millisecond
	response := func(status int) secureaccess.Res {
		return secureaccess.Res{Result: gjson.Parse(`{"id":1}`), StatusCode: status}
	}
	notFound := make([]secureaccess.Res, readableRetries+2)
	for i := range notFound {
		notFound[i] = response(404)
	}
	cases := []struct {
		name     string
		failures []secureaccess.Res
		calls    int
		fails    bool
	}{
		{"found", nil, 1, false},
		{"not found then found", notFound[:3], 4, false},
		{"not found exhausted", notFound, readableRetries + 1, true},
		{"other error not retried", []secureaccess.Res{response(500)}, 1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			_, err := waitUntilReadable(context.Background(), func() (secureaccess.Res, error) {
				calls++
				if calls <= len(c.failures) {
					return c.failures[calls-1], errors.New("HTTP Request failed")
				}
				return response(200), nil
			})
			if calls != c.calls || (err != nil) != c.fails {
				t.Errorf("got %d calls, error %v, expected %d calls, error %v", calls, err, c.calls, c.fails)
			}
		})
	}
}

// TestAccRetryNameReserved creates a Service Object, deletes it and creates it again with the same name at once,
// which the API rejects until the name is released. Run with TF_ACC set.
func TestAccRetryNameReserved(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("skipping acceptance test, set environment variable TF_ACC")
	}
	testAccPreCheck(t)
	url := os.Getenv("SECUREACCESS_URL")
	if url == "" {
		url = "https://api.sse.cisco.com"
	}
	client, err := secureaccess.NewClient(url, os.Getenv("SECUREACCESS_API_KEY"), os.Getenv("SECUREACCESS_API_KEY_SECRET"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	path := "/policies/v2/objects/serviceObjects"
	// A unique name, as the name of the previous run may still be reserved
	body := fmt.Sprintf(`{"name":"my_retry_name_reserved_%d","value":{"protocol":"TCP","ports":["8083"]}}`, time.Now().Unix())
	res, err := client.Post(ctx, path, body)
	if err != nil {
		t.Fatalf("create: %v, %s", err, res.String())
	}
	if res, err = client.Delete(ctx, path+"/"+res.Get("id").String()); err != nil {
		t.Fatalf("delete: %v, %s", err, res.String())
	}
	calls := 0
	start := time.Now()
	res, err = retryNameReserved(ctx, func() (secureaccess.Res, error) {
		calls++
		return client.Post(ctx, path, body)
	})
	if err != nil {
		t.Fatalf("create with the same name: %v, %s", err, res.String())
	}
	t.Logf("created again with the same name after %d calls in %v", calls, time.Since(start).Round(time.Second))
	if res, err = client.Delete(ctx, path+"/"+res.Get("id").String()); err != nil {
		t.Fatalf("cleanup: %v, %s", err, res.String())
	}
}
