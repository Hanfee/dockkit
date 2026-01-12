package cmd

import (
	"dockkit/internal"
	"fmt"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push docker image to private registry",
	Run: func(cmd *cobra.Command, args []string) {
		settings, err := LoadSettings(settingFile)
		if err != nil {
			fmt.Printf("Load settings fail, err:%v\n", err)
			return
		}
		if err := PushImage2Registry(settings, image); err != nil {
			fmt.Printf("Push iamge to registry fail, err:[%v]\n", err)
			return
		}
	},
}

func PushImage2Registry(settings internal.Settings, image string) error {
	client := internal.GetDockerClient(&settings)
	auth := settings.AuthConfig
	skopeo := settings.Skopeo
	taggedImage := fmt.Sprintf("%s/%s/%s", auth.Registry, auth.Namespace, image)
	if err := client.TagImage(image, taggedImage); err != nil {
		return fmt.Errorf("Tagged image %s failed, err:%v", image, err)
	}

	if skopeo || useSkopeo {
		if err := client.UseSkopeoPushImageV1(taggedImage); err != nil {
			return fmt.Errorf("Use skopeo push [%s] failed, err:%v\n", taggedImage, err)
		}
	} else {
		if err := client.PushImage(taggedImage); err != nil {
			return fmt.Errorf("Push [%s] failed, err:%v\n", taggedImage, err)
		}
	}
	fmt.Printf("Push [%s] succeeded.\n", taggedImage)
	if removeAfterPush {
		//Clear local tagged image
		if err := client.RemoveImage(taggedImage); err != nil {
			return fmt.Errorf("Delete local tagged image:%s failed, err:%v\n", taggedImage, err)
		}
	}
	return nil
}

func init() {
	pushCmd.Flags().StringVar(&image, "image", "Image to push", "image name")
	pushCmd.Flags().StringVar(&settingFile, "setting", "", "Path to auth JSON file (default: $HOME/.dockkit/setting.json)")
	pushCmd.Flags().BoolVar(&removeAfterPush, "rm", true, "Remove the local image after pushing") // 新增 flag
	pushCmd.Flags().BoolVar(&useSkopeo, "useSkopeo", false, "Use skopeo push image to registry.")
	pushCmd.MarkFlagRequired("image")
	rootCmd.AddCommand(pushCmd)
}
