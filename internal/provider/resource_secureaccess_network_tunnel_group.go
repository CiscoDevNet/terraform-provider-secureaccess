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
	"net/url"
	"regexp"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/CiscoDevNet/terraform-provider-secureaccess/internal/provider/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &NetworkTunnelGroupResource{}
	_ resource.ResourceWithImportState = &NetworkTunnelGroupResource{}
)

func NewNetworkTunnelGroupResource() resource.Resource {
	return &NetworkTunnelGroupResource{}
}

type NetworkTunnelGroupResource struct {
	client *secureaccess.Client
}

func (r *NetworkTunnelGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_tunnel_group"
}

func (r *NetworkTunnelGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a Network Tunnel Group.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Network Tunnel Group. It cannot exceed 50 characters, and can only contain alphanumeric characters, spaces, and hyphens.").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 50),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9 -]+$`), ""),
				},
			},
			"device_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of device that establishes the Network Tunnel Group.").AddStringEnumDescription("ASA", "AWS S2S VPN", "AZURE S2S VPN", "FTD", "ISR", "Meraki MX", "Viptela cEdge", "Viptela vEdge", "other").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("ASA", "AWS S2S VPN", "AZURE S2S VPN", "FTD", "ISR", "Meraki MX", "Viptela cEdge", "Viptela vEdge", "other"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"region": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the region that the system uses to obtain the primary and secondary data centers for the Hubs.").String,
				Required:            true,
			},
			"backup_region": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the backup region.").String,
				Optional:            true,
			},
			"tunnel_id_format_email": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Prefix for the authentication ID in email format (<tunnel_id_format_email>@<org><hub>.sse.cisco.com). The string should not have any special characters besides the period(.), underscore(_), and dash(-) characters.").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(8, 100),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9._-]+$`), ""),
				},
			},
			"tunnel_id_format_ip_addresses": schema.ListAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of IP addresses for the authentication ID in IP address format. Include exactly two IP addresses for primary region and two for backup region (if used).").String,
				ElementType:         types.StringType,
				Optional:            true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(2),
					listvalidator.SizeAtMost(4),
				},
			},
			"preshared_key": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Passphrase for the Network Tunnel Group. It must include at least one upper case letter, one lower case letter, one number, and cannot include any special characters.").String,
				Required:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(16, 64),
					stringvalidator.RegexMatches(regexp.MustCompile(`[a-z]`), ""),
					stringvalidator.RegexMatches(regexp.MustCompile(`[A-Z]`), ""),
					stringvalidator.RegexMatches(regexp.MustCompile(`[0-9]`), ""),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9]+$`), ""),
				},
			},
			"routing_type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of routing for the Network Tunnel Group.").AddStringEnumDescription("static", "bgp", "nat").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("static", "bgp", "nat"),
				},
			},
			"static_network_cidrs": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of network CIDRs for the static routing.").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"bgp_as_number": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP Autonomous System (AS) number for the Network Tunnel Group.").AddIntegerRangeDescription(1, 65536).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 65536),
				},
			},
			"bgp_multihop_count": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP hop count for the Network Tunnel Group.").AddIntegerRangeDescription(1, 64).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 64),
				},
			},
			"bgp_multihop_ip_ranges": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Public and private address ranges used internally by your organization for BGP multihop configuration.").String,
				ElementType:         types.StringType,
				Optional:            true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.SizeAtMost(20),
				},
			},
			"bgp_peering_types": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP peering types for the Network Tunnel Group.").AddStringEnumDescription("ipv4", "ipv6").String,
				ElementType:         types.StringType,
				Optional:            true,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(
						stringvalidator.OneOf("ipv4", "ipv6"),
					),
				},
			},
			"bgp_override_summarization": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether BGP summarization is overridden.").String,
				Optional:            true,
			},
			"ipv6_routing": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether IPv6 is enabled for the Network Tunnel Group in addition to IPv4.").String,
				Optional:            true,
			},
			"nat_source_csa_to_site_cidr": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Translate All source IP addresses to provided range for CSA to Site communication.").String,
				Optional:            true,
			},
			"nat_destination_mappings": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("NAT destination mappings.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the routing rule.").String,
							Required:            true,
						},
						"direction": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Direction of the routing rule.").AddStringEnumDescription("cloud-to-branch", "branch-to-cloud").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("cloud-to-branch", "branch-to-cloud"),
							},
						},
						"original_cidr": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Original CIDR.").String,
							Required:            true,
						},
						"translated_cidr": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Translated CIDR.").String,
							Required:            true,
						},
					},
				},
			},
			"hubs": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Remote connection endpoints of the Network Tunnel Group.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.List{
					planmodifiers.ConditionalUseStateForUnknownList("region"),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the hub.").String,
							Computed:            true,
						},
						"is_primary": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Specifies whether the hub is the primary hub.").String,
							Computed:            true,
						},
						"tunnel_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the tunnel.").String,
							Computed:            true,
						},
						"datacenter_name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the datacenter.").String,
							Computed:            true,
						},
						"datacenter_ip": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IP address of the datacenter.").String,
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (r *NetworkTunnelGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

var _ resource.ResourceWithValidateConfig = &NetworkTunnelGroupResource{}

// ValidateConfig requires `nat_source_csa_to_site_cidr` when `routing_type` is `nat`.
func (r *NetworkTunnelGroupResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config NetworkTunnelGroup
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.RoutingType.IsUnknown() {
		return
	}
	if config.RoutingType.ValueString() == "nat" && !config.NatSourceCsaToSiteCidr.IsUnknown() &&
		config.NatSourceCsaToSiteCidr.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("nat_source_csa_to_site_cidr"), "Missing Attribute", "`nat_source_csa_to_site_cidr` is required when `routing_type` is `nat`.")
	}

	// The API refuses backup_region and an email tunnel ID for device_type "AWS S2S VPN" (400, on apply). They apply to every routing type.
	if config.DeviceType.ValueString() == "AWS S2S VPN" {
		if !config.BackupRegion.IsNull() && !config.BackupRegion.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("backup_region"), "Invalid Attribute Combination",
				"`backup_region` is not supported when `device_type` is `AWS S2S VPN`.",
			)
		}
		if !config.TunnelIdFormatEmail.IsNull() && !config.TunnelIdFormatEmail.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("tunnel_id_format_email"), "Invalid Attribute Combination",
				"`tunnel_id_format_email` is not supported when `device_type` is `AWS S2S VPN`; use `tunnel_id_format_ip_addresses`.",
			)
		}
	}

	// Both attributes are sent as the same API field (authIdPrefix), so only one of them can be set.
	if !config.TunnelIdFormatEmail.IsNull() && !config.TunnelIdFormatIpAddresses.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("tunnel_id_format_ip_addresses"), "Invalid Attribute Combination",
			"`tunnel_id_format_email` and `tunnel_id_format_ip_addresses` cannot be set together.",
		)
	}

	if config.RoutingType.ValueString() == "bgp" {
		// Validate BGP attributes
		// The AS number is required. Its range is checked by the regex in the schema.
		if config.BgpAsNumber.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("bgp_as_number"), "Missing Attribute", "`bgp_as_number` is required when `routing_type` is `bgp`.")
		}

		// Validate bgp_peering_types based on ipv6_routing
		if !config.Ipv6Routing.IsUnknown() && !config.BgpPeeringTypes.IsUnknown() {
			ipv6Routing := !config.Ipv6Routing.IsNull() && config.Ipv6Routing.ValueBool()
			peeringTypeCount := len(config.BgpPeeringTypes.Elements())

			if ipv6Routing && peeringTypeCount == 0 {
				resp.Diagnostics.AddAttributeError(
					path.Root("bgp_peering_types"),
					"Missing Attribute",
					"`bgp_peering_types` needs at least one entry when `ipv6_routing` is `true`.",
				)
			} else if !ipv6Routing && peeringTypeCount > 0 {
				resp.Diagnostics.AddAttributeError(
					path.Root("bgp_peering_types"),
					"Invalid Attribute Combination",
					"`bgp_peering_types` must be empty when `ipv6_routing` is `false`.",
				)
			}
		}

		// The hop count and the neighbor CIDRs are set together or not at all.
		if !config.BgpMultihopCount.IsUnknown() && !config.BgpMultihopIpRanges.IsUnknown() {
			if config.BgpMultihopCount.IsNull() && !config.BgpMultihopIpRanges.IsNull() {
				resp.Diagnostics.AddAttributeError(path.Root("bgp_multihop_count"), "Missing Attribute", "`bgp_multihop_count` is required when `bgp_multihop_ip_ranges` is set.")
			}
			if !config.BgpMultihopCount.IsNull() && config.BgpMultihopIpRanges.IsNull() {
				resp.Diagnostics.AddAttributeError(path.Root("bgp_multihop_ip_ranges"), "Missing Attribute", "`bgp_multihop_ip_ranges` is required when `bgp_multihop_count` is set.")
			}
		}
	}
}

// Section below is generated&owned by "gen/generator.go". //template:begin create

func (r *NetworkTunnelGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan NetworkTunnelGroup

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Create object
	body := plan.toBody(ctx, NetworkTunnelGroup{})
	body = plan.adjustBody(ctx, body)
	res, err := retryNameReserved(ctx, func() (secureaccess.Res, error) {
		return r.client.Post(ctx, plan.getPath(), body, reqMods...)
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST/PUT), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())
	plan.fromBodyUnknowns(ctx, res.Result)

	// Wait until the API returns the created object, as it may not be usable by other objects before
	res, err = waitUntilReadable(ctx, func() (secureaccess.Res, error) {
		return r.client.Get(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), reqMods...)
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve created object (GET), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (r *NetworkTunnelGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state NetworkTunnelGroup

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	urlPath := state.getPath() + "/" + url.QueryEscape(state.Id.ValueString())
	res, err := r.client.Get(ctx, urlPath, reqMods...)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBody(ctx, res.Result)
	} else {
		state.fromBodyPartial(ctx, res.Result)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end read

func (r *NetworkTunnelGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state NetworkTunnelGroup

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Read state
	diags = req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	body := plan.toBodyPatch(ctx, state)
	if body != "" {
		res, err := r.client.Patch(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PATCH), got error: %s, %s", err, res.String()))
			return
		}

		// Hubs are recomputed on region change, retrieve them if not included in the PATCH response
		if plan.Hubs.IsUnknown() && !res.Get("hubs").Exists() {
			res, err = r.client.Get(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), reqMods...)
			if err != nil {
				resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
				return
			}
		}
		plan.fromBodyUnknowns(ctx, res.Result)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *NetworkTunnelGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state NetworkTunnelGroup

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))
	res, err := r.client.Delete(ctx, state.getPath()+"/"+url.QueryEscape(state.Id.ValueString()), reqMods...)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *NetworkTunnelGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Parse import ID
	var inputPattern = regexp.MustCompile(`^(?P<id>[^\s,]+?)$`)
	match := inputPattern.FindStringSubmatch(req.ID)
	if match == nil {
		errMsg := "Failed to parse import parameters.\nPlease provide import string in the following format: <id>\n" + fmt.Sprintf("Got: %q", req.ID)
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), match[inputPattern.SubexpIndex("id")])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import
