package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
