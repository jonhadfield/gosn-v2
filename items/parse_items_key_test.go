package items

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/common"
	"github.com/stretchr/testify/require"
)

func TestParseItemRejectsItemsKey(t *testing.T) {
	t.Parallel()

	got, err := ParseItem(DecryptedItem{
		UUID:        "ik-1",
		ContentType: common.SNItemTypeItemsKey,
		Content:     `{"itemsKey":"abc","isDefault":true,"version":"004"}`,
	})
	require.Error(t, err)
	require.Nil(t, got)
	require.Contains(t, err.Error(), "DecryptAndParseItemsKeys")
}

func TestDecryptedItemsParseSkipsItemsKey(t *testing.T) {
	t.Parallel()

	di := DecryptedItems{
		{
			UUID:        "ik-1",
			ContentType: common.SNItemTypeItemsKey,
			Content:     `{"itemsKey":"abc","isDefault":true,"version":"004"}`,
		},
		{
			UUID:        "note-1",
			ContentType: common.SNItemTypeNote,
			Content:     `{"title":"hello","text":"world","references":[],"appData":{"org.standardnotes.sn":{"client_updated_at":"2020-01-01T00:00:00.000Z"}}}`,
			Deleted:     true, // deleted notes parse without content
		},
	}

	parsed, err := di.Parse()
	require.NoError(t, err)
	require.Len(t, parsed, 1)
	require.Equal(t, "note-1", parsed[0].GetUUID())
	require.Equal(t, common.SNItemTypeNote, parsed[0].GetContentType())
}
