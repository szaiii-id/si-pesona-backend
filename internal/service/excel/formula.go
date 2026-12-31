package excel

import "strings"

// SanitizeExcelString mencegah formula injection pada sel teks bebas.
func SanitizeExcelString(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func sanitizeOptional(value *string) string {
	if value == nil {
		return ""
	}
	return SanitizeExcelString(strings.TrimSpace(*value))
}
