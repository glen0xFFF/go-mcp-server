package validation

import (
	"fmt"
	"math"
	"strings"

	apperrors "mcp-server-go/internal/errors"
)

func RequiredString(field, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", apperrors.MissingParameter(field)
	}
	return trimmed, nil
}

func NumberInRange(field string, value, min, max float64) (float64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, apperrors.InvalidInput(fmt.Sprintf("field '%s' must be a finite number", field))
	}
	if value < min || value > max {
		return 0, apperrors.InvalidInput(
			fmt.Sprintf("field '%s' must be between %v and %v", field, min, max),
		)
	}
	return value, nil
}

func EnumString(field, value string, allowed ...string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return "", apperrors.MissingParameter(field)
	}

	for _, candidate := range allowed {
		if trimmed == strings.ToLower(candidate) {
			return trimmed, nil
		}
	}

	return "", apperrors.InvalidInput(
		fmt.Sprintf("field '%s' must be one of: %s", field, strings.Join(allowed, ", ")),
	)
}
