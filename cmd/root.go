package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

var rootCmd = &cobra.Command{
	Use:   "dockkit",
	Short: "dockkit is a lightweight docker image management tool",
	Long: `    ___           _          _ _   
   /   \___   ___| | __ /\ /(_| |_ 
  / /\ / _ \ / __| |/ // //_| | __|
 / /_/| (_) | (__|   </ __ \| | |_ 
/___,' \___/ \___|_|\_\/  \/|_|\__|
                                   
dockkit is a CLI tool to build, pull, tag, and push docker images with private registry support.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
