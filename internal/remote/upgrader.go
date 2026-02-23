package remote

import (
	"fmt"
	"time"

	"flux-cli/internal/log"
)

type Upgrader struct {
	exec    Executor
	version string
}

func NewUpgrader(exec Executor, version string) *Upgrader {
	return &Upgrader{exec: exec, version: version}
}

func (u *Upgrader) Upgrade() error {

	log.Info("Stopping service...")

	if _, _, err := u.exec.Run("systemctl stop flux"); err != nil {
		return err
	}

	log.Info("Creating backup...")

	if _, _, err := u.exec.Run(
		"test -f /opt/flux/agent && cp /opt/flux/agent /opt/flux/agent.bak",
	); err != nil {
		return err
	}

	deployer := NewDeployer(u.exec, u.version)

	if err := deployer.DeployBinary(); err != nil {
		log.Error("Deploy failed. Rolling back...")
		u.rollback()
		return err
	}

	log.Info("Starting service...")

	if _, _, err := u.exec.Run("systemctl start flux"); err != nil {
		log.Error("Start failed. Rolling back...")
		u.rollback()
		return err
	}

	if err := WaitForHealthy(u.exec, 20*time.Second); err != nil {
		log.Error("Health check failed. Rolling back...")
		u.rollback()
		return fmt.Errorf("upgrade failed: agent not healthy")
	}

	log.Info("Upgrade completed successfully.")
	return nil
}

func (u *Upgrader) rollback() {
	u.exec.Run("mv /opt/flux/agent.bak /opt/flux/agent")
	u.exec.Run("systemctl start flux")
}
