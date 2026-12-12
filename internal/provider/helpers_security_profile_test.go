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
	"reflect"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

// These tests cover the logic that is written by hand: how the options are read from what the API stores, which combinations of options the
// Web UI does not offer, and which PUTs change one state into another. The expected PUT bodies are literals. The ids are made up.

func idp(id int64) *int64 { return &id }

func TestSecurityProfileDecryptionMode(t *testing.T) {
	tests := []struct {
		https, blockPage bool
		want             string
	}{
		{false, false, securityProfileDecryptionDisabled},
		{false, true, securityProfileDecryptionEndUserNotificationOnly},
		{true, false, securityProfileDecryptionEnabled},
		{true, true, securityProfileDecryptionEnabled},
	}
	for _, tt := range tests {
		if got := securityProfileDecryptionMode(tt.https, tt.blockPage); got != tt.want {
			t.Errorf("securityProfileDecryptionMode(https %t, block page %t) = %q, want %q", tt.https, tt.blockPage, got, tt.want)
		}
	}
}

func TestSecurityProfileTypeOf(t *testing.T) {
	tests := []struct {
		bundleTypeId int64
		want         string
	}{
		{2, "internet"},
		{5, "private"},
		{1, "unknown"},
		{0, "unknown"},
	}
	for _, tt := range tests {
		if got := securityProfileTypeOf(tt.bundleTypeId); got != tt.want {
			t.Errorf("securityProfileTypeOf(%d) = %q, want %q", tt.bundleTypeId, got, tt.want)
		}
	}
}

// profileBody is the answer of a GET with `optionalFields`: the list of the profile, the policy setting and the file inspection setting as JSON.
func profileBody(list, policy, fileInspection string) string {
	return `{"settingGroupBypassInspectionGroupId":` + list + `,"policySetting":` + policy + `,"fileInspectionSetting":` + fileInspection + `}`
}

const (
	policyOff           = `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`
	fileInspectionOff   = `{"fileEngines":false,"tgSandbox":false,"fileTypeControlStatus":false,"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[]}`
	fileInspectionOnAll = `{"fileEngines":true,"tgSandbox":true,"fileTypeControlStatus":true,"fileTypeBlockedForDownload":[22,16,18],"fileTypeBlockedForUpload":[21]}`
)

// aiMask is a mask of 54 digits, with the given first digit and 53 zeros.
func aiMask(first string) string { return first + strings.Repeat("0", 53) }

// policyWithMask is the policy setting with all options off and `aiSupplyChainCategories` as the given JSON value.
func policyWithMask(mask string) string {
	return `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false,"aiSupplyChainCategories":` + mask + `}`
}

func jsonString(s string) string { return `"` + s + `"` }

