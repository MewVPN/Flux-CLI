package cmd

import (
	"os"
	"time"

	"flux-cli/internal/log"
	"flux-cli/internal/remote"
	"flux-cli/internal/ssh"

	"github.com/spf13/cobra"
)

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade Flux agent on remote server",
	Run: func(cmd *cobra.Command, args []string) {

		start := time.Now()

		client, err := ssh.NewClient(host, "")
		if err != nil {
			log.Error("SSH connection failed: " + err.Error())
			log.Result("upgrade", false, err, time.Since(start))
			os.Exit(1)
		}
		defer client.Close()

		exec := ssh.NewExecutor(client)
		upgrader := remote.NewUpgrader(exec, version)

		if err := upgrader.Upgrade(); err != nil {
			log.Error("Upgrade failed: " + err.Error())
			log.Result("upgrade", false, err, time.Since(start))
			os.Exit(1)
		}

		log.Info("Upgrade completed successfully.")
		log.Result("upgrade", true, nil, time.Since(start))
	},
}

func init() {
	upgradeCmd.Flags().StringVar(&host, "host", "", "Server host")
	upgradeCmd.Flags().StringVar(&version, "version", "latest", "Agent version")

	upgradeCmd.MarkFlagRequired("host")

	rootCmd.AddCommand(upgradeCmd)
}
