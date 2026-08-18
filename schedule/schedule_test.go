package schedule

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
)

func TestParseEvery(t *testing.T) {
	s, err := Parse("@every 30s")
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsEvery() || s.Interval != 30 {
		t.Fatalf("got %+v", s)
	}
}

func TestParseCronFields(t *testing.T) {
	cases := []struct {
		expr  string
		field int
		want  int
	}{
		{"*/15 * * * *", 0, 4},
		{"0 */2 * * *", 1, 12},
		{"0 0 1 * *", 2, 1},
		{"0 0 * 1 *", 3, 1},
		{"0 0 * * 1", 4, 1},
	}
	for _, c := range cases {
		s, err := Parse(c.expr)
		if err != nil {
			t.Fatalf("%s: %v", c.expr, err)
		}
		var f Field
		switch c.field {
		case 0:
			f = Field{Min: 0, Max: 59, Bits: s.Minute}
		case 1:
			f = Field{Min: 0, Max: 23, Bits: s.Hour}
		case 2:
			f = Field{Min: 1, Max: 31, Bits: s.Dom}
		case 3:
			f = Field{Min: 1, Max: 12, Bits: s.Month}
		case 4:
			f = Field{Min: 0, Max: 6, Bits: s.Dow}
		}
		if got := f.Count(); got != c.want {
			t.Errorf("%s field %d: want %d got %d", c.expr, c.field, c.want, got)
		}
	}
}

func TestNextEveryAlignsToSeconds(t *testing.T) {
	loc := clock.Zone()
	from := time.Unix(0, 0).In(loc).Add(15 * time.Second) // 00:00:15
	nxt := Next(SpecOf("@every 30s"), from)
	if nxt.Sub(from.Round(time.Second)) <= 0 {
		t.Fatalf("next must be strictly after from: %v vs %v", nxt, from)
	}
	if nxt.Unix() != 30 {
		t.Fatalf("want 30 got %d", nxt.Unix())
	}
}

func TestNextCronSkipsToMatch(t *testing.T) {
	loc := clock.Zone()
	// Fires at minute 0 of every hour.
	from := time.Date(2026, 8, 19, 3, 30, 0, 0, loc)
	nxt := Next(SpecOf("0 * * * *"), from)
	if nxt.Minute() != 0 || nxt.Hour() != 4 {
		t.Fatalf("want 04:00 got %v", nxt)
	}
}

func TestNextCronHonorsDomMonth(t *testing.T) {
	loc := clock.Zone()
	// Fires at 00:00 on Jan 1.
	from := time.Date(2026, 6, 15, 12, 0, 0, 0, loc)
	nxt := Next(SpecOf("0 0 1 1 *"), from)
	if nxt.Month() != time.January || nxt.Day() != 1 || nxt.Year() != 2027 {
		t.Fatalf("want 2027-01-01 got %v", nxt)
	}
}

func TestNextCronDowOrSemantics(t *testing.T) {
	loc := clock.Zone()
	// 0 0 * * 5 → midnight on Fridays.
	from := time.Date(2026, 8, 19, 0, 0, 1, 0, loc) // Wed Aug 19 2026
	nxt := Next(SpecOf("0 0 * * 5"), from)
	if int(nxt.Weekday()) != 5 {
		t.Fatalf("want Friday got %v (%d)", nxt, nxt.Weekday())
	}
}

func TestPrevInverse(t *testing.T) {
	loc := clock.Zone()
	from := time.Date(2026, 8, 19, 3, 0, 0, 0, loc)
	prev := Prev(SpecOf("0 * * * *"), from)
	if prev.Hour() != 2 || prev.Minute() != 0 {
		t.Fatalf("want 02:00 got %v", prev)
	}
}

func TestParseRejectsBad(t *testing.T) {
	for _, expr := range []string{"", "not a cron", "* * * *", "60 * * * *", "* 25 * * *"} {
		if _, err := Parse(expr); err == nil {
			t.Errorf("expected error for %q", expr)
		}
	}
}
