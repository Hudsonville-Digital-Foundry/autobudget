package rates

import (
	"testing"

	"autobudget/budget"
)

func TestLatestSkipsBlankMonths(t *testing.T) {
	got, err := Latest("observation_date,TERMCBAUTO48NS\n2026-05-01,7.61\n2026-06-01,\n2026-07-01,\n2026-08-01,7.47\n2026-09-01,\n")
	if err != nil || got.Rate != 7_470 || got.On.String() != "2026-08-01" {
		t.Fatalf("Latest = %+v, %v", got, err)
	}
	if _, err := Latest("observation_date,X\n"); err == nil {
		t.Error("no values should fail")
	}
	if _, err := Latest("observation_date,X\n2026-01-01,abc\n"); err == nil {
		t.Error("a bad value should fail")
	}
}

func TestBenchmarks(t *testing.T) {
	cases := []struct {
		kind, band string
		term       int
		want       budget.Rate
		label      string
	}{
		{budget.DebtAutoNew, Good, 60, 6_150, "typical for good credit"},
		{budget.DebtAutoUsed, "", 60, 11_190, "average for all credit"},
		{budget.DebtMortgage, Excellent, 360, 7_230, "national average"},
		{budget.DebtMortgage, "", 180, 6_510, "national average"},
		{budget.DebtPersonal, Good, 36, 11_900, "national average"},
	}
	for _, c := range cases {
		got := For(c.kind, c.band, c.term, nil)
		if got == nil || got.Rate != c.want || got.Label != c.label {
			t.Errorf("For(%s, %q) = %+v, want %s %q", c.kind, c.band, got, c.want, c.label)
		}
	}
	for _, kind := range []string{budget.DebtStudent, budget.DebtOther} {
		if got := For(kind, Good, 0, nil); got != nil {
			t.Errorf("%s shouldn't have a benchmark: %+v", kind, got)
		}
	}
	if got := For(budget.DebtMortgage, Fair, 360, nil); got != nil {
		t.Errorf("fair credit mortgages shouldn't compare with the prime average: %+v", got)
	}
}
