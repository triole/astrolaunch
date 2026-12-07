package conf

import (
	"astrolaunch/src/logger"
	"path/filepath"
	"time"
)

func Init(confFile string, dryrun bool, lg *logger.Logger) (conf Conf) {
	conf.SetNow(time.Now())
	confFile, err := filepath.Abs(confFile)
	if err != nil {
		lg.Fatal(
			"unable to determine absolute path",
			map[string]interface{}{"path": confFile, "error": err},
		)
	}
	conf.FileName = confFile
	conf.Lg = lg
	conf.DryRun = dryrun
	return
}
