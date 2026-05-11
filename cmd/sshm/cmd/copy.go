package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/biva8710/my-go-bin/internal/sshconfig"
	"github.com/spf13/cobra"
)

var copyKeyFlag string

var copyCmd = &cobra.Command{
	Use:   "copy <host or user@host>",
	Short: "Copy public key to remote host",
	Args:  cobra.ExactArgs(1),
	RunE:  runCopy,
}

func init() {
	copyCmd.Flags().StringVarP(&copyKeyFlag, "key", "k", "", "IdentityFile path (config より優先)")
}

func runCopy(_ *cobra.Command, args []string) error {
	target := args[0]
	home, _ := os.UserHomeDir()

	keyPath := copyKeyFlag

	if keyPath == "" {
		hosts, err := sshconfig.ParseFiles(
			home+"/.ssh/config",
			home+"/.ssh/config.local",
		)
		if err != nil {
			return err
		}
		if h := sshconfig.FindHost(hosts, target); h != nil {
			keyPath = h.IdentityFile
			if !strings.Contains(target, "@") {
				user := h.User
				host := h.HostName
				if host == "" {
					host = target
				}
				if user != "" {
					target = user + "@" + host
				} else {
					target = host
				}
			}
			fmt.Printf("Config から解決: %s -> %s (key: %s)\n", args[0], target, keyPath)
		}
	}

	if keyPath == "" {
		return fmt.Errorf("IdentityFile が特定できません。--key で指定してください")
	}

	pubKey := keyPath + ".pub"
	if _, err := os.Stat(pubKey); err != nil {
		return fmt.Errorf("公開鍵が見つかりません: %s", pubKey)
	}

	fmt.Printf("公開鍵 %s を %s にコピーします...\n", pubKey, target)

	if _, err := exec.LookPath("ssh-copy-id"); err == nil {
		c := exec.Command("ssh-copy-id", "-i", pubKey, target)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	}

	// ssh-copy-id がない場合は手動で転送
	pubKeyContent, err := os.ReadFile(pubKey)
	if err != nil {
		return err
	}
	remoteCmd := "mkdir -p ~/.ssh && chmod 700 ~/.ssh && cat >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys"
	c := exec.Command("ssh", target, remoteCmd)
	c.Stdin = strings.NewReader(string(pubKeyContent))
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
