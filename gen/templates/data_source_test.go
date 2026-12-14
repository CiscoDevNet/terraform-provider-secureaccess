//go:build ignore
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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

{{- $dataSourceAttributes := getDataSourceQueryAttributes .}}
{{- $name := .Name }}

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource
{{- if .IsBulk}}

// Step 1 reads all {{.Name}} and expects at least one, step 2 reads only the example item
func TestAccDataSourceSecureAccess{{camelCase .Name}}(t *testing.T) {
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") == ""{{end}} {
        t.Skip("skipping test, set environment variable {{range $i, $e := .TestTags}}{{if $i}} and {{end}}{{$e}}{{end}}")
	}
	{{- end}}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrWith("data.secureaccess_{{snakeCase .Name}}.test", "items.%", func(value string) error {
		if n, err := strconv.Atoi(value); err != nil || n < 1 {
			return fmt.Errorf("expected at least one item, got %q", value)
		}
		return nil
	}))
	var checksOne []resource.TestCheckFunc
	{{- $name := .Name }}
	{{- range .Attributes}}
	{{- if isNestedMap .}}
	{{- $list := .TfName }}
	{{- $map := .MapKeyExample }}
	checksOne = append(checksOne, resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.one", "{{$list}}.%", "1"))
	{{- range .Attributes}}
	{{- if and (or .ResourceId (not .ExcludeTest)) (not .WriteOnly) (not (isNestedListMapSet .))}}
	checksOne = append(checksOne, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.one", "{{$list}}.{{$map}}.{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: {{if .TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccDataSourceSecureAccess{{camelCase .Name}}Config(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: {{if .TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccDataSourceSecureAccess{{camelCase .Name}}OneConfig(),
				Check:  resource.ComposeTestCheckFunc(checksOne...),
			},
		},
	})
}
{{- else if .NoResource}}

// The data source has no corresponding resource, the example of each query attribute identifies an object that exists on every tenant.
// Only the query attributes are known, the other attributes are only checked to be set, as their values depend on the tenant.
func TestAccDataSourceSecureAccess{{camelCase .Name}}(t *testing.T) {
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") == ""{{end}} {
        t.Skip("skipping test, set environment variable {{range $i, $e := .TestTags}}{{if $i}} and {{end}}{{$e}}{{end}}")
	}
	{{- end}}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase .Name}}.test", "id"))
	{{- range .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .ResourceId) (not .Computed) (not .TfOnly) (not (isNestedListMapSet .)) (not (isList .)) (not (isSet .)) (not .Reference) (not .DataSourceOptionalParameter)}}
	{{- if .DataSourceQuery}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}", "{{.Example}}"){{end}})
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{{- range $index, $dataSourceAttribute := $dataSourceAttributes}}
			{
				Config: {{if $.TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase $.Name}}PrerequisitesConfig+{{end}}testAccNamed{{- if not (eq $dataSourceAttribute.TfName "name") }}By{{toGoName $dataSourceAttribute.TfName}}{{end}}DataSourceSecureAccess{{camelCase $.Name}}Config(),
				Check: resource.ComposeTestCheckFunc(checks...),
			},
			{{- end}}
			{{- if $.NoGetById}}
			// The API has no route to get one object, so the ID of the object found by the first query attribute is looked up in the list
			{
				Config: {{if $.TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase $.Name}}PrerequisitesConfig+{{end}}testAccNamedByIdDataSourceSecureAccess{{camelCase $.Name}}Config(),
				Check: resource.ComposeTestCheckFunc(checks...),
			},
			{{- end}}
		},
	})
}
{{- else}}

