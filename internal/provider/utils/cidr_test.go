package utils

import (
	"testing"
)

func TestCIDRValidate(t *testing.T) {
	for _, c := range []struct {
		expectedError string
		cidr          string
	}{
		{"invalid CIDR address: ", ""},
		{"invalid CIDR address: abc", "abc"},
		{"invalid CIDR address: 192.1.2.3", "192.1.2.3"},
		{"invalid CIDR address: 500.1.2.3/20", "500.1.2.3/20"},
		{"invalid CIDR address: 192.1.2.3/500", "192.1.2.3/500"},

		{"", "192.1.2.1/20"},
	} {
		t.Run(c.cidr, func(t *testing.T) {
			_, actualErrs := CidrValidate(c.cidr, "key")
			switch len(actualErrs) {
			case 0:
				if c.expectedError != "" {
					t.Fatalf("expected no error, got %d: %#v", len(actualErrs), actualErrs)
				}
			case 1:
				actualErr := actualErrs[0].Error()
				if actualErr != c.expectedError {
					t.Fatalf("expected %q, got %q", c.expectedError, actualErr)
				}
			default:
				t.Fatalf("expected 0 or 1 errors, got %d: %#v", len(actualErrs), actualErrs)
			}
		})
	}
}

func TestGatewayCidr(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"192.168.99.0/24", "192.168.99.1/24"},     // network address: default gateway .1
		{"192.168.99.1/24", "192.168.99.1/24"},     // explicit .1
		{"192.168.99.254/24", "192.168.99.254/24"}, // explicit gateway keeps its host bits
		{"10.0.0.0/16", "10.0.0.1/16"},
		{"10.0.5.10/16", "10.0.5.10/16"},
		{"10.2.0.2/32", "10.2.0.2/32"}, // /31 and /32 are host addresses, unchanged
		{"10.2.0.0/32", "10.2.0.0/32"},
		{"abc", ""},
	} {
		t.Run(c.in, func(t *testing.T) {
			if got := GatewayCidr(c.in); got != c.want {
				t.Fatalf("GatewayCidr(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestGatewayCidrForState(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"192.168.99.1/24", "192.168.99.0/24"},     // default gateway reads back as the network address
		{"192.168.99.254/24", "192.168.99.254/24"}, // any other gateway keeps its host bits
		{"10.0.5.10/16", "10.0.5.10/16"},
		{"10.0.0.1/16", "10.0.0.0/16"},
		{"10.2.0.2/32", "10.2.0.2/32"},
		{"", ""},
	} {
		t.Run(c.in, func(t *testing.T) {
			if got := GatewayCidrForState(c.in); got != c.want {
				t.Fatalf("GatewayCidrForState(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestGatewayCidrDiffSuppress(t *testing.T) {
	for _, c := range []struct {
		old, new string
		suppress bool
	}{
		{"192.168.99.0/24", "192.168.99.1/24", true}, // same gateway, two spellings
		{"192.168.99.0/24", "192.168.99.0/24", true},
		{"192.168.99.254/24", "192.168.99.254/24", true},
		{"192.168.99.254/24", "192.168.99.0/24", false}, // gateway .254 vs .1 must show a diff
		{"192.168.99.254/24", "192.168.99.1/24", false},
		{"192.168.99.0/24", "192.168.98.0/24", false},
		{"192.168.99.0/24", "192.168.99.0/25", false},
		{"", "192.168.99.0/24", false},
	} {
		t.Run(c.old+"->"+c.new, func(t *testing.T) {
			if got := GatewayCidrDiffSuppress("subnet", c.old, c.new, nil); got != c.suppress {
				t.Fatalf("GatewayCidrDiffSuppress(%q, %q) = %v, want %v", c.old, c.new, got, c.suppress)
			}
		})
	}
}
