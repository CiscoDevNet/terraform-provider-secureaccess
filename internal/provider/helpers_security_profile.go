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
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

// The options of a Security Profile that the Web UI shows on the pages Decryption and Security and Acceptable Use Controls, and how they are
// read from the API and written to it. The body that toBody() writes is flat and holds the Threat Category, the Notification Page and the
// fixed values, but the options are stored in the policy setting and in the profile, and some of them are only reachable through a sequence of
// PUTs, so they are planned here: securityProfileStateFromBody() reads what the API stores and planSecurityProfileSettings() turns that and the
// wanted options into the ordered list of PUTs.
//
// File Inspection, Malware Analytics and File Type Blocking are stored in the file inspection setting (`fileInspectionSetting` of the same GET). They
// have no ordering to the Decryption steps and go in one request of their own.
//
// The three AI Supply Chain Blocking options are the bits of one string of the policy setting, `aiSupplyChainCategories`, and are written with it in a
// request of their own: see aiSupplyChainFirstDigit() and aiSupplyChainMaskWith().

const (
	// The values of `decryption`: the three radio buttons of the Web UI Decryption.
	securityProfileDecryptionEnabled                 = "enabled"                    // Enable Decryption
	securityProfileDecryptionEndUserNotificationOnly = "end_user_notification_only" // End-User Notification Only
	securityProfileDecryptionDisabled                = "disabled"                   // Disable Decryption
)

// securityProfileSystemContentCategoryList is the `aupSettingGroupId` that the Web UI sends for a new Security Profile, the system-provided
// Content Category List. No list of the Secure Access API returns it (GET `/policies/v2/categorySettings/9` answers 404), but a POST accepts it.
const securityProfileSystemContentCategoryList = 9

// The values of `type` and the bundle types of the API that they stand for.
const (
	securityProfileTypeInternet = "internet"
	securityProfileTypePrivate  = "private"

	securityProfileBundleInternet = 2
	securityProfileBundlePrivate  = 5
)

// securityProfilePrivateNotificationPage is the `landerSettingGroupId` that the Web UI sends for a new Private Access profile. Like the
// Content Category List 9 it is not an attribute of a `private` profile.
const securityProfilePrivateNotificationPage = 4

// securityProfileTypeOf returns the `type` of a Security Profile for the bundle type of the API: 2 is `internet` and 5 is `private`. Any other
// bundle type is `unknown`. The type is read from the API, so a profile of another type shows as a difference (a replacement) in the plan.
func securityProfileTypeOf(bundleTypeId int64) string {
	switch bundleTypeId {
	case securityProfileBundleInternet:
		return securityProfileTypeInternet
	case securityProfileBundlePrivate:
		return securityProfileTypePrivate
	}
	return "unknown"
}

// securityProfileDefaultThreatCategory returns the ID of the system default Threat Category from the list of the Threat Categories of the
// API: the one of the Internet bundle type that is marked `isSwgDefault`. A new `private` profile gets it, like in the Web UI. It is an error
// if there is not exactly one.
func securityProfileDefaultThreatCategory(items gjson.Result) (int64, error) {
	if !items.IsArray() {
		return 0, fmt.Errorf("expected a list of Threat Categories, got: %s", items.Type)
	}
	var ids []int64
	items.ForEach(func(_, item gjson.Result) bool {
		if item.Get("bundleTypeId").Int() == securityProfileBundleInternet && item.Get("isSwgDefault").Bool() && item.Get("id").Type == gjson.Number {
			ids = append(ids, item.Get("id").Int())
		}
		return true
	})
	if len(ids) != 1 {
		return 0, fmt.Errorf("expected exactly one default Threat Category, found %d", len(ids))
	}
	return ids[0], nil
}

const (
	// The keys of the PUT bodies that the planner builds.
	securityProfileKeyList       = "settingGroupBypassInspectionGroupId"
	securityProfileKeyBlockPage  = "swgDisplayBlockPage"
	securityProfileKeySaml       = "saml"
	securityProfileKeySafe       = "safeSearch"
	securityProfileKeyAiSemantic = "mcpSemanticInspection"
	securityProfileKeyAiSupply   = "aiSupplyChainCategories"

	securityProfileKeyFileEngines   = "fileEngines"
	securityProfileKeySandbox       = "tgSandbox"
	securityProfileKeyFileTypes     = "fileTypeBlockedForDownload"
	securityProfileKeyFileTypesUp   = "fileTypeBlockedForUpload"
	securityProfileKeyFileTypesFlag = "fileTypeControlStatus"
)

