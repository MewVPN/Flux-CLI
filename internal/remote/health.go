package remote

import (
	"fmt"
	"time"

	"flux-cli/internal/log"
)

func WaitForHealthy(exec Executor, timeout time.Duration) error {

	log.Info("Waiting for agent health...")

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {

		_, _, err := exec.Run(
			"curl -sf http://localhost:8080/status > /dev/null",
		)

		if err == nil {
			log.Info("Agent is healthy.")
			return nil
		}

		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("agent did not become healthy within timeout")
}
