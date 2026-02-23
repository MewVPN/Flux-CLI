package ssh

import (
	"bytes"
	"fmt"

	"flux-cli/internal/log"
)

type Executor struct {
	client *Client
}

func NewExecutor(c *Client) *Executor {
	return &Executor{client: c}
}

func (e *Executor) Run(cmd string) (string, string, error) {

	session, err := e.client.conn.NewSession()
	if err != nil {
		return "", "", err
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	log.Remote(cmd)

	err = session.Run(cmd)

	if err != nil {
		return stdout.String(), stderr.String(),
			fmt.Errorf("process exited with error: %w", err)
	}

	return stdout.String(), stderr.String(), nil
}
