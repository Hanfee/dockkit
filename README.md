## 🚀 Dockkit
```
    ___           _          _ _
    /   \___   ___| | __ /\ /(_| |_
    / /\ / _ \ / __| |/ // //_| | __|
    / /_/| (_) | (__|   </ __ \| | |_
    /___,' \___/ \___|_|\_\/  \/|_|\__|
```
dockkit is a CLI tool to build, pull, tag, and push docker images with private registry support.


dockkit 是一个轻量级的命令行工具，帮助你更便捷地构建、拉取、推送 Docker 镜像，并支持私有镜像仓库。它旨在提供统一的镜像管理体验，让开发者无需直接依赖 Docker CLI 的复杂命令。

## ✨ 特性 Features

1. 🛠 构建镜像：从 Dockerfile 直接构建镜像

2. ⬇️ 拉取镜像：从公共镜像仓库拉取镜像
3. ⬆️ 推送镜像：支持推送到 私有仓库

4. 📦 镜像列表：查看本地已有的 Docker 镜像

5. 🔧 命令自动补全：支持 bash/zsh/fish 等

6. 🎯 统一体验：提供一致、简洁、可扩展的 CLI 接口

## 📦 安装 Installation
下载预编译二进制（推荐）

前往 Releases 页面下载对应平台的二进制文件：

chmod +x dockkit
mv dockkit /usr/local/bin/

### 源码构建
```git clone https://github.com/yourname/dockkit.git
cd dockkit
go build -o dockkit
```

1. 🚀 快速开始 Quick Start
查看帮助
```dockkit --help```

* 构建镜像
```dockkit build -t myapp:latest -f Dockerfile .```

* 拉取镜像
```dockkit pull ubuntu:22.04```

* 推送镜像到私有仓库
```dockkit push myregistry.local:5000/myapp:latest ```

* 列出本地镜像
``` dockkit list ```

* 启用命令自动补全

    ```dockkit completion bash > /etc/bash_completion.d/dockkit```

    ```shell dockkit completion zsh  > ~/.zsh/completions/_dockkit ```

2. 📚 命令说明 Commands
* build

    构建 Docker 镜像。

```dockkit build -t <tag> -f <Dockerfile> <context> ```

* pull

从公共仓库拉取镜像。

```dockkit pull <image>```

* push

 将镜像推送到私有仓库.

``` dockkit push --image <image>:<tag> --useSkopoe ```

* list

 显示本地镜像列表，等价于：

```dockkit list ```
```
+------------------------------+--------------------+--------------------+--------------------+----------+
| REPOSITORY                    | TAG                 | IMAGE ID            | CREATED             | SIZE      |
+------------------------------+--------------------+--------------------+--------------------+----------+
| kyuubi-test                   | v1.0                | 77a770ad4ff9        | 68h17m0s            | 2.6 GB    |
| flink-kubernetes-operator-j…  | 1.13-t1             | 01bca677e4a1        | 311h47m44s          | 193.4 MB  |
+------------------------------+--------------------+--------------------+--------------------+----------+
```

completion

生成指定 Shell 的补全脚本。

dockkit completion [bash|zsh|fish]

## 🔧 配置私有仓库 Registry Configuration
* 配置私有仓库和其他参数配置文件
  * 创建配置文件在 ~/.dockkit/setting.json
  * 配置如下
  ```json  
    { 
      "auth": {
        "registry": "registry.xx.com",
        "username": "<harbor account>",
        "password": "<harbor password>",
        "namespace": "<namspace>"
       },
      "advance": {
          "provenance": false,
          "os" : "linux",
          "arch" : "amd64",
          "platform": "",
          "skopeo":true
      } 
    }
   ```
## 🗂 项目结构 Project Structure
```
  ├── cmd/            # CLI 命令实现
  ├── internal/       # 核心功能逻辑
  ├── docs/           # 文档
  ├── go.mod
  └── main.go
```

## 🤝 贡献 Contributing

* 欢迎提交 Issue、Pull Request！

* Fork 本项目
  
* 创建分支：```git checkout -b feature/my-feature```
  
* 提交修改：```git commit -m 'Add some feature'``` 
  
* Push：```git push origin feature/my-feature```

## 提交 PR

### 📄 许可证 License

### 本项目使用 MIT License。