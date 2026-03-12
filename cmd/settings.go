package cmd

import (
	"dockkit/internal"
	logger "dockkit/log"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// 环境变量名称常量
const (
	EnvRegistry   = "DOCKKIT_REGISTRY"
	EnvUsername   = "DOCKKIT_USERNAME"
	EnvPassword   = "DOCKKIT_PASSWORD"
	EnvNamespace  = "DOCKKIT_NAMESPACE"
	EnvOS         = "DOCKKIT_OS"
	EnvArch       = "DOCKKIT_ARCH"
	EnvPlatform   = "DOCKKIT_PLATFORM"
	EnvSkopeo     = "DOCKKIT_SKOPEO"
	EnvProvenance = "DOCKKIT_PROVENANCE"
)

func LoadSettings(settingFile string) (internal.Settings, error) {
	var settings internal.Settings
	fmt.Printf("setting file path:%s\n", settingFile)
	if settingFile != "" {
		fmt.Printf("Use [%s] dockkit settings\n", settingFile)
		data, err := os.ReadFile(settingFile)
		if err != nil {
			fmt.Printf("Failed to read auth file %s: %v\n", settingFile, err)
			return settings, err
		}
		err = json.Unmarshal(data, &settings)
		if err != nil {
			logger.Error("Invalid auth file format:", err)
			return settings, err
		}

	} else {
		// 默认从 $HOME/.dockkit/setting.json 加载
		homeDir, err := os.UserHomeDir()
		if err != nil {
			logger.Error("Unable to get home directory:", err)
			return settings, err
		}
		authPath := filepath.Join(homeDir, ".dockkit", "setting.json")
		fmt.Printf("Use [%s] settings\n", authPath)
		data, err := os.ReadFile(authPath)
		if err != nil {
			logger.Error("Failed to read default auth file %s: %v\n", authPath, err)
			return settings, err
		}
		err = json.Unmarshal(data, &settings)
		if err != nil {
			logger.Error("Invalid auth file format:", err)
			return settings, err
		}
	}

	// 环境变量覆盖配置文件（优先级：环境变量 > 配置文件）
	applyEnvOverrides(&settings)

	fmt.Printf("Loaded settings: %+v\n", settings)
	return settings, nil
}

// applyEnvOverrides 使用环境变量覆盖配置
func applyEnvOverrides(settings *internal.Settings) {
	// Auth 配置覆盖
	if v := os.Getenv(EnvRegistry); v != "" {
		settings.Registry = v
	}
	if v := os.Getenv(EnvUsername); v != "" {
		settings.Username = v
	}
	if v := os.Getenv(EnvPassword); v != "" {
		settings.Password = v
	}
	if v := os.Getenv(EnvNamespace); v != "" {
		settings.Namespace = v
	}

	// Advance 配置覆盖
	if v := os.Getenv(EnvOS); v != "" {
		settings.OS = v
	}
	if v := os.Getenv(EnvArch); v != "" {
		settings.Arch = v
	}
	if v := os.Getenv(EnvPlatform); v != "" {
		settings.Platform = v
	}
	if v := os.Getenv(EnvSkopeo); v != "" {
		if boolVal, err := strconv.ParseBool(v); err == nil {
			settings.Skopeo = boolVal
		}
	}
	if v := os.Getenv(EnvProvenance); v != "" {
		if boolVal, err := strconv.ParseBool(v); err == nil {
			settings.Provenance = boolVal
		}
	}
}
