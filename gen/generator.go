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

//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"gopkg.in/yaml.v3"
)

const (
	definitionsPath   = "./gen/definitions/"
	providerTemplate  = "./gen/templates/provider.go"
	providerLocation  = "./internal/provider/provider.go"
	changelogTemplate = "./gen/templates/changelog.md.tmpl"
	changelogLocation = "./templates/guides/changelog.md.tmpl"
	changelogOriginal = "./CHANGELOG.md"
)

type t struct {
	path   string
	prefix string
	suffix string
}

var templates = []t{
	{
		path:   "./gen/templates/model.go",
		prefix: "./internal/provider/model_secureaccess_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/data_source.go",
		prefix: "./internal/provider/data_source_secureaccess_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/data_source_test.go",
		prefix: "./internal/provider/data_source_secureaccess_",
		suffix: "_test.go",
	},
	{
		path:   "./gen/templates/resource.go",
		prefix: "./internal/provider/resource_secureaccess_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/resource_test.go",
		prefix: "./internal/provider/resource_secureaccess_",
		suffix: "_test.go",
	},
	{
		path:   "./gen/templates/data-source.tf",
		prefix: "./examples/data-sources/secureaccess_",
		suffix: "/data-source.tf",
	},
	{
		path:   "./gen/templates/resource.tf",
		prefix: "./examples/resources/secureaccess_",
		suffix: "/resource.tf",
	},
	{
		path:   "./gen/templates/import.sh",
		prefix: "./examples/resources/secureaccess_",
		suffix: "/import.sh",
	},
}

type YamlConfig struct {
	Name                    string                `yaml:"name"`
	NoDataSource            bool                  `yaml:"no_data_source"`
	NoResource              bool                  `yaml:"no_resource"`
	NoImport                bool                  `yaml:"no_import"`
	TfName                  string                `yaml:"tf_name"`
	RestEndpoint            string                `yaml:"rest_endpoint"`
	PutCreate               bool                  `yaml:"put_create"`
	PutDelete               bool                  `yaml:"put_delete"`
	NoUpdate                bool                  `yaml:"no_update"`
	PatchUpdateMerge        bool                  `yaml:"patch_update_merge"`
	PatchUpdateJson         bool                  `yaml:"patch_update_json"`
	NoDelete                bool                  `yaml:"no_delete"`
	DsDescription           string                `yaml:"ds_description"`
	ResDescription          string                `yaml:"res_description"`
	DocCategory             string                `yaml:"doc_category"`
	ExcludeTest             bool                  `yaml:"exclude_test"`
	SkipTest                bool                  `yaml:"skip_test"`
	SkipMinimumTest         bool                  `yaml:"skip_minimum_test"`
	Attributes              []YamlConfigAttribute `yaml:"attributes"`
	TestTags                []string              `yaml:"test_tags"`
	TestPrerequisites       string                `yaml:"test_prerequisites"`
	ImportNameQuery         bool                  `yaml:"import_name_query"`
	AdjustBody              bool                  `yaml:"adjust_body"`
	AdjustRead              bool                  `yaml:"adjust_read"`
	DeprecationMessage      string                `yaml:"deprecation_message"`
	NoId                    bool                  `yaml:"no_id"`
	NoGetById               bool                  `yaml:"no_get_by_id"`
	Retry400OnCreate        bool                  `yaml:"retry_400_on_create"`
	ResourceIdModelName     string                `yaml:"resource_id_model_name"`
	SettingsList            bool                  `yaml:"settings_list"`
	IsBulk                  bool                  `yaml:"is_bulk"`
	Paginator               *YamlConfigPaginator  `yaml:"paginator"`
	DataSourceQueryReadById bool                  `yaml:"data_source_query_read_by_id"`
}

// YamlConfigPaginator selects the go-secureaccess Paginator reading all objects
// from `rest_endpoint`.
type YamlConfigPaginator struct {
	Type      string `yaml:"type"`
	ItemsPath string `yaml:"items_path"`
	TotalPath string `yaml:"total_path"`
	Limit     int64  `yaml:"limit"`
}

