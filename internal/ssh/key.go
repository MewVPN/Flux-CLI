package ssh

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func EnsureKeyExists() error {

	home, _ := os.UserHomeDir()
	keyDir := filepath.Join(home, ".flux")
	keyPath := filepath.Join(keyDir, "id_ed25519")

	if _, err := os.Stat(keyPath); err == nil {
		return nil
	}

	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return err
	}

	cmd := exec.Command("ssh-keygen",
		"-t", "ed25519",
		"-f", keyPath,
		"-N", "",
	)

	return cmd.Run()
}

func InstallPublicKey(client *Client) error {

	home, _ := os.UserHomeDir()
	pubPath := filepath.Join(home, ".flux", "id_ed25519.pub")

	pubKey, err := os.ReadFile(pubPath)
	if err != nil {
		return err
	}

	session, err := client.conn.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	var stdout bytes.Buffer
	session.Stdout = &stdout

	cmd := fmt.Sprintf(`
mkdir -p /root/.ssh &&
chmod 700 /root/.ssh &&
echo '%s' >> /root/.ssh/authorized_keys &&
chmod 600 /root/.ssh/authorized_keys
`, string(pubKey))

	return session.Run(cmd)
}
