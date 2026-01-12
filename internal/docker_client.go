package internal

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	image2 "github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/archive"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Advance struct {
	Provenance bool   `json:"provenance"`
	Platform   string `json:"platform"`
	Skopeo     bool   `json:"skopeo"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
}
type AuthConfig struct {
	Registry  string `json:"registry"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Namespace string `json:"namespace"`
}
type Settings struct {
	Advance    `json:"advance"`
	AuthConfig `json:"auth"`
}

type DockerClient struct {
	cli      *client.Client
	settings *Settings
}

func GetDockerClient(settings *Settings) *DockerClient {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	return &DockerClient{
		cli:      cli,
		settings: settings,
	}
}

func (client *DockerClient) PullImage(image string) error {
	//ctx := context.Background()
	//fmt.Printf("Pulling image platform %s\n", client.settings.Platform)
	//reader, err := client.cli.ImagePull(ctx, image, image2.PullOptions{
	//	Platform: client.settings.Platform,
	//})
	//if err != nil {
	//	return err
	//}
	//defer reader.Close()
	//return displayPushProgress(reader)
	// 构建 docker 命令
	platform := fmt.Sprintf("%s/%s", client.settings.OS, client.settings.Arch)
	var cmd *exec.Cmd
	if platform != "" {
		cmd = exec.CommandContext(context.Background(), "docker", "pull", "--platform", platform, image)
	} else {
		cmd = exec.CommandContext(context.Background(), "docker", "pull", image)
	}
	// 连接 stdout 和 stderr，输出拉取过程
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 执行命令
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}

	return nil
}

