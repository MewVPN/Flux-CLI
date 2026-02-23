package cmd

import (
	"os"
	"time"

	"flux-cli/internal/log"
	"flux-cli/internal/ssh"

	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall Flux agent",
	Run: func(cmd *cobra.Command, args []string) {

		start := time.Now()

		client, err := ssh.NewClient(host, "")
		if err != nil {
			log.Error("SSH connection failed: " + err.Error())
			log.Result("uninstall", false, err, time.Since(start))
			os.Exit(1)
		}
		defer client.Close()

		exec := ssh.NewExecutor(client)

		log.Info("Stopping service (if exists)...")
		exec.Run("systemctl stop flux || true")

		log.Info("Disabling service (if exists)...")
		exec.Run("systemctl disable flux || true")

		log.Info("Resetting failed state (if any)...")
		exec.Run("systemctl reset-failed flux || true")

		log.Info("Removing systemd unit (if exists)...")
		exec.Run("rm -f /etc/systemd/system/flux.service || true")

		log.Info("Reloading systemd...")
		exec.Run("systemctl daemon-reload || true")

		log.Info("Removing /opt/flux (if exists)...")
		exec.Run("rm -rf /opt/flux || true")

		log.Info("Uninstall completed.")
		log.Result("uninstall", true, nil, time.Since(start))
	},
}

func init() {
	uninstallCmd.Flags().StringVar(&host, "host", "", "Server host")
	uninstallCmd.MarkFlagRequired("host")

	rootCmd.AddCommand(uninstallCmd)
}
