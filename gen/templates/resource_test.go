//go:build ignore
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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccess{{camelCase .Name}}(t *testing.T) {
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") == ""{{end}} {
        t.Skip("skipping test, set environment variable {{range $i, $e := .TestTags}}{{if $i}} and {{end}}{{$e}}{{end}}")
	}
	{{- end}}
	var checks []resource.TestCheckFunc
	{{- $name := .Name }}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .ResourceId) (not .Computed)}}
	{{- if isNestedMap .}}
	{{- $list := .TfName }}
	{{- $map := .MapKeyExample }}
	{{- range  .Attributes}}
	{{- if or (eq .TfName "id") (and .Computed (not .ExcludeTest)) }}
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}"))
	{{- end}}
	{{- if isNestedListSet .}}
	{{- $clist := .TfName }}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly) }}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}", "{{.Example}}"))
	{{- else if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (isSet .) (ne .ElementType "") (not .TfOnly) }}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- else if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly)}}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}", "{{.Example}}"))
	{{- else if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (isSet .) (ne .ElementType "") (not .TfOnly)}}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if isNestedListSet .}}
	{{- $list := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed)}}
	{{- if isNestedListSet .}}
	{{- $clist := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed)}}
	{{- if isNestedListSet .}}
	{{- $cclist := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	{{- end}}
	{{- else if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (isSet .) (ne .ElementType "")}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}.*", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if and (isSet .) (ne .ElementType "")}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}.*", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if and (isSet .) (ne .ElementType "")}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}.*", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if and (isSet .) (ne .ElementType "")}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{.TfName}}.*", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckTypeSetElemAttr("secureaccess_{{snakeCase $name}}.test", "{{.TfName}}.*", "{{.Example}}"))
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if and (.Computed) (not .ExcludeTest)}}
	{{- if isComputedNestedList .}}
	{{- $list := .TfName }}
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_{{snakeCase $name}}.test", "{{$list}}.#"))
	{{- range  .Attributes}}
	{{- if and (not .ExcludeTest) (not .Value)}}
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttrSet("secureaccess_{{snakeCase $name}}.test", "{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- end}}

	var steps []resource.TestStep
	{{- if not .SkipMinimumTest}}
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: {{if .TestPrerequisites}}testAccSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccSecureAccess{{camelCase .Name}}Config_minimum(),
		})
	}
	{{- end}}
	steps = append(steps, resource.TestStep{
		Config: {{if .TestPrerequisites}}testAccSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccSecureAccess{{camelCase .Name}}Config_all(),
		Check: resource.ComposeTestCheckFunc(checks...),
	})
	{{- if and .PatchUpdateMerge (not .SkipMinimumTest) (not (or .NoImport (hasReference .Attributes)))}}
	// Update to minimum config and verify with a full import read that removed attributes were cleared
	steps = append(steps, resource.TestStep{
		Config: {{if .TestPrerequisites}}testAccSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccSecureAccess{{camelCase .Name}}Config_minimum(),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      "secureaccess_{{snakeCase .Name}}.test",
		ImportState:       true,
		ImportStateVerify: true,
	})
	{{- else if not (or .NoImport (hasReference .Attributes))}}
	steps = append(steps, resource.TestStep{
		ResourceName:  "secureaccess_{{snakeCase $name}}.test",
		ImportState:   true,
	})
	{{- end}}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
{{- if .TestPrerequisites}}

const testAccSecureAccess{{camelCase .Name}}PrerequisitesConfig = `
{{.TestPrerequisites}}
`

{{- end}}
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
{{- if not .SkipMinimumTest}}

