package logging

func DefaultFields(service, version, env string) []any {
	return []any{
		"service", service,
		"version", version,
		"environment", env,
	}
}
