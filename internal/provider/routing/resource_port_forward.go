package routing

import (
	"context"
	"errors"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/utils"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

func ResourcePortForward() *schema.Resource {
	return &schema.Resource{
		Description: "The `unifi_port_forward` resource manages port forwarding rules on UniFi controllers.\n\n" +
			"Port forwarding allows external traffic to reach services hosted on your internal network by mapping external ports to internal IP addresses and ports. " +
			"This is commonly used for:\n" +
			"  * Hosting web servers, game servers, or other services\n" +
			"  * Remote access to internal services\n" +
			"  * Application-specific requirements\n\n" +
			"Each rule can be configured with source IP restrictions, protocol selection, and logging options for enhanced security and monitoring.",

		CreateContext: resourcePortForwardCreate,
		ReadContext:   resourcePortForwardRead,
		UpdateContext: resourcePortForwardUpdate,
		DeleteContext: resourcePortForwardDelete,
		Importer: &schema.ResourceImporter{
			StateContext: base.ImportSiteAndID,
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Description: "The unique identifier of the port forwarding rule in the UniFi controller.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"site": {
				Description: "The name of the UniFi site where the port forwarding rule should be created. If not specified, the default site will be used.",
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
				ForceNew:    true,
			},
			"dst_port": {
				Description:  "The external port(s) that will be forwarded. Can be a single port (e.g., '80') or a port range (e.g., '8080:8090').",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.PortRangeV2,
			},
			// TODO: remove this, disabled rules should just be deleted.
			"enabled": {
				Description: "Specifies whether the port forwarding rule is enabled or not.",
				Type:        schema.TypeBool,
				Default:     true,
				Optional:    true,
				Deprecated: "This will attribute will be removed in a future release. Instead of disabling a " +
					"port forwarding rule you can remove it from your configuration.",
			},
			"fwd_ip": {
				Description:  "The internal IPv4 address of the device or service that will receive the forwarded traffic (e.g., '192.168.1.100').",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.IsIPv4Address,
			},
			"fwd_port": {
				Description:  "The internal port(s) that will receive the forwarded traffic. Can be a single port (e.g., '8080') or a port range (e.g., '8080:8090').",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.PortRangeV2,
			},
			"log": {
				Description: "Enable logging of traffic matching this port forwarding rule. Useful for monitoring and troubleshooting.",
				Type:        schema.TypeBool,
				Default:     false,
				Optional:    true,
			},
			"name": {
				Description: "A friendly name for the port forwarding rule to help identify its purpose (e.g., 'Web Server' or 'Game Server').",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"port_forward_interface": {
				Description: "The WAN interface to apply the port forwarding rule to. Valid values are:\n" +
					"  * `wan` - Primary WAN interface\n" +
					"  * `wan2` - Secondary WAN interface\n" +
					"  * `both` - Both WAN interfaces\n" +
					"  * `all` - All WAN interfaces, each with its own destination IP in `destination_ips`",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"wan", "wan2", "both", "all"}, false),
			},
			"destination_ips": {
				Description: "The destination IP per WAN interface, used with `port_forward_interface` `all`. " +
					"When not set, UniFi's own value is kept.",
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"interface": {
							Description: "The WAN interface, e.g. `wan` or `wan2`.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"destination_ip": {
							Description: "The destination IP on that interface, or `any`.",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "any",
							ValidateFunc: validation.Any(
								validation.StringInSlice([]string{"any"}, false),
								validation.IsIPv4Address,
							),
						},
					},
				},
			},
			"protocol": {
				Description: "The network protocol(s) this rule applies to. Valid values are:\n" +
					"  * `tcp_udp` - Both TCP and UDP (default)\n" +
					"  * `tcp` - TCP only\n" +
					"  * `udp` - UDP only",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "tcp_udp",
				ValidateFunc: validation.StringInSlice([]string{"tcp_udp", "tcp", "udp"}, false),
			},
			"src_ip": {
				Description: "The source IP address or network in CIDR notation that is allowed to use this port forward. Use 'any' to allow all source IPs. " +
					"Examples: '203.0.113.1' for a single IP, '203.0.113.0/24' for a network, or 'any' for all IPs.",
				Type:     schema.TypeString,
				Optional: true,
				Default:  "any",
				ValidateFunc: validation.Any(
					validation.StringInSlice([]string{"any"}, false),
					validation.IsIPv4Address,
					utils.CidrValidate,
				),
			},
		},
	}
}

func resourcePortForwardCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, ok := meta.(*base.Client)
	if !ok {
		return diag.Errorf("unexpected meta type: %T", meta)
	}

	req := resourcePortForwardGetResourceData(d)

	site, _ := d.Get("site").(string)
	if site == "" {
		site = c.Site
	}
	resp, err := c.CreatePortForward(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(resp.ID)

	return resourcePortForwardSetResourceData(resp, d, site)
}

func resourcePortForwardGetResourceData(d *schema.ResourceData) *unifi.PortForward {
	dstPort, _ := d.Get("dst_port").(string)
	enabled, _ := d.Get("enabled").(bool)
	fwd, _ := d.Get("fwd_ip").(string)
	fwdPort, _ := d.Get("fwd_port").(string)
	log, _ := d.Get("log").(bool)
	name, _ := d.Get("name").(string)
	pfwdInterface, _ := d.Get("port_forward_interface").(string)
	proto, _ := d.Get("protocol").(string)
	src, _ := d.Get("src_ip").(string)

	var destinationIPs []unifi.PortForwardDestinationIPs
	dips, _ := d.Get("destination_ips").([]interface{})
	for _, raw := range dips {
		m, _ := raw.(map[string]interface{})
		iface, _ := m["interface"].(string)
		ip, _ := m["destination_ip"].(string)
		destinationIPs = append(destinationIPs, unifi.PortForwardDestinationIPs{Interface: iface, DestinationIP: ip})
	}

	return &unifi.PortForward{
		DestinationIPs: destinationIPs,
		DstPort:        dstPort,
		Enabled:        enabled,
		Fwd:            fwd,
		FwdPort:        fwdPort,
		Log:            log,
		Name:           name,
		PfwdInterface:  pfwdInterface,
		Proto:          proto,
		Src:            src,
	}
}

func resourcePortForwardSetResourceData(resp *unifi.PortForward, d *schema.ResourceData, site string) diag.Diagnostics {
	if err := d.Set("site", site); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("dst_port", resp.DstPort); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("enabled", resp.Enabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("fwd_ip", resp.Fwd); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("fwd_port", resp.FwdPort); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("log", resp.Log); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("name", resp.Name); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("port_forward_interface", resp.PfwdInterface); err != nil {
		return diag.FromErr(err)
	}
	destinationIPs := make([]map[string]interface{}, 0, len(resp.DestinationIPs))
	for _, dip := range resp.DestinationIPs {
		destinationIPs = append(destinationIPs, map[string]interface{}{"interface": dip.Interface, "destination_ip": dip.DestinationIP})
	}
	if err := d.Set("destination_ips", destinationIPs); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("protocol", resp.Proto); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("src_ip", resp.Src); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourcePortForwardRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, ok := meta.(*base.Client)
	if !ok {
		return diag.Errorf("unexpected meta type: %T", meta)
	}

	id := d.Id()

	site, _ := d.Get("site").(string)
	if site == "" {
		site = c.Site
	}
	resp, err := c.GetPortForward(ctx, site, id)
	if errors.Is(err, unifi.ErrNotFound) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}

	return resourcePortForwardSetResourceData(resp, d, site)
}

func resourcePortForwardUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, ok := meta.(*base.Client)
	if !ok {
		return diag.Errorf("unexpected meta type: %T", meta)
	}

	req := resourcePortForwardGetResourceData(d)

	req.ID = d.Id()

	site, _ := d.Get("site").(string)
	if site == "" {
		site = c.Site
	}
	req.SiteID = site

	// go-unifi v1.9.2's updatePortForward converts a successful-but-empty PUT
	// response into unifi.ErrNotFound (see utils.ReReadOnUpdateNotFound / issue #98);
	// re-read to tell a spurious error from a genuine out-of-band deletion.
	resp, err := c.UpdatePortForward(ctx, site, req)
	resp, found, err := utils.ReReadOnUpdateNotFound(resp, err, func() (*unifi.PortForward, error) {
		return c.GetPortForward(ctx, site, req.ID)
	})
	if err != nil {
		return diag.FromErr(err)
	}
	if !found {
		d.SetId("")
		return nil
	}

	return resourcePortForwardSetResourceData(resp, d, site)
}

func resourcePortForwardDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, ok := meta.(*base.Client)
	if !ok {
		return diag.Errorf("unexpected meta type: %T", meta)
	}

	id := d.Id()

	site, _ := d.Get("site").(string)
	if site == "" {
		site = c.Site
	}

	err := c.DeletePortForward(ctx, site, id)
	return diag.FromErr(err)
}
