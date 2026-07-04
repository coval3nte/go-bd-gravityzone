package format

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
)

// TextFormatter is implemented by types that can render a human-readable
// text representation. Implementations must be safe to call on a nil
// pointer receiver.
type TextFormatter interface {
	FormatText() string
}

// Print writes v to stdout in the given format ("text" or "json").
// An empty format defaults to "text".
func Print(v any, format string) error {
	return Fprint(os.Stdout, v, format)
}

// Fprint writes v to w in the given format.
func Fprint(w io.Writer, v any, format string) error {
	switch format {
	case "", "text":
		return printText(w, v)
	case "json":
		return printJSON(w, v)
	default:
		return fmt.Errorf("unknown format: %s", format)
	}
}

func printText(w io.Writer, v any) error {
	if isNil(v) {
		fmt.Fprintln(w)
		return nil
	}
	if tf, ok := v.(TextFormatter); ok {
		s := tf.FormatText()
		fmt.Fprint(w, s)
		if len(s) == 0 || s[len(s)-1] != '\n' {
			fmt.Fprintln(w)
		}
		return nil
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(b))
	return nil
}

func printJSON(w io.Writer, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(b))
	return nil
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}
