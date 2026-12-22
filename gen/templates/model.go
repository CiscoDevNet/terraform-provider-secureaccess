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
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type {{camelCase .Name}} struct {
{{- if not .NoId}}
	Id types.String `tfsdk:"id"`
{{- end}}
{{- range .Attributes}}
{{- if not .Value}}
{{- if isComputedNestedList .}}
	{{toGoName .TfName}} types.List `tfsdk:"{{.TfName}}"`
{{- else if isNestedListSet .}}
	{{toGoName .TfName}} []{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}

{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
type {{.GoTypeName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
{{- if isNestedListSet .}}
	{{toGoName .TfName}} []{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}
{{- if isComputedNestedList .}}

var {{.GoTypeName}}AttrTypes = map[string]attr.Type{
{{- range .Attributes}}
{{- if not .Value}}
	"{{.TfName}}": types.{{.Type}}Type,
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{end}}

{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
type {{.GoTypeName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
{{- if isNestedListSet .}}
	{{toGoName .TfName}} []{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{.GoTypeName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{end}}

{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
{{range .Attributes}}
{{- if not .Value}}
{{- if isNestedListMapSet .}}
type {{.GoTypeName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{end}}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data {{camelCase .Name}}) getPath() string {
	{{- if hasReference .Attributes}}
		return fmt.Sprintf("{{.RestEndpoint}}"{{range .Attributes}}{{if .Reference}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.RestEndpoint}}"
	{{- end}}
}
{{- if .Paginator}}

// Paginator reading all objects from getPath(), built once at package
// initialization, so that invalid options panic when the provider starts
var paginator{{camelCase .Name}} = secureaccess.New{{.Paginator.Type}}(
	{{- if .Paginator.ItemsPath}}secureaccess.WithItemsPath({{printf "%q" .Paginator.ItemsPath}}), {{end}}
	{{- if .Paginator.TotalPath}}secureaccess.WithTotalPath({{printf "%q" .Paginator.TotalPath}}), {{end}}
	{{- if .Paginator.Limit}}secureaccess.WithLimit({{.Paginator.Limit}}), {{end -}}
)

func (data {{camelCase .Name}}) getPaginator() secureaccess.Paginator {
	return paginator{{camelCase .Name}}
}
{{- end}}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
{{if and (not .NoResource) .SettingsList}}
func (data {{camelCase .Name}}) toBody(ctx context.Context, state {{camelCase .Name}}) string {
	body := "[]"
	{{- range .Attributes}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if !data.{{toGoName .TfName}}.IsNull() {{if .WriteChangesOnly}}&& data.{{toGoName .TfName}} != state.{{toGoName .TfName}}{{end}} {
		body, _ = sjson.Set(body, "-1", map[string]any{"settingName": "{{.SettingName}}", "settingValue": data.{{toGoName .TfName}}.Value{{.Type}}()})
	}
	{{- else if isListSet .}}
	if !data.{{toGoName .TfName}}.IsNull() {
		var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
		data.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "-1", map[string]any{"settingName": "{{.SettingName}}", "settingValue": values})
	}
	{{- end}}
	{{- end}}
	return body
}
{{else if not .NoResource}}
func (data {{camelCase .Name}}) toBody(ctx context.Context, state {{camelCase .Name}}) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "{{.ResourceIdModelName}}", data.Id.ValueString())
	}
	{{- range .Attributes}}
	{{- if and .Computed (not .ComputedBodyParam)}}{{- continue}}{{- end}}
	{{- if .TfOnly}}{{- continue}}{{- end}}
	{{- if .Value}}
	body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
	{{- else if .ResourceId}}
	if state.{{toGoName .TfName}}.ValueString() != "" {
		body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", state.{{toGoName .TfName}}.ValueString())
	}
	{{- else if not .Reference}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if !data.{{toGoName .TfName}}.IsNull() {{if .WriteChangesOnly}}&& data.{{toGoName .TfName}} != state.{{toGoName .TfName}}{{end}} {{if .ComputedBodyParam}} && !data.{{toGoName .TfName}}.IsUnknown(){{end}} {
		{{- if isListEntry .}}
		body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}.-1", {{listEntryMap . (printf "data.%s.Value%s()" (toGoName .TfName) .Type)}})
		{{- else}}
		body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", data.{{toGoName .TfName}}.Value{{.Type}}())
		{{- end}}
	}
	{{- else if isListSet .}}
	if !data.{{toGoName .TfName}}.IsNull() {
		var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
		data.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
		{{- if isListEntry .}}
		body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}.-1", {{listEntryMap . "values"}})
		{{- else}}
		body, _ = sjson.Set(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", values)
		{{- end}}
	}
	{{- else if isNestedListMapSet .}}
	{{- $listBld := printf "%sBody" (lowerFirst (toGoName .TfName))}}
	if len(data.{{toGoName .TfName}}) > 0 {
		var {{$listBld}} strings.Builder
		{{$listBld}}.WriteString("[")
		{{- if isNestedMap .}}
		for key, item := range data.{{toGoName .TfName}} {
			itemBody, _ := sjson.Set("{}", "name", key)
		{{- else}}
		for _, item := range data.{{toGoName .TfName}} {
			itemBody := ""
		{{- end}}
			{{- range .Attributes}}
			{{- if and .Computed (not .ComputedBodyParam)}}{{- continue}}{{- end}}
			{{- if .TfOnly}}{{- continue}}{{- end}}
			{{- if .Value}}
			itemBody, _ = sjson.Set(itemBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
			{{- else if not .Reference}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if !item.{{toGoName .TfName}}.IsNull() {{ if .ResourceId -}} && !item.{{toGoName .TfName}}.IsUnknown() {{- end}} {{if .ComputedBodyParam}} && !data.{{toGoName .TfName}}.IsUnknown(){{end}} {
				itemBody, _ = sjson.Set(itemBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", item.{{toGoName .TfName}}.Value{{.Type}}())
			}
			{{- else if isListSet .}}
			if !item.{{toGoName .TfName}}.IsNull() {
				var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
				item.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", values)
			}
			{{- else if isNestedListSet .}}
			{{- $childBld := printf "%sChildBody" (lowerFirst (toGoName .TfName))}}
			if len(item.{{toGoName .TfName}}) > 0 {
				var {{$childBld}} strings.Builder
				{{$childBld}}.WriteString("[")
				for _, childItem := range item.{{toGoName .TfName}} {
					itemChildBody := ""
					{{- range .Attributes}}
					{{- if and .Computed (not .ComputedBodyParam)}}{{- continue}}{{- end}}
					{{- if .TfOnly}}{{- continue}}{{- end}}
					{{- if .Value}}
					itemChildBody, _ = sjson.Set(itemChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
					{{- else if not .Reference}}
					{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
					if !childItem.{{toGoName .TfName}}.IsNull() {{if .ComputedBodyParam}} && !data.{{toGoName .TfName}}.IsUnknown(){{end}} {
						itemChildBody, _ = sjson.Set(itemChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", childItem.{{toGoName .TfName}}.Value{{.Type}}())
					}
					{{- else if isListSet .}}
					if !childItem.{{toGoName .TfName}}.IsNull() {
						var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
						childItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
						itemChildBody, _ = sjson.Set(itemChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", values)
					}
					{{- else if isNestedListSet .}}
					{{- $childChildBld := printf "%sChildChildBody" (lowerFirst (toGoName .TfName))}}
					if len(childItem.{{toGoName .TfName}}) > 0 {
						var {{$childChildBld}} strings.Builder
						{{$childChildBld}}.WriteString("[")
						for _, childChildItem := range childItem.{{toGoName .TfName}} {
							itemChildChildBody := ""
							{{- range .Attributes}}
							{{- if and .Computed (not .ComputedBodyParam)}}{{- continue}}{{- end}}
							{{- if .TfOnly}}{{- continue}}{{- end}}
							{{- if .Value}}
							itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
							{{- else if not .Reference}}
							{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
							if !childChildItem.{{toGoName .TfName}}.IsNull() {{if .ComputedBodyParam}} && !data.{{toGoName .TfName}}.IsUnknown(){{end}} {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", childChildItem.{{toGoName .TfName}}.Value{{.Type}}())
							}
							{{- else if isListSet .}}
							if !childChildItem.{{toGoName .TfName}}.IsNull() {
								var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
								childChildItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", values)
							}
							{{- end}}
							{{- end}}
							{{- end}}
							if itemChildChildBody != "" {
								if {{$childChildBld}}.Len() > 1 {
									{{$childChildBld}}.WriteString(",")
								}
								{{$childChildBld}}.WriteString(itemChildChildBody)
							}
						}
						{{$childChildBld}}.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{$childChildBld}}.String())
					}
					{{- end}}
					{{- end}}
					{{- end}}
					if itemChildBody != "" {
						if {{$childBld}}.Len() > 1 {
							{{$childBld}}.WriteString(",")
						}
						{{$childBld}}.WriteString(itemChildBody)
					}
				}
				{{$childBld}}.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{$childBld}}.String())
			}
			{{- end}}
			{{- end}}
			{{- end}}
			if itemBody != "" {
				if {{$listBld}}.Len() > 1 {
					{{$listBld}}.WriteString(",")
				}
				{{$listBld}}.WriteString(itemBody)
			}
		}
		{{$listBld}}.WriteString("]")
		{{- if isListEntry .}}
		entry, _ := sjson.SetRaw({{listEntryJson .}}, "{{listEntryValueKey .}}", {{$listBld}}.String())
		body, _ = sjson.SetRaw(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}.-1", entry)
		{{- else}}
		body, _ = sjson.SetRaw(body, "{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}", {{$listBld}}.String())
		{{- end}}
	}
	{{- end}}
	{{- end}}
	{{- end}}
	return body
}
{{end}}
// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge
{{if and (not .NoResource) .PatchUpdateMerge}}
// toBodyPatchMerge returns a PATCH body containing only the attributes which differ between data and state.
// Attributes removed from data are set to an empty value of their type, as null is ignored by the API.
// Returns an empty string if there is nothing to update.
func (data {{camelCase .Name}}) toBodyPatchMerge(ctx context.Context, state {{camelCase .Name}}) string {
	planBody := data.toBody(ctx, {{camelCase .Name}}{})
	stateBody := state.toBody(ctx, {{camelCase .Name}}{})
	{{- if .AdjustBody}}
	planBody = data.adjustBody(ctx, planBody)
	stateBody = state.adjustBody(ctx, stateBody)
	{{- end}}
	body := ""
	{{- range patchMergePaths .Attributes}}
	if planValue, stateValue := gjson.Get(planBody, "{{.Path}}"), gjson.Get(stateBody, "{{.Path}}"); planValue.Raw != stateValue.Raw {
		{{- if .Empty}}
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "{{.Path}}", planValue.Raw)
		} else {
			body, _ = sjson.SetRaw(body, "{{.Path}}", `{{.Empty}}`)
		}
		{{- else}}
		if planValue.Exists() {
			body, _ = sjson.SetRaw(body, "{{.Path}}", planValue.Raw)
		}
		{{- end}}
	}
	{{- end}}
	return body
}
{{end}}
// End of section. //template:end toBodyPatchMerge

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatch
{{if and (not .NoResource) .PatchUpdateJson}}
// toBodyPatch returns a JSON Patch body with a `replace` operation for each top-level attribute which differs between data and state.
// Attributes not set in data are left unchanged, as they cannot be unset with PATCH.
// Returns an empty string if there is nothing to update.
func (data {{camelCase .Name}}) toBodyPatch(ctx context.Context, state {{camelCase .Name}}) string {
	planBody := data.toBody(ctx, {{camelCase .Name}}{})
	stateBody := state.toBody(ctx, {{camelCase .Name}}{})
	{{- if .AdjustBody}}
	planBody = data.adjustBody(ctx, planBody)
	stateBody = state.adjustBody(ctx, stateBody)
	{{- end}}
	ops := "[]"
	for _, p := range []string{ {{- range $i, $p := patchJsonPaths .Attributes}}{{if $i}}, {{end}}"{{$p}}"{{end -}} } {
		planValue := gjson.Get(planBody, p)
		stateValue := gjson.Get(stateBody, p)
		if !planValue.Exists() {
			if stateValue.Exists() {
				tflog.Warn(ctx, fmt.Sprintf("%s: %s is not configured, it is left unchanged as it cannot be unset with PATCH", data.Id.ValueString(), p))
			}
			continue
		}
		if stateValue.Exists() && planValue.Raw == stateValue.Raw {
			continue
		}
		op := ""
		op, _ = sjson.Set(op, "op", "replace")
		op, _ = sjson.Set(op, "path", "/"+p)
		op, _ = sjson.SetRaw(op, "value", planValue.Raw)
		ops, _ = sjson.SetRaw(ops, "-1", op)
	}
	if !gjson.Get(ops, "0").Exists() {
		return ""
	}
	return ops
}
{{end}}
// End of section. //template:end toBodyPatch

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *{{camelCase .Name}}) fromBody(ctx context.Context, res gjson.Result) {
{{- define "fromBodyTemplate"}}
	{{- range .Attributes}}
	{{- if .TfOnly}}
	{{- if .DefaultValue}}
	data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
	{{- end}}
	{{- continue}}
	{{- end}}
	{{- if and (not .Value) (not .WriteOnly) (not .Reference)}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value := res.Get({{if isListEntry .}}`{{listEntryPath .}}`{{else}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"{{end}}); value.Exists(){{if or (isListEntry .) .EmptyAsNull}} && value.Type != gjson.Null{{end}}{{if .EmptyAsNull}}{{if eq .Type "String"}} && value.String() != ""{{else if eq .Type "Bool"}} && value.Bool(){{else if eq .Type "Int64"}} && value.Int() != 0{{else}} && value.Float() != 0{{end}}{{end}} {
		{{- if .CaseInsensitive}}
		// Case-insensitive comparison, keep the configured value if it differs only in case
		if data.{{toGoName .TfName}}.IsNull() || !strings.EqualFold(data.{{toGoName .TfName}}.ValueString(), value.String()) {
			data.{{toGoName .TfName}} = types.{{.Type}}Value(value.String())
		}
		{{- else}}
		data.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
		{{- end}}
	} else {
		{{- if .DefaultValue}}
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
		{{- else}}
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
		{{- end}}
	}
	{{- else if isListSet .}}
	if value := res.Get({{if isListEntry .}}`{{listEntryPath .}}`{{else}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"{{end}}); value.Exists(){{if isListEntry .}} && value.Type != gjson.Null{{end}}{{if .EmptyAsNull}} && len(value.Array()) > 0{{end}} {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- else if isComputedNestedList .}}
	data.fromBody{{toGoName .TfName}}(ctx, res)
	{{- else if isNestedListSet .}}
	if value := res{{if isListEntry .}}.Get(`{{listEntryPath .}}`){{else if .ModelName}}.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"){{end}}; value.Exists(){{if isListEntry .}} && value.Type != gjson.Null{{end}}{{if .EmptyAsNull}} && len(value.Array()) > 0{{end}} {
		data.{{toGoName .TfName}} = make([]{{.GoTypeName}}, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := {{.GoTypeName}}{}
			{{- template "fromBodyTemplate" .}}
			(*parent).{{toGoName .TfName}} = append((*parent).{{toGoName .TfName}}, data)
			return true
		})
	}
	{{- else if isNestedMap .}}
	// Build lookup map for O(1) access
	{{- if $.IsBulk}}
	itemsByName := make(map[string]gjson.Result)
	res.{{if .ModelName}}Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").{{end}}ForEach(func(_, v gjson.Result) bool {
		if name := v.Get("{{.MapKeyModelName}}").String(); name != "" {
			// Item names are matched case-insensitively
			itemsByName[strings.ToLower(name)] = v
		}
		return true
	})
	{{- else}}
	itemsById := make(map[string]gjson.Result)
	res.{{if .ModelName}}Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").{{end}}ForEach(func(_, v gjson.Result) bool {
		if id := v.Get("id").String(); id != "" {
			itemsById[id] = v
		}
		return true
	})
	{{- end}}
	for k := range data.{{toGoName .TfName}} {
		parent := &data
		data := (*parent).{{toGoName .TfName}}[k]
		{{- if $.IsBulk}}
		res, found := itemsByName[strings.ToLower(k)]
		if !found {
		{{- else}}
		res, found := itemsById[data.Id.ValueString()]
		if !found || data.Id.ValueString() == "" {
		{{- end}}
			{{- if $.IsBulk -}}
			tflog.Debug(ctx, fmt.Sprintf("subresource not found, removing: name=%v", k))
			{{- else -}}
			tflog.Debug(ctx, fmt.Sprintf("subresource not found, removing: uuid=%s, key=%v", data.Id, k))
			{{- end}}
			delete((*parent).{{toGoName .TfName}}, k)
			continue
		}
		{{- template "fromBodyTemplate" .}}
		(*parent).{{toGoName .TfName}}[k] = data
	}
	{{- end}}
	{{- end}}
	{{- end}}
{{- end}}
{{- if .SettingsList}}
	settings := helpers.GetSettings(res)
	{{- range .Attributes}}
	{{- if not .WriteOnly}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value, ok := settings["{{.SettingName}}"]; ok {
		data.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
	}
	{{- else if isListSet .}}
	if value, ok := settings["{{.SettingName}}"]; ok {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- end}}
	{{- end}}
	{{- end}}
{{- else}}
{{- template "fromBodyTemplate" .}}
{{- end}}
{{- if .AdjustRead}}
	data.adjustRead(ctx, res, nil)
{{- end}}
}
{{- range .Attributes}}
{{- if and (isComputedNestedList .) (not .Value) (not .WriteOnly) (not .Reference) (not .TfOnly)}}

// fromBody{{toGoName .TfName}} replaces the computed only {{.TfName}} list with the values from a JSON.
func (data *{{camelCase $.Name}}) fromBody{{toGoName .TfName}}(ctx context.Context, res gjson.Result) {
	elemType := types.ObjectType{AttrTypes: {{.GoTypeName}}AttrTypes}
	value := res{{if .ModelName}}.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"){{end}}
	if !value.Exists() {
		data.{{toGoName .TfName}} = types.ListNull(elemType)
		return
	}
	items := make([]{{.GoTypeName}}, 0, int(value.Get("#").Int()))
	value.ForEach(func(k, res gjson.Result) bool {
		data := {{.GoTypeName}}{}
		{{- template "fromBodyTemplate" .}}
		items = append(items, data)
		return true
	})
	list, diags := types.ListValueFrom(ctx, elemType, items)
	if diags.HasError() {
		tflog.Error(ctx, fmt.Sprintf("failed to convert {{.TfName}}: %v", diags))
	}
	data.{{toGoName .TfName}} = list
}
{{- end}}
{{- end}}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial
{{- define "fromBodyPartialTemplate"}}
	{{- range .Attributes}}
	{{- if .TfOnly}}{{- continue}}{{- end}}
	{{- if and (not .Value) (not .WriteOnly) (not .Reference)}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value := res.Get({{if isListEntry .}}`{{listEntryPath .}}`{{else}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"{{end}}); value.Exists(){{if isListEntry .}} && value.Type != gjson.Null{{end}}{{if not .ResourceId}}{{if not .ComputedRefreshValue}} && !data.{{toGoName .TfName}}.IsNull(){{end}}{{end}} {
		{{- if .CaseInsensitive}}
		// Case-insensitive comparison, keep the configured value if it differs only in case
		if !strings.EqualFold(data.{{toGoName .TfName}}.ValueString(), value.String()) {
			data.{{toGoName .TfName}} = types.{{.Type}}Value(value.String())
		}
		{{- else}}
		data.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
		{{- end}}
	} else {{if .DefaultValue}}if data.{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
	}
	{{- else if isListSet .}}
	if value := res.Get({{if isListEntry .}}`{{listEntryPath .}}`{{else}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"{{end}}); value.Exists(){{if isListEntry .}} && value.Type != gjson.Null{{end}} && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- else if isComputedNestedList .}}
	data.fromBody{{toGoName .TfName}}(ctx, res)
	{{- else if and (isListEntry .) (isNestedListSet .)}}
	// The whole list is the value of a single list entry, it is read back as a whole
	if value := res.Get(`{{listEntryPath .}}`); value.Exists() && value.Type != gjson.Null && len(data.{{toGoName .TfName}}) > 0 {
		data.{{toGoName .TfName}} = make([]{{.GoTypeName}}, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := {{.GoTypeName}}{}
			{{- template "fromBodyTemplate" .}}
			(*parent).{{toGoName .TfName}} = append((*parent).{{toGoName .TfName}}, data)
			return true
		})
	} else {
		data.{{toGoName .TfName}} = nil
	}
	{{- else if isNestedListMapSet .}}
	{{- $list := (toGoName .TfName)}}
	{{- if isNestedMap .}}
	// Build lookup map for O(1) access by id
	itemsById := make(map[string]gjson.Result)
	res.{{if .ModelName}}Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").{{end}}ForEach(func(_, v gjson.Result) bool {
		if id := v.Get("id").String(); id != "" {
			itemsById[id] = v
		}
		return true
	})
	for i := range data.{{toGoName .TfName}} {
		parent := &data
		data := (*parent).{{toGoName .TfName}}[i]
		if data.Id.ValueString() == "" {
			continue
		}
		res, _ := itemsById[data.Id.ValueString()]
	{{- else if .OrderedList }}
	{{- $arrayVar := printf "%sArray" (lowerFirst (toGoName .TfName))}}
	{{$arrayVar}} := res.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").Array()
	{
		l := len({{$arrayVar}})
		tflog.Debug(ctx, fmt.Sprintf("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}} array resizing from %d to %d", len(data.{{toGoName .TfName}}), l))
		for i := len(data.{{toGoName .TfName}}); i < l; i++ {
			data.{{toGoName .TfName}} = append(data.{{toGoName .TfName}}, {{.GoTypeName}}{})
		}
		if len(data.{{toGoName .TfName}}) > l {
			data.{{toGoName .TfName}} = data.{{toGoName .TfName}}[:l]
		}
	}
	for i := range data.{{toGoName .TfName}} {
		parent := &data
		data := (*parent).{{toGoName .TfName}}[i]
		res := {{$arrayVar}}[i]
	{{- else }}
	{{- $arrayVar := printf "%sArray" (lowerFirst (toGoName .TfName))}}
	{{if .ModelName}}{{$arrayVar}} := res.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"){{end}}
	for i := 0; i < len(data.{{toGoName .TfName}}); i++ {
		keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id (and $noId (not .Value))}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String") (and .Id (isListSet .))}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}{{if .CaseInsensitive}}|@case:lower{{end}}", {{end}}{{end}}{{end}} }
		keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id (and $noId (not .Value))}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}{{if .CaseInsensitive}}strings.ToLower(data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}()){{else}}data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}(){{end}}, {{else if and .Id (isListSet .)}}helpers.ListSetKeyValue(data.{{$list}}[i].{{toGoName .TfName}}), {{end}}{{end}}{{end}} }

		parent := &data
		data := (*parent).{{toGoName .TfName}}[i]
		var res gjson.Result

		{{if .ModelName}}{{$arrayVar}}{{else}}res{{end}}.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing {{toGoName .TfName}}[%d] = %+v",
				i,
				(*parent).{{toGoName .TfName}}[i],
			))
			(*parent).{{toGoName .TfName}} = slices.Delete((*parent).{{toGoName .TfName}}, i, i+1)
			i--

			continue
		}
	{{- end}}

		{{- template "fromBodyPartialTemplate" .}}
		(*parent).{{toGoName .TfName}}[i] = data
	}
	{{- end}}
	{{- end}}
	{{- end}}
{{- end}}

