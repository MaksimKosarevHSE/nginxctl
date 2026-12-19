package apply

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/MaksimKosarevHSE/nginxctl/internal/command"
)

type ApplyCommand struct {
	command.Command

	source          string
	target          string
	nginxExecutable string
}

func NewApplyCommand(args []string) *ApplyCommand {
	flags := flag.NewFlagSet(string(command.ApplyCommandName), flag.ContinueOnError)

	cmd := &ApplyCommand{
		Command: *command.NewCommand(
			command.ApplyCommandName,
			"Apply new nginx configuration from source to target",
			"to do",
			flags,
		),
	}

	flags.StringVar(&cmd.source, "source", "", "Path to the new config")
	flags.StringVar(&cmd.target, "target", "", "Path to the current config")
	flags.StringVar(&cmd.nginxExecutable, "nginx", "nginx", "Nginx executable name or path")

	return cmd
}

func (cmd *ApplyCommand) Run() error {
	data, err := os.ReadFile(cmd.source)
	if err != nil {
		return fmt.Errorf("read %q: %w", cmd.source, err)
	}

	nginxPath, err := exec.LookPath(cmd.nginxExecutable)
	if err != nil {
		return fmt.Errorf("find nginx executable %q: %w", cmd.nginxExecutable, err)
	}

	dir, err := filepath.Abs(filepath.Dir(cmd.target))
	if err != nil {
		return fmt.Errorf("resolve config directory for %q: %w", cmd.target, err)
	}

	tmp, err := os.CreateTemp(dir, ".nginxctl-*")
	if err != nil {
		return fmt.Errorf("create temporary config in %q: %w", dir, err)
	}
	defer os.Remove(tmp.Name())

	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if writeErr != nil {
		return fmt.Errorf("write temporary config: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close temporary config: %w", closeErr)
	}

	output, err := exec.Command(
		nginxPath,
		"-t",
		"-c", tmp.Name(),
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("nginx -t: %w\n%s", err, output)
	}
	fmt.Print(string(output))

	oldConfig, err := os.ReadFile(cmd.target)
	if err != nil {
		return fmt.Errorf("read current config %q: %w", cmd.target, err)
	}

	backup, err := os.CreateTemp(dir, ".nginxctl-backup-*")
	if err != nil {
		return fmt.Errorf("create backup in %q: %w", dir, err)
	}
	backupPath := backup.Name()

	if _, err := backup.Write(oldConfig); err != nil {
		_ = backup.Close()
		_ = os.Remove(backupPath)
		return fmt.Errorf("write backup %q: %w", backupPath, err)
	}

	if err := backup.Close(); err != nil {
		_ = os.Remove(backupPath)
		return fmt.Errorf("close backup %q: %w", backupPath, err)
	}

	fmt.Printf("Backup saved: %s\n", backupPath)

	info, err := os.Stat(cmd.target)
	if err != nil {
		return fmt.Errorf("read permissions for %q: %w", cmd.target, err)
	}

	if err := os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return fmt.Errorf("set temporary config permissions: %w", err)
	}

	if err := os.Rename(tmp.Name(), cmd.target); err != nil {
		return fmt.Errorf("replace config %q: %w", cmd.target, err)
	}

	output, err = exec.Command(
		nginxPath,
		"-s", "reload",
	).CombinedOutput()

	if err != nil {
		reloadErr := fmt.Errorf("nginx reload: %w\n%s", err, output)

		if restoreErr := os.Chmod(backupPath, info.Mode().Perm()); restoreErr != nil {
			return fmt.Errorf("%w\nset backup permissions for %q: %w", reloadErr, backupPath, restoreErr)
		}

		if restoreErr := os.Rename(backupPath, cmd.target); restoreErr != nil {
			return fmt.Errorf("%w\nrestore %q from %q: %w",
				reloadErr, cmd.target, backupPath, restoreErr)
		}

		return fmt.Errorf("previous config restored: %w", reloadErr)
	}
	fmt.Print(string(output))
	return nil
}
