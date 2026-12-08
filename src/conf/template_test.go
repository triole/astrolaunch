package conf

import (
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
