package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Server struct {
	Name  string `json:"name"`
	IP    string `json:"ip"`
	Color string `json:"color"`
}

func main() {
	// 1. Load Config
	home, _ := os.UserHomeDir()
	data, err := os.ReadFile(home + "/.config/hop/servers.json")
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	var servers []Server
	json.Unmarshal(data, &servers)

	// 2. Prepare FZF input with colored indicators and IP
	colorCodes := map[string]string{
		"black":   "\033[30m",
		"red":     "\033[31m",
		"green":   "\033[32m",
		"yellow":  "\033[33m",
		"blue":    "\033[34m",
		"pink":    "\033[35m",
		"magenta": "\033[35m",
		"cyan":    "\033[36m",
		"white":   "\033[37m",
		"orange":  "\033[38;5;208m",
	}
	reset := "\033[0m"

	maxLen := 0
	for _, s := range servers {
		if len(s.Name) > maxLen {
			maxLen = len(s.Name)
		}
	}

	var lines []string
	for _, s := range servers {
		code := colorCodes[s.Color]
		lines = append(lines, fmt.Sprintf("%s██%s %-*s  %s", code, reset, maxLen, s.Name, s.IP))
	}

	// 3. Run FZF
	cmd := exec.Command("fzf-tmux", "-p", "50%,40%", "--", "--ansi", "--reverse", "--header=🐇 Select Server")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return // User likely pressed ESC
	}

	// 4. Find selected server by matching name in output
	selected := strings.TrimSpace(string(out))
	var choice Server
	for _, s := range servers {
		if strings.Contains(selected, s.Name) {
			choice = s
			break
		}
	}

	// 5. Execute Tmux Logic
	// We create a new session if one doesn't exist, or a new window if it does.
	tmuxCmd := fmt.Sprintf("tmux set -p window-style fg=%s && ssh root@%s", choice.Color, choice.IP)

	if os.Getenv("TMUX") == "" {
		// Outside tmux: Create a new session named after the server
		exec.Command("tmux", "new-session", "-s", choice.Name, tmuxCmd).Run()
	} else {
		// Inside tmux: Create a new window
		exec.Command("tmux", "new-window", "-n", choice.Name, tmuxCmd).Run()
	}
}