// securityProfileOptionalFields makes a GET of a Security Profile return the embedded `policySetting` and `fileInspectionSetting`, without
// it only the flat profile comes back. The value is JSON, it is URL encoded when it is used.
const securityProfileOptionalFields = `["policySetting","fileInspectionSetting"]`

// securityProfileSettings are the options of the Web UI.
type securityProfileSettings struct {
	SingleSignOn         bool   // `saml` of the policy setting, the API wants the number 0 or 1
	Decryption           string // one of the securityProfileDecryption values
	DoNotDecryptListId   *int64 // `settingGroupBypassInspectionGroupId` of the profile, nil is the list None. Only exists with Enable Decryption
	SafeSearch           bool   // `safeSearch` of the policy setting
	AiSemanticInspection bool   // `mcpSemanticInspection` of the policy setting

	FileInspection     bool    // `fileEngines` of the file inspection setting
	MalwareAnalytics   bool    // `tgSandbox` of the file inspection setting, needs File Inspection
	BlockedFileTypeIds []int64 // `fileTypeBlockedForDownload` of the file inspection setting, sorted without duplicates. None is File Type Blocking off

	AiSupplyChainProhibitedSuppliers bool // the bit 2 of `aiSupplyChainCategories` of the policy setting
	AiSupplyChainCodeExecution       bool // the bit 4
	AiSupplyChainCopyleftLicense     bool // the bit 8
}

// aiSupplyChain returns the three AI Supply Chain Blocking options as the bits of the first digit of the mask.
func (s securityProfileSettings) aiSupplyChain() uint8 {
	var bits uint8
	if s.AiSupplyChainProhibitedSuppliers {
		bits |= aiSupplyChainProhibitedSuppliers
	}
	if s.AiSupplyChainCodeExecution {
		bits |= aiSupplyChainCodeExecution
	}
	if s.AiSupplyChainCopyleftLicense {
		bits |= aiSupplyChainCopyleftLicense
	}
	return bits
}

// securityProfileManaged says which options the configuration manages. An option that is not set is not managed: nothing is written for it and
// the value that the API stores stays. The Do Not Decrypt list is managed if it is set, and with Enable Decryption, where no list is the list None.
type securityProfileManaged struct {
	SingleSignOn         bool
	Decryption           bool
	List                 bool
	SafeSearch           bool
	AiSemanticInspection bool
	FileInspection       bool
	MalwareAnalytics     bool
	BlockedFileTypeIds   bool

	AiSupplyChainProhibitedSuppliers bool
	AiSupplyChainCodeExecution       bool
	AiSupplyChainCopyleftLicense     bool
}

// aiSupplyChain is true if the configuration manages at least one of the AI Supply Chain Blocking options, which share one string.
func (m securityProfileManaged) aiSupplyChain() bool {
	return m.AiSupplyChainProhibitedSuppliers || m.AiSupplyChainCodeExecution || m.AiSupplyChainCopyleftLicense
}

// allSecurityProfileOptions manages every option.
var allSecurityProfileOptions = securityProfileManaged{
	SingleSignOn: true, Decryption: true, List: true, SafeSearch: true, AiSemanticInspection: true, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: true,
	AiSupplyChainProhibitedSuppliers: true, AiSupplyChainCodeExecution: true, AiSupplyChainCopyleftLicense: true,
}

// securityProfilePolicyOptions are the options that a request for the Do Not Decrypt list can change on the way, they are the ones that are put
// back after such a request failed.
var securityProfilePolicyOptions = securityProfileManaged{SingleSignOn: true, Decryption: true, List: true, SafeSearch: true}

