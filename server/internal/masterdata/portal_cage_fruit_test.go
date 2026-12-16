package masterdata

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestFruitStock(t *testing.T) {
	const (
		interval = int32(480)
		maxStock = int32(3)
		now      = int64(1_700_000_000_000)
		hour     = int64(time.Hour / time.Millisecond)
	)

	cases := []struct {
		name  string
		start int64
		want  int32
	}{
		{"just started", now, 0},
		{"future start", now + hour, 0},
		{"short of one interval", now - 8*hour + 1, 0},
		{"exactly one interval", now - 8*hour, 1},
		{"nine hours", now - 9*hour, 1},
		{"sixteen hours", now - 16*hour, 2},
		{"thirty hours", now - 30*hour, 3},
		{"capped", now - 1000*hour, 3},
	}
	for _, c := range cases {
		if got := FruitStock(now, c.start, interval, maxStock); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}

	if got := FruitStock(now, now-30*hour, 0, maxStock); got != 0 {
		t.Errorf("zero interval: got %d, want 0", got)
	}
}

func TestPortalCageFruitStockStartFallback(t *testing.T) {
	const hour = int64(time.Hour / time.Millisecond)
	fruit := &PortalCageFruit{MaxStock: 3, IntervalMinutes: 480}
	now := int64(1_700_000_000_000)

	registered := store.UserState{RegisterDatetime: now - 9*hour}
	if got := fruit.Stock(registered, now); got != 1 {
		t.Errorf("unset start falls back to registration: got %d, want 1", got)
	}

	started := store.UserState{RegisterDatetime: now - 100*hour}
	started.PortalCageStatus.DropItemStartDatetime = now - 2*hour
	if got := fruit.Stock(started, now); got != 0 {
		t.Errorf("set start wins over registration: got %d, want 0", got)
	}
}

func TestPortalCageFruitPick(t *testing.T) {
	fruit := &PortalCageFruit{Drops: []FruitDrop{
		{PossessionType: model.PossessionTypeMaterial, PossessionId: 1, Count: 1},
		{PossessionType: model.PossessionTypeMaterial, PossessionId: 2, Count: 2},
		{PossessionType: model.PossessionTypeConsumableItem, PossessionId: 3, Count: 3},
	}}

	if got := fruit.Pick(0, rand.New(rand.NewSource(1)).Intn); len(got) != 0 {
		t.Errorf("zero stock picked %d", len(got))
	}

	a := fruit.Pick(3, rand.New(rand.NewSource(7)).Intn)
	b := fruit.Pick(3, rand.New(rand.NewSource(7)).Intn)
	if len(a) != 3 {
		t.Fatalf("picked %d, want 3", len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("same seed differs at %d: %v vs %v", i, a[i], b[i])
		}
	}

	seen := map[FruitDrop]int{}
	rnd := rand.New(rand.NewSource(42))
	for _, d := range fruit.Pick(3000, rnd.Intn) {
		seen[d]++
	}
	for _, d := range fruit.Drops {
		if seen[d] < 800 || seen[d] > 1200 {
			t.Errorf("drop %v picked %d of 3000, expected near-equal odds", d, seen[d])
		}
	}
}

func TestPortalCageFruitDropsEmbedded(t *testing.T) {
	var drops []FruitDrop
	if err := json.Unmarshal(portalCageFruitDropsJSON, &drops); err != nil {
		t.Fatal(err)
	}
	if len(drops) != 46 {
		t.Errorf("got %d drops, want 46", len(drops))
	}
	for _, d := range drops {
		if d.PossessionType == model.PossessionTypeUnknown || d.PossessionId == 0 || d.Count <= 0 {
			t.Errorf("incomplete drop %+v", d)
		}
	}
}
