//go:build !windows

package setting

func SupportsStartup() bool {
	return false
}

func ConfigureStartup(_ bool) error {
	return nil
}
