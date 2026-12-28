//go:build windows

package setting

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func SupportsStartup() bool {
	return true
}

func ConfigureStartup(enabled bool) error {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		registry.SET_VALUE|registry.QUERY_VALUE,
	)
	if err != nil {
		return fmt.Errorf("open Windows startup registry key: %w", err)
	}
	defer key.Close()

	const valueName = "Jade"
	if !enabled {
		err := key.DeleteValue(valueName)
		if err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("remove Windows startup entry: %w", err)
		}
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	executable = strings.TrimSpace(executable)
	if executable == "" {
		return fmt.Errorf("executable path is empty")
	}

	if err := key.SetStringValue(valueName, `"`+executable+`"`); err != nil {
		return fmt.Errorf("create Windows startup entry: %w", err)
	}
	return nil
}
