package remote

import (
	"fmt"
	"strings"

	"flux-cli/internal/agent"
	"flux-cli/internal/log"
)

type Executor interface {
	Run(cmd string) (stdout string, stderr string, err error)
}

type Deployer struct {
	exec    Executor
	version string
}

func NewDeployer(exec Executor, version string) *Deployer {
	return &Deployer{
		exec:    exec,
		version: version,
	}
}

func (d *Deployer) DeployBinary() error {

	if _, _, err := d.exec.Run("mkdir -p /opt/flux"); err != nil {
		return fmt.Errorf("failed to prepare /opt/flux: %w", err)
	}

	log.Info("Detecting OS...")

	osOut, osErr, err := d.exec.Run("uname -s")
	if err != nil {
		return wrapErr("failed to detect OS", osOut, osErr, err)
	}

	if strings.TrimSpace(osOut) != "Linux" {
		return fmt.Errorf("unsupported OS: %s", strings.TrimSpace(osOut))
	}

	log.Info("Detecting architecture...")

	archOut, archErr, err := d.exec.Run("uname -m")
	if err != nil {
		return wrapErr("failed to detect architecture", archOut, archErr, err)
	}

	binaryURL, err := agent.ResolveBinaryURL(d.version, archOut)
	if err != nil {
		return err
	}

	lastSlash := strings.LastIndex(binaryURL, "/")
	if lastSlash == -1 {
		return fmt.Errorf("invalid binary url")
	}

	checksumURL := binaryURL[:lastSlash] + "/checksums.txt"
	filename := binaryURL[lastSlash+1:]

	log.Info("Downloading checksums.txt...")

	if out, errOut, err := d.exec.Run(
		fmt.Sprintf("curl -fsSL %s -o /opt/flux/checksums.txt", checksumURL),
	); err != nil {
		return wrapErr("failed to download checksums", out, errOut, err)
	}

	log.Info("Extracting expected checksum...")

	cmd := fmt.Sprintf("grep %s /opt/flux/checksums.txt | awk '{print $1}'", filename)
	expectedOut, errOut, err := d.exec.Run(cmd)
	if err != nil {
		return wrapErr("failed to extract checksum", expectedOut, errOut, err)
	}

	expected := strings.TrimSpace(expectedOut)
	if expected == "" {
		return fmt.Errorf("checksum not found for %s", filename)
	}

	log.Info("Downloading new binary...")

	if out, errOut, err := d.exec.Run(
		fmt.Sprintf("curl -fsSL %s -o /opt/flux/agent.new", binaryURL),
	); err != nil {
		return wrapErr("failed to download binary", out, errOut, err)
	}

	log.Info("Verifying sha256...")

	verifyCmd := "sha256sum /opt/flux/agent.new | awk '{print $1}'"
	actualOut, errOut, err := d.exec.Run(verifyCmd)
	if err != nil {
		return wrapErr("failed to calculate sha256", actualOut, errOut, err)
	}

	actual := strings.TrimSpace(actualOut)
	if actual != expected {
		return fmt.Errorf("checksum mismatch: expected %s got %s", expected, actual)
	}

	log.Info("Replacing binary...")

	if _, _, err := d.exec.Run("mv /opt/flux/agent.new /opt/flux/agent"); err != nil {
		return fmt.Errorf("failed to replace binary: %w", err)
	}

	if _, _, err := d.exec.Run("chmod +x /opt/flux/agent"); err != nil {
		return fmt.Errorf("failed to chmod agent: %w", err)
	}

	log.Info("Binary deployment completed.")
	return nil
}

func wrapErr(message, stdout, stderr string, err error) error {
	return fmt.Errorf(
		"%s\nstdout:\n%s\nstderr:\n%s\noriginal error: %w",
		message,
		stdout,
		stderr,
		err,
	)
}