func TestAccDataSourceSecureAccess{{camelCase .Name}}(t *testing.T) {
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") == ""{{end}} {
        t.Skip("skipping test, set environment variable {{range $i, $e := .TestTags}}{{if $i}} and {{end}}{{$e}}{{end}}")
	}
	{{- end}}
	var checks []resource.TestCheckFunc
	{{- $name := .Name }}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .ResourceId) (not .Computed) (not .TfOnly) }}
	{{- if isNestedMap .}}
	{{- $list := .TfName }}
	{{- $map := .MapKeyExample }}
	{{- range  .Attributes}}
	{{- if or (eq .TfName "id") (and .Computed (not .ExcludeTest)) }}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}"))
	{{- end}}
	{{- if isNestedListSet .}}
	{{- $clist := .TfName }}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly)}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- else if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly) }}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{.TfName}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) ( isSet . ) (not .TfOnly) }}
	{{- $clist := .TfName }}
	{{- range  .Attributes}}
	{{- if and (eq .TfName "id") (not .WriteOnly) }}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}"))
	{{- end}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly) }}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.{{$map}}.{{$clist}}.0.{{.TfName}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if isNestedListSet .}}
	{{- $list := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not .TfOnly) }}
	{{- if isNestedListSet .}}
	{{- $clist := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not .TfOnly)}}
	{{- if isNestedListSet .}}
	{{- $cclist := .TfName }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	{{- range  .Attributes}}
	{{- if and (not .WriteOnly) (not .ExcludeTest) (not .Value) (not .TestValue) (not .Computed) (not (isSet .)) (not .TfOnly) }}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	}
	{{- else}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{$cclist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	}
	{{- else}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{$clist}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	}
	{{- else}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if len .TestTags}}
	}
	{{- end}}
	{{- else if not (or (isSet .) (isNestedMap .))}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
		checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	}
	{{- else}}
	checks = append(checks, {{if .CaseInsensitive}}resource.TestMatchResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", regexp.MustCompile(`(?i)^`+regexp.QuoteMeta("{{.Example}}")+`$`)){{else}}resource.TestCheckResourceAttr("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}{{if isList .}}.0{{end}}", "{{.Example}}"){{end}})
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if and (.Computed) (not .ExcludeTest)}}
	{{- if isComputedNestedList .}}
	{{- $list := .TfName }}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.#"))
	{{- range  .Attributes}}
	{{- if and (not .ExcludeTest) (not .Value)}}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{$list}}.0.{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- else}}
	checks = append(checks, resource.TestCheckResourceAttrSet("data.secureaccess_{{snakeCase $name}}.test", "{{.TfName}}"))
	{{- end}}
	{{- end}}
	{{- end}}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: {{if .TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase .Name}}PrerequisitesConfig+{{end}}testAccDataSourceSecureAccess{{camelCase .Name}}Config(),
				Check: resource.ComposeTestCheckFunc(checks...),
			},
			{{- if hasDataSourceQuery .Attributes}}
			{{- range $index, $dataSourceAttribute := $dataSourceAttributes}}
			{
				Config: {{if $.TestPrerequisites}}testAccDataSourceSecureAccess{{camelCase $.Name}}PrerequisitesConfig+{{end}}testAccNamed{{- if not (eq $dataSourceAttribute.TfName "name") }}By{{toGoName $dataSourceAttribute.TfName}}{{end}}DataSourceSecureAccess{{camelCase $.Name}}Config(),
				Check: resource.ComposeTestCheckFunc(checks...),
			},
			{{- end}}
			{{- end}}
		},
	})
}

{{- end}}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
{{- if .TestPrerequisites}}

const testAccDataSourceSecureAccess{{camelCase .Name}}PrerequisitesConfig = `
{{.TestPrerequisites}}
`

{{- end}}
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
{{- if .IsBulk}}

func testAccDataSourceSecureAccess{{camelCase .Name}}Config() string {
	config := `
		data "secureaccess_{{snakeCase .Name}}" "test" {
			{{- range .Attributes}}
			{{- if and (or .Reference .DataSourceOptionalParameter) (not .ExcludeTest)}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
		}
	`
	return config
}

func testAccDataSourceSecureAccess{{camelCase .Name}}OneConfig() string {
	config := `
		data "secureaccess_{{snakeCase .Name}}" "one" {
			{{- range .Attributes}}
			{{- if and (or .Reference .DataSourceOptionalParameter) (not .ExcludeTest)}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
			{{- range .Attributes}}
			{{- if isNestedMap .}}
			{{.TfName}} = {
				"{{.MapKeyExample}}" = {}
			}
			{{- end}}
			{{- end}}
		}
	`
	return config
}
{{- else if .NoResource}}
{{- range $index, $dataSourceAttribute := $dataSourceAttributes}}

