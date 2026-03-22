package middleware

import "fmt"

func RecoverPanic(err any) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("panic recovered: %v", err)
}
