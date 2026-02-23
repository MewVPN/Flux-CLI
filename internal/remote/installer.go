package remote

import (
	_ "embed"
	"fmt"
	"time"

	"flux-cli/internal/log"
)

//go:embed systemd.ini
var systemdUnit string

type Installer struct {
	exec    Executor
	version string
}

func NewInstaller(exec Executor, version string) *Installer {
	return &Installer{exec: exec, version: version}
}

func (i *Installer) Install() error {

	log.Info("Checking if Flux is already installed...")

	if _, _, err := i.exec.Run("test -f /etc/systemd/system/flux.service"); err == nil {
		return fmt.Errorf("flux is already installed (flux.service exists). use upgrade or uninstall first")
	}

	log.Info("Verifying systemd...")

	if err := VerifySystemd(i.exec); err != nil {
		return err
	}

	log.Info("Uploading systemd unit...")

	cmd := fmt.Sprintf(
		"cat > /etc/systemd/system/flux.service << 'EOF'\n%s\nEOF",
		systemdUnit,
	)

	if _, _, err := i.exec.Run(cmd); err != nil {
		return err
	}

	if _, _, err := i.exec.Run("systemctl daemon-reload"); err != nil {
		return err
	}

	deployer := NewDeployer(i.exec, i.version)

	if err := deployer.DeployBinary(); err != nil {
		return err
	}

	if _, _, err := i.exec.Run("systemctl enable flux"); err != nil {
		return err
	}

	log.Info("Starting service...")

	if _, _, err := i.exec.Run("systemctl start flux"); err != nil {
		return err
	}

	if err := WaitForHealthy(i.exec, 20*time.Second); err != nil {
		return err
	}

	log.Info("Installation completed successfully.")
	return nil
}
