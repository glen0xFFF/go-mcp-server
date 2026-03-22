package middleware

import "fmt"

func RequireString(value string, field string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}

func RequireIn[T comparable](value T, field string, allowed []T) error {
	for _, item := range allowed {
		if value == item {
			return nil
		}
	}
	return fmt.Errorf("%s has invalid value", field)
}