{{if not .NoResource}}
// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *{{camelCase .Name}}) fromBodyPartial(ctx context.Context, res gjson.Result) {
{{- if .AdjustRead}}
	prior := *data
{{- end}}
{{- if .SettingsList}}
	settings := helpers.GetSettings(res)
	{{- range .Attributes}}
	{{- if not .WriteOnly}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value, ok := settings["{{.SettingName}}"]; ok && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
	}
	{{- else if isListSet .}}
	if value, ok := settings["{{.SettingName}}"]; ok && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- end}}
	{{- end}}
	{{- end}}
{{- else}}
{{- template "fromBodyPartialTemplate" .}}
{{- end}}
{{- if .AdjustRead}}
	data.adjustRead(ctx, res, &prior)
{{- end}}
}
{{end}}
// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns
{{if not .NoResource}}
// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *{{camelCase .Name}}) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	{{- range .Attributes}}
	{{- if .TfOnly}}{{- continue}}{{- end}}
	{{- if or (and .ResourceId (not .Reference)) .Computed}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	{{- if not .ComputedRefreshValue }}
	if data.{{toGoName .TfName}}.IsUnknown() {
	{{- end}}
		if value := res.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"); value.Exists() {
			data.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
		} else {
			data.{{toGoName .TfName}} = types.{{.Type}}Null()
		}
	{{- if not .ComputedRefreshValue }}
	}
	{{- end}}
	{{- else if isComputedNestedList .}}
	if data.{{toGoName .TfName}}.IsUnknown() {
		data.fromBody{{toGoName .TfName}}(ctx, res)
	}
	{{- end}}
	{{- else if isNestedListMapSet .}}
	{{- if or (hasResourceId .Attributes) (and (isNestedListSet .) (or .OrderedList (hasId .Attributes)) (hasComputed .Attributes))}}
	{{- $list := (toGoName .TfName)}}
	{{- if .OrderedList }}
	{{- $arrayVar := printf "%sArray" (lowerFirst (toGoName .TfName))}}
	{{$arrayVar}} := res.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").Array()
	for i := range data.{{toGoName .TfName}} {
		var r gjson.Result
		if i < len({{$arrayVar}}) {
			r = {{$arrayVar}}[i]
		}
	{{- else if isNestedListSet .}}
	{{- $arrayVar := printf "%sArray" (lowerFirst (toGoName .TfName))}}
	{{if .ModelName}}{{$arrayVar}} := res.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"){{end}}
	for i := range data.{{toGoName .TfName}} {
		keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id (and $noId (not .Value))}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String") (and .Id (isListSet .))}}"{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}{{if .CaseInsensitive}}|@case:lower{{end}}", {{end}}{{end}}{{end}} }
		keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id (and $noId (not .Value))}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}{{if .CaseInsensitive}}strings.ToLower(data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}()){{else}}data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}(){{end}}, {{else if and .Id (isListSet .)}}helpers.ListSetKeyValue(data.{{$list}}[i].{{toGoName .TfName}}), {{end}}{{end}}{{end}} }

		var r gjson.Result
		{{if .ModelName}}{{$arrayVar}}{{else}}res{{end}}.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					r = v
					return false
				}
				return true
			},
		)
	{{- else if isNestedMap .}}
	// Build lookup maps for O(1) access
	itemsByName := make(map[string]gjson.Result)
	itemsById := make(map[string]gjson.Result)
	res.{{if .ModelName}}Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}").{{end}}ForEach(func(_, v gjson.Result) bool {
		if name := v.Get("{{.MapKeyModelName}}").String(); name != "" {
			itemsByName[name] = v
		}
		if id := v.Get("id").String(); id != "" {
			itemsById[id] = v
		}
		return true
	})
	for i, val := range data.{{toGoName .TfName}} {
		var r gjson.Result
		if val.Id.IsUnknown() {
			r = itemsByName[i]
		} else if val.Id.ValueString() != "" {
			r = itemsById[val.Id.ValueString()]
		}
	{{- end}}

		{{- range .Attributes}}
		{{- if or (and .ResourceId (not .Reference)) .Computed}}
		{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
		if v := data.{{$list}}[i]; v.{{toGoName .TfName}}.IsUnknown() {
			if value := r.Get("{{range .DataPath}}{{.}}.{{end}}{{.ModelName}}"); value.Exists() {
				v.{{toGoName .TfName}} = types.{{.Type}}Value(value.{{if eq .Type "Int64"}}Int{{else if eq .Type "Float64"}}Float{{else}}{{.Type}}{{end}}())
			} else {
				v.{{toGoName .TfName}} = types.{{.Type}}Null()
			}
			data.{{$list}}[i] = v
		}
		{{- else}}
		{{- errorf "resource_id is not yet implemented for type %v" .Type}}
		{{- end}}
		{{- end}}
		{{- end}}
	}
	{{- end}}
	{{- end}}
	{{- end}}
}
{{end}}
// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

