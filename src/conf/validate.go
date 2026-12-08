package conf

import (
	"errors"
	"fmt"

	"astrolaunch/src/calc"
	str2duration "github.com/xhit/go-str2duration/v2"
)

// ValidateRange checks a pre/post range value.
func ValidateRange(label, value string) error {
	dur, err := str2duration.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("invalid %s range %q: %w", label, value, err)
	}
	if dur < 0 {
		return fmt.Errorf("%s range %q must not be negative", label, value)
	}
	return nil
}

func validateOperationValues(op Operation) error {
	selectors := op.Selectors()
	if len(selectors) == 0 {
		return errors.New("operation defines no at event")
	}
	for _, selector := range selectors {
		if _, _, err := calc.ParseSelector(selector); err != nil {
			return fmt.Errorf("invalid at selector %q: %w", selector, err)
		}
	}
	if len(op.Exec) == 0 {
		return errors.New("operation defines no exec commands")
	}
	for idx, cmd := range op.Exec {
		if len(cmd) == 0 {
			return fmt.Errorf("operation defines an empty exec command at index %d", idx)
		}
		if cmd[0] == "" {
			return fmt.Errorf("operation defines an empty executable at index %d", idx)
		}
	}
	if err := ValidateRange("pre", op.Range.Pre); err != nil {
		return err
	}
	if err := ValidateRange("post", op.Range.Post); err != nil {
		return err
	}
	return nil
}
