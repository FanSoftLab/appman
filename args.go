package main

import (
	"slices"
	"strings"

	"github.com/urfave/cli/v2"
)

// reorderArgs moves flags in front of positional arguments.
//
// urfave/cli stops parsing flags at the first positional argument, so
// "appman remove firefox --yes" would silently ignore --yes.
func reorderArgs(app *cli.App, args []string) []string {
	if slices.Contains(args, "--generate-bash-completion") {
		return args
	}

	var cmd *cli.Command
	commands, i := app.Commands, 1
	for i < len(args) {
		next := findCommand(commands, args[i])
		if next == nil {
			break
		}
		cmd, commands = next, next.Subcommands
		i++
	}
	if cmd == nil || len(cmd.Subcommands) > 0 {
		return args
	}

	var flags, positional []string
	rest := args[i:]
	for j := 0; j < len(rest); j++ {
		arg := rest[j]
		if arg == "--" {
			positional = append(positional, rest[j+1:]...)
			break
		}
		if len(arg) < 2 || arg[0] != '-' {
			positional = append(positional, arg)
			continue
		}
		flags = append(flags, arg)
		if takesValue(cmd, arg) && j+1 < len(rest) {
			j++
			flags = append(flags, rest[j])
		}
	}

	out := append(slices.Clone(args[:i]), flags...)
	if len(positional) > 0 {
		// "--" keeps positional arguments that start with "-" positional.
		out = append(append(out, "--"), positional...)
	}
	return out
}

func findCommand(commands []*cli.Command, name string) *cli.Command {
	for _, c := range commands {
		if c.HasName(name) {
			return c
		}
	}
	return nil
}

// takesValue reports whether arg is a flag whose value is the next argument.
func takesValue(cmd *cli.Command, arg string) bool {
	name := strings.TrimLeft(arg, "-")
	if strings.Contains(name, "=") {
		return false
	}
	for _, f := range cmd.Flags {
		if slices.Contains(f.Names(), name) {
			_, isBool := f.(*cli.BoolFlag)
			return !isBool
		}
	}
	return false
}
