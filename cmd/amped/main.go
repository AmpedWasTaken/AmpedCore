package main

import (
	"context"
	"fmt"
	"os"

	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
	"github.com/AmpedWasTaken/AmpedCore/internal/ui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "amped:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	reg := module.NewRegistry()
	if err := reg.Register(module.Doctor{}); err != nil {
		return err
	}
	if len(args) == 0 {
		return ui.Run(reg)
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Println("amped tui | modules | run <module> | project check <file.scl>")
	case "tui":
		return ui.Run(reg)
	case "modules":
		for _, m := range reg.List() {
			fmt.Printf("%-20s %s\n", m.ID, m.Description)
		}
	case "run":
		if len(args) != 2 {
			return fmt.Errorf("usage: amped run <module>")
		}
		result, err := reg.Run(context.Background(), args[1])
		if err != nil {
			return err
		}
		fmt.Println(result.Summary)
	case "project":
		if len(args) != 3 || args[1] != "check" {
			return fmt.Errorf("usage: amped project check <file.scl>")
		}
		cfg, err := project.Load(args[2])
		if err != nil {
			return err
		}
		fmt.Printf("Valid project: %s (%d workers, %ds timeout)\n", cfg.Name, cfg.Workers, cfg.TimeoutSeconds)
	default:
		return fmt.Errorf("unknown command %q; run amped help", args[0])
	}
	return nil
}