func TestSecurityProfileStateFromBody(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantOK      bool
		wantState   securityProfileState
		wantOptions securityProfileSettings
	}{
		{
			name:        "made in the Web UI: SSO on, Enable Decryption, list None",
			body:        profileBody(`null`, `{"saml":1,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Saml: true, Https: true},
			wantOptions: securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled},
		},
		{
			name:        "Enable Decryption with a list and SafeSearch",
			body:        profileBody(`701`, `{"saml":0,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":true}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Https: true, List: idp(701), SafeSearch: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true},
		},
		{
			name:        "a list with Decryption off is stored but not an option",
			body:        profileBody(`701`, policyOff, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{List: idp(701)},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "End-User Notification Only",
			body:        profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":1,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{BlockPage: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly},
		},
		{
			name:        "SSO alone does not decrypt, so it is read as SSO with Disable Decryption",
			body:        profileBody(`null`, `{"saml":1,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Saml: true},
			wantOptions: securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "the id 0 is not a list",
			body:        profileBody(`0`, `{"saml":0,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Https: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEnabled},
		},
		{
			name:        "File Inspection, Malware Analytics and File Type Blocking: the ids are sorted, the upload list is not read",
			body:        profileBody(`null`, policyOff, fileInspectionOnAll),
			wantOK:      true,
			wantState:   securityProfileState{FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16, 18, 22}},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18, 22}},
		},
		{
			name:        "ids that the API keeps with File Type Blocking off are not an option",
			body:        profileBody(`null`, policyOff, `{"fileEngines":true,"tgSandbox":false,"fileTypeControlStatus":false,"fileTypeBlockedForDownload":[16],"fileTypeBlockedForUpload":[]}`),
			wantOK:      true,
			wantState:   securityProfileState{FileEngines: true, BlockedDownload: []int64{16}},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true},
		},
		{
			name:        "AI Supply Chain Blocking: Copyleft License only",
			body:        profileBody(`null`, policyWithMask(jsonString(aiMask("8"))), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{AiSupplyChain: aiMask("8")},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, AiSupplyChainCopyleftLicense: true},
		},
		{
			name:        "AI Supply Chain Blocking: all three, in lower case with the bit 1 and other digits set",
			body:        profileBody(`null`, policyWithMask(jsonString("f"+strings.Repeat("0", 52)+"a")), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{AiSupplyChain: "f" + strings.Repeat("0", 52) + "a"},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true},
		},
		{
			name:        "AI Supply Chain Blocking: 0 is off",
			body:        profileBody(`null`, policyWithMask(`"0"`), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{AiSupplyChain: "0"},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "AI Supply Chain Blocking: a policy setting without the key is not a reason to refuse the read",
			body:        profileBody(`null`, policyOff, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "AI Supply Chain Blocking: null is read like a missing key, as off",
			body:        profileBody(`null`, policyWithMask(`null`), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "AI Supply Chain Blocking: a value that cannot be read is kept and reads as off",
			body:        profileBody(`null`, policyWithMask(`"zz"`), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{AiSupplyChain: "zz"},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "AI Supply Chain Blocking: a value that is not a string is kept in a form that cannot be read",
			body:        profileBody(`null`, policyWithMask(`0`), fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{AiSupplyChain: "(not a string: 0)"},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{name: "no policy setting", body: `{"settingGroupBypassInspectionGroupId":null,"fileInspectionSetting":` + fileInspectionOff + `}`},
		{name: "no file inspection setting", body: `{"settingGroupBypassInspectionGroupId":null,"policySetting":` + policyOff + `}`},
		{name: "a policy setting without swgDisplayBlockPage", body: profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"safeSearch":false}`, fileInspectionOff)},
		{name: "a policy setting without safeSearch", body: profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0}`, fileInspectionOff)},
		{name: "a policy setting without saml", body: profileBody(`null`, `{"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff)},
		{name: "a policy setting without intelligentProxyHttps", body: profileBody(`null`, `{"saml":0,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff)},
		{name: "a file inspection setting without tgSandbox", body: profileBody(`null`, policyOff, `{"fileEngines":false,"fileTypeControlStatus":false}`)},
		{name: "a file inspection setting without fileEngines", body: profileBody(`null`, policyOff, `{"tgSandbox":false,"fileTypeControlStatus":false}`)},
		{name: "a file inspection setting without fileTypeControlStatus", body: profileBody(`null`, policyOff, `{"fileEngines":false,"tgSandbox":false}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, ok := securityProfileStateFromBody(gjson.Parse(tt.body))
			if ok != tt.wantOK {
				t.Fatalf("ok = %t, want %t", ok, tt.wantOK)
			}
			if !ok {
				return
			}
			if !reflect.DeepEqual(st, tt.wantState) {
				t.Errorf("state = %+v, want %+v", st, tt.wantState)
			}
			if got := st.options(); !sameSettings(got, tt.wantOptions) {
				t.Errorf("options = %+v, want %+v", got, tt.wantOptions)
			}
		})
	}
}

// TestAiSupplyChainFirstDigit checks which values of `aiSupplyChainCategories` are read: the empty string (a missing key) and `0` are off, 54
// hexadecimal digits are read by the first one, and anything else is not read, as what the API means by it is not known.
func TestAiSupplyChainFirstDigit(t *testing.T) {
	t.Run("off", func(t *testing.T) {
		for _, mask := range []string{"", "0"} {
			if got, ok := aiSupplyChainFirstDigit(mask); !ok || got != 0 {
				t.Errorf("%q = %d, %t, want 0, true", mask, got, ok)
			}
		}
	})

	t.Run("every value of the first digit, in both cases", func(t *testing.T) {
		for want, digit := range "0123456789abcdef" {
			for _, d := range []string{string(digit), strings.ToUpper(string(digit))} {
				if got, ok := aiSupplyChainFirstDigit(aiMask(d)); !ok || int(got) != want {
					t.Errorf("the first digit %s = %d, %t, want %d, true", d, got, ok, want)
				}
			}
		}
	})

	t.Run("the other digits are not read but have to be hexadecimal", func(t *testing.T) {
		for _, mask := range []string{"4" + strings.Repeat("F", 53), "4" + strings.Repeat("a", 53), "4" + strings.Repeat("0", 52) + "1"} {
			if got, ok := aiSupplyChainFirstDigit(mask); !ok || got != 4 {
				t.Errorf("%s = %d, %t, want 4, true", mask, got, ok)
			}
		}
	})

	t.Run("a value that is not 0 or 54 hexadecimal digits is not read", func(t *testing.T) {
		for name, mask := range map[string]string{
			"00":                              "00",
			"2":                               "2",
			"53 digits":                       aiMask("2")[:53],
			"55 digits":                       aiMask("2") + "0",
			"a letter that is not hex":        "G" + strings.Repeat("0", 53),
			"a letter that is not hex, last":  "2" + strings.Repeat("0", 52) + "g",
			"a sign":                          "+" + strings.Repeat("0", 53),
			"a space before":                  " " + strings.Repeat("0", 53),
			"a new line after 0":              "0\n",
			"0x":                              "0x" + strings.Repeat("0", 52),
			"a unicode digit":                 "٢" + strings.Repeat("0", 53),
			"not a string, as the read keeps": "(not a string: null)",
		} {
			if got, ok := aiSupplyChainFirstDigit(mask); ok {
				t.Errorf("%s (%q) = %d, true, want not read", name, mask, got)
			}
		}
		// The characters next to the ranges 0-9, A-F and a-f in the ASCII table, in every position: a check that is off by one or skips a position
		// would accept one of them
		for _, bad := range []byte{'/', ':', '@', 'G', '`', 'g', '_', 'x'} {
			for pos := 0; pos < aiSupplyChainMaskLength; pos++ {
				mask := []byte(aiMask("2"))
				mask[pos] = bad
				if _, ok := aiSupplyChainFirstDigit(string(mask)); ok {
					t.Errorf("%q at the position %d is read", bad, pos)
				}
			}
		}
	})
}

// TestAiSupplyChainMaskWith checks how the mask is written: the three categories are set and everything else, the bit 1 of the first digit and the
// other 53 digits, stays as stored. Nothing at all is `0`, which is what the Web UI stores with all three options off.
func TestAiSupplyChainMaskWith(t *testing.T) {
	const (
		prohibited = aiSupplyChainProhibitedSuppliers
		code       = aiSupplyChainCodeExecution
		copyleft   = aiSupplyChainCopyleftLicense
	)
	tests := []struct {
		name       string
		stored     string
		categories uint8
		want       string
		wantOK     bool
	}{
		{"off to Copyleft License", "0", copyleft, aiMask("8"), true},
		{"a missing mask is off", "", code, aiMask("4"), true},
		{"off to all three", "0", prohibited | code | copyleft, aiMask("E"), true},
		{"Copyleft License to Code Execution", aiMask("8"), code, aiMask("4"), true},
		{"Code Execution and Copyleft License to Prohibited Suppliers added", aiMask("C"), prohibited | code | copyleft, aiMask("E"), true},
		{"all three to none is 0", aiMask("E"), 0, "0", true},
		{"one to none is 0", aiMask("8"), 0, "0", true},
		{"none to none is 0", "0", 0, "0", true},
		{"the bit 1 stays when the categories change", aiMask("9"), code, aiMask("5"), true},
		{"the bit 1 stays when the categories are all cleared, the mask is not 0", aiMask("F"), 0, aiMask("1"), true},
		{"the other digits stay", "8" + strings.Repeat("0", 52) + "A", code | copyleft, "C" + strings.Repeat("0", 52) + "A", true},
		{"the other digits stay when the categories are all cleared, the mask is not 0", "8" + strings.Repeat("0", 52) + "A", 0, "0" + strings.Repeat("0", 52) + "A", true},
		{"the case of the other digits stays", "2" + strings.Repeat("0", 52) + "f", prohibited | copyleft, "A" + strings.Repeat("0", 52) + "f", true},
		{"the first digit is written in upper case", aiMask("a"), prohibited | copyleft, aiMask("A"), true},
		{"bits that are no category are ignored", "0", 0xFF, aiMask("E"), true},
		{"a mask that is not read is not written", "zz", copyleft, "", false},
		{"a mask of 53 digits is not written", aiMask("2")[:53], copyleft, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := aiSupplyChainMaskWith(tt.stored, tt.categories)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("aiSupplyChainMaskWith(%q, %d) = %q, %t, want %q, %t", tt.stored, tt.categories, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestSecurityProfileSettingsProblems(t *testing.T) {
	tests := []struct {
		name string
		s    securityProfileSettings
		want []string // attributes
	}{
		{"defaults", securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, nil},
		{"SSO with Enable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled}, nil},
		{"SSO with Disable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled}, []string{"decryption"}},
		{"SSO with End-User Notification Only", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEndUserNotificationOnly}, []string{"decryption"}},
		{"a list with Enable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)}, nil},
		{"a list with Disable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, DoNotDecryptListId: idp(701)}, []string{"do_not_decrypt_list_id"}},
		{"the list 0", securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(0)}, []string{"do_not_decrypt_list_id"}},
		{"Malware Analytics with File Inspection", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true, MalwareAnalytics: true}, nil},
		{"Malware Analytics without File Inspection", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, MalwareAnalytics: true}, []string{"malware_analytics"}},
		{"file types", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16, 18}}, nil},
		{"the file type id 0", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16, 0}}, []string{"blocked_file_type_ids"}},
		{"SSO and a list with Disable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled, DoNotDecryptListId: idp(701)}, []string{"decryption", "do_not_decrypt_list_id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, p := range securityProfileSettingsProblems(tt.s) {
				got = append(got, p.Attribute)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("attributes with a problem = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanSecurityProfileSettings(t *testing.T) {
	const (
		list701      = `{"settingGroupBypassInspectionGroupId":701}`
		list702      = `{"settingGroupBypassInspectionGroupId":702}`
		listNull     = `{"settingGroupBypassInspectionGroupId":null}`
		list0        = `{"settingGroupBypassInspectionGroupId":0}`
		blockOn      = `{"swgDisplayBlockPage":1}`
		blockOff     = `{"swgDisplayBlockPage":0}`
		samlOn       = `{"saml":1}`
		samlOff      = `{"saml":0}`
		safeOn       = `{"safeSearch":true}`
		safeOff      = `{"safeSearch":false}`
		samlList701  = `{"saml":1,"settingGroupBypassInspectionGroupId":701}`
		samlList0    = `{"saml":1,"settingGroupBypassInspectionGroupId":0}`
		safeList701  = `{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`
		safeList0    = `{"safeSearch":true,"settingGroupBypassInspectionGroupId":0}`
		safeSamlOff  = `{"safeSearch":true,"saml":0}`
		enabled      = securityProfileDecryptionEnabled
		notification = securityProfileDecryptionEndUserNotificationOnly
		disabled     = securityProfileDecryptionDisabled
	)
	off := securityProfileState{}
	offStaleList := securityProfileState{List: idp(701)}
	notificationOnly := securityProfileState{BlockPage: true}
	enabledNone := securityProfileState{Https: true}
	enabledList := securityProfileState{Https: true, List: idp(701)}
	ssoEnabledNone := securityProfileState{Saml: true, Https: true}
	ssoEnabledList := securityProfileState{Saml: true, Https: true, List: idp(701)}
	ssoOnly := securityProfileState{Saml: true}

	// rejected marks the one request whose 403 is accepted (the list id 0 that switches Decryption on without a list)
	tests := []struct {
		name         string
		cur          securityProfileState
		want         securityProfileSettings
		bodies       []string
		rejectedStep int // index of the step with ExpectRejected, -1 for none
	}{
		{"nothing to do", off, securityProfileSettings{Decryption: disabled}, nil, -1},
		{"nothing to do with Enable Decryption", enabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, nil, -1},
		{"nothing to do with SSO", ssoEnabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, nil, -1},

		// Decryption
		{"off to Enable Decryption with a list", off, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"off to Enable Decryption with the list None", off, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"off with a stored list to Enable Decryption with the list None", offStaleList, securityProfileSettings{Decryption: enabled}, []string{list0, listNull}, 0},
		{"End-User Notification Only to Enable Decryption with the list None", notificationOnly, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"End-User Notification Only to Enable Decryption with a list", notificationOnly, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"Enable Decryption: None to a list", enabledNone, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"Enable Decryption: a list to another list", enabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(702)}, []string{list702}, -1},
		{"Enable Decryption: a list to None", enabledList, securityProfileSettings{Decryption: enabled}, []string{listNull}, -1},
		{"Enable Decryption to End-User Notification Only", enabledNone, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"Enable Decryption with a list to End-User Notification Only", enabledList, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"Enable Decryption to Disable Decryption takes two requests", enabledList, securityProfileSettings{Decryption: disabled}, []string{blockOn, blockOff}, -1},
		{"End-User Notification Only to Disable Decryption", notificationOnly, securityProfileSettings{Decryption: disabled}, []string{blockOff}, -1},
		{"Disable Decryption to End-User Notification Only", off, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"nothing to do with End-User Notification Only", notificationOnly, securityProfileSettings{Decryption: notification}, nil, -1},

		// Single Sign-On
		{"SSO with Enable Decryption and a list is one request", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"SSO with Enable Decryption and the list None is one request", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{samlList0}, 0},
		{"SSO on when Decryption is enabled already", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{samlOn}, -1},
		{"SSO on with a new list when Decryption is enabled already is one request", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"SSO off, Decryption stays enabled", ssoEnabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlOff}, -1},
		{"SSO off before Decryption is switched off", ssoEnabledList, securityProfileSettings{Decryption: disabled}, []string{samlOff, blockOn, blockOff}, -1},
		{"SSO off before End-User Notification Only", ssoEnabledNone, securityProfileSettings{Decryption: notification}, []string{samlOff, blockOn}, -1},
		{"SSO alone is cleared without a request for Decryption", ssoOnly, securityProfileSettings{Decryption: disabled}, []string{samlOff}, -1},
		{"SSO alone with Enable Decryption and the list None switches Decryption on", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{list0}, 0},
		{"SSO alone with Enable Decryption and a list", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},

		// SafeSearch
		{"SafeSearch on", off, securityProfileSettings{Decryption: disabled, SafeSearch: true}, []string{safeOn}, -1},
		{"SafeSearch off", securityProfileState{SafeSearch: true}, securityProfileSettings{Decryption: disabled}, []string{safeOff}, -1},
		{"SafeSearch goes with a list", off, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true}, []string{safeList701}, -1},
		{"SafeSearch goes with the list 0", off, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{safeList0}, 0},
		{"SafeSearch goes with SSO alone", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled, SafeSearch: true}, []string{`{"safeSearch":true,"saml":1}`}, -1},
		{"SafeSearch goes with SSO off", ssoEnabledNone, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{safeSamlOff}, -1},
		{"SafeSearch has its own request next to SSO and a list", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true}, []string{samlList701, safeOn}, -1},
		{"SafeSearch has its own request next to the block page", off, securityProfileSettings{Decryption: notification, SafeSearch: true}, []string{blockOn, safeOn}, -1},
		{"the list None is never merged with SafeSearch", enabledList, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{listNull, safeOn}, -1},
		{"the list None is never merged with SSO", enabledList, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{listNull, samlOn}, -1},
		{"SafeSearch off goes with a new list", securityProfileState{Https: true, SafeSearch: true}, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{`{"safeSearch":false,"settingGroupBypassInspectionGroupId":701}`}, -1},
		{"Decryption on with the block page on is handled like off: None", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"Decryption on with the block page on is handled like off: a list and SSO", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"Decryption on with the block page on to End-User Notification Only", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"SafeSearch goes with the request that switches Decryption on, SSO is on already", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled, SafeSearch: true}, []string{safeList0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, allSecurityProfileOptions)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			rejected := -1
			for i, s := range steps {
				bodies = append(bodies, s.Body)
				if s.ExpectRejected {
					if rejected != -1 {
						t.Errorf("more than one step is marked ExpectRejected")
					}
					rejected = i
				}
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
			if rejected != tt.rejectedStep {
				t.Errorf("ExpectRejected is on step %d, want %d", rejected, tt.rejectedStep)
			}
		})
	}
}

func TestPlanSecurityProfileSettingsFileInspection(t *testing.T) {
	disabled := securityProfileDecryptionDisabled
	enabled := securityProfileDecryptionEnabled
	fileInspectionOn := securityProfileState{FileEngines: true}
	allOn := securityProfileState{FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16, 18}}
	tests := []struct {
		name   string
		cur    securityProfileState
		want   securityProfileSettings
		bodies []string
	}{
		{"nothing to do", fileInspectionOn, securityProfileSettings{Decryption: disabled, FileInspection: true}, nil},
		{"File Inspection on", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":false}`}},
		{"Malware Analytics on is sent with File Inspection", fileInspectionOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}},
		{"File Inspection off is sent with Malware Analytics off", securityProfileState{FileEngines: true, TgSandbox: true}, securityProfileSettings{Decryption: disabled}, []string{`{"fileEngines":false,"tgSandbox":false}`}},
		{"File Inspection and Malware Analytics on together", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}},
		{"File Type Blocking on", securityProfileState{}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{18, 16}}, []string{`{"fileTypeBlockedForDownload":[16,18],"fileTypeControlStatus":true}`}},
		{"the ids are a set", securityProfileState{}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{16, 16, 18}}, []string{`{"fileTypeBlockedForDownload":[16,18],"fileTypeControlStatus":true}`}},
		{"File Type Blocking: other ids", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 22}}, []string{`{"fileTypeBlockedForDownload":[16,22],"fileTypeControlStatus":true}`}},
		{"File Type Blocking: the same ids in another order", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{18, 16}}, nil},
		{"File Type Blocking off empties both lists", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[],"fileTypeControlStatus":false}`}},
		{"ids that the API keeps with File Type Blocking off are left alone", securityProfileState{FileEngines: true, BlockedDownload: []int64{16}}, securityProfileSettings{Decryption: disabled, FileInspection: true}, nil},
		{"an upload list alone is not an option and is left alone", securityProfileState{FileTypeControl: true}, securityProfileSettings{Decryption: disabled, SafeSearch: true}, []string{`{"safeSearch":true}`}},
		{"File Type Blocking on with the ids that the API kept", securityProfileState{BlockedDownload: []int64{16}}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{16}}, []string{`{"fileTypeBlockedForDownload":[16],"fileTypeControlStatus":true}`}},
		{"all the file inspection keys in one request", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16}},
			[]string{`{"fileEngines":true,"fileTypeBlockedForDownload":[16],"fileTypeControlStatus":true,"tgSandbox":true}`}},
		{"the file inspection request is last", securityProfileState{}, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true},
			[]string{`{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`, `{"fileEngines":true,"tgSandbox":false}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, allSecurityProfileOptions)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
				if s.ExpectRejected {
					t.Errorf("step %s is marked ExpectRejected", s.Body)
				}
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
		})
	}
}