type YamlConfigAttribute struct {
	ModelName                   string                `yaml:"model_name"`
	SettingName                 string                `yaml:"setting_name"`
	ConditionName               string                `yaml:"condition_name"`
	ConditionOperator           string                `yaml:"condition_operator"`
	TfName                      string                `yaml:"tf_name"`
	Type                        string                `yaml:"type"`
	ElementType                 string                `yaml:"element_type"`
	DataPath                    []string              `yaml:"data_path"`
	Id                          bool                  `yaml:"id"`
	ResourceId                  bool                  `yaml:"resource_id"`
	Reference                   bool                  `yaml:"reference"`
	RequiresReplace             bool                  `yaml:"requires_replace"`
	Mandatory                   bool                  `yaml:"mandatory"`
	WriteOnly                   bool                  `yaml:"write_only"`
	WriteChangesOnly            bool                  `yaml:"write_changes_only"`
	EmptyAsNull                 bool                  `yaml:"empty_as_null"`
	PatchMergeNoClear           bool                  `yaml:"patch_merge_no_clear"`
	ExcludeTest                 bool                  `yaml:"exclude_test"`
	ExcludeExample              bool                  `yaml:"exclude_example"`
	Description                 string                `yaml:"description"`
	DsDescription               string                `yaml:"ds_description"`
	Example                     string                `yaml:"example"`
	EnumValues                  []string              `yaml:"enum_values"`
	MinList                     int64                 `yaml:"min_list"`
	MaxList                     int64                 `yaml:"max_list"`
	MinInt                      int64                 `yaml:"min_int"`
	MaxInt                      int64                 `yaml:"max_int"`
	MinFloat                    float64               `yaml:"min_float"`
	MaxFloat                    float64               `yaml:"max_float"`
	MapKeyExample               string                `yaml:"map_key_example"`
	MapKeyModelName             string                `yaml:"map_key_model_name"`
	OrderedList                 bool                  `yaml:"ordered_list"`
	StringPatterns              []string              `yaml:"string_patterns"`
	StringMinLength             int64                 `yaml:"string_min_length"`
	StringMaxLength             int64                 `yaml:"string_max_length"`
	Computed                    bool                  `yaml:"computed"`
	Optional                    bool                  `yaml:"optional"`
	ComputedRefreshValue        bool                  `yaml:"computed_refresh_value"`
	CaseInsensitive             bool                  `yaml:"case_insensitive"`
	ComputedBodyParam           bool                  `yaml:"computed_body_param"`
	ComputedDependsOn           []string              `yaml:"computed_depends_on"`
	DefaultValue                string                `yaml:"default_value"`
	Value                       string                `yaml:"value"`
	TestValue                   string                `yaml:"test_value"`
	MinimumTestValue            string                `yaml:"minimum_test_value"`
	TestTags                    []string              `yaml:"test_tags"`
	PutCreateDataQuery          bool                  `yaml:"put_create_data_query"`
	DataSourceQuery             bool                  `yaml:"data_source_query"`
	DataSourceOptionalParameter bool                  `yaml:"data_source_optional_parameter"`
	Sensitive                   bool                  `yaml:"sensitive"`
	Attributes                  []YamlConfigAttribute `yaml:"attributes"`
	TfOnly                      bool                  `yaml:"tf_only"`
	GoTypeName                  string
}

// Templating helper function to convert TF name to GO name
func ToGoName(s string) string {
	var g []string

	for value := range strings.SplitSeq(s, "_") {
		g = append(g, strings.Title(value))
	}
	s = strings.Join(g, "")
	return s
}

// Templating helper function to convert string to camel case
func CamelCase(s string) string {
	var g []string

	s = strings.ReplaceAll(s, "-", " ")

	for value := range strings.FieldsSeq(s) {
		g = append(g, strings.Title(value))
	}
	return strings.Join(g, "")
}

// Templating helper function to convert string to snake case
func SnakeCase(s string) string {
	var g []string

	s = strings.ReplaceAll(s, "-", " ")

	for value := range strings.FieldsSeq(s) {
		g = append(g, strings.ToLower(value))
	}
	return strings.Join(g, "_")
}

// Templating helper function to lowercase the first character of a string
func LowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Templating helper function to fail a template mid-way
func Errorf(s string, args ...any) (struct{}, error) {
	return struct{}{}, fmt.Errorf(s, args...)
}

// Templating helper function to build a SJSON path
func BuildPath(s []string) string {
	return strings.Join(s, ".")
}

// Templating helper function to check if any of the attributes is a data source query
func HasDataSourceQuery(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.DataSourceQuery {
			return true
		}
	}
	return false
}

// Templating helper function to return Data Source Query Attribute
func GetDataSourceQueryAttributes(config YamlConfig) []YamlConfigAttribute {
	var result []YamlConfigAttribute
	for _, attr := range config.Attributes {
		if attr.DataSourceQuery {
			result = append(result, attr)
		}
	}
	return result
}

// Templating helper function to check if any of the attributes is a put create data query
func HasPutCreateDataQuery(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.PutCreateDataQuery {
			return true
		}
	}
	return false
}

// Templating helper function to return Put Create Data Query Attribute
func GetPutCreateDataQueryAttribute(config YamlConfig) YamlConfigAttribute {
	for _, attr := range config.Attributes {
		if attr.PutCreateDataQuery {
			return attr
		}
	}
	return YamlConfigAttribute{}
}

