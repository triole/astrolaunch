package launch

import (
	"time"

	"astrolaunch/src/conf"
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

func parseRanges(pre, post string) (time.Duration, time.Duration, error) {
	preRange, err := conf.ParseRange("pre", pre)
	if err != nil {
		return 0, 0, err
	}
	postRange, err := conf.ParseRange("post", post)
	if err != nil {
		return 0, 0, err
	}
	return preRange, postRange, nil
}