// fill returns the wanted options with the stored value for every option that is not managed.
func (m securityProfileManaged) fill(want, stored securityProfileSettings) securityProfileSettings {
	if !m.SingleSignOn {
		want.SingleSignOn = stored.SingleSignOn
	}
	if !m.Decryption {
		want.Decryption = stored.Decryption
	}
	if !m.List {
		want.DoNotDecryptListId = stored.DoNotDecryptListId
	}
	if !m.SafeSearch {
		want.SafeSearch = stored.SafeSearch
	}
	if !m.AiSemanticInspection {
		want.AiSemanticInspection = stored.AiSemanticInspection
	}
	if !m.FileInspection {
		want.FileInspection = stored.FileInspection
	}
	if !m.MalwareAnalytics {
		want.MalwareAnalytics = stored.MalwareAnalytics
	}
	if !m.BlockedFileTypeIds {
		want.BlockedFileTypeIds = stored.BlockedFileTypeIds
	}
	if !m.AiSupplyChainProhibitedSuppliers {
		want.AiSupplyChainProhibitedSuppliers = stored.AiSupplyChainProhibitedSuppliers
	}
	if !m.AiSupplyChainCodeExecution {
		want.AiSupplyChainCodeExecution = stored.AiSupplyChainCodeExecution
	}
	if !m.AiSupplyChainCopyleftLicense {
		want.AiSupplyChainCopyleftLicense = stored.AiSupplyChainCopyleftLicense
	}
	return want
}

// securityProfileState is what the API stores for the options, field by field. The Web UI shows Decryption as one of three radio buttons, but
// the API stores it as `intelligentProxyHttps` and `swgDisplayBlockPage`, and a profile can hold combinations that no radio button produces
// (Single Sign-On without Decryption, a list with Decryption off), so what has to be written is planned from these fields.
type securityProfileState struct {
	Saml                 bool   // `saml`
	Https                bool   // `intelligentProxyHttps`, read only
	BlockPage            bool   // `swgDisplayBlockPage`
	List                 *int64 // `settingGroupBypassInspectionGroupId`, in every mode
	SafeSearch           bool   // `safeSearch`
	AiSemanticInspection bool   // `mcpSemanticInspection`, a missing key reads as off

	FileEngines     bool    // `fileEngines`
	TgSandbox       bool    // `tgSandbox`
	FileTypeControl bool    // `fileTypeControlStatus`
	BlockedDownload []int64 // `fileTypeBlockedForDownload`, sorted without duplicates, the API keeps the ids when `fileTypeControlStatus` is off

	// AiSupplyChain is `aiSupplyChainCategories`, the string as it is stored, or `(not a string: ...)` with the JSON of a value that is not a string.
	// The empty string reads as `0`: it is what a missing key, a `null` and the empty state of the Create pre-check have. A value that is not `0` or
	// 54 hexadecimal digits cannot be read, it reads as all three options off, see aiSupplyChainFirstDigit().
	AiSupplyChain string
}

// securityProfileDecryptionMode reads the Decryption radio button back from the stored fields: Enable Decryption if `intelligentProxyHttps` is on,
// otherwise End-User Notification Only if `swgDisplayBlockPage` is on, otherwise Disable Decryption. The Web UI rule getDecryptionMode() also reads
// Enable Decryption for `saml` alone, but `saml` without `intelligentProxyHttps` does not decrypt (the API accepts it, see the header of
// gen/definitions/security_profile.yaml), so it is read as Single Sign-On with Disable Decryption and the plan shows what has to be written.
func securityProfileDecryptionMode(intelligentProxyHttps, swgDisplayBlockPage bool) string {
	switch {
	case intelligentProxyHttps:
		return securityProfileDecryptionEnabled
	case swgDisplayBlockPage:
		return securityProfileDecryptionEndUserNotificationOnly
	default:
		return securityProfileDecryptionDisabled
	}
}

