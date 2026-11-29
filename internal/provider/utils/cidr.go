package utils

import (
	"fmt"
	"net"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CidrValidate(raw interface{}, key string) ([]string, []error) {
	v, ok := raw.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected string, got %T", raw)}
	}

	_, _, err := net.ParseCIDR(v)
	if err != nil {
		return nil, []error{err}
	}

	return nil, nil
}

func CidrZeroBased(cidr string) string {
	_, cidrNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return ""
	}

	return cidrNet.String()
}

// CidrListZeroBased canonicalizes each CIDR in the list to its network address
// (see CidrZeroBased). An element that fails to parse is returned unchanged.
func CidrListZeroBased(cidrs []string) []string {
	out := make([]string, len(cidrs))
	for i, cidr := range cidrs {
		if canonical := CidrZeroBased(cidr); canonical != "" {
			out[i] = canonical
		} else {
			out[i] = cidr
		}
	}
	return out
}

// GatewayCidr returns the gateway address a LAN `subnet` value stands for, in CIDR form.
// A network address (192.168.1.0/24) keeps its long-standing meaning of "gateway .1"
// (192.168.1.1/24); any other host address (192.168.1.254/24) is the gateway itself and is
// returned unchanged. /31 and /32 have no network/gateway split and are returned as given.
// It returns "" for an invalid CIDR.
func GatewayCidr(cidr string) string {
	ip, cidrNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return ""
	}
	ones, bits := cidrNet.Mask.Size()
	if bits-ones <= 1 || !ip.Equal(cidrNet.IP) {
		return (&net.IPNet{IP: ip, Mask: cidrNet.Mask}).String()
	}
	gateway := &net.IPNet{IP: append(net.IP(nil), cidrNet.IP...), Mask: cidrNet.Mask}
	gateway.IP[len(gateway.IP)-1]++
	return gateway.String()
}

// GatewayCidrForState is the inverse of GatewayCidr for reading the controller's ip_subnet
// back into `subnet`: the default gateway (.1) reads back as the network address, so configs
// written as 192.168.1.0/24 see no diff, and any other gateway keeps its host bits so a
// change of gateway is visible in a plan.
func GatewayCidrForState(ipSubnet string) string {
	_, cidrNet, err := net.ParseCIDR(ipSubnet)
	if err != nil {
		return ipSubnet
	}
	if GatewayCidr(cidrNet.String()) == GatewayCidr(ipSubnet) {
		return cidrNet.String()
	}
	return GatewayCidr(ipSubnet)
}

// GatewayCidrDiffSuppress suppresses a `subnet` diff only when both values stand for the
// same gateway address and prefix (192.168.1.0/24 and 192.168.1.1/24), not merely the same
// network, so a gateway change (.1 to .254) is never hidden.
func GatewayCidrDiffSuppress(k, old, newValue string, d *schema.ResourceData) bool {
	oldGateway, newGateway := GatewayCidr(old), GatewayCidr(newValue)
	return oldGateway != "" && oldGateway == newGateway
}

func CidrDiffSuppress(k, old, newValue string, d *schema.ResourceData) bool {
	_, oldNet, err := net.ParseCIDR(old)
	if err != nil {
		return false
	}

	_, newNet, err := net.ParseCIDR(newValue)
	if err != nil {
		return false
	}

	return oldNet.String() == newNet.String()
}

// IsIPv4 checks if the provided address is a valid IPv4 address.
// It returns true if the address is a valid IPv4 address, false otherwise.
func IsIPv4(address string) bool {
	ip := net.ParseIP(address)
	return ip != nil && ip.To4() != nil
}

// IsIPv6 checks if the provided address is a valid IPv6 address.
// It returns true if the address is a valid IPv6 address, false otherwise.
func IsIPv6(address string) bool {
	// Handle zone index if present
	if idx := strings.Index(address, "%"); idx != -1 {
		address = address[:idx]
	}

	// Handle IPv4-mapped addresses
	isIPv4Mapped := strings.Contains(address, "::ffff:") && strings.Count(address, ".") == 3

	ip := net.ParseIP(address)
	if ip == nil || (!isIPv4Mapped && ip.To4() != nil) {
		return false
	}
	return true
}