func testAccNamed{{- if not (eq $dataSourceAttribute.TfName "name") }}By{{toGoName $dataSourceAttribute.TfName}}{{end}}DataSourceSecureAccess{{camelCase $.Name}}Config() string {
	config := `
		data "secureaccess_{{snakeCase $.Name}}" "test" {
			{{- range $.Attributes}}
			{{- if and (or .Reference .DataSourceOptionalParameter) (not .ExcludeTest)}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
			{{$dataSourceAttribute.TfName}} = {{if eq $dataSourceAttribute.Type "String"}}"{{$dataSourceAttribute.Example}}"{{else}}{{$dataSourceAttribute.Example}}{{end}}
		}
	`
	return config
}
{{- end}}
{{- if .NoGetById}}
{{- $first := index $dataSourceAttributes 0}}

func testAccNamedByIdDataSourceSecureAccess{{camelCase .Name}}Config() string {
	config := `
		data "secureaccess_{{snakeCase .Name}}" "lookup" {
			{{- range .Attributes}}
			{{- if and (or .Reference .DataSourceOptionalParameter) (not .ExcludeTest)}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
			{{$first.TfName}} = {{if eq $first.Type "String"}}"{{$first.Example}}"{{else}}{{$first.Example}}{{end}}
		}

		data "secureaccess_{{snakeCase .Name}}" "test" {
			{{- range .Attributes}}
			{{- if and (or .Reference .DataSourceOptionalParameter) (not .ExcludeTest)}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
			id = data.secureaccess_{{snakeCase .Name}}.lookup.id
		}
	`
	return config
}
{{- end}}
{{- else}}

func testAccDataSourceSecureAccess{{camelCase .Name}}Config() string {
	config := `resource "secureaccess_{{snakeCase $name}}" "test" {` + "\n"
	{{- range  .Attributes}}
	{{- if .Computed}}{{- continue }}{{- end}}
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

	config += `
		data "secureaccess_{{snakeCase .Name}}" "test" {
			{{- if .SettingsList}}
			depends_on = [secureaccess_{{snakeCase $name}}.test]
			{{- else}}
			id = secureaccess_{{snakeCase $name}}.test.id
			{{- end}}
			{{- range  .Attributes}}
			{{- if or .Reference .DataSourceOptionalParameter}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- else if isNestedMap .}}
			{{- $map := .TfName}}
			{{- $mapkey := .MapKeyExample}}
			{{- if .TestValue}}
			{{- $mapkey := .TestValue}}
			{{- end}}
			{{.TfName}} = {
				{{if .TestValue}}{{.TestValue}}{{else}}"{{.MapKeyExample}}"{{end}} = {
					{{- range  .Attributes}}
					{{- if .ResourceId }}
					{{.TfName}} = secureaccess_{{snakeCase $name}}.test.{{$map}}["{{$mapkey}}"].{{.TfName}}
					{{- end}}
					{{- end}}
				}
			}
			{{- end}}
			{{- end}}
		}
	`
	return config
}

{{if hasDataSourceQuery .Attributes -}}
{{- range $index, $dataSourceAttribute := $dataSourceAttributes}}
func testAccNamed{{- if not (eq $dataSourceAttribute.TfName "name") }}By{{toGoName $dataSourceAttribute.TfName}}{{end}}DataSourceSecureAccess{{camelCase $.Name}}Config() string {
	config := `resource "secureaccess_{{snakeCase $name}}" "test" {` + "\n"
	{{- range  $.Attributes}}
	{{- if .Computed}}{{- continue }}{{- end}}
	{{- if and (not .ExcludeTest) (not .Value) (not .ResourceId)}}
	{{- if isNestedListSet .}}
	{{- if len .TestTags}}
	if {{range $i, $e := .TestTags}}{{if $i}} || {{end}}os.Getenv("{{$e}}") != ""{{end}} {
	{{- end}}
	config += `	{{.TfName}} = [{` + "\n"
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
	config += `	}]` + "\n"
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

	config += `
		data "secureaccess_{{snakeCase $.Name}}" "test" {
			{{- range  $.Attributes}}
			{{- if or .Reference .DataSourceOptionalParameter}}
			{{.TfName}} = {{if .TestValue}}{{.TestValue}}{{else}}{{if eq .Type "String"}}"{{.Example}}"{{else if isStringListSet .}}["{{.Example}}"]{{else if isInt64ListSet .}}[{{.Example}}]{{else}}{{.Example}}{{end}}{{end}}
			{{- end}}
			{{- end}}
			{{$dataSourceAttribute.TfName}} = secureaccess_{{snakeCase $name}}.test.{{$dataSourceAttribute.TfName}}
		}
	`
	return config
}
{{- end}}
{{- end}}

{{- end}}

// End of section. //template:end testAccDataSourceConfig
