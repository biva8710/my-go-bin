package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/biva8710/my-go-bin/internal/sshconfig"
	"github.com/spf13/cobra"
)

var keysCmd = &cobra.Command{
	Use:   "keys",
	Short: "Manage SSH keys",
}

var keysCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Show key status from config",
	RunE:  runKeysCheck,
}

var keysSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Create missing keys defined in config",
	RunE:  runKeysSync,
}

func init() {
	keysCmd.AddCommand(keysCheckCmd)
	keysCmd.AddCommand(keysSyncCmd)
}

func loadKeys() ([]string, error) {
	home, _ := os.UserHomeDir()
	hosts, err := sshconfig.ParseFiles(
		home+"/.ssh/config",
		home+"/.ssh/config.local",
	)
	if err != nil {
		return nil, err
	}
	return sshconfig.IdentityFiles(hosts), nil
}

func runKeysCheck(_ *cobra.Command, _ []string) error {
	keys, err := loadKeys()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		fmt.Println("config に IdentityFile が見つかりません。")
		return nil
	}
	for _, k := range keys {
		if _, err := os.Stat(k); err == nil {
			fmt.Printf("  ✓  %s\n", k)
		} else {
			fmt.Printf("  ✗  %s (missing)\n", k)
		}
	}
	return nil
}

func runKeysSync(_ *cobra.Command, _ []string) error {
	keys, err := loadKeys()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		fmt.Println("config に IdentityFile が見つかりません。")
		return nil
	}

	created := 0
	for _, k := range keys {
		if _, err := os.Stat(k); err == nil {
			fmt.Printf("  skip  %s\n", k)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(k), 0700); err != nil {
			return fmt.Errorf("mkdir failed: %w", err)
		}
		c := exec.Command("ssh-keygen", "-t", "ed25519", "-f", k, "-N", "")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("ssh-keygen failed for %s: %w", k, err)
		}
		fmt.Printf("  ✓  created %s\n", k)
		created++
	}

	if created > 0 {
		fmt.Printf("\n%d 個のキーを作成しました。\n", created)
		fmt.Println("公開鍵を各サービスに登録してください。")
	}
	return nil
}
