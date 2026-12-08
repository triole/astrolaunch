package conf

import (
	"errors"
	"os/user"
	"path/filepath"
	"strings"
	"testing"
)

func TestPwdAndPabsReturnValues(t *testing.T) {
	c := Conf{FileName: "conf.yaml"}
	pwd, err := c.pwd()
	if err != nil {
		t.Fatalf("pwd: %v", err)
	}
	if !filepath.IsAbs(pwd) {
		t.Fatalf("pwd = %q, want an absolute path", pwd)
	}
	abs, err := c.pabs(c.FileName)
	if err != nil {
		t.Fatalf("pabs: %v", err)
	}
	if !filepath.IsAbs(abs) {
		t.Fatalf("pabs = %q, want an absolute path", abs)
	}
}

func TestTemplateFileExpandsPaths(t *testing.T) {
	c := Conf{FileName: "conf.yaml"}
	out, err := c.templateFile("{{.SELFDIR}}|{{.WORKDIR}}")
	if err != nil {
		t.Fatalf("templateFile: %v", err)
	}
	parts := strings.Split(string(out), "|")
	if len(parts) != 2 || !filepath.IsAbs(parts[0]) || !filepath.IsAbs(parts[1]) {
		t.Fatalf("templateFile = %q, want two absolute paths", out)
	}
}

func TestTemplateFileReturnsExecutionErrors(t *testing.T) {
	c := Conf{FileName: "conf.yaml"}
	if _, err := c.templateFile(`{{template "missing"}}`); err == nil {
		t.Fatal("templateFile accepted a missing template")
	}
}

func TestGetUserdataMapFallsBackOnLookupFailure(t *testing.T) {
	old := currentUser
	currentUser = func() (*user.User, error) { return nil, errors.New("no user") }
	t.Cleanup(func() { currentUser = old })
	t.Setenv("HOME", "/tmp/test-home")

	m := (Conf{}).getUserdataMap()
	if m["home"] != "/tmp/test-home/" {
		t.Fatalf("home = %q, want environment fallback", m["home"])
	}
	if _, ok := m["uid"]; ok {
		t.Fatal("fallback unexpectedly contains a uid")
	}
}
