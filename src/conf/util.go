package conf

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func (conf Conf) find(basedir string, rxFilter string) (filelist []string, err error) {
	filelist = []string{}
	inf, err := os.Stat(basedir)
	if err != nil {
		conf.Lg.Error(
			"unable to access folder", map[string]interface{}{
				"path": basedir, "error": err,
			},
		)
		return
	}
	if !inf.IsDir() {
		err = fmt.Errorf("not a folder: %s", basedir)
		conf.Lg.Error(
			"path is not a folder, please provide a directory",
			map[string]interface{}{"path": basedir, "error": err},
		)
		return
	}

	rxf, err := regexp.Compile(rxFilter)
	if err != nil {
		conf.Lg.Error(
			"invalid file filter regex",
			map[string]interface{}{"filter": rxFilter, "error": err},
		)
		return
	}
	err = filepath.Walk(basedir, func(path string, f os.FileInfo, err error) error {
		if rxf.MatchString(filepath.Base(path)) {
			inf, err := os.Stat(path)
			if err == nil {
				if !inf.IsDir() {
					filelist = append(filelist, path)
				}
			} else {
				conf.Lg.Info("stat file failed", map[string]interface{}{"path": path, "error": err})
			}
		}
		return nil
	})
	if err != nil {
		conf.Lg.Error("find files failed", map[string]interface{}{"path": basedir, "error": err})
	}
	return
}
