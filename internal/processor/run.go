package processor

import (
	"errors"
	"fmt"

	"github.com/MaksimKosarevHSE/nginxctl/internal/command"
	"github.com/MaksimKosarevHSE/nginxctl/internal/command/apply"
)

func Run(args []string) error {

	if len(args) == 0 {
		return fmt.Errorf("nginxctl: provide at least 1 argument")
	}

	switch command.CommandName(args[0]) {
	case command.ApplyCommandName:
		applyCommand := apply.NewApplyCommand(args)
		if err := applyCommand.Flags.Parse(args[1:]); err != nil {
			return err
		}
		if err := applyCommand.Validate(); err != nil {
			return err
		}
		if err := applyCommand.Run(); err != nil {
			return err
		}
	default:
		return errors.New("nginxctl: unsupported command")
	}

	return nil
}
