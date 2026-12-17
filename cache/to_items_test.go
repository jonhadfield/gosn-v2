package cache

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/common"
	"github.com/jonhadfield/gosn-v2/session"
	"github.com/stretchr/testify/require"
)

func TestToItemsSkipsMissingEncItemKey(t *testing.T) {
	t.Parallel()

	items := Items{
		{
			UUID:        "missing-key",
			ContentType: common.SNItemTypeNote,
			Content:     "004:deadbeef:ciphertext:auth",
			EncItemKey:  "",
			ItemsKeyID:  "ik-1",
		},
		{
			UUID:        "legacy-003",
			ContentType: common.SNItemTypeNote,
			Content:     "003:deadbeef:ciphertext:auth",
			EncItemKey:  "003:nonce:key:auth",
			ItemsKeyID:  "ik-1",
		},
		{
			UUID:        "deleted",
			ContentType: common.SNItemTypeNote,
			Content:     "004:deadbeef:ciphertext:auth",
			EncItemKey:  "004:nonce:key:auth",
			ItemsKeyID:  "ik-1",
			Deleted:     true,
		},
	}

	got, err := items.ToItems(&Session{Session: &session.Session{}})
	require.NoError(t, err)
	require.Empty(t, got)
}
