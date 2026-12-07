package conf

import (
	"errors"
	"os"
	"time"

	yaml "gopkg.in/yaml.v3"
)

func (conf *Conf) ReadConf() {
	by, err := os.ReadFile(conf.FileName)
	if err != nil {
		conf.Lg.Fatal(
			"can not read file",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	by, err = conf.templateFile(string(by))
	if err != nil {
		conf.Lg.Fatal(
			"can not expand config variables",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	err = yaml.Unmarshal(by, &conf.Content)
	if err != nil {
		conf.Lg.Fatal(
			"can not unmarshal config",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	for _, op := range conf.Content.Operations {
		conf.validateOperation(op, conf.FileName)
	}
	opsRx := "^(?:" + conf.OpsFilter + ").*\\.ya?ml$"
	conf.Content.OpsList, err = conf.find(conf.Content.OpsDir, opsRx)
	if err != nil {
		conf.Lg.Fatal(
			"find operations failed",
			map[string]any{
				"path": conf.FileName, "opsdir": conf.Content.OpsDir, "error": err,
			},
		)
	}
}

func (conf *Conf) ReadOps() {
	for _, el := range conf.Content.OpsList {
		op := conf.readOp(el)
		if op.Range.Pre == "" {
			op.Range.Pre = conf.Content.DefaultRange.Pre
		}
		if op.Range.Post == "" {
			op.Range.Post = conf.Content.DefaultRange.Post
		}
		conf.Content.Operations = append(conf.Content.Operations, op)
	}
}

func (conf Conf) readOp(fn string) (op Operation) {
	by, err := os.ReadFile(fn)
	if err != nil {
		conf.Lg.Fatal(
			"can not read file",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	by, err = conf.templateFile(string(by))
	if err != nil {
		conf.Lg.Fatal(
			"can not expand config variables",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	err = yaml.Unmarshal(by, &op)
	if err != nil {
		conf.Lg.Fatal(
			"can not unmarshal config",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	conf.validateOperation(op, fn)
	return
}

func (conf Conf) validateOperation(op Operation, path string) {
	if len(op.Exec) == 0 {
		conf.Lg.Fatal(
			"operation defines no exec commands",
			map[string]any{
				"path": path, "operation_name": op.Name,
				"error": errors.New("empty exec list"),
			},
		)
	}
	for idx, cmd := range op.Exec {
		if len(cmd) == 0 {
			conf.Lg.Fatal(
				"operation defines an empty exec command",
				map[string]any{
					"path": path, "operation_name": op.Name, "index": idx,
					"error": errors.New("empty exec command"),
				},
			)
		}
	}
}

func (conf *Conf) SetNow(tim time.Time) {
	conf.Now.Local = tim
	conf.Now.UTC = tim.UTC()
}
