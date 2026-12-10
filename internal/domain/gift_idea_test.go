package domain

import "testing"

func TestGiftIdeaHiddenFrom(t *testing.T) {
	first, second := int64(2), int64(3)

	cases := []struct {
		name string
		idea GiftIdea
		want map[int64]bool
	}{
		{
			name: "no recipient",
			idea: GiftIdea{},
			want: map[int64]bool{2: false, 3: false},
		},
		{
			name: "legacy single recipient",
			idea: GiftIdea{RecipientMemberID: &first},
			want: map[int64]bool{1: false, 2: true, 3: false},
		},
		{
			name: "several recipients",
			idea: GiftIdea{RecipientMemberIDs: []int64{first, second}},
			want: map[int64]bool{1: false, 2: true, 3: true},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for memberID, want := range tc.want {
				if got := tc.idea.HiddenFrom(memberID); got != want {
					t.Fatalf("HiddenFrom(%d) = %v, want %v", memberID, got, want)
				}
			}
		})
	}
}

func TestValidateGiftIdeaRecipients(t *testing.T) {
	first := int64(2)
	valid := []GiftIdea{
		{Title: "Idée"},
		{Title: "Idée", RecipientMemberIDs: []int64{2, 3}},
		{Title: "Idée", RecipientMemberID: &first},
		{Title: "Idée", RecipientName: "Mamie"},
	}
	for _, idea := range valid {
		if err := ValidateGiftIdea(idea); err != nil {
			t.Fatalf("ValidateGiftIdea(%+v) = %v", idea, err)
		}
	}

	invalid := []GiftIdea{
		{Title: "Idée", RecipientMemberIDs: []int64{2, 3}, RecipientName: "Mamie"},
		{Title: "Idée", RecipientMemberIDs: []int64{2, 2}},
		{Title: "Idée", RecipientMemberIDs: []int64{0}},
	}
	for _, idea := range invalid {
		if err := ValidateGiftIdea(idea); err == nil {
			t.Fatalf("ValidateGiftIdea(%+v) should fail", idea)
		}
	}
}
