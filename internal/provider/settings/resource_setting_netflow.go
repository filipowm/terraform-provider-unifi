package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"
)

// netflowModel represents the data model for NetFlow/IPFIX export settings.
// The controller sends flow records to the configured server; the collector
// address lives in the `server` field of the netflow setting.
type netflowModel struct {
	base.Model
	AutoEngineIDEnabled types.Bool   `tfsdk:"auto_engine_id_enabled"`
	Enabled             types.Bool   `tfsdk:"enabled"`
	EngineID            types.Int64  `tfsdk:"engine_id"`
	ExportFrequency     types.Int64  `tfsdk:"export_frequency"`
	NetworkIDs          types.List   `tfsdk:"network_ids"`
	Port                types.Int64  `tfsdk:"port"`
	RefreshRate         types.Int64  `tfsdk:"refresh_rate"`
	SamplingMode        types.String `tfsdk:"sampling_mode"`
	SamplingRate        types.Int64  `tfsdk:"sampling_rate"`
	Server              types.String `tfsdk:"server"`
	Version             types.Int64  `tfsdk:"version"`
}

func (d *netflowModel) AsUnifiModel(_ctx context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	model := &unifi.SettingNetflow{
		ID:              d.ID.ValueString(),
		Enabled:         d.Enabled.ValueBool(),
		ExportFrequency: int(d.ExportFrequency.ValueInt64()),
		Port:            int(d.Port.ValueInt64()),
		RefreshRate:     int(d.RefreshRate.ValueInt64()),
		SamplingRate:    int(d.SamplingRate.ValueInt64()),
		Version:         int(d.Version.ValueInt64()),
	}
	if ut.IsDefined(d.AutoEngineIDEnabled) {
		model.AutoEngineIDEnabled = d.AutoEngineIDEnabled.ValueBool()
	}
	if !ut.IsEmptyString(d.Server) {
		model.Server = d.Server.ValueString()
	}
	if !ut.IsEmptyString(d.SamplingMode) {
		model.SamplingMode = d.SamplingMode.ValueString()
	}
	if !d.EngineID.IsNull() && !d.EngineID.IsUnknown() {
		model.EngineID = int(d.EngineID.ValueInt64())
	}
	diags.Append(ut.ListElementsAs(_ctx, d.NetworkIDs, &model.NetworkIDs)...)

	return model, diags
}

func (d *netflowModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}

	model, ok := other.(*unifi.SettingNetflow)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingNetflow")
		return diags
	}

	d.ID = types.StringValue(model.ID)
	d.AutoEngineIDEnabled = types.BoolValue(model.AutoEngineIDEnabled)
	d.Enabled = types.BoolValue(model.Enabled)
	// Preserve wire values for fields whose go-unifi struct carries no value
	// constraint: a reported 0 cannot be told apart from "field omitted", so
	// mapping it to null would lose data and can cause perpetual drift when
	// the configuration sets the field to 0 (refresh_rate has no validator).
	// engine_id (^$|[1-9][0-9]*), port (1024-65535), sampling_rate (empty is
	// the "unset" form) and version (5|9|10) exclude 0 on the wire, so null
	// remains the correct state for them. sampling_mode (oneof) and server
	// (non-empty, non-dot-terminated) exclude "", so null stays correct there.
	d.EngineID = ut.Int64OrNull(model.EngineID)
	d.ExportFrequency = types.Int64Value(int64(model.ExportFrequency))
	d.Port = ut.Int64OrNull(model.Port)
	d.RefreshRate = types.Int64Value(int64(model.RefreshRate))
	d.SamplingMode = ut.StringOrNull(model.SamplingMode)
	d.SamplingRate = ut.Int64OrNull(model.SamplingRate)
	d.Server = ut.StringOrNull(model.Server)
	d.Version = ut.Int64OrNull(model.Version)
	networkIDs, listDiags := types.ListValueFrom(ctx, types.StringType, model.NetworkIDs)
	diags.Append(listDiags...)
	d.NetworkIDs = networkIDs

	return diags
}