// Templating helper function to return Attribute by TfName
func GetAttributeByTfName(attributes []YamlConfigAttribute, tfName string) YamlConfigAttribute {
	for _, attr := range attributes {
		if attr.TfName == tfName {
			return attr
		}
	}
	return YamlConfigAttribute{}
}

// Templating helper function to return true if any attribute is set as compute_refresh_value
func HasComputedRefreshValue(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.ComputedRefreshValue {
			return true
		}
		if len(attr.Attributes) > 0 {
			if HasComputedRefreshValue(attr.Attributes) {
				return true
			}
		}
	}
	return false
}

// Templating helper function to return true if id included in attributes
func HasId(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Id {
			return true
		}
	}
	return false
}

func HasComputed(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Computed && !attr.TfOnly {
			return true
		}
	}
	return false
}

// Templating helper function to return true if reference included in attributes
func HasReference(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Reference {
			return true
		}
	}
	return false
}

// Templating helper function to return true if reference included in attributes
func HasResourceId(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.ResourceId {
			return true
		}
		if len(attr.Attributes) > 0 {
			if HasResourceId(attr.Attributes) {
				return true
			}
		}
	}
	return false
}

// Templating helper function to return true if any of the attributes has `requires_replace: true`
func HasRequiresReplace(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.RequiresReplace {
			return true
		}
		if len(attr.Attributes) > 0 {
			if HasRequiresReplace(attr.Attributes) {
				return true
			}
		}
	}
	return false
}

