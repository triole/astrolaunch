package conf

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// find returns the files below basedir whose name matches rxFilter. It does
// not log: the caller reports the returned error once, with the config
// context it already has.
func (conf Conf) find(basedir string, rxFilter string) (filelist []string, err error) {
	filelist = []string{}
	inf, err := os.Stat(basedir)
	if err != nil {
		return filelist, fmt.Errorf("access folder %q: %w", basedir, err)
	}
	if !inf.IsDir() {
		return filelist, fmt.Errorf("not a folder: %s", basedir)
	}

	rxf, err := regexp.Compile(rxFilter)
	if err != nil {
		return filelist, fmt.Errorf("invalid file filter %q: %w", rxFilter, err)
	}
	err = filepath.Walk(basedir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("access %q: %w", path, walkErr)
		}
		if rxf.MatchString(filepath.Base(path)) {
			if info == nil {
				return fmt.Errorf("stat %q: missing file info", path)
			}
			if !info.IsDir() {
				filelist = append(filelist, path)
			}
		}
		return nil
	})
	if err != nil {
		return filelist, fmt.Errorf("walk folder %q: %w", basedir, err)
	}
	return filelist, nil
}
