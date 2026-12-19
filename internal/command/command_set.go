package command

import "flag"

type CommandName string

const (
	ApplyCommandName CommandName = "apply" // apply configuration
)

type Command struct {
	Command     CommandName
	Description string
	Guide       string
	Flags       *flag.FlagSet
}

func NewCommand(
	command CommandName,
	description string,
	Guide string,
	flags *flag.FlagSet,
) *Command {
	return &Command{
		Command:     command,
		Description: description,
		Guide:       Guide,
		Flags:       flags,
	}
}
