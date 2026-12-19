package apply

import (
	"fmt"
	"strings"
)

func (cmd *ApplyCommand) Validate() error {
	if strings.TrimSpace(cmd.source) == "" {
		return fmt.Errorf("%s: provide --source", cmd.Command.Command)
	}
	if strings.TrimSpace(cmd.target) == "" {
		return fmt.Errorf("%s: provide --target", cmd.Command.Command)
	}

	return nil
}
