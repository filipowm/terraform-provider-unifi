package settings

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func rsyslogdConfig(t *testing.T, values map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	var resp resource.SchemaResponse
	(&rsyslogdResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError())
	objType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	attrs := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		if v, ok := values[name]; ok {
			attrs[name] = v
		} else {
			attrs[name] = tftypes.NewValue(typ, nil)
		}
	}
	return tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, attrs)}
}

func TestRsyslogdRemoteServerValidator(t *testing.T) {
	t.Parallel()
	b := func(v bool) tftypes.Value { return tftypes.NewValue(tftypes.Bool, v) }
	s := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	for name, tc := range map[string]struct {
		values    map[string]tftypes.Value
		wantError bool
	}{
		"disabled":                        {map[string]tftypes.Value{"enabled": b(false)}, false},
		"enabled, unknown":                {map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)}, false},
		"enabled, this controller only":   {map[string]tftypes.Value{"enabled": b(true), "this_controller": b(true), "log_all_contents": b(true)}, false},
		"enabled, remote with all":        {map[string]tftypes.Value{"enabled": b(true), "ip": s("10.0.0.5"), "log_all_contents": b(true)}, false},
		"enabled, remote without ip":      {map[string]tftypes.Value{"enabled": b(true), "log_all_contents": b(true)}, true},
		"enabled, remote without content": {map[string]tftypes.Value{"enabled": b(true), "ip": s("10.0.0.5")}, true},
		"enabled, remote, all false":      {map[string]tftypes.Value{"enabled": b(true), "ip": s("10.0.0.5"), "log_all_contents": b(false)}, true},
		"enabled, remote, all unknown":    {map[string]tftypes.Value{"enabled": b(true), "ip": s("10.0.0.5"), "log_all_contents": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)}, false},
		"enabled, all unknown, no ip":     {map[string]tftypes.Value{"enabled": b(true), "log_all_contents": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var resp resource.ValidateConfigResponse
			rsyslogdRemoteServerValidator{}.ValidateResource(context.Background(),
				resource.ValidateConfigRequest{Config: rsyslogdConfig(t, tc.values)}, &resp)
			assert.Equal(t, tc.wantError, resp.Diagnostics.HasError(), resp.Diagnostics)
		})
	}
}
