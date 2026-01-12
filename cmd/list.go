package cmd

import (
	"dockkit/internal"
	logger "dockkit/log"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List local docker images(docker images)",
	Run: func(cmd *cobra.Command, args []string) {
		client := internal.GetDockerClient(nil)
		err := client.ListImage()
		if err != nil {
			logger.Error("List images failed:", err)
			return
		}
		logger.Error("Listed")
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
