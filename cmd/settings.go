package cmd

import (
	"dockkit/internal"
	logger "dockkit/log"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func LoadSettings(settingFile string) (internal.Settings, error) {
	var settings internal.Settings
	fmt.Printf("setting file path:%s\n", settingFile)
	if settingFile != "" {
		fmt.Printf("Use [%s] dockkit settings", settingFile)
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
		// 2. 默认从 $HOME/.dockkit/setting.json 加载
		homeDir, err := os.UserHomeDir()
		if err != nil {
			logger.Error("Unable to get home directory:", err)
			return settings, err
		}
		authPath := filepath.Join(homeDir, ".dockkit", "setting.json")
		fmt.Printf("Use [%s] settings", authPath)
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
		fmt.Printf("====%v\n", settings)
	}
	return settings, nil
}