// Templating helper function to return true if type is a list or set without nested elements
func IsListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType != "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list without nested elements
func IsList(attribute YamlConfigAttribute) bool {
	if attribute.Type == "List" && attribute.ElementType != "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a set without nested elements
func IsSet(attribute YamlConfigAttribute) bool {
	if attribute.Type == "Set" && (attribute.ElementType != "" || len(attribute.Attributes) > 0) {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set of strings without nested elements
func IsStringListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "String" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set of integers without nested elements
func IsInt64ListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "Int64" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or a map or a set, anyway with nested elements
func IsNestedListMapSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Map" || attribute.Type == "Set") && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set with nested elements
func IsNestedListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list with nested elements
func IsNestedList(attribute YamlConfigAttribute) bool {
	if attribute.Type == "List" && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a nested list fully managed by the API (computed only)
func IsComputedNestedList(attribute YamlConfigAttribute) bool {
	return IsNestedList(attribute) && attribute.Computed && !attribute.Optional && !attribute.Mandatory
}

// Templating helper function to return true if any attribute is set with computed_depends_on
func HasComputedDependsOn(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if len(attr.ComputedDependsOn) > 0 {
			return true
		}
	}
	return false
}

// Templating helper function to return true if type is a map with nested elements
func IsNestedMap(attribute YamlConfigAttribute) bool {
	if attribute.Type == "Map" && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a set with nested elements
func IsNestedSet(attribute YamlConfigAttribute) bool {
	if attribute.Type == "Set" && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return number of import parts
func ImportParts(attributes []YamlConfigAttribute) int {
	parts := 1
	for _, attr := range attributes {
		if attr.Reference {
			parts += 1
		} else if attr.Id {
			parts += 1
		}
	}
	return parts
}

// Templating helper function to subtract one number from another
func Subtract(a, b int) int {
	return a - b
}

// Templating helper function to return true if the attribute is an entry of a name/value list,
// i.e. it has either `setting_name` or `condition_name`
func IsListEntry(attr YamlConfigAttribute) bool {
	return attr.SettingName != "" || attr.ConditionName != ""
}

// Templating helper function to return the gjson path of the value of an attribute with `setting_name` or `condition_name`,
// located in the `{settingName, settingValue}` or `{attributeName, attributeOperator, attributeValue}` list
// referenced by `data_path` and `model_name`
func ListEntryPath(attr YamlConfigAttribute) string {
	path := ""
	for _, p := range attr.DataPath {
		path += p + "."
	}
	if attr.ConditionName != "" {
		return fmt.Sprintf(`%s%s.#(attributeName==%q).attributeValue`, path, attr.ModelName, attr.ConditionName)
	}
	return fmt.Sprintf(`%s%s.#(settingName==%q).settingValue`, path, attr.ModelName, attr.SettingName)
}

// Templating helper function to return the Go map literal of a name/value list entry of an attribute
// with `setting_name` or `condition_name`, holding the Go expression `value`
func ListEntryMap(attr YamlConfigAttribute, value string) string {
	if attr.ConditionName != "" {
		return fmt.Sprintf(`map[string]any{"attributeName": %q, "attributeOperator": %q, "attributeValue": %s}`, attr.ConditionName, attr.ConditionOperator, value)
	}
	return fmt.Sprintf(`map[string]any{"settingName": %q, "settingValue": %s}`, attr.SettingName, value)
}

// Templating helper function to return a Go raw string literal of the JSON name/value list entry of an attribute
// with `setting_name` or `condition_name`, without its value
func ListEntryJson(attr YamlConfigAttribute) string {
	if attr.ConditionName != "" {
		return fmt.Sprintf("`{\"attributeName\":%q,\"attributeOperator\":%q}`", attr.ConditionName, attr.ConditionOperator)
	}
	return fmt.Sprintf("`{\"settingName\":%q}`", attr.SettingName)
}

// Templating helper function to return the key of the value of a name/value list entry
func ListEntryValueKey(attr YamlConfigAttribute) string {
	if attr.ConditionName != "" {
		return "attributeValue"
	}
	return "settingValue"
}

// PatchMergePath is a top level body path compared by `toBodyPatchMerge`
type PatchMergePath struct {
	Path  string
	Empty string
	// Clear lists the paths inside the object at `Path` which are set to `Empty` when the plan has no value
	Clear []PatchMergePath
}

// patchMergeEmpty returns the raw JSON value which clears the attribute with a merge PATCH
func patchMergeEmpty(attr YamlConfigAttribute) string {
	if IsListEntry(attr) {
		return "[]"
	}
	switch attr.Type {
	case "String":
		return `""`
	case "Bool":
		return "false"
	case "Int64", "Float64":
		return "0"
	}
	return "[]"
}

// Templating helper function to return the unique body paths of the attributes written by `toBody`.
// List entry attributes (`setting_name`, `condition_name`) share the path of their list, which is compared as a whole.
// Attributes with `computed_body_param` are never cleared, as an unknown plan value is not written to the body.
// Attributes with `patch_merge_no_clear` are never cleared, as the API rejects an empty value.
// A path with an array index (e.g. `platforms.0.name`) is cut before the index, as the API replaces arrays as a whole.
// The array is cleared with `[]`, unless one of its attributes is never cleared.
// Attributes with `data_path` share the path of their top-level object, which is compared and sent as a whole,
// as some endpoints replace nested objects instead of merging them. Their own paths are listed in `Clear`,
// so a removed attribute is also cleared on endpoints which merge nested objects key by key.
func PatchMergePaths(attributes []YamlConfigAttribute) []PatchMergePath {
	var paths []PatchMergePath
	add := func(paths []PatchMergePath, path, empty string) ([]PatchMergePath, int) {
		if i := slices.IndexFunc(paths, func(p PatchMergePath) bool { return p.Path == path }); i >= 0 {
			if empty == "" {
				paths[i].Empty = ""
			}
			return paths, i
		}
		return append(paths, PatchMergePath{Path: path, Empty: empty}), len(paths)
	}
	for _, attr := range attributes {
		if (attr.Computed && !attr.ComputedBodyParam) || attr.TfOnly || attr.Value != "" || attr.ResourceId || attr.Reference {
			continue
		}
		segments := strings.Split(strings.Join(append(slices.Clone(attr.DataPath), attr.ModelName), "."), ".")
		empty := ""
		if !attr.ComputedBodyParam && !attr.PatchMergeNoClear {
			empty = patchMergeEmpty(attr)
		}
		if i := slices.IndexFunc(segments, func(s string) bool { _, err := strconv.Atoi(s); return err == nil }); i > 0 {
			segments = segments[:i]
			if empty != "" {
				empty = "[]"
			}
		}
		if len(segments) == 1 {
			paths, _ = add(paths, segments[0], empty)
			continue
		}
		var i int
		paths, i = add(paths, segments[0], "")
		paths[i].Clear, _ = add(paths[i].Clear, strings.Join(segments, "."), empty)
	}
	return paths
}

// Map of templating functions
var functions = template.FuncMap{
	"toGoName":                       ToGoName,
	"camelCase":                      CamelCase,
	"snakeCase":                      SnakeCase,
	"lowerFirst":                     LowerFirst,
	"sprintf":                        fmt.Sprintf,
	"errorf":                         Errorf,
	"toLower":                        strings.ToLower,
	"path":                           BuildPath,
	"hasDataSourceQuery":             HasDataSourceQuery,
	"getDataSourceQueryAttributes":   GetDataSourceQueryAttributes,
	"hasPutCreateDataQuery":          HasPutCreateDataQuery,
	"getPutCreateDataQueryAttribute": GetPutCreateDataQueryAttribute,
	"getAttributeByTfName":           GetAttributeByTfName,
	"hasId":                          HasId,
	"hasComputed":                    HasComputed,
	"hasComputedRefreshValue":        HasComputedRefreshValue,
	"hasReference":                   HasReference,
	"hasResourceId":                  HasResourceId,
	"hasRequiresReplace":             HasRequiresReplace,
	"isListSet":                      IsListSet,
	"isList":                         IsList,
	"isSet":                          IsSet,
	"isStringListSet":                IsStringListSet,
	"isInt64ListSet":                 IsInt64ListSet,
	"isNestedListMapSet":             IsNestedListMapSet,
	"isNestedListSet":                IsNestedListSet,
	"isNestedList":                   IsNestedList,
	"isComputedNestedList":           IsComputedNestedList,
	"hasComputedDependsOn":           HasComputedDependsOn,
	"isNestedMap":                    IsNestedMap,
	"isNestedSet":                    IsNestedSet,
	"importParts":                    ImportParts,
	"subtract":                       Subtract,
	"isListEntry":                    IsListEntry,
	"listEntryPath":                  ListEntryPath,
	"listEntryMap":                   ListEntryMap,
	"listEntryJson":                  ListEntryJson,
	"listEntryValueKey":              ListEntryValueKey,
	"patchMergePaths":                PatchMergePaths,
}

func (attr *YamlConfigAttribute) init(parentGoTypeName string) error {
	// Augument
	if attr.TfName == "" {
		var words []string
		l := 0
		for s := attr.ModelName; s != ""; s = s[l:] {
			l = strings.IndexFunc(s[1:], unicode.IsUpper) + 1
			if l <= 0 {
				l = len(s)
			}
			words = append(words, strings.ToLower(s[:l]))
		}
		attr.TfName = strings.Join(words, "_")
	}

	attr.GoTypeName = parentGoTypeName + ToGoName(attr.TfName)
	if attr.DefaultValue != "" && (attr.Type == "List" || attr.Type == "Set") && (attr.DefaultValue != "[]" || attr.ElementType == "") {
		return fmt.Errorf("%q: only `[]` is supported as `default_value` of a List or Set of primitives", attr.TfName)
	}

	// Validate
	if len(attr.Attributes) > 0 && attr.Type != "List" && attr.Type != "Map" && attr.Type != "Set" {
		return fmt.Errorf("%q has type %q which cannot have `attributes`: instead use type List, Map, Set",
			attr.TfName, attr.Type)
	}

	if len(attr.Attributes) > 0 && attr.ElementType != "" {
		return fmt.Errorf("%q: either `attributes` or `element_type` can be specified, but not both", attr.TfName)
	}

	if attr.Type == "Map" && attr.ElementType != "" {
		return fmt.Errorf("%q: the `element_type` is not yet implemented for type Map", attr.TfName)
	}

	if attr.OrderedList {
		if attr.Type != "List" {
			return fmt.Errorf("%q has type %q which cannot use `ordered_list`: instead use type List",
				attr.TfName, attr.Type)
		}
		if HasId(attr.Attributes) {
			return fmt.Errorf("%q: the `ordered_list: true` conflicts with sub-attributes having `id: true`, as it treats list index ([i]) as the only unique id",
				attr.TfName)
		}
	}

	if attr.Type == "Map" && HasId(attr.Attributes) {
		return fmt.Errorf("Map %q cannot contain sub-attributes with `id: true`, as it treats map key ([k]) as the only unique id",
			attr.TfName)
	}

	if attr.Type == "Map" && attr.MapKeyModelName == "" {
		attr.MapKeyModelName = "name"
	}

	if attr.CaseInsensitive && attr.Type != "String" {
		return fmt.Errorf("%q: `case_insensitive: true` can only be used with `type: String`", attr.TfName)
	}

	if attr.ComputedRefreshValue && !attr.Computed {
		return fmt.Errorf("%q: `computed_refresh_value: true` can only be used with `computed: true`", attr.TfName)
	}

	if attr.ComputedBodyParam && !attr.Computed {
		return fmt.Errorf("%q: `computed_body_param: true` can only be used with `computed: true`", attr.TfName)
	}

	if attr.Optional && !attr.Computed {
		return fmt.Errorf("%q: `optional: true` can only be used with `computed: true`, as attributes are optional by default", attr.TfName)
	}

	if attr.Optional && attr.Mandatory {
		return fmt.Errorf("%q: `optional: true` cannot be combined with `mandatory: true`", attr.TfName)
	}

	if len(attr.ComputedDependsOn) > 0 && !IsComputedNestedList(*attr) {
		return fmt.Errorf("%q: `computed_depends_on` can only be used with a computed only nested List", attr.TfName)
	}

	if IsComputedNestedList(*attr) {
		for _, child := range attr.Attributes {
			if child.Type != "String" && child.Type != "Int64" && child.Type != "Float64" && child.Type != "Bool" {
				return fmt.Errorf("%q: computed only nested List supports only String, Int64, Float64 and Bool sub-attributes, got %q (%s)",
					attr.TfName, child.TfName, child.Type)
			}
		}
	}

	// Recurse
	for i := range attr.Attributes {
		if IsComputedNestedList(attr.Attributes[i]) {
			return fmt.Errorf("%q: computed only nested List is only supported as a top level attribute", attr.Attributes[i].TfName)
		}
		if err := attr.Attributes[i].init(attr.GoTypeName); err != nil {
			return err
		}
	}

	return nil
}

// validateSettingAttribute checks that an attribute with `setting_name` only uses features supported by the settings templates
func validateSettingAttribute(attr YamlConfigAttribute) error {
	if attr.SettingName == "" || attr.TfName == "" {
		return fmt.Errorf("%q: `setting_name` and `tf_name` are required on setting attributes", attr.TfName)
	}
	if len(attr.Attributes) > 0 || attr.Type == "Map" {
		return fmt.Errorf("%q: only String, Int64, Float64, Bool and List or Set of primitives are supported with `setting_name`", attr.TfName)
	}
	if attr.Id || attr.Reference || attr.ResourceId || (attr.Computed && !attr.Optional) || attr.Value != "" || attr.TfOnly {
		return fmt.Errorf("%q: `id`, `reference`, `resource_id`, `computed` (without `optional`), `value` and `tf_only` are not supported with `setting_name`", attr.TfName)
	}
	return nil
}

// validateConditionAttribute checks that an attribute with `condition_name` only uses features supported by the templates
func validateConditionAttribute(attr YamlConfigAttribute) error {
	if attr.TfName == "" || attr.ConditionOperator == "" {
		return fmt.Errorf("%q: `tf_name` and `condition_operator` are required with `condition_name`", attr.TfName)
	}
	if attr.SettingName != "" {
		return fmt.Errorf("%q: `setting_name` and `condition_name` are mutually exclusive", attr.TfName)
	}
	if attr.Type == "Map" || attr.OrderedList {
		return fmt.Errorf("%q: only String, Int64, Float64, Bool and List or Set are supported with `condition_name`", attr.TfName)
	}
	// Nested items are read back as a whole, they can only hold primitives and List or Set of primitives
	for _, child := range attr.Attributes {
		if len(child.Attributes) > 0 || child.Type == "Map" || child.Id || child.Reference || child.Computed || child.TfOnly {
			return fmt.Errorf("%q: only String, Int64, Float64, Bool and List or Set of primitives without `id`, `reference`, `computed` and `tf_only` are supported in items of `condition_name` attributes", attr.TfName+"."+child.TfName)
		}
	}
	if attr.Id || attr.Reference || attr.ResourceId || attr.Computed || attr.Value != "" || attr.TfOnly {
		return fmt.Errorf("%q: `id`, `reference`, `resource_id`, `computed`, `value` and `tf_only` are not supported with `condition_name`", attr.TfName)
	}
	return nil
}

// validatePatchUpdate checks that the `patch_update_*` flags are only used with supported features
func validatePatchUpdate(config YamlConfig) error {
	if config.PatchUpdateJson {
		return fmt.Errorf("`patch_update_json: true` is not yet supported by templates")
	}
	if !config.PatchUpdateMerge {
		return nil
	}
	if config.NoUpdate || config.SettingsList {
		return fmt.Errorf("`patch_update_merge: true` cannot be combined with `no_update: true` or `settings_list: true`")
	}
	if HasComputedRefreshValue(config.Attributes) || HasComputedDependsOn(config.Attributes) {
		return fmt.Errorf("`patch_update_merge: true` cannot be combined with `computed_refresh_value` or `computed_depends_on` attributes")
	}
	return nil
}

// validateSettingsList checks that a `settings_list` definition only uses features supported by the settings templates
func validateSettingsList(config YamlConfig) error {
	if config.NoId {
		return fmt.Errorf("`settings_list: true` cannot be combined with `no_id: true`")
	}
	for _, attr := range config.Attributes {
		if attr.SettingName == "" {
			return fmt.Errorf("%q: `settings_list: true` requires `setting_name` on every attribute", attr.TfName)
		}
		if attr.ModelName != "" || len(attr.DataPath) > 0 {
			return fmt.Errorf("%q: `model_name` and `data_path` are not supported with `settings_list: true`, use `setting_name`", attr.TfName)
		}
		if err := validateSettingAttribute(attr); err != nil {
			return err
		}
	}
	return nil
}

// validateSettingAttributes checks attributes with `setting_name` or `condition_name` of a regular (non `settings_list`) definition.
// Such attributes are mapped to an entry of the `{settingName, settingValue}` or `{attributeName, attributeOperator, attributeValue}`
// list referenced by `model_name`.
func validateSettingAttributes(config YamlConfig) error {
	var checkNested func(attrs []YamlConfigAttribute) error
	checkNested = func(attrs []YamlConfigAttribute) error {
		for _, attr := range attrs {
			if IsListEntry(attr) {
				return fmt.Errorf("%q: `setting_name` and `condition_name` are only supported on top-level attributes", attr.TfName)
			}
			if err := checkNested(attr.Attributes); err != nil {
				return err
			}
		}
		return nil
	}
	for _, attr := range config.Attributes {
		if err := checkNested(attr.Attributes); err != nil {
			return err
		}
		if !IsListEntry(attr) {
			continue
		}
		if attr.ModelName == "" {
			return fmt.Errorf("%q: `setting_name` and `condition_name` require `model_name` of the list", attr.TfName)
		}
		if attr.ConditionName != "" {
			if err := validateConditionAttribute(attr); err != nil {
				return err
			}
		} else if err := validateSettingAttribute(attr); err != nil {
			return err
		}
	}
	return nil
}

// validateBulk checks that an `is_bulk` definition only uses features supported by the bulk templates
func validateBulk(config YamlConfig) error {
	if !config.NoResource {
		return fmt.Errorf("`is_bulk: true` is only supported for data sources, set `no_resource: true`")
	}
	if !config.NoId {
		return fmt.Errorf("`is_bulk: true` requires `no_id: true`, as all objects are read from `rest_endpoint`")
	}
	if HasDataSourceQuery(config.Attributes) {
		return fmt.Errorf("`is_bulk: true` cannot be combined with `data_source_query` attributes")
	}
	if items := GetAttributeByTfName(config.Attributes, "items"); !IsNestedMap(items) {
		return fmt.Errorf("`is_bulk: true` requires a top level nested Map attribute with `tf_name: items`")
	}
	return nil
}

// validateNoGetById checks that a `no_get_by_id` definition only uses features supported by the data source template
func validateNoGetById(config YamlConfig) error {
	if !config.NoResource {
		return fmt.Errorf("`no_get_by_id: true` is only supported for data sources, set `no_resource: true`")
	}
	if config.NoId || config.SettingsList || config.IsBulk || config.NoDataSource {
		return fmt.Errorf("`no_get_by_id: true` cannot be combined with `no_id`, `settings_list`, `is_bulk` or `no_data_source`")
	}
	if config.DataSourceQueryReadById {
		return fmt.Errorf("`no_get_by_id: true` cannot be combined with `data_source_query_read_by_id`, the API has no route to read the object by its ID")
	}
	if !HasDataSourceQuery(config.Attributes) {
		return fmt.Errorf("`no_get_by_id: true` requires at least one `data_source_query` attribute, the object is found in the list by its `id` like it is found by a query attribute")
	}
	return nil
}

func NewYamlConfig(bytes []byte) (YamlConfig, error) {
	var config YamlConfig
	var hasPutCreateDataQuery bool = false

	if err := yaml.Unmarshal(bytes, &config); err != nil {
		return config, err
	}

	if err := validatePatchUpdate(config); err != nil {
		return YamlConfig{}, err
	}

	if config.SettingsList {
		if err := validateSettingsList(config); err != nil {
			return YamlConfig{}, err
		}
	} else if err := validateSettingAttributes(config); err != nil {
		return YamlConfig{}, err
	}

	for i := range config.Attributes {
		if err := config.Attributes[i].init(CamelCase(config.Name)); err != nil {
			return YamlConfig{}, err
		}
		if config.Attributes[i].PutCreateDataQuery {
			if hasPutCreateDataQuery {
				return YamlConfig{}, fmt.Errorf("Multiple `put_create_data_query` attributes found. Only one is allowed.")
			}
			hasPutCreateDataQuery = true
		}
	}
	if config.IsBulk {
		if err := validateBulk(config); err != nil {
			return YamlConfig{}, err
		}
	}
	if config.NoGetById {
		if err := validateNoGetById(config); err != nil {
			return YamlConfig{}, err
		}
	}
	if config.DsDescription == "" {
		config.DsDescription = fmt.Sprintf("This data source reads the %s.", config.Name)
	}
	if config.ResDescription == "" {
		name := strings.ToLower(config.Name)
		if strings.HasPrefix(name, "a") || strings.HasPrefix(name, "e") || strings.HasPrefix(name, "i") || strings.HasPrefix(name, "o") || strings.HasPrefix(name, "u") {
			config.ResDescription = fmt.Sprintf("This resource manages an %s.", config.Name)
		} else {
			config.ResDescription = fmt.Sprintf("This resource manages a %s.", config.Name)
		}
	}
	if config.TfName == "" {
		config.TfName = strings.ReplaceAll(config.Name, " ", "_")
	}
	if config.ResourceIdModelName == "" {
		config.ResourceIdModelName = "id"
	}

	return config, nil
}

func getTemplateSection(content, name string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	result := ""
	foundSection := false
	beginRegex := regexp.MustCompile(`\/\/template:begin\s` + name + `$`)
	endRegex := regexp.MustCompile(`\/\/template:end\s` + name + `$`)
	for scanner.Scan() {
		line := scanner.Text()
		if !foundSection {
			match := beginRegex.MatchString(line)
			if match {
				foundSection = true
				result += line + "\n"
			}
		} else {
			result += line + "\n"
			match := endRegex.MatchString(line)
			if match {
				foundSection = false
			}
		}
	}
	return result
}

func renderTemplate(templatePath, outputPath string, config any) {
	file, err := os.Open(templatePath)
	if err != nil {
		log.Fatalf("Error opening template: %v", err)
	}
	defer file.Close()

	// skip first line with 'build-ignore' directive for go files
	scanner := bufio.NewScanner(file)
	if strings.HasSuffix(templatePath, ".go") {
		scanner.Scan()
	}
	var temp string
	for scanner.Scan() {
		temp = temp + scanner.Text() + "\n"
	}

	template, err := template.New(path.Base(templatePath)).Funcs(functions).Parse(temp)
	if err != nil {
		log.Fatalf("Error parsing template: %v", err)
	}

	output := new(bytes.Buffer)
	err = template.Execute(output, config)
	if err != nil {
		log.Fatalf("Error executing template for %s: %v", outputPath, err)
	}

	outputFile := filepath.Join(outputPath)
	existingFile, err := os.Open(outputPath)
	if err != nil {
		os.MkdirAll(filepath.Dir(outputFile), 0755)
	} else if strings.HasSuffix(templatePath, ".go") {
		existingScanner := bufio.NewScanner(existingFile)
		var newContent string
		currentSectionName := ""
		beginRegex := regexp.MustCompile(`\/\/template:begin\s(.*?)$`)
		endRegex := regexp.MustCompile(`\/\/template:end\s(.*?)$`)
		for existingScanner.Scan() {
			line := existingScanner.Text()
			if currentSectionName == "" {
				matches := beginRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] != "" {
					currentSectionName = matches[1]
				} else {
					newContent += line + "\n"
				}
			} else {
				matches := endRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] == currentSectionName {
					currentSectionName = ""
					newSection := getTemplateSection(output.String(), matches[1])
					newContent += newSection
				}
			}
		}
		output = bytes.NewBufferString(newContent)
	}
	// write to output file
	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	f.Write(output.Bytes())
}

func main() {
	// Load configs
	var configs []YamlConfig
	files, _ := os.ReadDir(definitionsPath)

	for _, filename := range files {
		path := filepath.Join(definitionsPath, filename.Name())
		bytes, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("Error reading file %q: %v", path, err)
		}

		config, err := NewYamlConfig(bytes)
		if err != nil {
			log.Fatalf("Error parsing %q: %v", path, err)
		}
		configs = append(configs, config)
	}

	for i := range configs {
		// Iterate over templates and render files
		for _, t := range templates {
			if configs[i].NoImport && t.path == "./gen/templates/import.sh" ||
				configs[i].NoDataSource && t.path == "./gen/templates/data_source.go" ||
				configs[i].NoDataSource && t.path == "./gen/templates/data_source_test.go" ||
				configs[i].SkipTest && t.path == "./gen/templates/data_source_test.go" ||
				configs[i].NoDataSource && t.path == "./gen/templates/data-source.tf" ||
				configs[i].NoResource && t.path == "./gen/templates/resource.go" ||
				configs[i].SkipTest && t.path == "./gen/templates/resource_test.go" ||
				configs[i].NoResource && t.path == "./gen/templates/resource_test.go" ||
				configs[i].NoResource && t.path == "./gen/templates/resource.tf" {
				continue
			}
			renderTemplate(t.path, t.prefix+SnakeCase(configs[i].Name)+t.suffix, configs[i])
		}
	}

	// render provider.go
	renderTemplate(providerTemplate, providerLocation, configs)

	changelog, err := os.ReadFile(changelogOriginal)
	if err != nil {
		log.Fatalf("Error reading %q: %v", changelogOriginal, err)
	}
	renderTemplate(changelogTemplate, changelogLocation, string(changelog))
}
