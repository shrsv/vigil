package domain

import "testing"

func TestLostKeepsOnlyWhatDiffers(t *testing.T) {
	now := Entry{Text: "final", Conscious: Yes}
	got := Lost(now, []Version{
		{Text: "final", UpdatedAt: 4},                 // answered since: nothing lost
		{Conscious: Yes, UpdatedAt: 3},                // written since: nothing lost
		{Text: "other", Conscious: Yes, UpdatedAt: 1}, // lost
		{Text: "other", Conscious: Yes, UpdatedAt: 2}, // the same again
		{Text: "final", Conscious: No, UpdatedAt: 5},  // another answer
	})
	if len(got) != 2 || got[0].Conscious != No || got[1].UpdatedAt != 2 {
		t.Fatalf("lost = %+v", got)
	}
}
