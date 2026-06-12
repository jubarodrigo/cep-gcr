package domain

import (
	"regexp"
	"strings"
)

var zipcodePattern = regexp.MustCompile(`^\d{8}$`)

func NormalizeZipcode(raw string) (string, error) {
	zipcode := strings.TrimSpace(raw)
	zipcode = strings.ReplaceAll(zipcode, "-", "")

	if !zipcodePattern.MatchString(zipcode) {
		return "", ErrInvalidZipcode
	}

	return zipcode, nil
}