func TestPlanSecurityProfileSettingsAiSupplyChain(t *testing.T) {
	disabled := securityProfileDecryptionDisabled
	enabled := securityProfileDecryptionEnabled
	mask := func(first string) string { return `{"aiSupplyChainCategories":"` + aiMask(first) + `"}` }
	allManaged := securityProfileManaged{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true}
	tests := []struct {
		name    string
		cur     securityProfileState
		want    securityProfileSettings
		managed securityProfileManaged
		bodies  []string
		wantErr string
	}{
		{"nothing to do", securityProfileState{AiSupplyChain: aiMask("8")}, securityProfileSettings{AiSupplyChainCopyleftLicense: true}, allManaged, nil, ""},
		{"a missing mask is off and nothing to do", securityProfileState{}, securityProfileSettings{}, allManaged, nil, ""},
		{"Copyleft License on from 0", securityProfileState{AiSupplyChain: "0"}, securityProfileSettings{AiSupplyChainCopyleftLicense: true}, allManaged, []string{mask("8")}, ""},
		{"all three on from a missing mask", securityProfileState{}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true}, allManaged, []string{mask("E")}, ""},
		{"all off is 0", securityProfileState{AiSupplyChain: aiMask("E")}, securityProfileSettings{}, allManaged, []string{`{"aiSupplyChainCategories":"0"}`}, ""},
		{"only the managed option changes", securityProfileState{AiSupplyChain: aiMask("C")}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true},
			securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}, []string{mask("E")}, ""},
		{"an option that is not managed keeps its stored bit when another is switched off", securityProfileState{AiSupplyChain: aiMask("E")}, securityProfileSettings{},
			securityProfileManaged{AiSupplyChainCodeExecution: true}, []string{mask("A")}, ""},
		{"a managed option as stored and the others not managed is nothing to do", securityProfileState{AiSupplyChain: aiMask("A")}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true},
			securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}, nil, ""},
		{"the bit 1 and the other digits are kept", securityProfileState{AiSupplyChain: "9" + strings.Repeat("0", 52) + "1"}, securityProfileSettings{AiSupplyChainCodeExecution: true}, allManaged,
			[]string{`{"aiSupplyChainCategories":"5` + strings.Repeat("0", 52) + `1"}`}, ""},
		{"nothing is managed, nothing is written", securityProfileState{AiSupplyChain: aiMask("E")}, securityProfileSettings{}, securityProfileManaged{}, nil, ""},
		{"the bit 1 of the first digit is no category: nothing to do", securityProfileState{AiSupplyChain: aiMask("9")}, securityProfileSettings{AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{AiSupplyChainCopyleftLicense: true}, nil, ""},
		{"a first digit in lower case is no change", securityProfileState{AiSupplyChain: aiMask("e")}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true},
			allSecurityProfileOptions, nil, ""},
		{"every option that is not managed keeps its own stored bit", securityProfileState{AiSupplyChain: aiMask("4")}, securityProfileSettings{AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{AiSupplyChainCopyleftLicense: true}, []string{mask("C")}, ""},
		{"Prohibited Suppliers is kept as stored when Code Execution is switched on", securityProfileState{AiSupplyChain: aiMask("2")}, securityProfileSettings{AiSupplyChainCodeExecution: true},
			securityProfileManaged{AiSupplyChainCodeExecution: true}, []string{mask("6")}, ""},
		{"Copyleft License is kept as stored when Prohibited Suppliers is switched on", securityProfileState{AiSupplyChain: aiMask("8")}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true},
			securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}, []string{mask("A")}, ""},

		// the request of its own
		{"the mask is not merged with SafeSearch", securityProfileState{}, securityProfileSettings{Decryption: disabled, SafeSearch: true, AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{Decryption: true, SafeSearch: true, AiSupplyChainCopyleftLicense: true}, []string{`{"safeSearch":true}`, mask("8")}, ""},
		{"the mask is not merged with a list", securityProfileState{}, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701), AiSupplyChainCodeExecution: true},
			allSecurityProfileOptions, []string{`{"settingGroupBypassInspectionGroupId":701}`, mask("4")}, ""},
		{"the mask comes before the file inspection request", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true, AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{Decryption: true, FileInspection: true, AiSupplyChainCopyleftLicense: true}, []string{mask("8"), `{"fileEngines":true,"tgSandbox":false}`}, ""},
		{"the mask after SSO, Decryption, SafeSearch and before the file inspection request", securityProfileState{},
			securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true, AiSupplyChainProhibitedSuppliers: true}, allSecurityProfileOptions,
			[]string{`{"saml":1,"settingGroupBypassInspectionGroupId":701}`, `{"safeSearch":true}`, mask("2"), `{"fileEngines":true,"tgSandbox":false}`}, ""},

		// a mask that cannot be read
		{"a mask that cannot be read is not changed", securityProfileState{AiSupplyChain: "zz"}, securityProfileSettings{AiSupplyChainCopyleftLicense: true}, allManaged, nil, `the API stores "zz" for the AI Supply Chain Blocking, which is not ` + "`0`" + ` or 54 hexadecimal digits`},
		{"a value that is not a string is shown as it is, not in quotes", securityProfileState{AiSupplyChain: aiSupplyChainNotAString + "true)"}, securityProfileSettings{AiSupplyChainCopyleftLicense: true}, allManaged, nil, "the API stores (not a string: true) for the AI Supply Chain Blocking"},
		{"a mask that cannot be read reads as off: everything off is nothing to do and no error", securityProfileState{AiSupplyChain: aiMask("8")[:53]}, securityProfileSettings{}, allManaged, nil, ""},
		{"a mask that cannot be read is no obstacle to another change", securityProfileState{AiSupplyChain: "zz"}, securityProfileSettings{SafeSearch: true}, allSecurityProfileOptions, []string{`{"safeSearch":true}`}, ""},
		{"a mask that cannot be read is no error if no option is managed", securityProfileState{AiSupplyChain: "zz"}, securityProfileSettings{SafeSearch: true},
			securityProfileManaged{SafeSearch: true}, []string{`{"safeSearch":true}`}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, tt.managed)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
				if s.ExpectRejected {
					t.Errorf("step %s is marked ExpectRejected", s.Body)
				}
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
		})
	}
}

