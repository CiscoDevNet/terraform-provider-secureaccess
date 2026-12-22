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
	"sort"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &GeolocationsDataSource{}
	_ datasource.DataSourceWithConfigure = &GeolocationsDataSource{}
)

func NewGeolocationsDataSource() datasource.DataSource {
	return &GeolocationsDataSource{}
}

type GeolocationsDataSource struct {
	client *secureaccess.Client
}

func (d *GeolocationsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_geolocations"
}

func (d *GeolocationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource reads Geolocations (countries).\n If `items` is empty, all countries are returned, otherwise only the listed ones.\n").String,

		Attributes: map[string]schema.Attribute{
			"items": schema.MapNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Map of countries. The key of the map is the name of the individual country.").String,
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"code": schema.StringAttribute{
							MarkdownDescription: "ISO 3166-1 alpha-2 code of the country.",
							Computed:            true,
						},
						"continent": schema.StringAttribute{
							MarkdownDescription: "Name of the continent the country belongs to.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *GeolocationsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (d *GeolocationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config Geolocations

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", "Geolocations"))

	urlPath := config.getPath()
	// Endpoint is not paginated, a single request returns all items
	res, err := d.client.Get(ctx, urlPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}
	// Continents are wrapped in {"results": [{"continentName": ..., "countries": [...]}]}
	resData := res.Get("results")
	if !resData.IsArray() {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, expected a list, got: %s", resData.Type))
		return
	}

	// Flatten countries into a single list, each country enriched with its continent name.
	// Duplicate country names (case-insensitive) are skipped, first country is kept.
	countries := "[]"
	seen := map[string]string{}
	resData.ForEach(func(_, continent gjson.Result) bool {
		continentName := continent.Get("continentName").String()
		continent.Get("countries").ForEach(func(_, country gjson.Result) bool {
			name := country.Get("countryName").String()
			if name == "" {
				return true
			}
			if first, ok := seen[strings.ToLower(name)]; ok {
				resp.Diagnostics.AddWarning("Duplicate item", fmt.Sprintf("%s: %q found in %q and %q, keeping %q.", "Geolocations", name, first, continentName, first))
				return true
			}
			seen[strings.ToLower(name)] = continentName
			item, _ := sjson.Set(country.Raw, "continentName", continentName)
			countries, _ = sjson.SetRaw(countries, "-1", item)
			return true
		})
		return true
	})
	flatData := gjson.Parse(countries)

	// Item names requested in config, used to warn about the ones not found
	requestedNames := make([]string, 0, len(config.Items))
	for name := range config.Items {
		requestedNames = append(requestedNames, name)
	}
	sort.Strings(requestedNames)

	// Read all items if user did not provide any specific item names in the config
	if len(config.Items) == 0 {
		config.Items = map[string]GeolocationsItems{}
		flatData.ForEach(func(_, v gjson.Result) bool {
			if name := v.Get("countryName").String(); name != "" {
				config.Items[name] = GeolocationsItems{}
			}
			return true
		})
	}

	config.fromBody(ctx, flatData)
	for _, name := range requestedNames {
		if _, ok := config.Items[name]; !ok {
			resp.Diagnostics.AddWarning("Item not found", fmt.Sprintf("%s: %q not found, removed from `items`.", "Geolocations", name))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", "Geolocations"))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}
