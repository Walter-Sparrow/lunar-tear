package partslottery

import (
	"slices"
	"testing"
)

func TestMainWeightsBySlot(t *testing.T) {
	tests := []struct {
		slot int
		want map[int32]int32
	}{
		{1, map[int32]int32{1: 1, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1}},
		{2, map[int32]int32{1: 1, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1, 7: 1, 8: 1}},
		{3, map[int32]int32{1: 1, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1, 9: 1}},
		{4, map[int32]int32{1: 3, 2: 1, 3: 3, 4: 1, 5: 1, 6: 1}},
		{5, map[int32]int32{1: 1, 2: 3, 3: 1, 4: 3, 5: 1, 6: 1}},
		{6, map[int32]int32{1: 1, 2: 1, 3: 1, 4: 1, 5: 3, 6: 3}},
	}
	for _, tt := range tests {
		got := map[int32]int32{}
		for _, row := range statRows {
			if w := row.mainWeights[tt.slot-1]; w > 0 {
				got[row.mainPosition] = w
			}
		}
		if len(got) != len(tt.want) {
			t.Errorf("slot %d: pool %v, want %v", tt.slot, got, tt.want)
			continue
		}
		for position, w := range tt.want {
			if got[position] != w {
				t.Errorf("slot %d: position %d weight %d, want %d", tt.slot, position, got[position], w)
			}
		}
	}
}

func TestRollMainStatusId(t *testing.T) {
	for tier := int32(1); tier <= 4; tier++ {
		for slot := int32(1); slot <= 6; slot++ {
			for range 200 {
				id := RollMainStatusId(tier*10 + slot)

				position := (id-1)/4 + 1
				if (id-1)%4+1 != tier {
					t.Fatalf("group %d: id %d has the wrong tier", tier*10+slot, id)
				}

				var weight int32
				for _, row := range statRows {
					if row.mainPosition == position {
						weight = row.mainWeights[slot-1]
					}
				}
				if weight == 0 {
					t.Fatalf("group %d: id %d is outside the slot pool", tier*10+slot, id)
				}
			}
		}
	}
}

func TestInitialSubStatusCount(t *testing.T) {
	tests := []struct {
		initialLotteryId int32
		want             map[int32]int32
	}{
		{1, map[int32]int32{1: 1}},
		{2, nil},
		{3, map[int32]int32{1: 4, 2: 3, 3: 1, 4: 1}},
		{4, map[int32]int32{3: 2, 4: 1}},
		{5, map[int32]int32{4: 1}},
		{6, nil},
	}
	for _, tt := range tests {
		got := map[int32]int32{}
		for _, c := range initialCounts[tt.initialLotteryId] {
			got[c.count] = c.weight
		}
		if len(got) != len(tt.want) {
			t.Errorf("lottery id %d: weights %v, want %v", tt.initialLotteryId, got, tt.want)
		}
		for count, w := range tt.want {
			if got[count] != w {
				t.Errorf("lottery id %d: count %d weight %d, want %d", tt.initialLotteryId, count, got[count], w)
			}
		}

		for range 100 {
			rolled := RollInitialSubStatusCount(tt.initialLotteryId)
			if _, ok := tt.want[rolled]; !ok && (len(tt.want) > 0 || rolled != 0) {
				t.Fatalf("lottery id %d: rolled %d", tt.initialLotteryId, rolled)
			}
		}
	}
}

func TestRollSubStatus(t *testing.T) {
	bands := map[int32]struct {
		band int32
		tier int
	}{1: {0, 0}, 2: {1, 1}, 3: {2, 2}, 4: {3, 3}, 11: {4, 0}, 12: {5, 1}}

	for group, want := range bands {
		var taken []Stat
		for range statRows {
			sub, ok := RollSubStatus(group, taken)
			if !ok {
				t.Fatalf("group %d: no draw with %d taken", group, len(taken))
			}
			if slices.Contains(taken, sub.Stat) {
				t.Fatalf("group %d: %v drawn twice", group, sub.Stat)
			}

			var row statRow
			for _, r := range statRows {
				if r.stat == sub.Stat {
					row = r
				}
			}
			if sub.LotteryId != 9*want.band+row.subPosition {
				t.Errorf("group %d: lottery id %d for %v, want %d", group, sub.LotteryId, sub.Stat, 9*want.band+row.subPosition)
			}
			r := row.values[want.tier]
			if sub.Value < r.min || sub.Value > r.max || (sub.Value-r.min)%r.step != 0 {
				t.Errorf("group %d: value %d of %v outside %+v", group, sub.Value, sub.Stat, r)
			}

			taken = append(taken, sub.Stat)
		}

		if _, ok := RollSubStatus(group, taken); ok {
			t.Errorf("group %d: drew a tenth stat", group)
		}
	}

	if _, ok := RollSubStatus(5, nil); ok {
		t.Error("unknown group drew a stat")
	}
}

func TestSubStatusSlotOf(t *testing.T) {
	tests := []struct {
		level  int32
		want   int32
		wantOk bool
	}{
		{1, 0, false},
		{2, 0, false},
		{3, 1, true},
		{5, 0, false},
		{6, 2, true},
		{9, 3, true},
		{12, 4, true},
		{15, 0, false},
	}
	for _, tt := range tests {
		got, ok := SubStatusSlotOf(tt.level)
		if ok != tt.wantOk || (ok && got != tt.want) {
			t.Errorf("level %d: got (%d, %v), want (%d, %v)", tt.level, got, ok, tt.want, tt.wantOk)
		}
	}
}