func TestPlanSecurityProfileSettingsRefusesWhatTheWebUiLocks(t *testing.T) {
	_, err := planSecurityProfileSettings(securityProfileState{}, securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled}, allSecurityProfileOptions)
	if err == nil || !strings.Contains(err.Error(), "Decryption must be enabled for SSO enforcement") {
		t.Errorf("SSO with Disable Decryption: error = %v", err)
	}
	_, err = planSecurityProfileSettings(securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly, DoNotDecryptListId: idp(701)}, allSecurityProfileOptions)
	if err == nil || !strings.Contains(err.Error(), "only exists with Enable Decryption") {
		t.Errorf("a list with End-User Notification Only: error = %v", err)
	}
}

// TestPlanSecurityProfileSettingsUnmanaged checks the options that the configuration does not manage: nothing is written for them, they have the
// stored value in the rules between options, and only a rule that involves an option that is managed can refuse the plan.
func TestPlanSecurityProfileSettingsUnmanaged(t *testing.T) {
	storedEverything := securityProfileState{Saml: true, Https: true, List: idp(701), SafeSearch: true, FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16}}
	ssoOnly := securityProfileState{Saml: true}
	enabledNone := securityProfileState{Https: true}
	enabledList := securityProfileState{Https: true, List: idp(701)}
	ssoEnabledNone := securityProfileState{Saml: true, Https: true}
	sandboxOnly := securityProfileState{TgSandbox: true}

	tests := []struct {
		name    string
		cur     securityProfileState
		want    securityProfileSettings
		managed securityProfileManaged
		bodies  []string
		wantErr string
	}{
		{"nothing is managed, nothing is written", storedEverything, securityProfileSettings{}, securityProfileManaged{}, nil, ""},
		{"a stored combination that the configuration does not touch is no error", ssoOnly, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true}, []string{`{"safeSearch":true}`}, ""},

		// the rules between options use the stored value of the one that is not managed
		{"SSO on with a stored Enable Decryption", enabledNone, securityProfileSettings{SingleSignOn: true}, securityProfileManaged{SingleSignOn: true}, []string{`{"saml":1}`}, ""},
		{"SSO on with a stored Disable Decryption is refused", securityProfileState{}, securityProfileSettings{SingleSignOn: true}, securityProfileManaged{SingleSignOn: true}, nil, "Decryption must be enabled for SSO"},
		{"Disable Decryption with a stored SSO is refused", ssoEnabledNone, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true}, nil, "Decryption must be enabled for SSO"},
		{"a list with a stored Enable Decryption", enabledList, securityProfileSettings{DoNotDecryptListId: idp(702)}, securityProfileManaged{List: true}, []string{`{"settingGroupBypassInspectionGroupId":702}`}, ""},
		{"a list with a stored Disable Decryption is refused", securityProfileState{}, securityProfileSettings{DoNotDecryptListId: idp(701)}, securityProfileManaged{List: true}, nil, "only exists with Enable Decryption"},
		{"Enable Decryption without a list is the list None", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionEnabled}, securityProfileManaged{Decryption: true, List: true}, []string{`{"settingGroupBypassInspectionGroupId":null}`}, ""},
		{"SafeSearch is left alone next to a Decryption change", securityProfileState{SafeSearch: true}, securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)}, securityProfileManaged{Decryption: true, List: true}, []string{`{"settingGroupBypassInspectionGroupId":701}`}, ""},

		// File Inspection and Malware Analytics are sent together, the one that is not managed with its stored value
		{"File Inspection on, Malware Analytics stored on", sandboxOnly, securityProfileSettings{FileInspection: true}, securityProfileManaged{FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}, ""},
		{"File Inspection off with a stored Malware Analytics is refused", securityProfileState{FileEngines: true, TgSandbox: true}, securityProfileSettings{}, securityProfileManaged{FileInspection: true}, nil, "requires File Inspection"},
		{"Malware Analytics on with a stored File Inspection off is refused", securityProfileState{}, securityProfileSettings{MalwareAnalytics: true}, securityProfileManaged{MalwareAnalytics: true}, nil, "requires File Inspection"},
		{"Malware Analytics on with a stored File Inspection on", securityProfileState{FileEngines: true}, securityProfileSettings{MalwareAnalytics: true}, securityProfileManaged{MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}, ""},
		{"file types that are not managed are left alone", securityProfileState{FileTypeControl: true, BlockedDownload: []int64{16}}, securityProfileSettings{FileInspection: true}, securityProfileManaged{FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":false}`}, ""},
		{"no file types with File Inspection not managed", securityProfileState{FileEngines: true, FileTypeControl: true, BlockedDownload: []int64{16}}, securityProfileSettings{}, securityProfileManaged{BlockedFileTypeIds: true},
			[]string{`{"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[],"fileTypeControlStatus":false}`}, ""},

		// Decryption is managed without a list: the list is not managed, a stored list goes with the mode and is no error
		{"Disable Decryption from Enable Decryption with a stored list", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`, `{"swgDisplayBlockPage":0}`}, ""},
		{"End-User Notification Only from Enable Decryption with a stored list", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`}, ""},
		{"Disable Decryption from Enable Decryption", enabledNone, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`, `{"swgDisplayBlockPage":0}`}, ""},
		{"End-User Notification Only from Disable Decryption", securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`}, ""},
		{"Disable Decryption from End-User Notification Only", securityProfileState{BlockPage: true}, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":0}`}, ""},

		// what the configuration does not manage is not touched, whatever is stored
		{"Decryption that is not managed is left alone, also with the stored block page and Decryption both on", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true},
			[]string{`{"safeSearch":true}`}, ""},
		{"a stored Malware Analytics without File Inspection that is not touched is no error", sandboxOnly, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true},
			[]string{`{"safeSearch":true}`}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, tt.managed)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
		})
	}
}

