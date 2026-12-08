package conf

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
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
	err = decodeYAML(by, &conf.Content)
	if err != nil {
		conf.Lg.Fatal(
			"can not unmarshal config",
			map[string]any{"path": conf.FileName, "error": err},
		)
	}
	if err := ValidateLocation(conf.Content.Location.Lat, conf.Content.Location.Lon); err != nil {
		conf.Lg.Fatal(
			"invalid location",
			map[string]any{
				"path":  conf.FileName,
				"lat":   conf.Content.Location.Lat,
				"lon":   conf.Content.Location.Lon,
				"error": err,
			},
		)
	}
}

// decodeYAML rejects unknown fields so config typos are reported instead of
// being silently ignored. An empty document is accepted.
func decodeYAML(by []byte, out any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(by))
	decoder.KnownFields(true)
	err := decoder.Decode(out)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func (conf *Conf) ReadOps() {
	conf.validateDefaultRange()
	for i := range conf.Content.Operations {
		conf.applyDefaults(&conf.Content.Operations[i])
		conf.validateOperation(conf.Content.Operations[i], conf.FileName)
	}

	opsRx, err := opsFilterRegexp(conf.OpsFilter)
	if err != nil {
		conf.Lg.Fatal(
			"invalid operations filter",
			map[string]any{
				"path": conf.FileName, "filter": conf.OpsFilter, "error": err,
			},
		)
	}

	conf.Content.OpsList = nil
	if conf.Content.OpsDir == "" {
		if len(conf.Content.Operations) == 0 {
			conf.Lg.Fatal(
				"no operations configured",
				map[string]any{
					"path":  conf.FileName,
					"error": errors.New("operations_dir is empty and no inline operations are defined"),
				},
			)
		}
		return
	}

	conf.Content.OpsList, err = conf.find(conf.Content.OpsDir, opsRx)
	if err != nil {
		conf.Lg.Fatal(
			"find operations failed",
			map[string]any{
				"path": conf.FileName, "opsdir": conf.Content.OpsDir, "error": err,
			},
		)
	}
	for _, el := range conf.Content.OpsList {
		op := conf.readOp(el)
		conf.applyDefaults(&op)
		conf.validateOperation(op, el)
		conf.Content.Operations = append(conf.Content.Operations, op)
	}
	if len(conf.Content.Operations) == 0 {
		conf.Lg.Fatal(
			"no operations configured",
			map[string]any{
				"path":   conf.FileName,
				"opsdir": conf.Content.OpsDir,
				"filter": conf.OpsFilter,
				"error":  errors.New("no operations matched the operations_dir and filter"),
			},
		)
	}
}

func opsFilterRegexp(filter string) (string, error) {
	opsRx := "^(?:" + filter + ").*\\.ya?ml$"
	if _, err := regexp.Compile(opsRx); err != nil {
		return "", err
	}
	return opsRx, nil
}

func (conf Conf) readOp(fn string) (op Operation) {
	by, err := os.ReadFile(fn)
	if err != nil {
		conf.Lg.Fatal(
			"can not read file",
			map[string]any{"path": fn, "error": err},
		)
	}
	by, err = conf.templateFile(string(by))
	if err != nil {
		conf.Lg.Fatal(
			"can not expand config variables",
			map[string]any{"path": fn, "error": err},
		)
	}
	err = decodeYAML(by, &op)
	if err != nil {
		conf.Lg.Fatal(
			"can not unmarshal config",
			map[string]any{"path": fn, "error": err},
		)
	}
	return
}

func (conf Conf) validateOperation(op Operation, path string) {
	if err := validateOperationValues(op); err != nil {
		conf.Lg.Fatal(
			"invalid operation",
			map[string]any{
				"path": path, "operation_name": op.Name, "error": err,
			},
		)
	}
}

func (conf Conf) validateDefaultRange() {
	ranges := []struct {
		label string
		value string
	}{
		{"default_range.pre", conf.Content.DefaultRange.Pre},
		{"default_range.post", conf.Content.DefaultRange.Post},
	}
	for _, r := range ranges {
		if r.value == "" {
			continue
		}
		if err := ValidateRange(r.label, r.value); err != nil {
			conf.Lg.Fatal(
				"invalid default range",
				map[string]any{
					"path": conf.FileName, "range": r.label, "error": err,
				},
			)
		}
	}
}

func (conf Conf) applyDefaults(op *Operation) {
	if op.Range.Pre == "" {
		op.Range.Pre = conf.Content.DefaultRange.Pre
	}
	if op.Range.Post == "" {
		op.Range.Post = conf.Content.DefaultRange.Post
	}
}

func (conf *Conf) SetNow(tim time.Time) {
	conf.Now.Local = tim
	conf.Now.UTC = tim.UTC()
}
