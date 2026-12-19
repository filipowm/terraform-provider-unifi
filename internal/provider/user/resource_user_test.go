package user

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	ctymsgpack "github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfiguredVirtualNetworkOverrideID(t *testing.T) {
	t.Parallel()
	obj := func(v cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"virtual_network_override_id": v})
	}
	for name, tc := range map[string]struct {
		config  cty.Value
		wantID  string
		wantSet bool
	}{
		"null config":    {cty.NullVal(cty.Object(map[string]cty.Type{"virtual_network_override_id": cty.String})), "", false},
		"omitted":        {obj(cty.NullVal(cty.String)), "", false},
		"unknown":        {obj(cty.UnknownVal(cty.String)), "", true},
		"empty string":   {obj(cty.StringVal("")), "", true},
		"network set":    {obj(cty.StringVal("net1")), "net1", true},
		"unknown config": {cty.UnknownVal(cty.Object(map[string]cty.Type{"virtual_network_override_id": cty.String})), "", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			id, set := configuredVirtualNetworkOverrideID(tc.config)
			assert.Equal(t, tc.wantID, id)
			assert.Equal(t, tc.wantSet, set)
		})
	}
}

// TestResourceUserPlanVirtualNetworkOverride plans through the SDK's gRPC server, where an empty string in an
// Optional+Computed attribute is otherwise read as "not set".
func TestResourceUserPlanVirtualNetworkOverride(t *testing.T) {
	t.Parallel()
	r := ResourceUser()
	srv := schema.NewGRPCProviderServer(&schema.Provider{ResourcesMap: map[string]*schema.Resource{"unifi_user": r}})
	ty := r.CoreConfigSchema().ImpliedType()
	value := func(t *testing.T, vals map[string]cty.Value) cty.Value {
		t.Helper()
		m := map[string]cty.Value{}
		for n, at := range ty.AttributeTypes() {
			if v, ok := vals[n]; ok {
				m[n] = v
			} else {
				m[n] = cty.NullVal(at)
			}
		}
		return cty.ObjectVal(m)
	}
	encode := func(t *testing.T, v cty.Value) *tfprotov5.DynamicValue {
		t.Helper()
		b, err := ctymsgpack.Marshal(v, ty)
		require.NoError(t, err)
		return &tfprotov5.DynamicValue{MsgPack: b}
	}
	mac := cty.StringVal("aa:bb:cc:dd:ee:ff")
	for name, tc := range map[string]struct {
		prior   string
		config  cty.Value
		planned cty.Value
	}{
		"empty string turns the override off": {"net1", cty.StringVal(""), cty.UnknownVal(cty.String)},
		"omitted keeps the override":          {"net1", cty.NullVal(cty.String), cty.StringVal("net1")},
		"unchanged network":                   {"net1", cty.StringVal("net1"), cty.StringVal("net1")},
		"changed network":                     {"net1", cty.StringVal("net2"), cty.StringVal("net2")},
		"already off":                         {"", cty.StringVal(""), cty.StringVal("")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := map[string]cty.Value{
				"id": cty.StringVal("u1"), "mac": mac, "site": cty.StringVal("default"),
				"allow_existing": cty.True, "skip_forget_on_destroy": cty.False,
				"virtual_network_override_id": cty.StringVal(tc.prior),
			}
			config := value(t, map[string]cty.Value{"mac": mac, "virtual_network_override_id": tc.config})
			proposed := map[string]cty.Value{}
			for k, v := range state {
				proposed[k] = v
			}
			if !tc.config.IsNull() {
				proposed["virtual_network_override_id"] = tc.config
			}
			resp, err := srv.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "unifi_user",
				PriorState:       encode(t, value(t, state)),
				Config:           encode(t, config),
				ProposedNewState: encode(t, value(t, proposed)),
			})
			require.NoError(t, err)
			require.Empty(t, resp.Diagnostics)
			planned, err := ctymsgpack.Unmarshal(resp.PlannedState.MsgPack, ty)
			require.NoError(t, err)
			assert.True(t, tc.planned.RawEquals(planned.GetAttr("virtual_network_override_id")),
				"planned %#v, want %#v", planned.GetAttr("virtual_network_override_id"), tc.planned)
		})
	}
}
