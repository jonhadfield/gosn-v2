package items

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTagContentStubAccessors(t *testing.T) {
	var tc TagContent
	require.False(t, tc.GetActive())
	require.Empty(t, tc.GetName())
	require.Empty(t, tc.GetText())
	require.Nil(t, tc.GetItemAssociations())
	require.Nil(t, tc.GetItemDisassociations())
}