// TestPlanSecurityProfileSettingsUnreadableMaskEachOption checks that a mask that cannot be read is refused, whichever single option is managed and
// wanted on: the planner would write a mask over it, and its other digits would be lost.
func TestPlanSecurityProfileSettingsUnreadableMaskEachOption(t *testing.T) {
	for name, tt := range map[string]struct {
		managed securityProfileManaged
		want    securityProfileSettings
	}{
		"Prohibited Suppliers": {securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}, securityProfileSettings{AiSupplyChainProhibitedSuppliers: true}},
		"Code Execution":       {securityProfileManaged{AiSupplyChainCodeExecution: true}, securityProfileSettings{AiSupplyChainCodeExecution: true}},
		"Copyleft License":     {securityProfileManaged{AiSupplyChainCopyleftLicense: true}, securityProfileSettings{AiSupplyChainCopyleftLicense: true}},
	} {
		steps, err := planSecurityProfileSettings(securityProfileState{AiSupplyChain: "zz"}, tt.want, tt.managed)
		if err == nil || !strings.Contains(err.Error(), `"zz"`) || len(steps) != 0 {
			t.Errorf("%s only: steps %v, error %v, want no steps and an error with \"zz\"", name, steps, err)
			continue
		}
		// the message names the three attributes that cannot be changed
		for _, attr := range []string{"ai_supply_chain_prohibited_suppliers", "ai_supply_chain_code_execution", "ai_supply_chain_copyleft_license"} {
			if !strings.Contains(err.Error(), attr) {
				t.Errorf("%s only: the error %q does not name %s", name, err, attr)
			}
		}
		// wanted off, the same mask is nothing to do
		if steps, err := planSecurityProfileSettings(securityProfileState{AiSupplyChain: "zz"}, securityProfileSettings{}, tt.managed); err != nil || len(steps) != 0 {
			t.Errorf("%s only, wanted off: steps %v, error %v, want nothing", name, steps, err)
		}
	}
}

