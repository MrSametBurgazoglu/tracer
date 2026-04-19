package strutil

// DerefStr returns the string value pointed to by s, or an empty string if s is nil
func DerefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// DerefStrDefault returns the string value pointed to by s, or fallback if s is nil or empty
func DerefStrDefault(s *string, fallback string) string {
	if s != nil && *s != "" {
		return *s
	}
	return fallback
}

// StrPtr returns a pointer to the given string
func StrPtr(s string) *string {
	return &s
}
