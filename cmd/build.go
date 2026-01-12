package cmd

import (
	"dockkit/internal"
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build docker image from Dockerfile",
	Run: func(cmd *cobra.Command, args []string) {
		settings, err := LoadSettings(settingFile)
		if err != nil {
			fmt.Printf("Load settings fail, err:%v\n", err)

		}
		client := internal.GetDockerClient(&settings)
		if image == "" {
			fmt.Println("❌ Error: --name 参数是必须的，请使用 --name 指定镜像名")
			os.Exit(1)
		}
		if contextDir == "" {
			contextDir = "."
		}
		if err := client.BuildImageWithBuildx(dockerfile, image, contextDir); err != nil {
			fmt.Println("Build failed:", err)
		}
		fmt.Println("Build succeeded.")
		if buildWithPush {
			if err := PushImage2Registry(settings, image); err != nil {
				fmt.Printf("Push iamge to registry fail, err:[%v]\n", err)
			}
		}
		fmt.Printf("Push image [%s] succeed", image)
	},
}

func init() {
	buildCmd.Flags().StringVar(&dockerfile, "file", "Dockerfile", "Path to Dockerfile")
	buildCmd.Flags().StringVar(&image, "name", "", "Image name to tag")
	buildCmd.Flags().StringVar(&contextDir, "contextdir", ".", "Build image use context path")
	buildCmd.Flags().BoolVar(&buildWithPush, "withPush", false, "Push image to private registry")
	buildCmd.Flags().StringVar(&settingFile, "settings", "", "Docker yet paramters in in!")
	buildCmd.MarkFlagRequired("name")
	rootCmd.AddCommand(buildCmd)
}
