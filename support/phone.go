// Phone validation accepts +234... or Nigerian 080... and stores E.164.
package support

import (
	"regexp"
	"strings"
)

var (
	intlPhone     = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)
	nigerianLocal = regexp.MustCompile(`^0[789][01]\d{8}$`)
	phoneNoise    = regexp.MustCompile(`[\s\-().]`)
)

// CompactPhone strips spaces and punctuation from a phone string.
func CompactPhone(raw string) string {
	return phoneNoise.ReplaceAllString(strings.TrimSpace(raw), "")
}

// ValidPhone reports whether raw is E.164 or a Nigerian local mobile number.
func ValidPhone(raw string) bool {
	phone := CompactPhone(raw)
	return intlPhone.MatchString(phone) || nigerianLocal.MatchString(phone)
}

// NormalizePhone stores Nigerian local numbers as +234 E.164. Empty input stays empty.
func NormalizePhone(raw string) (string, error) {
	phone := CompactPhone(raw)
	if phone == "" {
		return "", nil
	}
	if nigerianLocal.MatchString(phone) {
		return "+234" + phone[1:], nil
	}
	if intlPhone.MatchString(phone) {
		return phone, nil
	}
	return "", Unprocessable("phone must be an international number starting with + or a Nigerian number without +")
}

// PhoneLookupValues returns the compact form plus E.164 and local variants for login lookup.
func PhoneLookupValues(raw string) []string {
	phone := CompactPhone(raw)
	if phone == "" {
		return nil
	}
	values := []string{phone}
	if normalized, err := NormalizePhone(phone); err == nil && normalized != "" && normalized != phone {
		values = append(values, normalized)
	}
	if strings.HasPrefix(phone, "+234") && len(phone) == 14 {
		values = append(values, "0"+phone[4:])
	}
	return uniqueStrings(values)
}

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
