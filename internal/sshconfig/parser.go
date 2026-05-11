package sshconfig

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Host struct {
	Pattern      string
	HostName     string
	User         string
	Port         string
	IdentityFile string
}

func ParseFiles(paths ...string) ([]Host, error) {
	var hosts []Host
	for _, p := range paths {
		h, err := parseFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		hosts = append(hosts, h...)
	}
	return hosts, nil
}

func parseFile(path string) ([]Host, error) {
	f, err := os.Open(ExpandHome(path))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var hosts []Host
	var current *Host

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "include ") {
			parts := strings.SplitN(line, " ", 2)
			if len(parts) == 2 {
				matches, _ := filepath.Glob(ExpandHome(strings.TrimSpace(parts[1])))
				for _, match := range matches {
					included, err := parseFile(match)
					if err == nil {
						hosts = append(hosts, included...)
					}
				}
			}
			continue
		}

		parts := strings.SplitN(line, " ", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch key {
		case "host":
			if current != nil {
				hosts = append(hosts, *current)
			}
			current = &Host{Pattern: value}
		case "hostname":
			if current != nil {
				current.HostName = value
			}
		case "user":
			if current != nil {
				current.User = value
			}
		case "port":
			if current != nil {
				current.Port = value
			}
		case "identityfile":
			if current != nil {
				current.IdentityFile = ExpandHome(value)
			}
		}
	}
	if current != nil {
		hosts = append(hosts, *current)
	}
	return hosts, scanner.Err()
}

func IdentityFiles(hosts []Host) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, h := range hosts {
		if h.IdentityFile == "" {
			continue
		}
		if _, ok := seen[h.IdentityFile]; ok {
			continue
		}
		seen[h.IdentityFile] = struct{}{}
		result = append(result, h.IdentityFile)
	}
	return result
}

func FindHost(hosts []Host, alias string) *Host {
	for i := range hosts {
		if hosts[i].Pattern == alias {
			return &hosts[i]
		}
	}
	return nil
}

func ExpandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