// securityProfileStateFromBody reads the stored options from a GET of a Security Profile that asked for `optionalFields`. ok is false if the
// response has no embedded `policySetting` and `fileInspectionSetting` or they miss one of the keys, then the options cannot be read from them.
func securityProfileStateFromBody(res gjson.Result) (st securityProfileState, ok bool) {
	policy := res.Get("policySetting")
	if !policy.IsObject() {
		return securityProfileState{}, false
	}
	for _, key := range []string{"saml", "intelligentProxyHttps", "swgDisplayBlockPage", "safeSearch"} {
		if !policy.Get(key).Exists() {
			return securityProfileState{}, false
		}
	}
	st.Saml = policy.Get("saml").Bool()
	st.Https = policy.Get("intelligentProxyHttps").Bool()
	st.BlockPage = policy.Get("swgDisplayBlockPage").Bool()
	st.SafeSearch = policy.Get("safeSearch").Bool()
	st.AiSemanticInspection = policy.Get(securityProfileKeyAiSemantic).Bool()
	// The mask is not one of the keys that the read needs: a policy setting without it, or with `null`, is read as `0` (it is not known whether
	// the API ever leaves it out), and a value that is not a string is kept in a form that cannot be read
	if mask := policy.Get(securityProfileKeyAiSupply); mask.Exists() && mask.Type != gjson.Null {
		if mask.Type == gjson.String {
			st.AiSupplyChain = mask.String()
		} else {
			st.AiSupplyChain = aiSupplyChainNotAString + mask.Raw + ")"
		}
	}
	fileInspection := res.Get("fileInspectionSetting")
	if !fileInspection.IsObject() {
		return securityProfileState{}, false
	}
	for _, key := range []string{securityProfileKeyFileEngines, securityProfileKeySandbox, securityProfileKeyFileTypesFlag} {
		if !fileInspection.Get(key).Exists() {
			return securityProfileState{}, false
		}
	}
	st.FileEngines = fileInspection.Get(securityProfileKeyFileEngines).Bool()
	st.TgSandbox = fileInspection.Get(securityProfileKeySandbox).Bool()
	st.FileTypeControl = fileInspection.Get(securityProfileKeyFileTypesFlag).Bool()
	for _, id := range fileInspection.Get(securityProfileKeyFileTypes).Array() {
		st.BlockedDownload = append(st.BlockedDownload, id.Int())
	}
	st.BlockedDownload = normalizeFileTypeIds(st.BlockedDownload)
	if list := res.Get("settingGroupBypassInspectionGroupId"); list.Type == gjson.Number && list.Int() > 0 {
		id := list.Int()
		st.List = &id
	}
	return st, true
}

// options returns the options of the Web UI that the stored state shows. The Do Not Decrypt list is only read with Enable Decryption: the Web
// UI keeps the id of the list when the mode changes and shows the list only under Enable Decryption, and an existing profile can have a list
// with Decryption off.
func (st securityProfileState) options() securityProfileSettings {
	s := securityProfileSettings{
		SingleSignOn:         st.Saml,
		Decryption:           securityProfileDecryptionMode(st.Https, st.BlockPage),
		SafeSearch:           st.SafeSearch,
		AiSemanticInspection: st.AiSemanticInspection,

		FileInspection:   st.FileEngines,
		MalwareAnalytics: st.TgSandbox,
	}
	// A mask that cannot be read shows as off here, the planner does not accept it for an option that is managed
	first, _ := aiSupplyChainFirstDigit(st.AiSupplyChain)
	s.AiSupplyChainProhibitedSuppliers = first&aiSupplyChainProhibitedSuppliers != 0
	s.AiSupplyChainCodeExecution = first&aiSupplyChainCodeExecution != 0
	s.AiSupplyChainCopyleftLicense = first&aiSupplyChainCopyleftLicense != 0
	if s.Decryption == securityProfileDecryptionEnabled {
		s.DoNotDecryptListId = st.List
	}
	// The Web UI shows File Type Blocking as off when `fileTypeControlStatus` is off, whatever ids the API still holds
	if st.FileTypeControl {
		s.BlockedFileTypeIds = st.BlockedDownload
	}
	return s
}

// aiSupplyChainNotAString is the start of what a stored value that is not a string is kept as, see securityProfileStateFromBody().
const aiSupplyChainNotAString = "(not a string: "

