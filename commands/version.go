package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/support"
)

type Version struct{}

func (*Version) Name() string        { return "version" }
func (*Version) Description() string { return "Display the application and framework versions" }

func (*Version) Run(ctx context.Context, c *console.Console) error {
	c.Linef("GoMenu %s (Laravel for Go %s)", support.Version, laravel.Version)

	return nil
}
