package launch

import (
	"fmt"
	"testing"
	"time"
)

func TestCalcRangeDiff(t *testing.T) {
	assertCalcRangeDiff(
		toTime("2024-01-01T10:00:00+01:00"),
		toTime("2024-01-01T10:00:00+01:00"),
		toDur("2m"), toDur("2h"), true, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-02T08:00:00+01:00"),
		toTime("2024-01-02T10:00:00+01:00"),
		toDur("2m"), toDur("2h"), true, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-03T10:00:00+01:00"),
		toTime("2024-01-03T08:00:00+01:00"),
		toDur("2h"), toDur("2m"), true, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-02T08:00:00+01:00"),
		toTime("2024-01-02T10:00:00+01:00"),
		toDur("2m"), toDur("1h"), false, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-03T10:00:00+01:00"),
		toTime("2024-01-03T08:00:00+01:00"),
		toDur("1h"), toDur("2m"), false, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-03T08:00:00+01:00"),
		toTime("2024-01-03T10:00:00+01:00"),
		toDur("1h"), toDur("2m"), false, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-03T10:00:00+01:00"),
		toTime("2024-01-03T08:00:00+01:00"),
		toDur("3h"), toDur("2m"), true, t,
	)
	assertCalcRangeDiff(
		toTime("2024-01-03T08:00:00+01:00"),
		toTime("2024-01-03T10:00:00+01:00"),
		toDur("2m"), toDur("3h"), true, t,
	)
}

func assertCalcRangeDiff(t1, t2 time.Time, r1, r2 time.Duration, exp bool, t *testing.T) {
	la := testLaunch(t)
	diff, match := la.calcRangeDiff(t1, t2, r1, r2)
	if match != exp {
		t.Errorf(
			"calcRangeDiff fail: %v, %v, %v, %v, diff: %v, match: %v",
			t1.Format("2006-01-02 15:04:05 MST"), t2.Format("2006-01-02 15:04:05 MST"), r1, r2, diff, match,
		)
	}
}

func toDur(str string) (dur time.Duration) {
	dur, _ = time.ParseDuration(str)
	return
}

func toTime(str string) (tim time.Time) {
	loc, _ := time.LoadLocation("Europe/Berlin")
	tim, err := time.ParseInLocation(time.RFC3339, str, loc)
	if err != nil {
		fmt.Println("time parse error: " + err.Error())
	}
	return
}

func TestParseRanges(t *testing.T) {
	pre, post, err := parseRanges("1m", "2h")
	if err != nil {
		t.Fatalf("parseRanges valid error: %v", err)
	}
	if pre != time.Minute || post != 2*time.Hour {
		t.Fatalf("parseRanges = %s/%s, want 1m/2h", pre, post)
	}

	tests := []struct {
		name string
		pre  string
		post string
	}{
		{name: "invalid pre", pre: "nope", post: "1m"},
		{name: "invalid post", pre: "1m", post: "nope"},
		{name: "negative pre", pre: "-1m", post: "1m"},
		{name: "negative post", pre: "1m", post: "-1m"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := parseRanges(tc.pre, tc.post); err == nil {
				t.Fatal("parseRanges() succeeded, want error")
			}
		})
	}
}
