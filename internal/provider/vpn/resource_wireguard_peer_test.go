package vpn

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitPeerID(t *testing.T) {
	t.Parallel()
	n, p, err := splitPeerID("net1/peer1")
	require.NoError(t, err)
	assert.Equal(t, "net1", n)
	assert.Equal(t, "peer1", p)
	for _, bad := range []string{"", "net1", "/peer1", "net1/"} {
		_, _, err := splitPeerID(bad)
		assert.Error(t, err, bad)
	}
}

func TestWireguardPeerModelRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := &wireguardPeerModel{PresharedKey: types.StringValue("psk")}
	require.False(t, m.Merge(ctx, &unifi.WireguardPeer{
		ID: "peer1", NetworkID: "net1", Name: "phone", InterfaceIP: "192.168.10.21", PublicKey: "pub",
	}).HasError())
	assert.Equal(t, "net1/peer1", m.ID.ValueString())
	assert.Equal(t, "psk", m.PresharedKey.ValueString(), "a pre-shared key UniFi does not return is kept")
	assert.True(t, m.InterfaceIPV6.IsNull())
	assert.Empty(t, m.AllowedIPs.Elements())

	out, diags := m.AsUnifiModel(ctx)
	require.False(t, diags.HasError())
	p, ok := out.(*unifi.WireguardPeer)
	require.True(t, ok)
	assert.Equal(t, "peer1", p.ID)
	assert.Equal(t, "net1", p.NetworkID)
	assert.Equal(t, []string{}, p.AllowedIPs)
}
