// Package rates says what borrowers typically pay, to compare a household's debts with. Mortgage,
// personal loan and credit card averages come from FRED, the St. Louis Fed's public data, which
// needs no key; auto loan rates by credit band are bundled from Experian's quarterly report and
// updated with each release.
package rates

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"autobudget/budget"
	"autobudget/netguard"
)

// Credit bands, by VantageScore or FICO range. People pick one; nobody types a score.
const (
	Excellent = "excellent"
	Good      = "good"
	Fair      = "fair"
	Building  = "building"
)

var Bands = []string{Excellent, Good, Fair, Building}

// BandLabels describe each band the way people know it.
var BandLabels = map[string]string{
	Excellent: "Excellent (781 and up)",
	Good:      "Good (661 to 780)",
	Fair:      "Fair (601 to 660)",
	Building:  "Building (600 or below)",
}

// The FRED series Autobudget reads.
const (
	Mortgage30   = "MORTGAGE30US"
	Mortgage15   = "MORTGAGE15US"
	Personal24   = "TERMCBPER24NS"
	CardInterest = "TERMCBCCINTNS"
)

var Series = []string{Mortgage30, Mortgage15, Personal24, CardInterest}

// Observation is a series' latest value.
type Observation struct {
	Rate budget.Rate
	On   date.Date
}

// Bundled are the values each series had when this release was made, used until the first fetch
// and whenever fetching is off or fails.
var Bundled = map[string]Observation{
	Mortgage30:   {7_230, date.Of(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))},
	Mortgage15:   {6_510, date.Of(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))},
	Personal24:   {11_900, date.Of(time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC))},
	CardInterest: {22_360, date.Of(time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC))},
}

var sources = map[string]string{
	Mortgage30:   "Freddie Mac weekly survey",
	Mortgage15:   "Freddie Mac weekly survey",
	Personal24:   "Federal Reserve G.19",
	CardInterest: "Federal Reserve G.19",
}

// autoByBand is Experian's State of the Automotive Finance Market, 2nd quarter 2026, average APR by
// VantageScore band, with "" for every band together.
var (
	autoAsOf = date.Of(time.Date(2026, time.June, 30, 0, 0, 0, 0, time.UTC))
	autoNew  = map[string]budget.Rate{"": 6_350, Excellent: 4_410, Good: 6_150, Fair: 9_710, Building: 13_520}
	autoUsed = map[string]budget.Rate{"": 11_190, Excellent: 6_290, Good: 8_810, Fair: 13_930, Building: 19_100}
)

// For is what to compare a debt of this kind with for someone in this credit band ("" when they
// haven't said), or nil when there's nothing fair to compare with. Mortgage and personal loan
// averages describe borrowers with strong credit, so they're only used for those bands.
func For(kind, band string, termMonths int, latest map[string]Observation) *budget.Benchmark {
	switch kind {
	case budget.DebtAutoNew, budget.DebtAutoUsed:
		table := autoNew
		if kind == budget.DebtAutoUsed {
			table = autoUsed
		}
		return &budget.Benchmark{Rate: table[band], Label: label(band, "for all credit"), Source: "Experian", AsOf: autoAsOf}
	case budget.DebtMortgage:
		if band == Fair || band == Building {
			return nil
		}
		series := Mortgage30
		if termMonths > 0 && termMonths <= 180 {
			series = Mortgage15
		}
		return fromSeries(series, band, latest)
	case budget.DebtPersonal:
		if band == Fair || band == Building {
			return nil
		}
		return fromSeries(Personal24, band, latest)
	}

	return nil
}

// CardAverage is the average rate on credit cards that charge interest, for context.
func CardAverage(latest map[string]Observation) *budget.Benchmark {
	return fromSeries(CardInterest, "", latest)
}

func fromSeries(series, band string, latest map[string]Observation) *budget.Benchmark {
	o, ok := latest[series]
	if !ok {
		o = Bundled[series]
	}

	return &budget.Benchmark{Rate: o.Rate, Label: "national average", Source: sources[series], AsOf: o.On}
}

func label(band, all string) string {
	if band == "" {
		return "average " + all
	}

	return "typical for " + strings.ToLower(strings.SplitN(BandLabels[band], " (", 2)[0]) + " credit"
}

const fredURL = "https://fred.stlouisfed.org/graph/fredgraph.csv?id="

// Fetch reads a FRED series' latest value.
func Fetch(ctx context.Context, series string) (Observation, error) {
	res, err := httpclient.Timeout(30*time.Second).Transport(netguard.Shared()).Get(ctx, fredURL+series)
	if err != nil {
		return Observation{}, fmt.Errorf("rates: couldn't reach FRED: %w", err)
	}
	if !res.Successful() {
		return Observation{}, fmt.Errorf("rates: FRED answered %d for %s", res.Status, series)
	}

	return Latest(res.Text())
}

// Latest is the last value in a FRED CSV download. Months without a value yet are blank.
func Latest(csv string) (Observation, error) {
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	for i := len(lines) - 1; i > 0; i-- {
		day, value, ok := strings.Cut(strings.TrimSpace(lines[i]), ",")
		if !ok || value == "" || value == "." {
			continue
		}
		on, err := date.Parse(day)
		if err != nil {
			return Observation{}, fmt.Errorf("rates: bad date %q", day)
		}
		percent, err := strconv.ParseFloat(value, 64)
		if err != nil || percent <= 0 || percent > 100 {
			return Observation{}, fmt.Errorf("rates: bad value %q", value)
		}

		return Observation{Rate: budget.Rate(percent*1000 + 0.5), On: on}, nil
	}

	return Observation{}, errors.New("rates: no values")
}
