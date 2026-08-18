package config

import "strings"

// ValidDir rejects empty, root, or nul-laced directory names.
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr requires a host:port style address without embedded spaces.
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}
