package internal

import (
	"fmt"
	"testing"
)

func TestPullImage(t *testing.T) {
	auth := Settings{}
	client := GetDockerClient(&auth)
	testImage := "busybox:unstable-glibc"
	err := client.PullImage(testImage)
	if err != nil {
		t.Errorf("Pull image %s fail, error:%v\n", testImage, err)
	}
}

func TestBuildImage(t *testing.T) {
	client := GetDockerClient(&Settings{})
	imageTag := "dockkit-test:latest"
	dockerfilePath := "../resource/Dockerfile"
	if err := client.BuildImageWithBuildx(dockerfilePath, imageTag, "."); err != nil {
		t.Errorf("Build image %s fail, error:%v\n", imageTag, err)
	}
}

func TestTagImage(t *testing.T) {
	settings := &Settings{
		Advance{},
		AuthConfig{
			Registry:  "temp.registry.cn",
			Username:  "xx",
			Password:  "yy",
			Namespace: "dockerlift",
		},
	}

	client := GetDockerClient(settings)
	sourceImageTag := "dockkit-test:latest"
	targetImageTag := fmt.Sprintf("%s/%s/%s", settings.Registry, settings.Namespace, sourceImageTag)
	if err := client.TagImage(sourceImageTag, targetImageTag); err != nil {
		t.Errorf("Tag image %s to %s\n", sourceImageTag, targetImageTag)
	}
}

func TestPushImage(t *testing.T) {
	settings := &Settings{
		Advance{},
		AuthConfig{
			Registry:  "temp.registry.cn",
			Username:  "xx",
			Password:  "yy",
			Namespace: "dockerlift",
		},
	}
	sourceImageTag := "dockkit-test:latest"
	client := GetDockerClient(settings)
	targetImageTag := fmt.Sprintf("%s/%s/%s", settings.Registry, settings.Namespace, sourceImageTag)
	if err := client.TagImage(sourceImageTag, targetImageTag); err != nil {
		t.Errorf("Tag image %s to %s\n", sourceImageTag, targetImageTag)
	}

	if err := client.PushImage(targetImageTag); err != nil {
		t.Errorf("Push image %s fail\n", targetImageTag)
	}

}
