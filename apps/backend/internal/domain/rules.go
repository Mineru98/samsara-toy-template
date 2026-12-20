package domain

import (
	"crypto/rand"
	"fmt"
	"strings"
	"unicode/utf8"
)

func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("failed to generate random uuid: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	)
}

func ValidateID(raw, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ValidationError("INVALID_ID", field, "identifier must not be empty")
	}
	if strings.ContainsAny(trimmed, " \t\r\n") {
		return "", ValidationError("INVALID_ID", field, "identifier must not contain whitespace")
	}
	return trimmed, nil
}

func ValidateTitle(raw string, maxLen int, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ValidationError("TITLE_REQUIRED", field, "title must not be empty")
	}
	if utf8.RuneCountInString(trimmed) > maxLen {
		return "", ValidationError(
			"TITLE_TOO_LONG",
			field,
			fmt.Sprintf("title must be at most %d characters", maxLen),
		)
	}
	return trimmed, nil
}

func ValidateDescription(raw string, maxLen int, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxLen {
		return "", ValidationError(
			"DESCRIPTION_TOO_LONG",
			field,
			fmt.Sprintf("description must be at most %d characters", maxLen),
		)
	}
	return trimmed, nil
}

func ValidatePosition(pos int, field string) error {
	if pos < 0 {
		return ValidationError("INVALID_POSITION", field, "position must be greater than or equal to 0")
	}
	return nil
}
