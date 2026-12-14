package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func guestAccessWithPortal(t *testing.T, pc portalCustomizationModel) *unifi.SettingGuestAccess {
	t.Helper()
	ctx := context.Background()
	pc.Languages = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("en")})
	portal, diags := types.ObjectValueFrom(ctx, (&portalCustomizationModel{}).AttributeTypes(), pc)
	require.False(t, diags.HasError(), diags)

	model := guestAccessModel{PortalCustomization: portal}
	out, diags := model.AsUnifiModel(ctx)
	require.False(t, diags.HasError(), diags)
	return out.(*unifi.SettingGuestAccess)
}

func TestGuestAccessModel_AsUnifiModel_LogoEnabled(t *testing.T) {
	t.Parallel()

	withLogo := guestAccessWithPortal(t, portalCustomizationModel{LogoFileID: types.StringValue("logo-file-id")})
	assert.True(t, withLogo.PortalCustomizedLogoEnabled)
	assert.Equal(t, "logo-file-id", withLogo.PortalCustomizedLogoFilename)

	withoutLogo := guestAccessWithPortal(t, portalCustomizationModel{LogoFileID: types.StringValue("")})
	assert.False(t, withoutLogo.PortalCustomizedLogoEnabled)
}

func TestGuestAccessModel_AsUnifiModel_BgImageEnabled(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		bgType  string
		fileID  string
		enabled bool
	}{
		{"image with a file", "image", "bg-file-id", true},
		{"image without a file", "image", "", false},
		{"color with a file", "color", "bg-file-id", false},
		{"gallery with a file", "gallery", "bg-file-id", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := guestAccessWithPortal(t, portalCustomizationModel{
				BgType:        types.StringValue(c.bgType),
				BgImageFileID: types.StringValue(c.fileID),
			})
			assert.Equal(t, c.enabled, got.PortalCustomizedBgImageEnabled)
		})
	}
}

func portalAfterMerge(t *testing.T, api *unifi.SettingGuestAccess) portalCustomizationModel {
	t.Helper()
	ctx := context.Background()
	api.PortalCustomizedLanguages = []string{"en"}
	var model guestAccessModel
	diags := model.Merge(ctx, api)
	require.False(t, diags.HasError(), diags)

	var pc portalCustomizationModel
	diags = model.PortalCustomization.As(ctx, &pc, basetypes.ObjectAsOptions{})
	require.False(t, diags.HasError(), diags)
	return pc
}

func TestGuestAccessModel_Merge_LogoFileIDFollowsFlag(t *testing.T) {
	t.Parallel()

	shown := portalAfterMerge(t, &unifi.SettingGuestAccess{
		PortalCustomizedLogoFilename: "logo-file-id",
		PortalCustomizedLogoEnabled:  true,
	})
	assert.Equal(t, "logo-file-id", shown.LogoFileID.ValueString())

	// Left off by older provider versions or outside Terraform: reads back as no logo, so a configured
	// logo_file_id plans an update that turns it on.
	hidden := portalAfterMerge(t, &unifi.SettingGuestAccess{
		PortalCustomizedLogoFilename: "logo-file-id",
		PortalCustomizedLogoEnabled:  false,
	})
	assert.Equal(t, "", hidden.LogoFileID.ValueString())
}

func TestGuestAccessModel_Merge_BgImageFileIDFollowsFlag(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		bgType  string
		enabled bool
		want    string
	}{
		{"image shown", "image", true, "bg-file-id"},
		{"image not shown", "image", false, ""},
		{"color keeps its file", "color", false, "bg-file-id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := portalAfterMerge(t, &unifi.SettingGuestAccess{
				PortalCustomizedBgType:          c.bgType,
				PortalCustomizedBgImageFilename: "bg-file-id",
				PortalCustomizedBgImageEnabled:  c.enabled,
			})
			assert.Equal(t, c.want, got.BgImageFileID.ValueString())
		})
	}
}
