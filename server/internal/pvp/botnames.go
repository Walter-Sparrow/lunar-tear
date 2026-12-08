package pvp

import (
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	botNameLowercasePercent = 35
	botNameSuffixPercent    = 20
	botNameSuffixLimit      = 100
)

func ladderNames(count, maxLength int, rng *rand.Rand) []string {
	names := slices.Clone(botNames)
	taken := make(map[string]bool, count)
	for _, name := range names {
		taken[strings.ToLower(name)] = true
	}

	pairs := make([][2]int, 0, len(botNameAdjectives)*len(botNameNouns))
	for a := range botNameAdjectives {
		for n := range botNameNouns {
			pairs = append(pairs, [2]int{a, n})
		}
	}
	rng.Shuffle(len(pairs), func(i, j int) { pairs[i], pairs[j] = pairs[j], pairs[i] })

	for _, pair := range pairs {
		if len(names) >= count {
			break
		}

		name := botNameAdjectives[pair[0]] + botNameNouns[pair[1]]
		if rng.Intn(100) < botNameLowercasePercent {
			name = strings.ToLower(name)
		}
		if suffix := strconv.Itoa(rng.Intn(botNameSuffixLimit)); rng.Intn(100) < botNameSuffixPercent && utf8.RuneCountInString(name+suffix) <= maxLength {
			name += suffix
		}

		if utf8.RuneCountInString(name) > maxLength || taken[strings.ToLower(name)] {
			continue
		}
		taken[strings.ToLower(name)] = true
		names = append(names, name)
	}

	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })

	return names[:min(count, len(names))]
}
