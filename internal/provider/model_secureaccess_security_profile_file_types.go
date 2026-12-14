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
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type SecurityProfileFileTypes struct {
	Items map[string]SecurityProfileFileTypesItems `tfsdk:"items"`
}

type SecurityProfileFileTypesItems struct {
	Id      types.Int64  `tfsdk:"id"`
	GroupId types.Int64  `tfsdk:"group_id"`
	Group   types.String `tfsdk:"group"`
}

// End of section. //template:end types

// securityProfileFileTypeStatic and securityProfileFileTypesStatic hold the hardcoded Security Profile File Types. They are the file types of the Web UI File Type Blocking of a Security Profile: 112 File Types in
// 9 File Type Groups, sorted by id (16 to 127, none is missing). The ids are not the ids of the DLP File Types, see `secureaccess_dlp_file_types`
type securityProfileFileTypeStatic struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	GroupId   int64  `json:"groupId"`
	GroupName string `json:"groupName"`
}

var securityProfileFileTypesStatic = []securityProfileFileTypeStatic{
	{Id: 16, Name: "avi", GroupId: 5, GroupName: "Videos"},
	{Id: 17, Name: "moo", GroupId: 1, GroupName: "Executables"},
	{Id: 18, Name: "mpa", GroupId: 3, GroupName: "Audio"},
	{Id: 19, Name: "rm", GroupId: 5, GroupName: "Videos"},
	{Id: 20, Name: "snd", GroupId: 3, GroupName: "Audio"},
	{Id: 21, Name: "flv", GroupId: 5, GroupName: "Videos"},
	{Id: 22, Name: "m4a", GroupId: 3, GroupName: "Audio"},
	{Id: 23, Name: "mov", GroupId: 5, GroupName: "Videos"},
	{Id: 24, Name: "mpg", GroupId: 5, GroupName: "Videos"},
	{Id: 25, Name: "qtm", GroupId: 5, GroupName: "Videos"},
	{Id: 26, Name: "rv", GroupId: 5, GroupName: "Videos"},
	{Id: 27, Name: "ssm", GroupId: 5, GroupName: "Videos"},
	{Id: 28, Name: "vob", GroupId: 5, GroupName: "Videos"},
	{Id: 29, Name: "wma", GroupId: 3, GroupName: "Audio"},
	{Id: 30, Name: "mid", GroupId: 3, GroupName: "Audio"},
	{Id: 31, Name: "mp3", GroupId: 3, GroupName: "Audio"},
	{Id: 32, Name: "swf", GroupId: 1, GroupName: "Executables"},
	{Id: 33, Name: "wav", GroupId: 3, GroupName: "Audio"},
	{Id: 34, Name: "vm", GroupId: 1, GroupName: "Executables"},
	{Id: 35, Name: "ram", GroupId: 3, GroupName: "Audio"},
	{Id: 36, Name: "zip", GroupId: 2, GroupName: "Compressed files"},
	{Id: 37, Name: "com", GroupId: 1, GroupName: "Executables"},
	{Id: 38, Name: "emu", GroupId: 9, GroupName: "System related files"},
	{Id: 39, Name: "jar", GroupId: 1, GroupName: "Executables"},
	{Id: 40, Name: "pl", GroupId: 1, GroupName: "Executables"},
	{Id: 41, Name: "vbs", GroupId: 1, GroupName: "Executables"},
	{Id: 42, Name: "bin", GroupId: 1, GroupName: "Executables"},
	{Id: 43, Name: "gz", GroupId: 2, GroupName: "Compressed files"},
	{Id: 44, Name: "torrent", GroupId: 8, GroupName: "Data and database"},
	{Id: 45, Name: "exe", GroupId: 1, GroupName: "Executables"},
	{Id: 46, Name: "gat", GroupId: 8, GroupName: "Data and database"},
	{Id: 47, Name: "pif", GroupId: 1, GroupName: "Executables"},
	{Id: 48, Name: "rar", GroupId: 2, GroupName: "Compressed files"},
	{Id: 49, Name: "scr", GroupId: 9, GroupName: "System related files"},
	{Id: 50, Name: "vb", GroupId: 1, GroupName: "Executables"},
	{Id: 51, Name: "gif", GroupId: 4, GroupName: "Images"},
	{Id: 52, Name: "js", GroupId: 1, GroupName: "Executables"},
	{Id: 53, Name: "pak", GroupId: 2, GroupName: "Compressed files"},
	{Id: 54, Name: "prg", GroupId: 1, GroupName: "Executables"},
	{Id: 55, Name: "tbz", GroupId: 2, GroupName: "Compressed files"},
	{Id: 56, Name: "wmv", GroupId: 5, GroupName: "Videos"},
	{Id: 57, Name: "xlsx", GroupId: 6, GroupName: "Documents"},
	{Id: 58, Name: "doc", GroupId: 6, GroupName: "Documents"},
	{Id: 59, Name: "jpeg", GroupId: 4, GroupName: "Images"},
	{Id: 60, Name: "pdf", GroupId: 6, GroupName: "Documents"},
	{Id: 61, Name: "pop", GroupId: 6, GroupName: "Documents"},
	{Id: 62, Name: "cgi", GroupId: 1, GroupName: "Executables"},
	{Id: 63, Name: "docx", GroupId: 6, GroupName: "Documents"},
	{Id: 64, Name: "hta", GroupId: 1, GroupName: "Executables"},
	{Id: 65, Name: "jpg", GroupId: 4, GroupName: "Images"},
	{Id: 66, Name: "nzb", GroupId: 8, GroupName: "Data and database"},
	{Id: 67, Name: "pptx", GroupId: 6, GroupName: "Documents"},
	{Id: 68, Name: "aif", GroupId: 3, GroupName: "Audio"},
	{Id: 69, Name: "cda", GroupId: 3, GroupName: "Audio"},
	{Id: 70, Name: "wpl", GroupId: 3, GroupName: "Audio"},
	{Id: 71, Name: "7z", GroupId: 2, GroupName: "Compressed files"},
	{Id: 72, Name: "arj", GroupId: 2, GroupName: "Compressed files"},
	{Id: 73, Name: "deb", GroupId: 2, GroupName: "Compressed files"},
	{Id: 74, Name: "pkg", GroupId: 2, GroupName: "Compressed files"},
	{Id: 75, Name: "rpm", GroupId: 2, GroupName: "Compressed files"},
	{Id: 76, Name: "tar.gz", GroupId: 2, GroupName: "Compressed files"},
	{Id: 77, Name: "z", GroupId: 2, GroupName: "Compressed files"},
	{Id: 78, Name: "dmg", GroupId: 7, GroupName: "Disc and media files"},
	{Id: 79, Name: "iso", GroupId: 7, GroupName: "Disc and media files"},
	{Id: 80, Name: "toast", GroupId: 7, GroupName: "Disc and media files"},
	{Id: 81, Name: "vcd", GroupId: 7, GroupName: "Disc and media files"},
	{Id: 82, Name: "csv", GroupId: 8, GroupName: "Data and database"},
	{Id: 83, Name: "dat", GroupId: 8, GroupName: "Data and database"},
	{Id: 84, Name: "db", GroupId: 8, GroupName: "Data and database"},
	{Id: 85, Name: "log", GroupId: 8, GroupName: "Data and database"},
	{Id: 86, Name: "mdb", GroupId: 8, GroupName: "Data and database"},
	{Id: 87, Name: "sav", GroupId: 8, GroupName: "Data and database"},
	{Id: 88, Name: "sql", GroupId: 8, GroupName: "Data and database"},
	{Id: 89, Name: "tar", GroupId: 8, GroupName: "Data and database"},
	{Id: 90, Name: "apk", GroupId: 1, GroupName: "Executables"},
	{Id: 91, Name: "bat", GroupId: 1, GroupName: "Executables"},
	{Id: 92, Name: "py", GroupId: 1, GroupName: "Executables"},
	{Id: 93, Name: "wsf", GroupId: 1, GroupName: "Executables"},
	{Id: 94, Name: "ai", GroupId: 4, GroupName: "Images"},
	{Id: 95, Name: "bmp", GroupId: 4, GroupName: "Images"},
	{Id: 96, Name: "ico", GroupId: 4, GroupName: "Images"},
	{Id: 97, Name: "png", GroupId: 4, GroupName: "Images"},
	{Id: 98, Name: "ps", GroupId: 4, GroupName: "Images"},
	{Id: 99, Name: "psd", GroupId: 4, GroupName: "Images"},
	{Id: 100, Name: "svg", GroupId: 4, GroupName: "Images"},
	{Id: 101, Name: "tif", GroupId: 4, GroupName: "Images"},
	{Id: 102, Name: "tiff", GroupId: 4, GroupName: "Images"},
	{Id: 103, Name: "sh", GroupId: 1, GroupName: "Executables"},
	{Id: 104, Name: "xls", GroupId: 6, GroupName: "Documents"},
	{Id: 105, Name: "dll", GroupId: 1, GroupName: "Executables"},
	{Id: 106, Name: "bak", GroupId: 9, GroupName: "System related files"},
	{Id: 107, Name: "cab", GroupId: 9, GroupName: "System related files"},
	{Id: 108, Name: "cpl", GroupId: 9, GroupName: "System related files"},
	{Id: 109, Name: "cur", GroupId: 9, GroupName: "System related files"},
	{Id: 110, Name: "drv", GroupId: 9, GroupName: "System related files"},
	{Id: 111, Name: "icns", GroupId: 9, GroupName: "System related files"},
	{Id: 112, Name: "ini", GroupId: 9, GroupName: "System related files"},
	{Id: 113, Name: "msi", GroupId: 1, GroupName: "Executables"},
	{Id: 114, Name: "sys", GroupId: 9, GroupName: "System related files"},
	{Id: 115, Name: "tmp", GroupId: 9, GroupName: "System related files"},
	{Id: 116, Name: "h264", GroupId: 5, GroupName: "Videos"},
	{Id: 117, Name: "mkv", GroupId: 5, GroupName: "Videos"},
	{Id: 118, Name: "mp4", GroupId: 5, GroupName: "Videos"},
	{Id: 119, Name: "mpeg", GroupId: 5, GroupName: "Videos"},
	{Id: 120, Name: "m4v", GroupId: 5, GroupName: "Videos"},
	{Id: 121, Name: "rtf", GroupId: 6, GroupName: "Documents"},
	{Id: 122, Name: "tex", GroupId: 6, GroupName: "Documents"},
	{Id: 123, Name: "ps1", GroupId: 9, GroupName: "System related files"},
	{Id: 124, Name: "xlsm", GroupId: 6, GroupName: "Documents"},
	{Id: 125, Name: "docm", GroupId: 6, GroupName: "Documents"},
	{Id: 126, Name: "dotm", GroupId: 6, GroupName: "Documents"},
	{Id: 127, Name: "potm", GroupId: 6, GroupName: "Documents"},
}

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data SecurityProfileFileTypes) getPath() string {
	return "NOT_AVAILABLE"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPatchMerge

// End of section. //template:end toBodyPatchMerge

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *SecurityProfileFileTypes) fromBody(ctx context.Context, res gjson.Result) {
	// Build lookup map for O(1) access
	itemsByName := make(map[string]gjson.Result)
	res.ForEach(func(_, v gjson.Result) bool {
		if name := v.Get("name").String(); name != "" {
			// Item names are matched case-insensitively
			itemsByName[strings.ToLower(name)] = v
		}
		return true
	})
	for k := range data.Items {
		parent := &data
		data := (*parent).Items[k]
		res, found := itemsByName[strings.ToLower(k)]
		if !found {
			tflog.Debug(ctx, fmt.Sprintf("subresource not found, removing: name=%v", k))
			delete((*parent).Items, k)
			continue
		}
		if value := res.Get("id"); value.Exists() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("groupId"); value.Exists() {
			data.GroupId = types.Int64Value(value.Int())
		} else {
			data.GroupId = types.Int64Null()
		}
		if value := res.Get("groupName"); value.Exists() {
			data.Group = types.StringValue(value.String())
		} else {
			data.Group = types.StringNull()
		}
		(*parent).Items[k] = data
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustRead

// End of section. //template:end adjustRead
