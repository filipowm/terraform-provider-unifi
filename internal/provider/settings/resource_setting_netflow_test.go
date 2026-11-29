package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSettingNetflow_AutoEngineIDEnabledUndefinedIsNotForceWritten covers the
// guard around auto_engine_id_enabled: AsUnifiModel writes the field only when
// the attribute is known and not null, like engine_id. The go-unifi field is a
// plain bool without omitempty, so a null attribute still serializes as false;
// the guard removes the explicit assignment, it cannot make the field absent.
// The reader-visible property is that a controller-reported true survives the
// Merge -> AsUnifiModel round trip, which the last subtest checks.
func TestSettingNetflow_AutoEngineIDEnabledUndefinedIsNotForceWritten(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	for name, value := range map[string]types.Bool{
		"null":    types.BoolNull(),
		"unknown": types.BoolUnknown(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			model := netflowModel{AutoEngineIDEnabled: value}
			wireValue, diags := model.AsUnifiModel(ctx)
			require.False(t, diags.HasError())
			wire, ok := wireValue.(*unifi.SettingNetflow)
			require.True(t, ok)
			// The guarded field keeps the struct zero value. The SDK tag has no
			// omitempty, so this is what a null attribute marshals to anyway.
			assert.False(t, wire.AutoEngineIDEnabled)
			// AsUnifiModel must not modify the model value.
			assert.Equal(t, value, model.AutoEngineIDEnabled)
		})
	}

	t.Run("controller true survives round trip", func(t *testing.T) {
		t.Parallel()
		model := netflowModel{}
		model.Merge(ctx, &unifi.SettingNetflow{AutoEngineIDEnabled: true})
		require.True(t, model.AutoEngineIDEnabled.ValueBool())

		wireValue, diags := model.AsUnifiModel(ctx)
		require.False(t, diags.HasError())
		wire, ok := wireValue.(*unifi.SettingNetflow)
		require.True(t, ok)
		assert.True(t, wire.AutoEngineIDEnabled)
	})
}

// TestSettingNetflow_MergePreservesZeroAndEmpty covers the fields whose wire
// value can legitimately be 0 or "". Fields with a go-unifi value constraint
// that excludes 0/"" still map to null, which is the absence form the schema
// asks for.
func TestSettingNetflow_MergePreservesZeroAndEmpty(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	wire := &unifi.SettingNetflow{
		ID:              "netflow-id",
		Enabled:         true,
		ExportFrequency: 0,
		RefreshRate:     0,
		EngineID:        0,
		Port:            0,
		SamplingRate:    0,
		Version:         0,
		SamplingMode:    "",
		Server:          "",
		NetworkIDs:      []string{"net-1"},
	}

	model := netflowModel{}
	diags := model.Merge(ctx, wire)
	require.False(t, diags.HasError())

	// No value constraint in the go-unifi struct: 0 is preserved, not nulled.
	assert.Equal(t, types.Int64Value(0), model.ExportFrequency)
	assert.Equal(t, types.Int64Value(0), model.RefreshRate)

	// Wire constraints exclude 0, so null is the faithful representation.
	assert.True(t, model.EngineID.IsNull(), "engine_id: regex requires 1..n")
	assert.True(t, model.Port.IsNull(), "port: regex starts at 1024")
	assert.True(t, model.SamplingRate.IsNull(), "sampling_rate: empty wire value means unset")
	assert.True(t, model.Version.IsNull(), "version: one of 5, 9, 10")

	// Wire constraints require a non-empty value for both strings.
	assert.True(t, model.SamplingMode.IsNull(), "sampling_mode: one of off/hash/random/deterministic")
	assert.True(t, model.Server.IsNull(), "server: non-empty, non-dot-terminated")

	// Round trip: Merge must not invent values on the way back out.
	roundTripped, roundTripDiags := model.AsUnifiModel(ctx)
	require.False(t, roundTripDiags.HasError())
	got, ok := roundTripped.(*unifi.SettingNetflow)
	require.True(t, ok)
	assert.Equal(t, 0, got.ExportFrequency)
	assert.Equal(t, 0, got.RefreshRate)
	assert.Equal(t, 0, got.EngineID)
	assert.Equal(t, 0, got.Port)
	assert.Equal(t, 0, got.SamplingRate)
	assert.Equal(t, "", got.SamplingMode)
	assert.Equal(t, "", got.Server)
	assert.Equal(t, []string{"net-1"}, got.NetworkIDs)
}