// TestPlanSecurityProfileSettingsMaskIsARequestOfItsOwn checks that the mask is not merged into the earlier request of any kind, only the combinations
// of keys that were proven on the API are sent together.
func TestPlanSecurityProfileSettingsMaskIsARequestOfItsOwn(t *testing.T) {
	mask := `{"aiSupplyChainCategories":"8` + strings.Repeat("0", 53) + `"}`
	tests := []struct {
		name    string
		cur     securityProfileState
		want    securityProfileSettings
		managed securityProfileManaged
		bodies  []string
	}{
		{"SSO on, Decryption not managed", securityProfileState{Https: true}, securityProfileSettings{SingleSignOn: true, AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{SingleSignOn: true, AiSupplyChainCopyleftLicense: true}, []string{`{"saml":1}`, mask}},
		{"SSO off", securityProfileState{Saml: true, Https: true}, securityProfileSettings{AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{SingleSignOn: true, AiSupplyChainCopyleftLicense: true}, []string{`{"saml":0}`, mask}},
		{"End-User Notification Only", securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly, AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{Decryption: true, AiSupplyChainCopyleftLicense: true}, []string{`{"swgDisplayBlockPage":1}`, mask}},
		{"Disable Decryption from Enable Decryption, two requests", securityProfileState{Https: true}, securityProfileSettings{Decryption: securityProfileDecryptionDisabled, AiSupplyChainCopyleftLicense: true},
			securityProfileManaged{Decryption: true, AiSupplyChainCopyleftLicense: true}, []string{`{"swgDisplayBlockPage":1}`, `{"swgDisplayBlockPage":0}`, mask}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, tt.managed)
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
			}
			if err != nil || !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies %v, error %v, want %v", bodies, err, tt.bodies)
			}
		})
	}
}

