package cmd

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
)

// ModuleValue is a pflag.Value for repeated --module name=on|off flags.
// Multiple occurrences accumulate into the underlying map.
type ModuleValue struct {
	modules map[string]bool
}

func NewModuleValue() *ModuleValue {
	return &ModuleValue{modules: make(map[string]bool)}
}

func (v *ModuleValue) String() string { return "" }
func (v *ModuleValue) Type() string   { return "name=on|off" }

func (v *ModuleValue) Set(s string) error {
	parts := strings.SplitN(s, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("module must be name=on|off, got %s", s)
	}
	name := strings.TrimSpace(parts[0])
	val := strings.TrimSpace(parts[1])
	on, err := strconv.ParseBool(val)
	if err != nil {
		return fmt.Errorf("module value must be on|off, got %s", val)
	}
	v.modules[name] = on
	return nil
}

// Modules returns a copy of the accumulated module toggles.
func (v *ModuleValue) Modules() map[string]bool {
	out := make(map[string]bool, len(v.modules))
	maps.Copy(out, v.modules)
	return out
}

// AddModuleFlag binds a --module flag on the given flagset that accumulates
// into the provided map.
func AddModuleFlag(fs *pflag.FlagSet, store map[string]bool) {
	v := &ModuleValue{modules: store}
	fs.Var(v, "module", "module toggle name=on|off (repeatable)")
}
