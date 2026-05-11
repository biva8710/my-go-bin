package cmd

import (
	"fmt"
	"os"

	"github.com/biva8710/my-go-bin/internal/sshconfig"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show SSH setup status",
	RunE:  runStatus,
}

func runStatus(_ *cobra.Command, _ []string) error {
	home, _ := os.UserHomeDir()
	configPath := home + "/.ssh/config"
	localPath := home + "/.ssh/config.local"

	fmt.Println("Config files:")
	printFileStatus(configPath)
	printFileStatus(localPath)
	fmt.Println()

	hosts, err := sshconfig.ParseFiles(configPath, localPath)
	if err != nil {
		return err
	}

	keys := sshconfig.IdentityFiles(hosts)
	if len(keys) == 0 {
		fmt.Println("Keys: config に IdentityFile が見つかりません")
		return nil
	}

	fmt.Println("Keys:")
	for _, k := range keys {
		if _, err := os.Stat(k); err == nil {
			fmt.Printf("  ✓  %s\n", k)
		} else {
			fmt.Printf("  ✗  %s (missing)\n", k)
		}
	}
	return nil
}

func printFileStatus(path string) {
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("  ✓  %s\n", path)
	} else {
		fmt.Printf("  ✗  %s (not found)\n", path)
	}
}
