package cmd

import (
	"os"
	"time"

	"flux-cli/internal/log"
	"flux-cli/internal/remote"
	"flux-cli/internal/ssh"

	"github.com/spf13/cobra"
)

var (
	host     string
	password string
	version  string
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install Flux agent on remote server",
	Run: func(cmd *cobra.Command, args []string) {

		start := time.Now()

		log.Info("Preparing SSH key...")

		if err := ssh.EnsureKeyExists(); err != nil {
			log.Error("Failed to prepare SSH key: " + err.Error())
			log.Result("install", false, err, time.Since(start))
			os.Exit(1)
		}

		client, err := ssh.NewClient(host, password)
		if err != nil {
			log.Error("SSH connection failed: " + err.Error())
			log.Result("install", false, err, time.Since(start))
			os.Exit(1)
		}
		defer client.Close()

		if password != "" {
			log.Info("Installing SSH public key on server...")
			if err := ssh.InstallPublicKey(client); err != nil {
				log.Error("Failed to install SSH key: " + err.Error())
				log.Result("install", false, err, time.Since(start))
				os.Exit(1)
			}
			log.Info("SSH key installed.")
		}

		exec := ssh.NewExecutor(client)
		installer := remote.NewInstaller(exec, version)

		if err := installer.Install(); err != nil {
			log.Error("Installation failed: " + err.Error())
			log.Result("install", false, err, time.Since(start))
			os.Exit(1)
		}

		log.Info("Flux agent installed successfully.")
		log.Result("install", true, nil, time.Since(start))
	},
}

func init() {
	installCmd.Flags().StringVar(&host, "host", "", "Server host")
	installCmd.Flags().StringVar(&password, "pass", "", "Root SSH password (first install only)")
	installCmd.Flags().StringVar(&version, "version", "latest", "Agent version")

	installCmd.MarkFlagRequired("host")

	rootCmd.AddCommand(installCmd)
}
