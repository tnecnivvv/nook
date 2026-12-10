// Package theme reads whether windows apps use the light or the dark look.
package theme

import "golang.org/x/sys/windows/registry"

// IsDark reports whether windows apps use the dark theme; a missing value means light.
func IsDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer func() { _ = k.Close() }()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && v == 0
}
