package agentkit

import "strings"

// SanitizeStackID приводит пользовательский ввод к допустимому stack_id или возвращает generic.
func SanitizeStackID(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "generic"
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "generic"
	}
	return b.String()
}
