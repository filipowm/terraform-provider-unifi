package contentfilter

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

type contentFilterModel struct {
	base.Model
	Name         types.String `tfsdk:"name"`
	Enabled      types.Bool   `tfsdk:"enabled"`
	Categories   types.Set    `tfsdk:"categories"`
	NetworkIDs   types.Set    `tfsdk:"network_ids"`
	ClientMACs   types.Set    `tfsdk:"client_macs"`
	AllowList    types.Set    `tfsdk:"allow_list"`
	BlockList    types.Set    `tfsdk:"block_list"`
	SafeSearch   types.Set    `tfsdk:"safe_search"`
	ScheduleMode types.String `tfsdk:"schedule_mode"`
}

func setStrings(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	out := []string{}
	if ut.IsDefined(s) {
		diags.Append(s.ElementsAs(ctx, &out, false)...)
	}
	return out
}

func stringsSet(ctx context.Context, v []string, diags *diag.Diagnostics) types.Set {
	if v == nil {
		v = []string{}
	}
	s, d := types.SetValueFrom(ctx, types.StringType, v)
	diags.Append(d...)
	return s
}

func (m *contentFilterModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	return &unifi.ContentFilter{
		ID:         m.ID.ValueString(),
		Name:       m.Name.ValueString(),
		Enabled:    m.Enabled.ValueBool(),
		Categories: setStrings(ctx, m.Categories, &diags),
		NetworkIDs: setStrings(ctx, m.NetworkIDs, &diags),
		ClientMACs: setStrings(ctx, m.ClientMACs, &diags),
		AllowList:  setStrings(ctx, m.AllowList, &diags),
		BlockList:  setStrings(ctx, m.BlockList, &diags),
		SafeSearch: setStrings(ctx, m.SafeSearch, &diags),
		Schedule:   unifi.ContentFilterSchedule{Mode: m.ScheduleMode.ValueString()},
	}, diags
}

func (m *contentFilterModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	f, ok := other.(*unifi.ContentFilter)
	if !ok {
		diags.AddError("Invalid model type", "Expected *unifi.ContentFilter")
		return diags
	}
	m.ID = types.StringValue(f.ID)
	m.Name = types.StringValue(f.Name)
	m.Enabled = types.BoolValue(f.Enabled)
	m.Categories = stringsSet(ctx, f.Categories, &diags)
	m.NetworkIDs = stringsSet(ctx, f.NetworkIDs, &diags)
	m.ClientMACs = stringsSet(ctx, f.ClientMACs, &diags)
	m.AllowList = stringsSet(ctx, f.AllowList, &diags)
	m.BlockList = stringsSet(ctx, f.BlockList, &diags)
	m.SafeSearch = stringsSet(ctx, f.SafeSearch, &diags)
	m.ScheduleMode = types.StringValue(f.Schedule.Mode)
	return diags
}

var (
	_ resource.Resource                = &contentFilterResource{}
	_ resource.ResourceWithConfigure   = &contentFilterResource{}
	_ resource.ResourceWithImportState = &contentFilterResource{}
	_ base.Resource                    = &contentFilterResource{}
)

type contentFilterResource struct {
	*base.GenericResource[*contentFilterModel]
}

func NewContentFilterResource() resource.Resource {
	return &contentFilterResource{
		GenericResource: base.NewGenericResource(
			"unifi_content_filter",
			func() *contentFilterModel { return &contentFilterModel{} },
			base.ResourceFunctions{
				Read: func(ctx context.Context, client *base.Client, site, id string) (interface{}, error) {
					return client.GetContentFilter(ctx, site, id)
				},
				Create: func(ctx context.Context, client *base.Client, site string, model interface{}) (interface{}, error) {
					f, _ := model.(*unifi.ContentFilter)
					return client.CreateContentFilter(ctx, site, f)
				},
				Update: func(ctx context.Context, client *base.Client, site string, model interface{}) (interface{}, error) {
					f, _ := model.(*unifi.ContentFilter)
					return client.UpdateContentFilter(ctx, site, f)
				},
				Delete: func(ctx context.Context, client *base.Client, site, id string) error {
					return client.DeleteContentFilter(ctx, site, id)
				},
			},
		),
	}
}

func (r *contentFilterResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	set := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc, Optional: true, Computed: true, ElementType: types.StringType}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_content_filter` resource manages a content filtering rule of the gateway: " +
			"blocked categories, allow and block lists and safe search, on networks or clients.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the rule.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the rule is active.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"categories":  set("Blocked categories, e.g. `ADVERTISEMENT`."),
			"network_ids": set("IDs of the networks the rule applies to."),
			"client_macs": set("MAC addresses of the clients the rule applies to."),
			"allow_list":  set("Domains that are always allowed."),
			"block_list":  set("Domains that are always blocked."),
			"safe_search": set("Search engines with safe search enforced."),
			"schedule_mode": schema.StringAttribute{
				MarkdownDescription: "When the rule applies; `ALWAYS` (the default).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("ALWAYS"),
			},
		},
	}
}