// `aiSupplyChainCategories` is a string that is `0` if AI Supply Chain Blocking is off and otherwise 54 hexadecimal digits: the first adds up the
// categories that are blocked and the other 53 are 0. Each option alone was set in the Web UI of a production organization and read back, the sum
// of several is from the vendor guide. The bit 1 of the first digit and the other digits are no option of the Web UI, they are kept as the API
// stores them.
const (
	aiSupplyChainMaskLength          = 54
	aiSupplyChainProhibitedSuppliers = 2
	aiSupplyChainCodeExecution       = 4
	aiSupplyChainCopyleftLicense     = 8
	aiSupplyChainCategories          = aiSupplyChainProhibitedSuppliers | aiSupplyChainCodeExecution | aiSupplyChainCopyleftLicense
)

// aiSupplyChainFirstDigit returns the first digit of a mask. The empty string, a mask that is missing, reads as `0`. ok is false for a value that is
// not `0` or 54 hexadecimal digits (in either case), which is not read: it is unknown what the API means by it.
func aiSupplyChainFirstDigit(mask string) (digit uint8, ok bool) {
	if mask == "" || mask == "0" {
		return 0, true
	}
	if len(mask) != aiSupplyChainMaskLength {
		return 0, false
	}
	for i := 0; i < len(mask); i++ {
		if c := mask[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return 0, false
		}
	}
	first, err := strconv.ParseUint(mask[:1], 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(first), true
}

// aiSupplyChainMaskWith returns the mask that has the given categories (the bits 2, 4 and 8 of the first digit) and the rest of the stored mask as it
// is. It is `0` if nothing is blocked and nothing else is set, which is what the Web UI stores with all three options off. ok is false if the
// stored mask cannot be read.
func aiSupplyChainMaskWith(stored string, categories uint8) (mask string, ok bool) {
	first, ok := aiSupplyChainFirstDigit(stored)
	if !ok {
		return "", false
	}
	rest := strings.Repeat("0", aiSupplyChainMaskLength-1)
	if len(stored) == aiSupplyChainMaskLength {
		rest = stored[1:]
	}
	first = first&^aiSupplyChainCategories | categories&aiSupplyChainCategories
	if first == 0 && strings.Trim(rest, "0") == "" {
		return "0", true
	}
	return strings.ToUpper(strconv.FormatUint(uint64(first), 16)) + rest, true
}

// normalizeFileTypeIds sorts file type ids and removes duplicates, as a set of ids is: the API sorts them, and it changes a duplicate into another id.
func normalizeFileTypeIds(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}

// securityProfileProblem is a combination of options that the Web UI does not offer, for the attribute that has to change.
type securityProfileProblem struct {
	Attribute string
	Message   string
}

// securityProfileSettingsProblems returns the combinations of options that the Web UI does not offer: with Single Sign-On the options
// End-User Notification Only and Disable Decryption are disabled, and the Do Not Decrypt list is only offered under Enable Decryption.
func securityProfileSettingsProblems(s securityProfileSettings) []securityProfileProblem {
	return securityProfileManagedProblems(s, allSecurityProfileOptions)
}

// securityProfileManagedProblems is securityProfileSettingsProblems for options of which some are not managed and have the stored value. A
// combination only counts if the configuration manages at least one of its options: a combination that the API stores and the configuration does
// not touch is not an error of the configuration.
func securityProfileManagedProblems(s securityProfileSettings, m securityProfileManaged) []securityProfileProblem {
	var problems []securityProfileProblem
	if s.SingleSignOn && s.Decryption != securityProfileDecryptionEnabled && (m.SingleSignOn || m.Decryption) {
		problems = append(problems, securityProfileProblem{"decryption", "Decryption must be enabled for SSO enforcement: with `single_sign_on` set, `decryption` must be `enabled` " +
			"(the Web UI does not offer End-User Notification Only and Disable Decryption while Single Sign-On (SSO) is checked)."})
	}
	// A stored list that the configuration does not manage is no error while Decryption is switched off: the requests that switch it off clear
	// the list, and the stored list is only read with Enable Decryption.
	if s.DoNotDecryptListId != nil && s.Decryption != securityProfileDecryptionEnabled && m.List {
		problems = append(problems, securityProfileProblem{"do_not_decrypt_list_id", "The Do Not Decrypt list only exists with Enable Decryption: " +
			"`do_not_decrypt_list_id` needs `decryption` to be `enabled` (the Web UI only offers the list under Enable Decryption)."})
	}
	if s.DoNotDecryptListId != nil && *s.DoNotDecryptListId <= 0 && m.List {
		problems = append(problems, securityProfileProblem{"do_not_decrypt_list_id", "`do_not_decrypt_list_id` must be the ID of a Do Not Decrypt list, 0 or less is not an ID. Leave it out for the list None."})
	}
	if s.MalwareAnalytics && !s.FileInspection && (m.MalwareAnalytics || m.FileInspection) {
		problems = append(problems, securityProfileProblem{"malware_analytics", "Cisco Secure Malware Analytics requires File Inspection: with `malware_analytics` set, `file_inspection` must be set too " +
			"(the Web UI turns Malware Analytics off when File Inspection is unchecked)."})
	}
	if m.BlockedFileTypeIds {
		for _, id := range s.BlockedFileTypeIds {
			if id <= 0 {
				problems = append(problems, securityProfileProblem{"blocked_file_type_ids", "`blocked_file_type_ids` must be IDs of file types, 0 or less is not an ID."})
				break
			}
		}
	}
	return problems
}

// securityProfileStep is one PUT of a plan.
type securityProfileStep struct {
	Body string
	// ExpectRejected marks the request that switches Decryption on without a Do Not Decrypt list: the API answers 403 `not_authorized` for the
	// list id 0 but has applied the rest of the body. The 403 is accepted, a body that was not applied shows in the next plan.
	ExpectRejected bool
}

// securityProfileStepKeys is a PUT body that is still being built.
type securityProfileStepKeys struct {
	keys           map[string]any
	expectRejected bool
}

// planSecurityProfileSettings returns the PUTs, in the order to send them, that change the options of a Security Profile from the stored state
// cur to the wanted options, which are the options that the configuration manages. An empty list means nothing to do. The options that are not
// managed are left alone. Only combinations of keys that were proven on the real API are sent together:
//
//   - Decryption: see securityProfileDecryptionSteps().
//   - Single Sign-On: `saml` is the number 0 or 1. The API does not enforce that it needs Decryption, so the order does: `saml` 1 goes with the
//     request that switches Decryption on, or after it if Decryption is on already, and `saml` 0 goes in a request of its own before the
//     requests that switch Decryption off.
//   - SafeSearch is independent. It goes with the first request if that has one key of the proven pairs (a list id or `saml`), otherwise in a request of its own.
//   - AI Semantic Inspection is independent. It goes with the SafeSearch request if there is one with no other key (the two together were proven on int),
//     otherwise in a request of its own. It is not sent with a list id, with `saml` 1 or with the file inspection keys, which were not tried.
//   - AI Supply Chain Blocking is one string, `aiSupplyChainCategories`, and goes in one request of its own, before the file inspection request:
//     only the string alone was proven (on production, int answers 200 and ignores it, so a value of true stays a difference in the next plan).
//   - File Inspection, Malware Analytics and File Type Blocking go in one request of their own, last. That request was proven by the acceptance test on int
//     ({fileEngines, tgSandbox: false, fileTypeControlStatus, fileTypeBlockedForDownload} in one PUT).
//
// The changes of the profile itself (Threat Category, Notification Page) are not part of the plan, they are sent in a request of their own.
func planSecurityProfileSettings(cur securityProfileState, want securityProfileSettings, managed securityProfileManaged) ([]securityProfileStep, error) {
	// An option that is not managed has the value that the API stores: nothing is planned for it, and a combination that the configuration does
	// not touch is not an error. Single Sign-On with a Decryption that the configuration does not manage is checked here, against the stored one.
	want = managed.fill(want, cur.options())
	if problems := securityProfileManagedProblems(want, managed); len(problems) > 0 {
		return nil, errors.New(problems[0].Message)
	}
	var steps []securityProfileStepKeys
	if managed.Decryption || managed.List {
		steps = securityProfileDecryptionSteps(cur, want)
	}

	// Single Sign-On
	switch {
	case !managed.SingleSignOn:
	case cur.Saml && !want.SingleSignOn:
		steps = append([]securityProfileStepKeys{{keys: map[string]any{securityProfileKeySaml: 0}}}, steps...)
	case !cur.Saml && want.SingleSignOn:
		if len(steps) > 0 && onlyListKey(steps[0]) {
			steps[0].keys[securityProfileKeySaml] = 1
		} else {
			steps = append(steps, securityProfileStepKeys{keys: map[string]any{securityProfileKeySaml: 1}})
		}
	}

	// SafeSearch
	if managed.SafeSearch && cur.SafeSearch != want.SafeSearch {
		switch {
		case len(steps) > 0 && (onlyListKey(steps[0]) || onlyKey(steps[0], securityProfileKeySaml)):
			steps[0].keys[securityProfileKeySafe] = want.SafeSearch
		default:
			steps = append(steps, securityProfileStepKeys{keys: map[string]any{securityProfileKeySafe: want.SafeSearch}})
		}
	}

	// AI Semantic Inspection: with the request that only has SafeSearch, otherwise in a request of its own
	if managed.AiSemanticInspection && cur.AiSemanticInspection != want.AiSemanticInspection {
		shared := false
		for i := range steps {
			if onlyKey(steps[i], securityProfileKeySafe) {
				steps[i].keys[securityProfileKeyAiSemantic] = want.AiSemanticInspection
				shared = true
				break
			}
		}
		if !shared {
			steps = append(steps, securityProfileStepKeys{keys: map[string]any{securityProfileKeyAiSemantic: want.AiSemanticInspection}})
		}
	}

	// AI Supply Chain Blocking: the three options are the bits of one string, written in a request of its own with the rest of the stored string as
	// it is. An option that is not managed has its stored bit, so only the managed ones change.
	// A mask that cannot be read reads as all three off, like in options(), and is not changed: its other digits would be lost. It is only an error
	// if a change is wanted.
	if managed.aiSupplyChain() {
		if first, _ := aiSupplyChainFirstDigit(cur.AiSupplyChain); first&aiSupplyChainCategories != want.aiSupplyChain() {
			mask, ok := aiSupplyChainMaskWith(cur.AiSupplyChain, want.aiSupplyChain())
			if !ok {
				return nil, fmt.Errorf("the API stores %s for the AI Supply Chain Blocking, which is not `0` or 54 hexadecimal digits and is read as all options off, so `ai_supply_chain_prohibited_suppliers`, `ai_supply_chain_code_execution` and `ai_supply_chain_copyleft_license` cannot be changed", describeAiSupplyChainMask(cur.AiSupplyChain))
			}
			steps = append(steps, securityProfileStepKeys{keys: map[string]any{securityProfileKeyAiSupply: mask}})
		}
	}

	// File Inspection, Malware Analytics and File Type Blocking: the keys of the file inspection setting that change go in one request. The API
	// checks that Malware Analytics needs File Inspection only within one request and does not change one when the other changes, so both are sent
	// together. File Type Blocking is on with at least one file type, the Web UI saves it as off with none. The API keeps the ids when it is switched
	// off, so the Web UI empties both lists, and the ids of the Web UI are the download list only (the upload list is not an option here).
	// The one that is not managed is sent with its stored value.
	fileKeys := map[string]any{}
	if (managed.FileInspection && cur.FileEngines != want.FileInspection) || (managed.MalwareAnalytics && cur.TgSandbox != want.MalwareAnalytics) {
		fileKeys[securityProfileKeyFileEngines] = want.FileInspection
		fileKeys[securityProfileKeySandbox] = want.MalwareAnalytics
	}
	switch wantIds := normalizeFileTypeIds(want.BlockedFileTypeIds); {
	case !managed.BlockedFileTypeIds:
	case len(wantIds) == 0 && cur.FileTypeControl && len(cur.BlockedDownload) > 0:
		fileKeys[securityProfileKeyFileTypesFlag] = false
		fileKeys[securityProfileKeyFileTypes] = []int64{}
		fileKeys[securityProfileKeyFileTypesUp] = []int64{}
	case len(wantIds) > 0 && (!cur.FileTypeControl || !slices.Equal(cur.BlockedDownload, wantIds)):
		fileKeys[securityProfileKeyFileTypesFlag] = true
		fileKeys[securityProfileKeyFileTypes] = wantIds
	}
	if len(fileKeys) > 0 {
		steps = append(steps, securityProfileStepKeys{keys: fileKeys})
	}

	out := make([]securityProfileStep, 0, len(steps))
	for _, s := range steps {
		b, err := json.Marshal(s.keys)
		if err != nil {
			return nil, err
		}
		out = append(out, securityProfileStep{Body: string(b), ExpectRejected: s.expectRejected})
	}
	return out, nil
}

// onlyListKey is true for a step with the Do Not Decrypt list as its only key, with a list id or with the id that is rejected on purpose.
func onlyListKey(s securityProfileStepKeys) bool {
	if len(s.keys) != 1 {
		return false
	}
	v, ok := s.keys[securityProfileKeyList]
	return ok && v != nil
}

func onlyKey(s securityProfileStepKeys, key string) bool {
	_, ok := s.keys[key]
	return ok && len(s.keys) == 1
}

// securityProfileDecryptionSteps returns the PUTs that change Decryption and the Do Not Decrypt list from the stored state to the wanted
// mode, for the proven behaviour of the API (the API sets `intelligentProxyHttps` itself, it cannot be written):
//
//   - Enable Decryption with the list L: {list: L} from every state, the API switches Decryption on and resets `swgDisplayBlockPage` itself. With
//     Decryption on already, {list: L} changes the list and {list: null} makes it None, Decryption stays on.
//   - Enable Decryption with the list None from Decryption off or End-User Notification Only: {list: 0}. The API answers 403 for the list but has
//     switched Decryption on and set `swgDisplayBlockPage` to 0, and a stored list is left as it is, so {list: null} follows if one is stored.
//   - End-User Notification Only: {swgDisplayBlockPage: 1}, the API clears a stored list and switches Decryption off.
//   - Disable Decryption: {swgDisplayBlockPage: 0} from End-User Notification Only. From Decryption on it takes two requests, End-User
//     Notification Only first, as {list: null, swgDisplayBlockPage: 0} does not switch Decryption off.
//
// {list: L, swgDisplayBlockPage: 1} is rejected by the API, so a list is never sent with the block page on.
func securityProfileDecryptionSteps(cur securityProfileState, want securityProfileSettings) []securityProfileStepKeys {
	list := func(id any) map[string]any { return map[string]any{securityProfileKeyList: id} }

	switch want.Decryption {
	case securityProfileDecryptionEnabled:
		// Decryption is on and the block page is off. A stored state with both on is not one that a request can make or the Web UI writes,
		// it is handled like Decryption off: {list: L} and {list: 0} reset the block page.
		if cur.Https && !cur.BlockPage {
			switch {
			case want.DoNotDecryptListId == nil && cur.List != nil:
				return []securityProfileStepKeys{{keys: list(nil)}}
			case want.DoNotDecryptListId != nil && !sameListId(cur.List, want.DoNotDecryptListId):
				return []securityProfileStepKeys{{keys: list(*want.DoNotDecryptListId)}}
			}
			return nil
		}
		if want.DoNotDecryptListId != nil {
			return []securityProfileStepKeys{{keys: list(*want.DoNotDecryptListId)}}
		}
		steps := []securityProfileStepKeys{{keys: list(0), expectRejected: true}}
		if cur.List != nil {
			steps = append(steps, securityProfileStepKeys{keys: list(nil)})
		}
		return steps
	case securityProfileDecryptionEndUserNotificationOnly:
		if cur.BlockPage && !cur.Https {
			return nil
		}
		return []securityProfileStepKeys{{keys: map[string]any{securityProfileKeyBlockPage: 1}}}
	default:
		switch {
		case cur.Https:
			return []securityProfileStepKeys{{keys: map[string]any{securityProfileKeyBlockPage: 1}}, {keys: map[string]any{securityProfileKeyBlockPage: 0}}}
		case cur.BlockPage:
			return []securityProfileStepKeys{{keys: map[string]any{securityProfileKeyBlockPage: 0}}}
		default:
			return nil
		}
	}
}

func sameListId(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// describeAiSupplyChainMask returns a stored mask for a message: a string is quoted, a value that is not a string is shown as it was kept.
func describeAiSupplyChainMask(mask string) string {
	if strings.HasPrefix(mask, aiSupplyChainNotAString) {
		return mask
	}
	return strconv.Quote(mask)
}
