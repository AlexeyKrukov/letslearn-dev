package client

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
)

type PiClient struct {
	rolesDir string
	homeDir  string
}

func NewPiClient(rolesDir, homeDir string) *PiClient {
	return &PiClient{
		rolesDir: rolesDir,
		homeDir:  homeDir,
	}
}

func (c *PiClient) Run(ctx context.Context, role, prompt, sessionID string) (string, error) {
	roleFile := c.rolesDir + "/" + role + ".md"
	args := []string{"-p", "--no-tools", "--system-prompt", roleFile, "--session-id", sessionID, prompt}

	cmd := exec.CommandContext(ctx, "pi", args...)
	cmd.Env = append(os.Environ(), "HOME="+c.homeDir)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return strings.TrimSpace(stdout.String() + "\n" + stderr.String()), err
	}
	return strings.TrimSpace(stdout.String()), nil
}
