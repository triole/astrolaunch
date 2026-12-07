package launch

import (
	"fmt"
	"time"

	str2duration "github.com/xhit/go-str2duration/v2"
)

func (la Launch) calcRangeDiff(t1, t2 time.Time, preRange, postRange time.Duration) (diff time.Duration, b bool) {
	diff = t2.Sub(t1)
	diffSec := diff.Seconds()
	preSec := -(preRange.Seconds())
	postSec := postRange.Seconds()
	b = preSec <= diffSec && diffSec <= postSec
	la.Lg.Debug(
		"calc range diff",
		map[string]any{"t1": t1, "t2": t2, "rpre": preSec, "rpost": postSec, "diff": diffSec},
	)
	return
}

func str2dur(s string) (time.Duration, error) {
	return str2duration.ParseDuration(s)
}

func (la Launch) printTime(t time.Time) (s string) {
	return t.Format("2006-01-02 15:04:05 MST")
}

func parseRanges(pre, post string) (time.Duration, time.Duration, error) {
	preRange, err := str2dur(pre)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid pre range %q: %w", pre, err)
	}
	if preRange < 0 {
		return 0, 0, fmt.Errorf("pre range %q must not be negative", pre)
	}
	postRange, err := str2dur(post)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid post range %q: %w", post, err)
	}
	if postRange < 0 {
		return 0, 0, fmt.Errorf("post range %q must not be negative", post)
	}
	return preRange, postRange, nil
}