{{if .PutDelete}}
// toBodyPutDelete is used to create the body for PUT requests to clear the resource state
func (data {{camelCase .Name}}) toBodyPutDelete(ctx context.Context) string {
	{{- if .SettingsList}}
	body := "[]"
	{{- range .Attributes}}
	{{- if .DefaultValue}}
	body, _ = sjson.Set(body, "-1", map[string]any{"settingName": "{{.SettingName}}", "settingValue": {{if isListSet .}}[]any{}{{else if eq .Type "String"}}{{printf "%q" .DefaultValue}}{{else}}{{.DefaultValue}}{{end}}})
	{{- end}}
	{{- end}}
	{{- else}}
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if data.Type.ValueString() != "" {
		body, _ = sjson.Set(body, "type", data.Type.ValueString())
	}
	{{- end}}
	return body
}
{{- end}}

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

{{if .AdjustBody}}
func (data {{camelCase .Name}}) adjustBody(ctx context.Context, req string) string {
	return req
}
{{- end}}

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

{{if .AdjustRead}}
// adjustRead adjusts the values read from `res`, `prior` holds the values before a partial read (nil for a full read).
func (data *{{camelCase .Name}}) adjustRead(ctx context.Context, res gjson.Result, prior *{{camelCase .Name}}) {
}
{{- end}}

