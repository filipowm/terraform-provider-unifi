package vpn

import (
	"context"
	"fmt"
	"strings"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"
)

// A peer's ID in state is "<network_id>/<peer_id>": UniFi lists and writes peers per WireGuard server network only.
func splitPeerID(id string) (string, string, error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid WireGuard peer ID %q: expected <network_id>/<peer_id>", id)
	}
	return parts[0], parts[1], nil
}

type wireguardPeerModel struct {
	base.Model
	NetworkID     types.String `tfsdk:"network_id"`
	Name          types.String `tfsdk:"name"`
	InterfaceIP   types.String `tfsdk:"interface_ip"`
	InterfaceIPV6 types.String `tfsdk:"interface_ipv6"`
	PublicKey     types.String `tfsdk:"public_key"`
	PresharedKey  types.String `tfsdk:"preshared_key"`
	AllowedIPs    types.List   `tfsdk:"allowed_ips"`
}

func (m *wireguardPeerModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	peerID := ""
	if id := m.ID.ValueString(); id != "" {
		_, p, err := splitPeerID(id)
		if err != nil {
			diags.AddError("Invalid ID", err.Error())
			return nil, diags
		}
		peerID = p
	}
	allowed := []string{}
	if ut.IsDefined(m.AllowedIPs) {
		diags.Append(ut.ListElementsAs(ctx, m.AllowedIPs, &allowed)...)
	}
	return &unifi.WireguardPeer{
		ID:            peerID,
		NetworkID:     m.NetworkID.ValueString(),
		Name:          m.Name.ValueString(),
		InterfaceIP:   m.InterfaceIP.ValueString(),
		InterfaceIPV6: m.InterfaceIPV6.ValueString(),
		PublicKey:     m.PublicKey.ValueString(),
		PresharedKey:  m.PresharedKey.ValueString(),
		AllowedIPs:    allowed,
	}, diags
}

func (m *wireguardPeerModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	p, ok := other.(*unifi.WireguardPeer)
	if !ok {
		diags.AddError("Invalid model type", "Expected *unifi.WireguardPeer")
		return diags
	}
	m.ID = types.StringValue(p.NetworkID + "/" + p.ID)
	m.NetworkID = types.StringValue(p.NetworkID)
	m.Name = types.StringValue(p.Name)
	m.InterfaceIP = ut.StringOrNull(p.InterfaceIP)
	m.InterfaceIPV6 = ut.StringOrNull(p.InterfaceIPV6)
	m.PublicKey = types.StringValue(p.PublicKey)
	// The controller does not return the pre-shared key: keep what is configured.
	if p.PresharedKey != "" {
		m.PresharedKey = types.StringValue(p.PresharedKey)
	}
	allowed, d := types.ListValueFrom(ctx, types.StringType, p.AllowedIPs)
	diags.Append(d...)
	if p.AllowedIPs == nil {
		allowed, d = types.ListValueFrom(ctx, types.StringType, []string{})
		diags.Append(d...)
	}
	m.AllowedIPs = allowed
	return diags
}

var (
	_ resource.Resource                = &wireguardPeerResource{}
	_ resource.ResourceWithConfigure   = &wireguardPeerResource{}
	_ resource.ResourceWithImportState = &wireguardPeerResource{}
	_ base.Resource                    = &wireguardPeerResource{}
)

type wireguardPeerResource struct {
	*base.GenericResource[*wireguardPeerModel]
}

func NewWireguardPeerResource() resource.Resource {
	return &wireguardPeerResource{
		GenericResource: base.NewGenericResource(
			"unifi_wireguard_peer",
			func() *wireguardPeerModel { return &wireguardPeerModel{} },
			base.ResourceFunctions{
				Read: func(ctx context.Context, client *base.Client, site, id string) (interface{}, error) {
					networkID, peerID, err := splitPeerID(id)
					if err != nil {
						return nil, err
					}
					return client.GetWireguardPeer(ctx, site, networkID, peerID)
				},
				Create: func(ctx context.Context, client *base.Client, site string, model interface{}) (interface{}, error) {
					p, _ := model.(*unifi.WireguardPeer)
					return client.CreateWireguardPeer(ctx, site, p.NetworkID, p)
				},
				Update: func(ctx context.Context, client *base.Client, site string, model interface{}) (interface{}, error) {
					p, _ := model.(*unifi.WireguardPeer)
					return client.UpdateWireguardPeer(ctx, site, p.NetworkID, p)
				},
				Delete: func(ctx context.Context, client *base.Client, site, id string) error {
					networkID, peerID, err := splitPeerID(id)
					if err != nil {
						return err
					}
					return client.DeleteWireguardPeer(ctx, site, networkID, peerID)
				},
			},
		),
	}
}

func (r *wireguardPeerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_wireguard_peer` resource manages a peer (a \"client\" in the UniFi UI) of a WireGuard " +
			"VPN server: a `unifi_network` with `purpose` `remote-user-vpn` and `vpn_type` `wireguard-server`.\n\n" +
			"The ID is `<network_id>/<peer_id>`; import with `<site>:<network_id>/<peer_id>`.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"network_id": schema.StringAttribute{
				MarkdownDescription: "ID of the WireGuard server network the peer belongs to.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the peer.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"interface_ip": schema.StringAttribute{
				MarkdownDescription: "The peer's IPv4 address inside the VPN. When not set, UniFi assigns one.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{validators.IPv4()},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"interface_ipv6": schema.StringAttribute{
				MarkdownDescription: "The peer's IPv6 address inside the VPN. When not set, UniFi assigns one.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "The peer's WireGuard public key.",
				Required:            true,
			},
			"preshared_key": schema.StringAttribute{
				MarkdownDescription: "An optional WireGuard pre-shared key. UniFi does not return it, so it is not read back.",
				Optional:            true,
				Sensitive:           true,
			},
			"allowed_ips": schema.ListAttribute{
				MarkdownDescription: "Extra networks (CIDR) routed to this peer, beyond its VPN address.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Validators:          []validator.List{listvalidator.ValueStringsAre(validators.CIDR())},
			},
		},
	}
}
