package conf

import (
	"bytes"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"text/template"
)

func (conf Conf) templateFile(str string) ([]byte, error) {
	confPath, err := conf.pabs(conf.FileName)
	if err != nil {
		return nil, err
	}
	workdir, err := conf.pwd()
	if err != nil {
		return nil, err
	}
	ud := conf.getUserdataMap()
	templ, err := template.New("conf").Parse(str)
	if err != nil {
		return nil, err
	}
	buf := &bytes.Buffer{}
	// Execute errors are preserved for the caller to report.
	if err := templ.Execute(buf, map[string]any{
		"confdir": filepath.Dir(confPath),
		"CONFDIR": filepath.Dir(confPath),
		"SELFDIR": filepath.Dir(confPath),
		"selfdir": filepath.Dir(confPath),
		"workdir": workdir,
		"WORKDIR": workdir,
		"home":    ud["home"],
		"HOME":    ud["home"],
		"uid":     ud["uid"],
		"UID":     ud["uid"],
		"gid":     ud["gid"],
		"GID":     ud["gid"],
		"user":    ud["username"],
		"USER":    ud["username"],
	}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var currentUser = user.Current

func (conf Conf) getUserdataMap() map[string]string {
	m := make(map[string]string)
	if home := os.Getenv("HOME"); home != "" {
		m["home"] = home + "/"
	}
	current, err := currentUser()
	if err != nil || current == nil {
		return m
	}
	home := current.HomeDir
	if home == "" {
		home = os.Getenv("HOME")
	}
	if home != "" {
		m["home"] = home + "/"
	}
	m["uid"] = current.Uid
	m["gid"] = current.Gid
	m["username"] = current.Username
	m["name"] = current.Name
	return m
}

func (conf Conf) pwd() (string, error) {
	pwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	return pwd, nil
}

func (conf Conf) pabs(pathstring string) (string, error) {
	r, err := filepath.Abs(pathstring)
	if err != nil {
		return "", fmt.Errorf("make %q absolute: %w", pathstring, err)
	}
	return r, nil
}
