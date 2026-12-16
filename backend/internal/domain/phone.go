package domain

import (
	"regexp"
	"strings"
)

var phoneRe = regexp.MustCompile(`^(\+380|380|0)\d{9}$`)

// ValidPhone accepts an empty phone or a Ukrainian number such as +380 50 123 45 67 or 0501234567.
func ValidPhone(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return true
	}
	p = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(p)
	return phoneRe.MatchString(p)
}
