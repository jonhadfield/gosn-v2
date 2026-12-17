package items

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/common"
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

func TestTagContentEquals(t *testing.T) {
	t.Parallel()

	refA := ItemReference{UUID: "note-a", ContentType: common.SNItemTypeNote}
	refB := ItemReference{UUID: "note-b", ContentType: common.SNItemTypeNote}

	tests := []struct {
		name  string
		left  TagContent
		right TagContent
		want  bool
	}{
		{
			name:  "same title and no refs",
			left:  TagContent{Title: "animals"},
			right: TagContent{Title: "animals"},
			want:  true,
		},
		{
			name:  "different titles",
			left:  TagContent{Title: "animals"},
			right: TagContent{Title: "food"},
			want:  false,
		},
		{
			name:  "same refs different order",
			left:  TagContent{Title: "animals", ItemReferences: ItemReferences{refA, refB}},
			right: TagContent{Title: "animals", ItemReferences: ItemReferences{refB, refA}},
			want:  true,
		},
		{
			name:  "missing ref",
			left:  TagContent{Title: "animals", ItemReferences: ItemReferences{refA, refB}},
			right: TagContent{Title: "animals", ItemReferences: ItemReferences{refA}},
			want:  false,
		},
		{
			name:  "different ref",
			left:  TagContent{Title: "animals", ItemReferences: ItemReferences{refA}},
			right: TagContent{Title: "animals", ItemReferences: ItemReferences{refB}},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, tt.left.Equals(tt.right))
			require.Equal(t, tt.want, tt.right.Equals(tt.left))
		})
	}
}
