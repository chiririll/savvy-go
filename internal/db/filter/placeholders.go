// Package filter builds dynamic SQL for transaction filters and search.
package filter

import "strings"

// Placeholders returns n comma-separated `?` markers.
func Placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}
