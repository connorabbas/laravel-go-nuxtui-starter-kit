package commands

import (
	"context"
	"flag"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/internal/frontendcontracts"
	"app/services"
)

type FrontendGenerate struct {
	check bool
}

func (*FrontendGenerate) Name() string { return "frontend:generate" }
func (*FrontendGenerate) Description() string {
	return "Generate TypeScript declarations and named frontend routes"
}

func (cmd *FrontendGenerate) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.check, "check", false, "Check that both generated files are current without writing")
}

func (cmd *FrontendGenerate) Run(ctx context.Context, c *console.Console) error {
	root := config.From(ctx).App.BasePath
	if err := frontendcontracts.Generate(root, services.From(ctx).Routes(), cmd.check); err != nil {
		return err
	}

	if cmd.check {
		c.Line("Frontend contracts are current.")
	}

	return nil
}
