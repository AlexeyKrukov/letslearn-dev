package client

import (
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

func (c *PiClient) Run(ctx context.Context, role, prompt string, cont bool) (string, error) {
	roleFile := c.rolesDir + "/" + role + ".md"
	args := []string{"-p", "--no-tools", "--system-prompt", roleFile}
	if cont {
		args = append(args, "-c")
	}
	args = append(args, prompt)

	cmd := exec.CommandContext(ctx, "pi", args...)
	cmd.Env = append(os.Environ(), "HOME="+c.homeDir)

	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
