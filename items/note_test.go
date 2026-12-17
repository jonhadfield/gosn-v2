package items

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoteContentGetTrashed(t *testing.T) {
	var nc NoteContent
	require.False(t, nc.GetTrashed())

	nc.SetTrashed(false)
	require.False(t, nc.GetTrashed())

	nc.SetTrashed(true)
	require.True(t, nc.GetTrashed())
}

func TestNoteContentStubAccessors(t *testing.T) {
	var nc NoteContent
	require.False(t, nc.GetActive())
	require.Empty(t, nc.GetName())
	require.Empty(t, nc.AddItemAssociations())
	require.Nil(t, nc.GetItemAssociations())
	require.Nil(t, nc.GetItemDisassociations())
}
