package contentfilter

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentFilterModelRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	in := &unifi.ContentFilter{
		ID: "f1", Name: "Ad blocker", Enabled: true, Categories: []string{"ADVERTISEMENT"},
		NetworkIDs: []string{"n1", "n2"}, Schedule: unifi.ContentFilterSchedule{Mode: "ALWAYS"},
	}
	m := &contentFilterModel{}
	require.False(t, m.Merge(ctx, in).HasError())
	assert.Empty(t, m.ClientMACs.Elements(), "a missing list is an empty set")

	out, diags := m.AsUnifiModel(ctx)
	require.False(t, diags.HasError())
	f, ok := out.(*unifi.ContentFilter)
	require.True(t, ok)
	assert.Equal(t, "f1", f.ID)
	assert.Equal(t, []string{"ADVERTISEMENT"}, f.Categories)
	assert.ElementsMatch(t, []string{"n1", "n2"}, f.NetworkIDs)
	assert.Equal(t, []string{}, f.ClientMACs, "empty lists are sent as [], not null")
	assert.Equal(t, "ALWAYS", f.Schedule.Mode)
}
