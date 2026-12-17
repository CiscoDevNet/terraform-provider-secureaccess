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
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &SecurityProfileFileTypesDataSource{}
	_ datasource.DataSourceWithConfigure = &SecurityProfileFileTypesDataSource{}
)

func NewSecurityProfileFileTypesDataSource() datasource.DataSource {
	return &SecurityProfileFileTypesDataSource{}
}

type SecurityProfileFileTypesDataSource struct {
	client *secureaccess.Client
}

func (d *SecurityProfileFileTypesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_profile_file_types"
}

func (d *SecurityProfileFileTypesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource reads Security Profile File Types, the file types that a Security Profile can block (Web UI Security and Acceptable Use Controls, File Type Blocking).\n If `items` is empty, all Security Profile File Types are returned, otherwise only the listed ones.\n").String,

		Attributes: map[string]schema.Attribute{
			"items": schema.MapNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Map of Security Profile File Types. The key of the map is the name of the individual Security Profile File Type, which is its file extension.").String,
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "ID of the Security Profile File Type.",
							Computed:            true,
						},
						"group_id": schema.Int64Attribute{
							MarkdownDescription: "ID of the File Type Group the Security Profile File Type belongs to.",
							Computed:            true,
						},
						"group": schema.StringAttribute{
							MarkdownDescription: "Name of the File Type Group the Security Profile File Type belongs to, for example `Executables`.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *SecurityProfileFileTypesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (d *SecurityProfileFileTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config SecurityProfileFileTypes

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", "Security Profile File Types"))

	body := securityProfileFileTypesStaticBody()
	res := secureaccess.Res{
		Result: gjson.ParseBytes(body),
	}

	// Item names requested in config, used to warn about the ones not found
	requestedNames := make([]string, 0, len(config.Items))
	for name := range config.Items {
		requestedNames = append(requestedNames, name)
	}
	sort.Strings(requestedNames)

	// Read all items if user did not provide any specific item names in the config
	if len(config.Items) == 0 {
		config.Items = map[string]SecurityProfileFileTypesItems{}
		res.ForEach(func(_, v gjson.Result) bool {
			if name := v.Get("name").String(); name != "" {
				config.Items[name] = SecurityProfileFileTypesItems{}
			}
			return true
		})
	}

	config.fromBody(ctx, res.Result)
	for _, name := range requestedNames {
		if _, ok := config.Items[name]; !ok {
			resp.Diagnostics.AddWarning("Item not found", fmt.Sprintf("%s: %q not found, removed from `items`.", "Security Profile File Types", name))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", "Security Profile File Types"))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// securityProfileFileTypesStaticBody returns securityProfileFileTypesStatic as a JSON list of the File Types with the name of their File Type Group
func securityProfileFileTypesStaticBody() []byte {
	body, _ := json.Marshal(securityProfileFileTypesStatic)
	return body
}