func (client *DockerClient) TagImage(source, target string) error {
	ctx := context.Background()
	return client.cli.ImageTag(ctx, source, target)
}
func (client *DockerClient) PushImage(image string) error {
	platform := fmt.Sprintf("%s/%s", client.settings.OS, client.settings.Arch)
	// 1. docker login
	loginCmd := exec.CommandContext(context.Background(), "docker", "login",
		client.settings.Registry,
		"-u", client.settings.AuthConfig.Username,
		"-p", client.settings.AuthConfig.Password,
	)
	loginCmd.Stdout = os.Stdout
	loginCmd.Stderr = os.Stderr
	if err := loginCmd.Run(); err != nil {
		return fmt.Errorf("docker login failed: %w", err)
	}
	// 2. docker push
	var pushCmd *exec.Cmd
	if platform != "" {
		pushCmd = exec.CommandContext(context.Background(), "docker", "push", "--platform", platform, image)
	} else {
		pushCmd = exec.CommandContext(context.Background(), "docker", "push", image)
	}
	pushCmd.Stdout = os.Stdout
	pushCmd.Stderr = os.Stderr

	if err := pushCmd.Run(); err != nil {
		return fmt.Errorf("docker push failed: %w", err)
	}

	return nil
}
func (client *DockerClient) UseSkopeoPushImage(image string) error {
	skopeoPath := os.Getenv("SKOPEO_PATH")
	if skopeoPath == "" {
		skopeoPath = "/opt/homebrew/bin/skopeo"
	}
	// 检查 skopeo 是否可用
	checkCmd := exec.Command(skopeoPath, "--version")
	if err := checkCmd.Run(); err != nil {
		return fmt.Errorf("skopeo not available at path %s: %w", skopeoPath, err)
	}
	// 1. docker save 到本地 tar 文件
	tarFile := fmt.Sprintf("%s.tar", strings.ReplaceAll(image, "/", "_"))
	tarFile = strings.ReplaceAll(tarFile, ":", "_")

	saveCmd := exec.Command("docker", "save", image, "-o", tarFile)
	saveCmd.Stdout = os.Stdout
	saveCmd.Stderr = os.Stderr
	if err := saveCmd.Run(); err != nil {
		return fmt.Errorf("docker save failed: %w", err)
	}

	// 2. skopeo login
	loginCmd := exec.Command(skopeoPath, "login",
		"--username", client.settings.Username,
		"--password", client.settings.Password,
		client.settings.Registry,
	)
	loginCmd.Stdout = os.Stdout
	loginCmd.Stderr = os.Stderr
	if err := loginCmd.Run(); err != nil {
		return fmt.Errorf("skopeo login failed: %w", err)
	}

	// 3. 构建目标 image（确保是 docker://xxx/xxx:tag 格式）
	var target string
	if strings.HasPrefix(image, client.settings.Registry) {
		// 已包含 registry，全路径
		target = fmt.Sprintf("docker://%s", image)
	} else {
		// 不包含 registry，拼接上
		target = fmt.Sprintf("docker://%s/%s/%s", client.settings.Registry, client.settings.Namespace, image)
	}

	// 4. skopeo copy（使用 schema v2）
	copyCmd := exec.Command(skopeoPath, "copy",
		"--override-arch", client.settings.Arch,
		"--format", "v2s2",
		fmt.Sprintf("docker-archive:%s", tarFile),
		target,
	)
	copyCmd.Stdout = os.Stdout
	copyCmd.Stderr = os.Stderr
	if err := copyCmd.Run(); err != nil {
		return fmt.Errorf("skopeo copy failed: %w", err)
	}

	// 5. 删除临时文件
	if err := os.Remove(tarFile); err != nil {
		fmt.Printf("warning: failed to remove tar file: %v\n", err)
	}

	return nil

}
func (client *DockerClient) UseSkopeoPushImageV1(image string) error {
	skopeoPath := os.Getenv("SKOPEO_PATH")
	if skopeoPath == "" {
		skopeoPath = "/opt/homebrew/bin/skopeo"
	}

	// 检查 skopeo 是否可用
	if err := exec.Command(skopeoPath, "--version").Run(); err != nil {
		return fmt.Errorf("skopeo not available at path %s: %w", skopeoPath, err)
	}

	// 登录一次（如果没有登录过）
	loginCmd := exec.Command(skopeoPath, "login",
		"--username", client.settings.Username,
		"--password", client.settings.Password,
		client.settings.Registry,
	)
	loginCmd.Stdout = os.Stdout
	loginCmd.Stderr = os.Stderr
	if err := loginCmd.Run(); err != nil {
		return fmt.Errorf("skopeo login failed: %w", err)
	}

	// 构建目标镜像地址
	var target string
	if strings.HasPrefix(image, client.settings.Registry) {
		// 已包含 registry，全路径
		target = fmt.Sprintf("docker://%s", image)
	} else {
		// 拼接 registry/namespace/image
		target = fmt.Sprintf("docker://%s/%s/%s", client.settings.Registry, client.settings.Namespace, image)
	}

	// 直接从 docker-daemon 拷贝（无需 docker save）
	source := fmt.Sprintf("docker-daemon:%s", image)

	copyCmd := exec.Command(skopeoPath, "copy",
		"--override-arch", client.settings.Arch, // 指定架构
		"--override-os", client.settings.OS,
		"--format", "v2s2", // 强制 schema v2
		source,
		target,
	)
	copyCmd.Stdout = os.Stdout
	copyCmd.Stderr = os.Stderr
	if err := copyCmd.Run(); err != nil {
		return fmt.Errorf("skopeo copy failed: %w", err)
	}

	return nil
}
func (client *DockerClient) BuildImageWithVersion(dockerfilePath string, version, imageName string) error {
	if version == "" {
		version = "latest"
	}
	tag := fmt.Sprintf("%s:%s", imageName, version)
	return client.BuildImage(dockerfilePath, tag)
}
func (client *DockerClient) BuildImageWithBuildx(dockerfilePath, tag string, contextDir string) error {
	dir, file := filepath.Split(dockerfilePath)

	// 构造 docker build 参数
	args := []string{"build"}

	// 判断是否需要加 --platform
	if client.settings.OS != "" && client.settings.Arch != "" {
		archParam := fmt.Sprintf("--platform=%s/%s", client.settings.OS, client.settings.Arch)
		args = append(args, archParam)
	}

	args = append(args,
		"-t", tag,
		"-f", file,
		contextDir,
	)

	cmd := exec.Command("docker", args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Running command: docker %v\n", args)

	return cmd.Run()
}
func (client *DockerClient) BuildImage(dockerfilePath string, tag string) error {
	ctx := context.Background()
	dir, file := filepath.Split(dockerfilePath)
	tar, err := archive.TarWithOptions(dir, &archive.TarOptions{})
	if err != nil {
		return err
	}
	defer tar.Close()
	prov := "false"

	options := types.ImageBuildOptions{
		Tags:        []string{tag},
		Dockerfile:  file,
		Remove:      true,
		ForceRemove: true,
		Version:     types.BuilderV1,
		BuildArgs: map[string]*string{
			"provenance": &prov,
		},
	}

	res, err := client.cli.ImageBuild(ctx, tar, options)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return displayPushProgress(res.Body)
}

func (client *DockerClient) ListImage() error {
	ctx := context.Background()
	images, err := client.cli.ImageList(ctx, image2.ListOptions{})
	if err != nil {
		return err
	}

	// 表头列宽
	colWidths := []int{30, 20, 20, 20, 10}
	// 打印边框行
	printBorder(colWidths)

	// 打印表头行
	printRow(colWidths, []string{"REPOSITORY", "TAG", "IMAGE ID", "CREATED", "SIZE"})

	// 打印边框行
	printBorder(colWidths)

	for _, imageItem := range images {
		createdTime := time.Unix(imageItem.Created, 0)
		createdAgo := time.Since(createdTime).Round(time.Second)

		size := byteCountDecimal(imageItem.Size)

		repoTags := imageItem.RepoTags
		if len(repoTags) == 0 {
			printRow(colWidths, []string{"<none>", "<none>", trimImageID(imageItem.ID), createdAgo.String(), size})
		} else {
			for _, tag := range repoTags {
				repo, tagName := parseRepoTag(tag)
				printRow(colWidths, []string{repo, tagName, trimImageID(imageItem.ID), createdAgo.String(), size})
			}
		}
	}

	// 结尾边框
	printBorder(colWidths)

	return nil
}

func (client *DockerClient) RemoveImage(image string) error {
	// 使用标准 ImageRemove API
	removed, err := client.cli.ImageRemove(context.Background(), image, image2.RemoveOptions{
		Force:         true,
		PruneChildren: true,
	})
	if err != nil {
		return err
	}
	// 打印被删除的镜像信息
	for _, r := range removed {
		if r.Deleted != "" {
			fmt.Println("Deleted:", r.Deleted)
		} else if r.Untagged != "" {
			fmt.Println("Untagged:", r.Untagged)
		}
	}
	return nil
}

func displayPushProgress(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	layerOrder := []string{}
	layerStatus := make(map[string]string)
	layerSeen := make(map[string]bool)

	printLines := func() {
		// 回退 N 行
		for i := 0; i < len(layerOrder); i++ {
			fmt.Print("\033[F") // ANSI 转义符：光标回退一行
		}

		for _, id := range layerOrder {
			fmt.Printf("%-16s: %s\n", id, layerStatus[id])
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		var msg map[string]interface{}
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}

		id, _ := msg["id"].(string)
		status, _ := msg["status"].(string)
		progress, _ := msg["progress"].(string)

		if id != "" {
			if !layerSeen[id] {
				layerOrder = append(layerOrder, id)
				layerSeen[id] = true
				layerStatus[id] = fmt.Sprintf("%-22s %s", status, progress)
				fmt.Printf("%-16s: %-22s %s\n", id, status, progress)
			} else {
				layerStatus[id] = fmt.Sprintf("%-22s %s", status, progress)
				printLines()
			}
		} else if status != "" {
			fmt.Println(status)
		}
	}

	return scanner.Err()
}
func displayPushProgressDebug(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
	return scanner.Err()
}