// TestSecurityProfileStateKeepsMaskVerbatim checks that the stored mask is kept exactly as the API has it, so that what is not read is not made
// readable: the case of the digits, padding and the text of a number stay.
func TestSecurityProfileStateKeepsMaskVerbatim(t *testing.T) {
	upper := "E" + strings.Repeat("0", 52) + "F"
	for name, tt := range map[string]struct{ json, want string }{
		"upper case digits":               {jsonString(upper), upper},
		"a trailing space is not read":    {jsonString(aiMask("8") + " "), aiMask("8") + " "},
		"a number is kept as it was sent": {"1.0", aiSupplyChainNotAString + "1.0)"},
	} {
		st, ok := securityProfileStateFromBody(gjson.Parse(profileBody(`null`, policyWithMask(tt.json), fileInspectionOff)))
		if !ok || st.AiSupplyChain != tt.want {
			t.Errorf("%s: state %q, %t, want %q", name, st.AiSupplyChain, ok, tt.want)
		}
	}
	if _, ok := aiSupplyChainFirstDigit(aiMask("8") + " "); ok {
		t.Errorf("a mask with a trailing space is read")
	}
}

func TestSameSettings(t *testing.T) {
	base := securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18}}
	same := func(mod func(*securityProfileSettings)) securityProfileSettings {
		c := base
		c.BlockedFileTypeIds = []int64{16, 18}
		mod(&c)
		return c
	}

	equal := []struct {
		name string
		s    securityProfileSettings
	}{
		{"the same", same(func(*securityProfileSettings) {})},
		{"the same list id as another pointer", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = idp(701) })},
		{"the ids in another order", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{18, 16} })},
		{"the ids with a duplicate", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16, 16, 18} })},
	}
	for _, tt := range equal {
		if !sameSettings(base, tt.s) {
			t.Errorf("%s: sameSettings = false, want true", tt.name)
		}
	}

	different := []struct {
		name string
		s    securityProfileSettings
	}{
		{"Single Sign-On", same(func(c *securityProfileSettings) { c.SingleSignOn = false })},
		{"Decryption", same(func(c *securityProfileSettings) { c.Decryption = securityProfileDecryptionDisabled })},
		{"another list", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = idp(702) })},
		{"no list", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = nil })},
		{"SafeSearch", same(func(c *securityProfileSettings) { c.SafeSearch = false })},
		{"File Inspection", same(func(c *securityProfileSettings) { c.FileInspection = false })},
		{"Malware Analytics", same(func(c *securityProfileSettings) { c.MalwareAnalytics = false })},
		{"Prohibited Suppliers", same(func(c *securityProfileSettings) { c.AiSupplyChainProhibitedSuppliers = true })},
		{"Code Execution", same(func(c *securityProfileSettings) { c.AiSupplyChainCodeExecution = true })},
		{"Copyleft License", same(func(c *securityProfileSettings) { c.AiSupplyChainCopyleftLicense = true })},
		{"other file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16, 22} })},
		{"fewer file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16} })},
		{"no file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = nil })},
	}
	for _, tt := range different {
		if sameSettings(base, tt.s) {
			t.Errorf("%s: sameSettings = true, want false", tt.name)
		}
	}
}

// TestSecurityProfileStepCarriesListId checks which steps can trigger the restore of the options after a 403: only a step that sets a list id
// (above 0). The list 0 request is rejected on purpose, and a step without the list never is.
func TestSecurityProfileStepCarriesListId(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"a list id", `{"settingGroupBypassInspectionGroupId":701}`, true},
		{"a list id with SSO", `{"saml":1,"settingGroupBypassInspectionGroupId":701}`, true},
		{"a list id with SafeSearch", `{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`, true},
		{"the list None", `{"settingGroupBypassInspectionGroupId":null}`, false},
		{"the list 0 that is rejected on purpose", `{"settingGroupBypassInspectionGroupId":0}`, false},
		{"the list 0 with SSO", `{"saml":1,"settingGroupBypassInspectionGroupId":0}`, false},
		{"no list", `{"swgDisplayBlockPage":1}`, false},
		{"an empty body", `{}`, false},
		{"a list id as a string", `{"settingGroupBypassInspectionGroupId":"701"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (securityProfileStep{Body: tt.body}).carriesListId(); got != tt.want {
				t.Errorf("carriesListId() of %s = %t, want %t", tt.body, got, tt.want)
			}
		})
	}
}

// TestSecurityProfileManagedFill checks that an option that is not managed takes its own stored value, one option at a time: a mix-up between two
// options of the same kind would not show if the stored values were all the same.
func TestSecurityProfileManagedFill(t *testing.T) {
	options := []struct {
		name   string
		stored securityProfileSettings
		get    func(securityProfileSettings) bool
		mgd    securityProfileManaged
	}{
		{"Single Sign-On", securityProfileSettings{SingleSignOn: true}, func(s securityProfileSettings) bool { return s.SingleSignOn }, securityProfileManaged{SingleSignOn: true}},
		{"SafeSearch", securityProfileSettings{SafeSearch: true}, func(s securityProfileSettings) bool { return s.SafeSearch }, securityProfileManaged{SafeSearch: true}},
		{"File Inspection", securityProfileSettings{FileInspection: true}, func(s securityProfileSettings) bool { return s.FileInspection }, securityProfileManaged{FileInspection: true}},
		{"Malware Analytics", securityProfileSettings{MalwareAnalytics: true}, func(s securityProfileSettings) bool { return s.MalwareAnalytics }, securityProfileManaged{MalwareAnalytics: true}},
		{"Prohibited Suppliers", securityProfileSettings{AiSupplyChainProhibitedSuppliers: true}, func(s securityProfileSettings) bool { return s.AiSupplyChainProhibitedSuppliers }, securityProfileManaged{AiSupplyChainProhibitedSuppliers: true}},
		{"Code Execution", securityProfileSettings{AiSupplyChainCodeExecution: true}, func(s securityProfileSettings) bool { return s.AiSupplyChainCodeExecution }, securityProfileManaged{AiSupplyChainCodeExecution: true}},
		{"Copyleft License", securityProfileSettings{AiSupplyChainCopyleftLicense: true}, func(s securityProfileSettings) bool { return s.AiSupplyChainCopyleftLicense }, securityProfileManaged{AiSupplyChainCopyleftLicense: true}},
	}
	for _, o := range options {
		t.Run(o.name, func(t *testing.T) {
			// stored on and wanted off: it is managed, so the wanted value wins, and not managed, so the stored value does
			if got := o.mgd.fill(securityProfileSettings{}, o.stored); o.get(got) {
				t.Errorf("a managed option takes the stored value: %+v", got)
			}
			if got := (securityProfileManaged{}).fill(securityProfileSettings{}, o.stored); !o.get(got) {
				t.Errorf("an option that is not managed does not take its stored value: %+v", got)
			}
			// the other options are not touched by it: with only this one stored, only this one is on, and with another one managed it stays so
			for _, other := range options {
				if other.name == o.name {
					continue
				}
				got := other.mgd.fill(securityProfileSettings{}, o.stored)
				if !o.get(got) || other.get(got) {
					t.Errorf("%s managed, %s stored: %+v", other.name, o.name, got)
				}
			}
		})
	}
}

func TestDescribeAiSupplyChainMask(t *testing.T) {
	for mask, want := range map[string]string{
		"zz":                            `"zz"`,
		"":                              `""`,
		aiSupplyChainNotAString + "0)":  "(not a string: 0)",
		aiSupplyChainNotAString + "[])": "(not a string: [])",
		"a\"b\n":                        `"a\"b\n"`,
		"(zz":                           `"(zz"`,
	} {
		if got := describeAiSupplyChainMask(mask); got != want {
			t.Errorf("describeAiSupplyChainMask(%q) = %s, want %s", mask, got, want)
		}
	}
}
