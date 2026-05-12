package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage SSH config",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create ~/.ssh/config.local",
	RunE:  runConfigInit,
}

var configAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a Host entry to config.local",
	RunE:  runConfigAdd,
}

func init() {
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configAddCmd)
}

const configLocalTemplate = `# Machine-specific SSH config
# This file is NOT synced to iCloud/git

# Example:
# Host work-server
#     HostName 192.168.1.10
#     User your-username
#     IdentityFile ~/.ssh/keys/work-server
`

func runConfigInit(_ *cobra.Command, _ []string) error {
	home, _ := os.UserHomeDir()
	localPath := home + "/.ssh/config.local"

	if _, err := os.Stat(localPath); err == nil {
		fmt.Printf("%s は既に存在します。\n", localPath)
		return nil
	}

	var choice string
	if err := survey.AskOne(&survey.Select{
		Message: "config.local の作成方法:",
		Options: []string{
			"テンプレートから作成",
			"空ファイルを作成",
			"スキップ",
		},
	}, &choice); err != nil {
		return err
	}

	switch choice {
	case "テンプレートから作成":
		return os.WriteFile(localPath, []byte(configLocalTemplate), 0600)
	case "空ファイルを作成":
		return os.WriteFile(localPath, []byte(""), 0600)
	}
	return nil
}

func runConfigAdd(_ *cobra.Command, _ []string) error {
	home, _ := os.UserHomeDir()
	localPath := home + "/.ssh/config.local"

	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		fmt.Println("config.local が存在しません。先に `sshm config init` を実行してください。")
		return nil
	}

	answers := struct {
		Alias        string
		HostName     string
		User         string
		Port         string
		IdentityFile string
	}{}

	if err := survey.AskOne(&survey.Input{Message: "Host alias:"}, &answers.Alias, survey.WithValidator(survey.Required)); err != nil {
		return err
	}

	qs := []*survey.Question{
		{Name: "hostName", Prompt: &survey.Input{Message: "HostName:"}, Validate: survey.Required},
		{Name: "user", Prompt: &survey.Input{Message: "User:", Default: os.Getenv("USER")}},
		{Name: "port", Prompt: &survey.Input{Message: "Port (空でスキップ):"}},
		{Name: "identityFile", Prompt: &survey.Input{Message: "IdentityFile:", Default: "~/.ssh/keys/" + answers.Alias}},
	}

	if err := survey.Ask(qs, &answers); err != nil {
		return err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\nHost %s\n", answers.Alias))
	sb.WriteString(fmt.Sprintf("    HostName %s\n", answers.HostName))
	if answers.User != "" {
		sb.WriteString(fmt.Sprintf("    User %s\n", answers.User))
	}
	if answers.Port != "" {
		sb.WriteString(fmt.Sprintf("    Port %s\n", answers.Port))
	}
	if answers.IdentityFile != "" {
		sb.WriteString(fmt.Sprintf("    IdentityFile %s\n", answers.IdentityFile))
	}

	f, err := os.OpenFile(localPath, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err = f.WriteString(sb.String()); err != nil {
		return err
	}

	fmt.Printf("\n✓ Host '%s' を %s に追記しました。\n", answers.Alias, localPath)
	return nil
}
