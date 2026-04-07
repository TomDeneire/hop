package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Server struct {
	Name             string `json:"name"`
	IP               string `json:"ip"`
	Color            string `json:"color"`
	User             string `json:"user,omitempty"`
	Port             int    `json:"port,omitempty"`
	BackupRemotePath string `json:"backup_remote_path,omitempty"`
	BackupLocalDir   string `json:"backup_local_dir,omitempty"`
	BackupName       string `json:"backup_name,omitempty"`
}

func (s Server) SSHUser() string {
	if s.User != "" {
		return s.User
	}
	return "root"
}

func (s Server) SSHPort() int {
	if s.Port != 0 {
		return s.Port
	}
	return 22
}

var colorCodes = map[string]string{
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

const reset = "\033[0m"

func configPath() string {
	home, _ := os.UserHomeDir()
	return home + "/.config/hop/servers.json"
}

func historyPath() string {
	home, _ := os.UserHomeDir()
	return home + "/.config/hop/history"
}

func loadServers() ([]Server, error) {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil, err
	}
	var servers []Server
	err = json.Unmarshal(data, &servers)
	return servers, err
}

func saveServers(servers []Server) error {
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0644)
}

func loadHistory() []string {
	data, _ := os.ReadFile(historyPath())
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func recordHistory(name string) {
	history := loadHistory()
	// Remove existing entry and prepend
	var updated []string
	updated = append(updated, name)
	for _, h := range history {
		if h != name {
			updated = append(updated, h)
		}
	}
	// Keep last 100 entries
	if len(updated) > 100 {
		updated = updated[:100]
	}
	os.WriteFile(historyPath(), []byte(strings.Join(updated, "\n")+"\n"), 0644)
}

func sortByHistory(servers []Server) []Server {
	history := loadHistory()
	rank := make(map[string]int)
	for i, h := range history {
		rank[h] = len(history) - i // higher = more recent
	}
	sorted := make([]Server, len(servers))
	copy(sorted, servers)
	sort.SliceStable(sorted, func(i, j int) bool {
		return rank[sorted[i].Name] > rank[sorted[j].Name]
	})
	return sorted
}

func pingServer(ip string) bool {
	conn, err := net.DialTimeout("tcp", ip+":22", 1*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func pingAll(servers []Server) map[string]bool {
	results := make(map[string]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, s := range servers {
		wg.Add(1)
		go func(ip, name string) {
			defer wg.Done()
			up := pingServer(ip)
			mu.Lock()
			results[name] = up
			mu.Unlock()
		}(s.IP, s.Name)
	}
	wg.Wait()
	return results
}

func connectServer(s Server) {
	sshTarget := fmt.Sprintf("%s@%s", s.SSHUser(), s.IP)
	sshArgs := []string{sshTarget}
	if s.SSHPort() != 22 {
		sshArgs = []string{"-p", fmt.Sprintf("%d", s.SSHPort()), sshTarget}
	}
	tmuxCmd := fmt.Sprintf("tmux set -p window-style fg=%s && ssh %s", s.Color, strings.Join(sshArgs, " "))

	recordHistory(s.Name)

	if os.Getenv("TMUX") == "" {
		exec.Command("tmux", "new-session", "-s", s.Name, tmuxCmd).Run()
	} else {
		exec.Command("tmux", "new-window", "-n", s.Name, tmuxCmd).Run()
	}
}

func findServer(servers []Server, name string) (Server, bool) {
	for _, s := range servers {
		if s.Name == name {
			return s, true
		}
	}
	return Server{}, false
}

func cmdAdd(servers []Server) {
	var s Server
	fmt.Print("Name: ")
	fmt.Scanln(&s.Name)
	fmt.Print("IP: ")
	fmt.Scanln(&s.IP)
	fmt.Print("Color (e.g. red, green, blue, orange): ")
	fmt.Scanln(&s.Color)
	fmt.Print("SSH user (default: root): ")
	fmt.Scanln(&s.User)
	fmt.Print("SSH port (default: 22): ")
	fmt.Scanln(&s.Port)

	if s.Name == "" || s.IP == "" {
		fmt.Println("Name and IP are required.")
		return
	}

	servers = append(servers, s)
	if err := saveServers(servers); err != nil {
		fmt.Println("Error saving config:", err)
		return
	}
	fmt.Printf("Added server %q.\n", s.Name)
}

func cmdRemove(servers []Server, name string) {
	var updated []Server
	found := false
	for _, s := range servers {
		if s.Name == name {
			found = true
			continue
		}
		updated = append(updated, s)
	}
	if !found {
		fmt.Printf("Server %q not found.\n", name)
		return
	}
	if err := saveServers(updated); err != nil {
		fmt.Println("Error saving config:", err)
		return
	}
	fmt.Printf("Removed server %q.\n", name)
}

func cmdBackup(servers []Server) {
	home, _ := os.UserHomeDir()
	dropboxBackup := home + "/Dropbox/backup"

	hasBackup := false
	for _, s := range servers {
		if s.BackupRemotePath == "" || s.BackupLocalDir == "" || s.BackupName == "" {
			continue
		}
		hasBackup = true
		fmt.Printf("Backing up %s...\n", s.Name)

		localDir := os.ExpandEnv(s.BackupLocalDir)
		remotePath := fmt.Sprintf("%s@%s:%s", s.SSHUser(), s.IP, s.BackupRemotePath)
		scpArgs := []string{remotePath, localDir + "/"}
		if s.SSHPort() != 22 {
			scpArgs = append([]string{"-P", fmt.Sprintf("%d", s.SSHPort())}, scpArgs...)
		}

		var scpErr error
		for attempt := 1; attempt <= 3; attempt++ {
			cmd := exec.Command("scp", scpArgs...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			scpErr = cmd.Run()
			if scpErr == nil {
				break
			}
			if attempt < 3 {
				fmt.Printf("  scp failed for %s (attempt %d/3), retrying...\n", s.Name, attempt)
				time.Sleep(2 * time.Second)
			}
		}
		if scpErr != nil {
			fmt.Printf("  scp failed for %s after 3 attempts: %v\n", s.Name, scpErr)
			continue
		}

		// Copy to Dropbox backup
		srcFile := localDir + "/" + filepath.Base(s.BackupRemotePath)
		dstFile := dropboxBackup + "/" + s.BackupName
		if err := copyFile(srcFile, dstFile); err != nil {
			fmt.Printf("  copy to Dropbox failed for %s: %v\n", s.Name, err)
			continue
		}
		fmt.Printf("  %s done\n", s.Name)
	}

	// Backup hop config itself
	fmt.Println("Backing up hop config...")
	if err := copyFile(configPath(), dropboxBackup+"/servers.json"); err != nil {
		fmt.Printf("  hop config backup failed: %v\n", err)
	} else {
		fmt.Println("  hop config done")
	}

	if !hasBackup {
		fmt.Println("No servers have backup configured. Add backup_remote_path, backup_local_dir, and backup_name to server config.")
	}
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func cmdCompletion(shell string) {
	switch shell {
	case "bash":
		fmt.Print(`_hop_completions() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local servers
    servers=$(hop --list-names 2>/dev/null)
    COMPREPLY=($(compgen -W "add rm backup completion ${servers}" -- "$cur"))
}
complete -F _hop_completions hop
`)
	case "zsh":
		fmt.Print(`#compdef hop
_hop() {
    local -a servers
    servers=(${(f)"$(hop --list-names 2>/dev/null)"})
    _arguments '1:command:(add rm backup completion '"${servers[@]}"')'
}
_hop
`)
	default:
		fmt.Println("Usage: hop completion bash|zsh")
	}
}

func main() {
	servers, err := loadServers()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	args := os.Args[1:]

	// Handle subcommands
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			fmt.Print(`hop - SSH server hopper with tmux integration

Usage:
  hop                        Interactive server selection (fzf popup)
  hop <name>                 Connect directly to a server by name
  hop add                    Add a new server interactively
  hop rm <name>              Remove a server
  hop backup                 Backup all configured servers
  hop completion bash|zsh    Print shell completion script
  hop --help                 Show this help

Config: ~/.config/hop/servers.json
`)
			return
		case "add":
			cmdAdd(servers)
			return
		case "backup":
			cmdBackup(servers)
			return
		case "rm":
			if len(args) < 2 {
				fmt.Println("Usage: hop rm <server-name>")
				return
			}
			cmdRemove(servers, args[1])
			return
		case "completion":
			shell := "bash"
			if len(args) > 1 {
				shell = args[1]
			}
			cmdCompletion(shell)
			return
		case "--list-names":
			for _, s := range servers {
				fmt.Println(s.Name)
			}
			return
		default:
			// Direct connect: hop <server-name>
			if s, ok := findServer(servers, args[0]); ok {
				connectServer(s)
				return
			}
			fmt.Printf("Unknown server or command: %q\n", args[0])
			return
		}
	}

	// Interactive mode: sort by history, ping, and show fzf
	servers = sortByHistory(servers)
	status := pingAll(servers)

	maxLen := 0
	for _, s := range servers {
		if len(s.Name) > maxLen {
			maxLen = len(s.Name)
		}
	}

	var lines []string
	for _, s := range servers {
		code := colorCodes[s.Color]
		indicator := "\033[32m●\033[0m" // green dot
		if !status[s.Name] {
			indicator = "\033[31m●\033[0m" // red dot
		}
		lines = append(lines, fmt.Sprintf("%s %s██%s %-*s  %s", indicator, code, reset, maxLen, s.Name, s.IP))
	}

	cmd := exec.Command("fzf-tmux", "-p", "50%,40%", "--", "--ansi", "--reverse", "--multi", "--header=🐇 Select Server(s)")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return
	}

	// Handle multi-select: each line is a selection
	selections := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, selected := range selections {
		for _, s := range servers {
			if strings.Contains(selected, s.Name) {
				connectServer(s)
				break
			}
		}
	}
}
