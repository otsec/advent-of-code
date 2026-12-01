package aoc

import (
	"fmt"
	"os/exec"
	"strings"
)

// CopyToClipboard is for macOS
func CopyToClipboard(text string) error {
	command := exec.Command("pbcopy")
	command.Stdin = strings.NewReader(text)

	if err := command.Run(); err != nil {
		return fmt.Errorf("error running pbcopy: %w", err)
	}

	return nil
}
