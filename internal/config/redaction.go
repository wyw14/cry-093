package config

import "strings"

func Redact(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "****"
	}
	return value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
}
func SafeLogFields(fields map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range fields {
		lower := strings.ToLower(k)
		if strings.Contains(lower, "token") || strings.Contains(lower, "password") || strings.Contains(lower, "secret") || strings.Contains(lower, "address") {
			out[k] = Redact(v)
		} else {
			out[k] = v
		}
	}
	return out
}