// TestSettingNetflow_SamplingRateValidator pins the controller's accepted
// range: 1 is rejected, 2 and the upper bound are accepted.
func TestSettingNetflow_SamplingRateValidator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var resp resource.SchemaResponse
	(&netflowResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["sampling_rate"].(schema.Int64Attribute)
	require.True(t, ok, "sampling_rate must be an Int64 attribute")
	require.NotEmpty(t, attr.Validators)

	validate := func(value int64) bool {
		var problems int
		for _, v := range attr.Validators {
			vresp := &validator.Int64Response{}
			v.ValidateInt64(ctx, validator.Int64Request{
				ConfigValue: types.Int64Value(value),
				Path:        path.Root("sampling_rate"),
			}, vresp)
			problems += len(vresp.Diagnostics)
		}
		return problems == 0
	}

	assert.False(t, validate(1), "controller rejects sampling_rate 1")
	assert.True(t, validate(2))
	assert.True(t, validate(16383))
	assert.False(t, validate(16384))
}

func TestSettingNetflow_PrepareUpdateKeepsUnknownBooleansFromState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	prior := &netflowModel{
		AutoEngineIDEnabled: types.BoolValue(true),
		Enabled:             types.BoolValue(true),
	}
	plan := &netflowModel{
		AutoEngineIDEnabled: types.BoolUnknown(),
		Enabled:             types.BoolUnknown(),
		Server:              types.StringValue("192.168.10.230"),
	}

	require.False(t, plan.PrepareUpdate(ctx, prior).HasError())
	assert.True(t, plan.AutoEngineIDEnabled.ValueBool())
	assert.True(t, plan.Enabled.ValueBool())

	wireValue, diags := plan.AsUnifiModel(ctx)
	require.False(t, diags.HasError())
	wire, ok := wireValue.(*unifi.SettingNetflow)
	require.True(t, ok)
	// A collector-only change must not disable export on the controller.
	assert.True(t, wire.Enabled)
	assert.True(t, wire.AutoEngineIDEnabled)
	assert.Equal(t, "192.168.10.230", wire.Server)
}

func TestSettingNetflow_PrepareUpdateKeepsPlannedBooleans(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	prior := &netflowModel{
		AutoEngineIDEnabled: types.BoolValue(true),
		Enabled:             types.BoolValue(true),
	}
	plan := &netflowModel{
		AutoEngineIDEnabled: types.BoolValue(false),
		Enabled:             types.BoolValue(false),
	}

	require.False(t, plan.PrepareUpdate(ctx, prior).HasError())
	assert.False(t, plan.AutoEngineIDEnabled.ValueBool())
	assert.False(t, plan.Enabled.ValueBool())
}

func TestSettingNetflow_PrepareCreateAdoptsExistingBooleans(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	live := &unifi.SettingNetflow{Enabled: true, AutoEngineIDEnabled: true}
	plan := &netflowModel{
		AutoEngineIDEnabled: types.BoolUnknown(),
		Enabled:             types.BoolUnknown(),
		Server:              types.StringValue("192.168.10.230"),
	}

	require.False(t, plan.PrepareCreate(ctx, live).HasError())
	assert.True(t, plan.Enabled.ValueBool())
	assert.True(t, plan.AutoEngineIDEnabled.ValueBool())

	wireValue, diags := plan.AsUnifiModel(ctx)
	require.False(t, diags.HasError())
	wire, ok := wireValue.(*unifi.SettingNetflow)
	require.True(t, ok)
	// First adoption must not disable a site that already exports.
	assert.True(t, wire.Enabled)
	assert.True(t, wire.AutoEngineIDEnabled)
}

func TestSettingNetflow_PrepareCreateKeepsExplicitConfiguration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	live := &unifi.SettingNetflow{Enabled: true, AutoEngineIDEnabled: true}
	plan := &netflowModel{
		AutoEngineIDEnabled: types.BoolValue(false),
		Enabled:             types.BoolValue(false),
	}

	require.False(t, plan.PrepareCreate(ctx, live).HasError())
	assert.False(t, plan.Enabled.ValueBool())
	assert.False(t, plan.AutoEngineIDEnabled.ValueBool())
}

func TestSettingNetflow_RefreshRateValidator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var resp resource.SchemaResponse
	(&netflowResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["refresh_rate"].(schema.Int64Attribute)
	require.True(t, ok, "refresh_rate must be an Int64 attribute")
	require.NotEmpty(t, attr.Validators)

	validate := func(value int64) bool {
		var problems int
		for _, v := range attr.Validators {
			vresp := &validator.Int64Response{}
			v.ValidateInt64(ctx, validator.Int64Request{
				ConfigValue: types.Int64Value(value),
				Path:        path.Root("refresh_rate"),
			}, vresp)
			problems += len(vresp.Diagnostics)
		}
		return problems == 0
	}

	// The API tag is omitempty, so 0 is never sent and cannot round-trip.
	assert.False(t, validate(0))
	assert.True(t, validate(1))
}
