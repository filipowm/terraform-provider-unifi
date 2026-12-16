package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

var mdnsCustomServiceType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":    types.StringType,
	"address": types.StringType,
}}

type mdnsModel struct {
	base.Model
	Mode                 types.String `tfsdk:"mode"`
	EnabledFor           types.String `tfsdk:"enabled_for"`
	EnabledForNetworkIDs types.Set    `tfsdk:"enabled_for_network_ids"`
	PredefinedServices   types.Set    `tfsdk:"predefined_services"`
	CustomServices       types.List   `tfsdk:"custom_services"`
}

type mdnsCustomService struct {
	Name    types.String `tfsdk:"name"`
	Address types.String `tfsdk:"address"`
}

func (d *mdnsModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	m := &unifi.SettingMdns{
		ID:         d.ID.ValueString(),
		Mode:       d.Mode.ValueString(),
		EnabledFor: d.EnabledFor.ValueString(),
	}
	if ut.IsDefined(d.EnabledForNetworkIDs) {
		diags.Append(d.EnabledForNetworkIDs.ElementsAs(ctx, &m.EnabledForNetworkIDs, false)...)
	}
	if ut.IsDefined(d.PredefinedServices) {
		var codes []string
		diags.Append(d.PredefinedServices.ElementsAs(ctx, &codes, false)...)
		for _, c := range codes {
			m.PredefinedServices = append(m.PredefinedServices, unifi.SettingMdnsPredefinedServices{Code: c})
		}
	}
	if ut.IsDefined(d.CustomServices) {
		var custom []mdnsCustomService
		diags.Append(d.CustomServices.ElementsAs(ctx, &custom, false)...)
		for _, c := range custom {
			m.CustomServices = append(m.CustomServices, unifi.SettingMdnsCustomServices{Name: c.Name.ValueString(), Address: c.Address.ValueString()})
		}
	}
	return m, diags
}

func (d *mdnsModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	m, ok := other.(*unifi.SettingMdns)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingMdns")
		return diags
	}
	d.ID = types.StringValue(m.ID)
	d.Mode = types.StringValue(m.Mode)
	d.EnabledFor = types.StringValue(m.EnabledFor)
	ids := m.EnabledForNetworkIDs
	if ids == nil {
		ids = []string{}
	}
	var dd diag.Diagnostics
	d.EnabledForNetworkIDs, dd = types.SetValueFrom(ctx, types.StringType, ids)
	diags.Append(dd...)
	codes := []string{}
	for _, s := range m.PredefinedServices {
		codes = append(codes, s.Code)
	}
	d.PredefinedServices, dd = types.SetValueFrom(ctx, types.StringType, codes)
	diags.Append(dd...)
	custom := []mdnsCustomService{}
	for _, s := range m.CustomServices {
		custom = append(custom, mdnsCustomService{Name: types.StringValue(s.Name), Address: types.StringValue(s.Address)})
	}
	d.CustomServices, dd = types.ListValueFrom(ctx, mdnsCustomServiceType, custom)
	diags.Append(dd...)
	return diags
}

var (
	_ base.ResourceModel               = &mdnsModel{}
	_ resource.Resource                = &mdnsResource{}
	_ resource.ResourceWithConfigure   = &mdnsResource{}
	_ resource.ResourceWithImportState = &mdnsResource{}
)

type mdnsResource struct {
	*base.GenericResource[*mdnsModel]
}

func (r *mdnsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the mDNS (multicast DNS) proxy settings of a UniFi site: which services are " +
			"forwarded between networks, and on which networks.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"mode": schema.StringAttribute{
				MarkdownDescription: "Which services are forwarded: `all`, `auto` or `custom` (`predefined_services` and `custom_services`).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf("all", "auto", "custom")},
			},
			"enabled_for": schema.StringAttribute{
				MarkdownDescription: "On which networks mDNS is forwarded: e.g. `all`, or `some` (the networks in `enabled_for_network_ids`).",
				Optional:            true,
				Computed:            true,
			},
			"enabled_for_network_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the networks mDNS is forwarded on, when `enabled_for` is `some`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			"predefined_services": schema.SetAttribute{
				MarkdownDescription: "Codes of the predefined services to forward in `custom` mode (e.g. `apple_airPlay`, `printers`).",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			"custom_services": schema.ListNestedAttribute{
				MarkdownDescription: "Custom services to forward in `custom` mode.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name":    schema.StringAttribute{MarkdownDescription: "Name of the service.", Required: true},
					"address": schema.StringAttribute{MarkdownDescription: "Service type, e.g. `_http._tcp.local`.", Required: true},
				}},
			},
		},
	}
}

func NewMdnsResource() resource.Resource {
	r := &mdnsResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_mdns",
		func() *mdnsModel { return &mdnsModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingMdns(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			b, _ := body.(*unifi.SettingMdns)
			return client.UpdateSettingMdns(ctx, site, b)
		},
	)
	return r
}
