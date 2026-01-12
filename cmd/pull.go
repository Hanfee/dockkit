package cmd

import (
	"dockkit/internal"
	logger "dockkit/log"
	"fmt"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull docker image from public registry",
	Run: func(cmd *cobra.Command, args []string) {
		settings, err := LoadSettings(settingFile)
		if err != nil {
			fmt.Printf("Load settings fail, err:%v\n", err)
			return
		}
		client := internal.GetDockerClient(&settings)
		err = client.PullImage(image)
		if err != nil {
			logger.Error("Pull failed:", err)
			return
		}
		logger.Info("Pull succeeded.")
		if pullWithPush {
			if err := PushImage2Registry(settings, image); err != nil {
				fmt.Printf("Push iamge to registry fail, err:[%v]\n", err)
				return
			}
		}
	},
}

func init() {
	pullCmd.Flags().StringVar(&image, "image", "", "Image to pull")
	pullCmd.Flags().StringVar(&settingFile, "settings", "", "dockkit settings")
	pullCmd.Flags().BoolVar(&pullWithPush, "withPush", false, "Push image to private registry")
	pullCmd.MarkFlagRequired("image")

	rootCmd.AddCommand(pullCmd)
}
