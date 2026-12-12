package budget

import (
	"math"
	"slices"
)

const (
	// payRangeMinimum is how many paychecks it takes before a range suggests a take-home.
	payRangeMinimum = 3
	// safePercentile picks the suggested take-home: a check this low or lower came in about one
	// time in five.
	safePercentile = 0.2
	// safeRounding rounds the suggested take-home down to whole $10.
	safeRounding Cents = 1000
	// cushionHintRounding rounds the suggested cushion up to whole $50.
	cushionHintRounding Cents = 5000
)

// PayRange is what a paycheck that varies has come to.
type PayRange struct {
	Count   int   `json:"count"`
	Low     Cents `json:"low"`
	Typical Cents `json:"typical"`
	High    Cents `json:"high"`
	// Safe is a take-home to plan on, low enough that most checks beat it, or 0 until there are
	// enough checks to say.
	Safe Cents `json:"safe"`
}

// RangeOf works out a paycheck's range from what its checks came to. Typical is the median; Safe is
// the check at the 20th percentile, rounded down to $10, so a lean week or two doesn't set it.
func RangeOf(amounts []Cents) PayRange {
	sorted := slices.Clone(amounts)
	sorted = slices.DeleteFunc(sorted, func(c Cents) bool { return c <= 0 })
	if len(sorted) == 0 {
		return PayRange{}
	}
	slices.Sort(sorted)

	n := len(sorted)
	r := PayRange{Count: n, Low: sorted[0], High: sorted[n-1]}
	if n%2 == 1 {
		r.Typical = sorted[n/2]
	} else {
		r.Typical = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	if n >= payRangeMinimum {
		rank := max(int(math.Ceil(safePercentile*float64(n))), 1)
		r.Safe = sorted[rank-1] / safeRounding * safeRounding
	}

	return r
}

// cushionHint is the cushion to suggest when a member's pay varies: at least one of their steady
// transfers, so a short week that leaves one transfer light doesn't touch a bill. It's 0 when the
// cushion already covers that, or nobody's pay varies.
func cushionHint(in Input, steady map[int64]Cents, cushion Cents) Cents {
	var want Cents
	for _, member := range in.Members {
		if member.Variable {
			want = max(want, steady[member.ID])
		}
	}
	if want == 0 || cushion >= want {
		return 0
	}

	return (want + cushionHintRounding - 1) / cushionHintRounding * cushionHintRounding
}
