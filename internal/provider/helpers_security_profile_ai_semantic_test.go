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
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// AI Semantic Inspection (`mcpSemanticInspection` of the policy setting) is a boolean option that the API accepts in a PUT of the profile, alone or
// in the request of SafeSearch (observed on the int environment, see the YAML). These tests cover the logic of the option written by hand: how it
// is read, which requests plan it, and how it is mapped between the configuration and the options.

func TestSecurityProfileAiSemanticInspectionIsRead(t *testing.T) {
	for name, tc := range map[string]struct {
		policy string
		want   bool
	}{
		"on":      {`{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false,"mcpSemanticInspection":true}`, true},
		"off":     {`{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false,"mcpSemanticInspection":false}`, false},
		"missing": {policyOff, false},
		"null":    {`{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false,"mcpSemanticInspection":null}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			st, ok := securityProfileStateFromBody(gjson.Parse(profileBody(`null`, tc.policy, fileInspectionOff)))
			if !ok {
				t.Fatal("the policy setting could not be read")
			}
			if st.AiSemanticInspection != tc.want || st.options().AiSemanticInspection != tc.want {
				t.Errorf("state %v, options %v, want %v", st.AiSemanticInspection, st.options().AiSemanticInspection, tc.want)
			}
		})
	}
}

// bodiesOf returns the bodies of the requests of a plan.
func bodiesOf(t *testing.T, cur securityProfileState, want securityProfileSettings, managed securityProfileManaged) []string {
	t.Helper()
	steps, err := planSecurityProfileSettings(cur, want, managed)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	var bodies []string
	for _, step := range steps {
		bodies = append(bodies, step.Body)
	}
	return bodies
}

func TestPlanSecurityProfileAiSemanticInspection(t *testing.T) {
	ai := securityProfileManaged{AiSemanticInspection: true}

	t.Run("it is switched on in a request of its own", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{}, securityProfileSettings{AiSemanticInspection: true}, ai)
		if want := []string{`{"mcpSemanticInspection":true}`}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("it is switched off in a request of its own", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{AiSemanticInspection: true}, securityProfileSettings{}, ai)
		if want := []string{`{"mcpSemanticInspection":false}`}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("nothing is sent if the stored value is the wanted one", func(t *testing.T) {
		for _, on := range []bool{false, true} {
			if got := bodiesOf(t, securityProfileState{AiSemanticInspection: on}, securityProfileSettings{AiSemanticInspection: on}, ai); len(got) != 0 {
				t.Errorf("value %v: got %v", on, got)
			}
		}
	})
	t.Run("nothing is sent if the option is not managed", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{AiSemanticInspection: true}, securityProfileSettings{}, securityProfileManaged{SafeSearch: true})
		if len(got) != 0 {
			t.Errorf("an option that is not managed keeps its stored value, got %v", got)
		}
	})
	t.Run("it goes in the request of SafeSearch if that has no other key", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{}, securityProfileSettings{SafeSearch: true, AiSemanticInspection: true},
			securityProfileManaged{SafeSearch: true, AiSemanticInspection: true})
		if want := []string{`{"mcpSemanticInspection":true,"safeSearch":true}`}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("it does not go with SafeSearch if SafeSearch goes with a list", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true, AiSemanticInspection: true},
			securityProfileManaged{Decryption: true, List: true, SafeSearch: true, AiSemanticInspection: true})
		if len(got) != 2 || gjson.Get(got[0], "mcpSemanticInspection").Exists() || got[1] != `{"mcpSemanticInspection":true}` {
			t.Errorf("got %v, want the list with SafeSearch first and the option alone after it", got)
		}
		if !gjson.Get(got[0], "safeSearch").Bool() || gjson.Get(got[0], "settingGroupBypassInspectionGroupId").Int() != 701 {
			t.Errorf("the first request has SafeSearch and the list: %s", got[0])
		}
	})
	t.Run("it does not go with Single Sign-On", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{Https: true}, securityProfileSettings{Decryption: securityProfileDecryptionEnabled, SingleSignOn: true, AiSemanticInspection: true},
			securityProfileManaged{SingleSignOn: true, AiSemanticInspection: true})
		if want := []string{`{"saml":1}`, `{"mcpSemanticInspection":true}`}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("it comes before the file inspection request", func(t *testing.T) {
		got := bodiesOf(t, securityProfileState{}, securityProfileSettings{FileInspection: true, AiSemanticInspection: true},
			securityProfileManaged{FileInspection: true, AiSemanticInspection: true})
		if len(got) != 2 || got[0] != `{"mcpSemanticInspection":true}` || !gjson.Get(got[1], "fileEngines").Exists() || gjson.Get(got[1], "mcpSemanticInspection").Exists() {
			t.Errorf("got %v", got)
		}
	})
}

func TestSecurityProfileAiSemanticInspectionOptions(t *testing.T) {
	stored := securityProfileSettings{AiSemanticInspection: true}
	if got := (securityProfileManaged{}).fill(securityProfileSettings{}, stored); !got.AiSemanticInspection {
		t.Error("an option that is not managed has the stored value")
	}
	if got := (securityProfileManaged{AiSemanticInspection: true}).fill(securityProfileSettings{}, stored); got.AiSemanticInspection {
		t.Error("an option that is managed keeps the wanted value")
	}
	if !allSecurityProfileOptions.AiSemanticInspection {
		t.Error("the option is one of the options that a full read sets")
	}
	if sameSettings(securityProfileSettings{AiSemanticInspection: true}, securityProfileSettings{}) {
		t.Error("two sets of options that differ in the option are not the same")
	}
}

// nullSecurityProfile is a model with no option set.
func nullSecurityProfile() SecurityProfile {
	return SecurityProfile{
		SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
		AiSemanticInspection: types.BoolNull(), FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type),
		AiSupplyChainProhibitedSuppliers: types.BoolNull(), AiSupplyChainCodeExecution: types.BoolNull(), AiSupplyChainCopyleftLicense: types.BoolNull(),
	}
}

func TestSecurityProfileAiSemanticInspectionMapping(t *testing.T) {
	t.Run("an option that is set is managed with its value", func(t *testing.T) {
		for _, on := range []bool{false, true} {
			d := nullSecurityProfile()
			d.AiSemanticInspection = types.BoolValue(on)
			s, m, ok := d.settings()
			if !ok || !m.AiSemanticInspection || s.AiSemanticInspection != on {
				t.Errorf("value %v: ok %v, managed %v, value %v", on, ok, m.AiSemanticInspection, s.AiSemanticInspection)
			}
		}
	})
	t.Run("an option that is not set is not managed", func(t *testing.T) {
		if _, m, ok := nullSecurityProfile().settings(); !ok || m.AiSemanticInspection {
			t.Errorf("ok %v, managed %v", ok, m.AiSemanticInspection)
		}
	})
	t.Run("an unknown value cannot be planned yet", func(t *testing.T) {
		d := nullSecurityProfile()
		d.AiSemanticInspection = types.BoolUnknown()
		if _, _, ok := d.settings(); ok {
			t.Error("the options of a model with an unknown option are not known")
		}
	})
	t.Run("a refresh sets the option only if it is managed", func(t *testing.T) {
		d := nullSecurityProfile()
		d.setManagedSettings(securityProfileSettings{AiSemanticInspection: true})
		if !d.AiSemanticInspection.IsNull() {
			t.Errorf("an option that is not set stays null: %v", d.AiSemanticInspection)
		}
		d.AiSemanticInspection = types.BoolValue(false)
		d.setManagedSettings(securityProfileSettings{AiSemanticInspection: true})
		if !d.AiSemanticInspection.ValueBool() {
			t.Errorf("a managed option takes the stored value: %v", d.AiSemanticInspection)
		}
	})
	t.Run("an import sets the option", func(t *testing.T) {
		d := nullSecurityProfile()
		d.setSettings(securityProfileSettings{AiSemanticInspection: true})
		if d.AiSemanticInspection.IsNull() || !d.AiSemanticInspection.ValueBool() {
			t.Errorf("got %v", d.AiSemanticInspection)
		}
	})
	t.Run("a null and a value are different options", func(t *testing.T) {
		a, b := nullSecurityProfile(), nullSecurityProfile()
		b.AiSemanticInspection = types.BoolValue(false)
		if a.sameOptions(b) {
			t.Error("an option that is null in one and set in the other is a difference")
		}
		a.AiSemanticInspection = types.BoolValue(false)
		if !a.sameOptions(b) {
			t.Error("equal values are the same")
		}
	})
}
