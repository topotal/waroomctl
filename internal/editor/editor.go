// Package editor opens files in the user's editor, like kubectl's
// pkg/cmd/util/editor.
package editor

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"runtime"
)

// Launch opens path with command and waits for the editor to exit. command
// may carry arguments (e.g. "code --wait"), so it runs through the shell.
func Launch(ctx context.Context, command, path string, stdin io.Reader, stdout, stderr io.Writer) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", command+` "`+path+`"`)
	} else {
		// Pass path as $1 so the shell neither splits nor expands it.
		c = exec.CommandContext(ctx, "sh", "-c", command+` "$1"`, "sh", path)
	}
	c.Stdin = stdin
	c.Stdout = stdout
	c.Stderr = stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("editor %q: %w", command, err)
	}
	return nil
}
