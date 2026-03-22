package domain

import "context"

type ResourceReader func(ctx context.Context, uri string) (map[string]any, error)

type Resource struct {
	URI         string
	Description string
	Read        ResourceReader
}