func testAccSecureAccess{{camelCase .Name}}Config_minimum() string {
	config := `resource "secureaccess_{{snakeCase $name}}" "test" {` + "\n"
	{{- range  .Attributes}}
	{{- if .Computed}}{{- continue }}{{- end}}
	{{- if or .Id .Reference .Mandatory .MinimumTestValue}}
	{{- if isNestedListMapSet .}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- if isNestedListSet .}}
	config += `	{{.TfName}} = [{` + "\n"
	{{- else if isNestedMap .}}
	config += `	{{.TfName}} = { {{if .TestValue}}{{.TestValue}}{{else}}"{{.MapKeyExample}}"{{end}} = {` + "\n"
	{{- end}}
		{{- range  .Attributes}}
		{{- if .Computed}}{{- continue }}{{- end}}
		{{- if or .Id .Reference .Mandatory .MinimumTestValue}}
		{{- if isNestedListSet .}}
		{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		{{- end}}
	config += `		{{.TfName}} = [{` + "\n"
			{{- range  .Attributes}}
			{{- if .Computed}}{{- continue }}{{- end}}
			{{- if or .Id .Reference .Mandatory .MinimumTestValue}}
			{{- if isNestedListSet .}}
			{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
			{{- end}}
	config += `			{{.TfName}} = [{` + "\n"
				{{- range  .Attributes}}
				{{- if .Computed}}{{- continue }}{{- end}}
				{{- if or .Id .Reference .Mandatory .MinimumTestValue}}
				{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `				{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
				{{- else}}
	config += `				{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
				{{- end}}
				{{- end}}
				{{- end}}
	config += `			}]` + "\n"
			{{- if len .TestTags}}
	}
			{{- end}}
			{{- else}}
			{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `			{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
			{{- else}}
	config += `			{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
			{{- end}}
			{{- end}}
			{{- end}}
			{{- end}}
	config += `		}]` + "\n"
		{{- if len .TestTags}}
	}
		{{- end}}
		{{- else}}
		{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `		{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
			{{- else}}
	config += `		{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
		{{- end}}
		{{- end}}
		{{- end}}
		{{- end}}
	{{- if isNestedListSet .}}
	config += `	}]` + "\n"
	{{- else if isNestedMap .}}
	config += `	}}` + "\n"
	{{- end}}
		{{- if len .TestTags}}
	}
		{{- end}}
	{{- else}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `	{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
	{{- else}}
	config += `	{{.TfName}} = {{if .MinimumTestValue}}{{.MinimumTestValue}}{{else if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	config += `}` + "\n"
	return config
}
{{- end}}
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccess{{camelCase .Name}}Config_all() string {
	config := `resource "secureaccess_{{snakeCase $name}}" "test" {` + "\n"
	{{- range  .Attributes}}
	{{- if and .Computed (not .Optional)}}{{- continue }}{{- end}}
	{{- if and (not .ExcludeTest) (not .Value) (not .ResourceId)}}
	{{- if isNestedListMapSet .}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- if isNestedListSet .}}
	config += `	{{.TfName}} = [{` + "\n"
	{{- else if isNestedMap .}}
	config += `	{{.TfName}} = { {{if .TestValue}}{{.TestValue}}{{else}}"{{.MapKeyExample}}"{{end}} = {` + "\n"
	{{- end}}
		{{- range  .Attributes}}
		{{- if .Computed}}{{- continue }}{{- end}}
		{{- if and (not .ExcludeTest) (not .Value)}}
		{{- if isNestedListSet .}}
		{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		{{- end}}
	config += `		{{.TfName}} = [{` + "\n"
			{{- range  .Attributes}}
			{{- if .Computed}}{{- continue }}{{- end}}
			{{- if and (not .ExcludeTest) (not .Value)}}
			{{- if isNestedListSet .}}
			{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
			{{- end}}
	config += `			{{.TfName}} = [{` + "\n"
				{{- range  .Attributes}}
				{{- if .Computed}}{{- continue }}{{- end}}
				{{- if and (not .ExcludeTest) (not .Value)}}
				{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `				{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
				{{- else}}
	config += `				{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
				{{- end}}
				{{- end}}
				{{- end}}
	config += `			}]` + "\n"
			{{- if len .TestTags}}
	}
			{{- end}}
			{{- else}}
			{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
			{{- else}}
	config += `			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
			{{- end}}
			{{- end}}
			{{- end}}
			{{- end}}
	config += `		}]` + "\n"
		{{- if len .TestTags}}
	}
		{{- end}}
		{{- else}}
		{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `		{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
			{{- else}}
	config += `		{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
		{{- end}}
		{{- end}}
		{{- end}}
		{{- end}}
	{{- if isNestedListSet .}}
	config += `	}]` + "\n"
	{{- else if isNestedMap .}}
	config += `	}}` + "\n"
	{{- end}}
		{{- if len .TestTags}}
	}
		{{- end}}
	{{- else}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		config += `	{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	}
	{{- else}}
	config += `	{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}` + "\n"
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
