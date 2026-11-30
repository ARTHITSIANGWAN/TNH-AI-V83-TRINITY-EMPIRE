package security

import (
	"regexp"
	"strings"
)

type SecureGate struct {
	SecretPhrase string
	DangerWords  []string
}

func (s *SecureGate) Clean(input string) string {
	reg := regexp.MustCompile(`\[.*?\]`)
	return strings.TrimSpace(reg.ReplaceAllString(input, ""))
}

func (s *SecureGate) IsValid(input string) bool {
	cleaned := s.Clean(input)
	for _, word := range s.DangerWords {
		if strings.Contains(cleaned, word) {
			return false
		}
	}
	return strings.Contains(cleaned, s.SecretPhrase)
}
