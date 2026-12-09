package conf

import "time"

// Init creates the in-memory runtime state used by the launch package.
func Init(dryrun bool) (conf Conf) {
	conf.SetNow(time.Now())
	conf.DryRun = dryrun
	return
}

// SetNow updates the current time in both UTC and local form.
func (conf *Conf) SetNow(tim time.Time) {
	conf.Now.Local = tim
	conf.Now.UTC = tim.UTC()
}
