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

	// 2. Prepare FZF input
	var names []string
	for _, s := range servers {
		names = append(names, s.Name)
	}

	// 3. Run FZF
	cmd := exec.Command("fzf-tmux", "-p", "40%,30%", "--", "--reverse", "--header=🐇 Select Server")
	cmd.Stdin = strings.NewReader(strings.Join(names, "\n"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return // User likely pressed ESC
	}

	selectedName := strings.TrimSpace(string(out))

	// 4. Find the selected server object
	var choice Server
	for _, s := range servers {
		if s.Name == selectedName {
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
