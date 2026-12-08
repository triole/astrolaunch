package conf

import (
	"astrolaunch/src/logger"
	"time"
)

// Init creates the in-memory configuration. Astrolaunch no longer reads
// configuration files.
func Init(dryrun bool, lg *logger.Logger) (conf Conf) {
	conf.SetNow(time.Now())
	conf.Lg = lg
	conf.DryRun = dryrun
	return
}

// SetNow updates the current time in both UTC and local form.
func (conf *Conf) SetNow(tim time.Time) {
	conf.Now.Local = tim
	conf.Now.UTC = tim.UTC()
}
