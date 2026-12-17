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

func TestTagEquals(t *testing.T) {
	t.Parallel()

	refA := ItemReference{UUID: "note-a", ContentType: common.SNItemTypeNote}
	refB := ItemReference{UUID: "note-b", ContentType: common.SNItemTypeNote}

	base := Tag{
		ItemCommon: ItemCommon{
			UUID:        "tag-1",
			ContentType: common.SNItemTypeTag,
		},
		Content: TagContent{
			Title:          "animals",
			ItemReferences: ItemReferences{refA, refB},
		},
	}

	sameRefsReordered := base
	sameRefsReordered.Content = TagContent{
		Title:          "animals",
		ItemReferences: ItemReferences{refB, refA},
	}
	require.True(t, base.Equals(sameRefsReordered))

	differentRefs := base
	differentRefs.Content = TagContent{
		Title:          "animals",
		ItemReferences: ItemReferences{refA},
	}
	require.False(t, base.Equals(differentRefs))

	differentUUID := base
	differentUUID.UUID = "tag-2"
	require.False(t, base.Equals(differentUUID))
}