// PrepareUpdate keeps the controller's current value for booleans the plan
// leaves unknown, so an update that changes only the collector address does
// not silently disable export or the automatic engine ID.
func (d *netflowModel) PrepareUpdate(_ context.Context, prior base.ResourceModel) diag.Diagnostics {
	previous, ok := prior.(*netflowModel)
	if !ok {
		return diag.Diagnostics{diag.NewErrorDiagnostic(
			"Cannot prepare update",
			"Prior state is not *unifi.SettingNetflow",
		)}
	}
	if !ut.IsDefined(d.AutoEngineIDEnabled) {
		d.AutoEngineIDEnabled = previous.AutoEngineIDEnabled
	}
	if !ut.IsDefined(d.Enabled) {
		d.Enabled = previous.Enabled
	}
	return nil
}

// PrepareCreate adopts the controller's booleans when the configuration omits
// them; explicit configuration always wins.
func (d *netflowModel) PrepareCreate(_ context.Context, current interface{}) diag.Diagnostics {
	live, ok := current.(*unifi.SettingNetflow)
	if !ok {
		return diag.Diagnostics{diag.NewErrorDiagnostic(
			"Cannot prepare create",
			"Existing settings are not *unifi.SettingNetflow",
		)}
	}
	if !ut.IsDefined(d.Enabled) {
		d.Enabled = types.BoolValue(live.Enabled)
	}
	if !ut.IsDefined(d.AutoEngineIDEnabled) {
		d.AutoEngineIDEnabled = types.BoolValue(live.AutoEngineIDEnabled)
	}
	return nil
}

var (
	_ base.ResourceModel               = &netflowModel{}
	_ base.UpdatePreparer              = &netflowModel{}
	_ base.CreatePreparer              = &netflowModel{}
	_ resource.Resource                = &netflowResource{}
	_ resource.ResourceWithConfigure   = &netflowResource{}
	_ resource.ResourceWithImportState = &netflowResource{}
)

type netflowResource struct {
	*base.GenericResource[*netflowModel]
}

func (r *netflowResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_setting_netflow` resource manages NetFlow/IPFIX export settings for a UniFi site. " +
			"When enabled, the gateway exports flow records to the configured `server`.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"auto_engine_id_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the controller derives the flow engine ID automatically.",
				Optional:            true,
				Computed:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether NetFlow/IPFIX export is enabled.",
				Optional:            true,
				Computed:            true,
			},
			"engine_id": schema.Int64Attribute{
				MarkdownDescription: "Flow engine ID sent in exported records. Ignored when `auto_engine_id_enabled` is true.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"export_frequency": schema.Int64Attribute{
				MarkdownDescription: "Export interval in seconds.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"network_ids": schema.ListAttribute{
				MarkdownDescription: "Networks whose traffic is exported. The controller requires at least one network when `enabled` is true.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
			},
			"port": schema.Int64Attribute{
				MarkdownDescription: "Collector UDP port. Defaults to `2055` on the controller.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(1024, 65535),
				},
			},
			"refresh_rate": schema.Int64Attribute{
				MarkdownDescription: "Template refresh rate in packets or seconds, as interpreted by the controller. The API omits `0`, so `0` is not a valid value.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"sampling_mode": schema.StringAttribute{
				MarkdownDescription: "Flow sampling mode. One of `off`, `hash`, `random` or `deterministic`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("off", "hash", "random", "deterministic"),
				},
			},
			"sampling_rate": schema.Int64Attribute{
				MarkdownDescription: "Sampling rate applied when `sampling_mode` is not `off`. Valid range is `2`-`16383`; the controller rejects `1`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(2, 16383),
				},
			},
			"server": schema.StringAttribute{
				MarkdownDescription: "Collector hostname or IPv4 address that receives the flow records.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.Any(validators.Hostname(), validators.IPv4()),
				},
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: "Export protocol version. One of `5`, `9` or `10` (IPFIX).",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.OneOf(5, 9, 10),
				},
			},
		},
	}
}

// NewNetflowResource creates a new instance of the NetFlow settings resource.
func NewNetflowResource() resource.Resource {
	r := &netflowResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_netflow",
		func() *netflowModel { return &netflowModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingNetflow(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			b, _ := body.(*unifi.SettingNetflow)
			return client.UpdateSettingNetflow(ctx, site, b)
		},
	)
	// The netflow setting is a site singleton, so a first apply adopts the
	// controller's existing export settings for attributes the config omits.
	r.Handlers.ReadBeforeCreate = true
	return r
}