// End of section. //template:end adjustRead


{{- range .Attributes}}
	{{- if isNestedMap .}}
		{{- $found := false }}
		{{- range .Attributes }}
			{{- if and (eq .ModelName "id") (eq .TfName "id") .ResourceId}}
				{{- $found = true }}
			{{- end}}
		{{- end}}
		{{- if and (not $found) (not $.NoResource) }}
			{{- errorf "type Map with attributes has a limitation for now: it must always contain attribute with `model_name: id` and `tf_name: id` and `resource_id: true`, because it must always be used to track subresources. This limitation is applicable for Resources only."}}
		{{- end}}
	{{- end}}
	{{- range .Attributes}}
		{{- if isNestedMap .}}
			{{- errorf "Map not yet implemented at this depth"}}
		{{- end}}
		{{- if hasResourceId .Attributes}}
			{{- errorf "resource_id not yet implemented at this depth"}}
		{{- end}}

		{{- range .Attributes}}
			{{- if isNestedMap .}}
				{{- errorf "Map not yet implemented at this depth"}}
			{{- end}}
			{{- if .OrderedList }}
				{{- errorf "ordered_list not yet implemented at this depth"}}
			{{- end}}
			{{- if hasResourceId .Attributes}}
				{{- errorf "resource_id not yet implemented at this depth"}}
			{{- end}}

			{{- range .Attributes}}
				{{- if isNestedMap .}}
					{{- errorf "Map not yet implemented at this depth"}}
				{{- end}}
				{{- if .OrderedList }}
					{{- errorf "ordered_list not yet implemented at this depth"}}
				{{- end}}
				{{- if hasResourceId .Attributes}}
					{{- errorf "resource_id not yet implemented at this depth"}}
				{{- end}}
				{{- range .Attributes}}
					{{- errorf "attributes not yet implemented at this depth"}}
				{{- end}}
			{{- end}}
		{{- end}}
	{{- end}}
{{- end}}
