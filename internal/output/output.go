package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func Write(format string, data any) error {
	switch strings.ToLower(format) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case "", "text":
		return nil
	default:
		return fmt.Errorf("unsupported output format %q (use text or json)", format)
	}
}
