package store

import (
	"testing"

	"lunar-tear/server/internal/model"
)

func TestGrantFullThought(t *testing.T) {
	user := &UserState{Thoughts: map[string]ThoughtState{}}
	granter := &PossessionGranter{}

	granter.GrantFull(user, model.PossessionTypeThought, 42, 1, 1000)
	granter.GrantFull(user, model.PossessionTypeThought, 42, 1, 2000)

	if len(user.Thoughts) != 1 {
		t.Fatalf("thoughts = %d, want 1", len(user.Thoughts))
	}
	for _, thought := range user.Thoughts {
		if thought.ThoughtId != 42 || thought.AcquisitionDatetime != 1000 || thought.UserThoughtUuid == "" {
			t.Fatalf("thought = %+v", thought)
		}
	}
}

func TestCanGrant(t *testing.T) {
	if !CanGrant(model.PossessionTypeThought) || CanGrant(model.PossessionTypeMissionPassPoint) {
		t.Fatal("unexpected CanGrant result")
	}
}

func TestGrantFullReportsOwnedThought(t *testing.T) {
	user := &UserState{Thoughts: map[string]ThoughtState{}}
	granter := &PossessionGranter{}

	if !granter.GrantFull(user, model.PossessionTypeThought, 42, 1, 1000) {
		t.Fatal("first thought grant reported as not granted")
	}
	if granter.GrantFull(user, model.PossessionTypeThought, 42, 1, 2000) {
		t.Fatal("owned thought reported as granted")
	}
}
