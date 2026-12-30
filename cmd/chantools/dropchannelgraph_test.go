package main

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/wire"
	"github.com/lightningnetwork/lnd/keychain"
	"github.com/lightningnetwork/lnd/lnwire"
	"github.com/lightningnetwork/lnd/netann"
	"github.com/stretchr/testify/require"
)

// TestNewChanAnnouncementHTLCLimits checks that restored channel policies use
// lnd's default minimum HTLC and cap the maximum HTLC at the channel capacity.
func TestNewChanAnnouncementHTLCLimits(t *testing.T) {
	_, local := btcec.PrivKeyFromBytes(
		append(make([]byte, 31), 1),
	)
	_, remote := btcec.PrivKeyFromBytes(
		append(make([]byte, 31), 2),
	)

	tests := []struct {
		name     string
		minHTLC  lnwire.MilliSatoshi
		wantMin  lnwire.MilliSatoshi
		maxHTLC  lnwire.MilliSatoshi
		capacity btcutil.Amount
		wantMax  lnwire.MilliSatoshi
	}{
		{
			name:     "maximum above capacity",
			minHTLC:  1,
			wantMin:  1000,
			maxHTLC:  20000000000,
			capacity: 1000000,
			wantMax:  1000000000,
		},
		{
			name:     "maximum equal to capacity",
			minHTLC:  1000,
			wantMin:  1000,
			maxHTLC:  1000000000,
			capacity: 1000000,
			wantMax:  1000000000,
		},
		{
			name:     "maximum below capacity",
			minHTLC:  2000,
			wantMin:  2000,
			maxHTLC:  500000000,
			capacity: 1000000,
			wantMax:  500000000,
		},
	}

	directions := []struct {
		name          string
		local, remote *btcec.PublicKey
	}{
		{
			name:   "first direction",
			local:  local,
			remote: remote,
		},
		{
			name:   "opposite direction",
			local:  remote,
			remote: local,
		},
	}
	require.NotZero(t, bytes.Compare(
		local.SerializeCompressed(), remote.SerializeCompressed(),
	))

	for _, tc := range tests {
		for _, dir := range directions {
			t.Run(tc.name+"/"+dir.name, func(t *testing.T) {
				edge, policy, err := newChanAnnouncement(
					dir.local, dir.remote,
					&keychain.KeyDescriptor{
						PubKey: dir.local,
					},
					dir.remote, lnwire.ShortChannelID{},
					tc.minHTLC, tc.maxHTLC, tc.capacity,
					wire.OutPoint{},
				)
				require.NoError(t, err)
				require.Equal(t, tc.wantMin, policy.MinHTLC)
				require.Equal(t, tc.wantMax, policy.MaxHTLC)

				update := netann.UnsignedChannelUpdateFromEdge(
					edge, policy,
				)
				require.NoError(
					t, netann.ValidateChannelUpdateFields(
						tc.capacity, update,
					),
				)
				require.Equal(
					t, tc.wantMin, update.HtlcMinimumMsat,
				)
				require.Equal(
					t, tc.wantMax, update.HtlcMaximumMsat,
				)
			})
		}
	}
}
