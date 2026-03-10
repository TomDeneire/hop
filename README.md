# 🐇 hop

SSH server hopper with tmux integration and fzf popup selection.

## Features

- **Interactive selection** — fuzzy-find servers in a tmux popup with color-coded entries
- **Ping status** — green/red dot showing server reachability
- **Direct connect** — `hop <name>` to skip the picker
- **Multi-select** — Tab to select multiple servers, each opens in its own tmux window
- **Server management** — `hop add` / `hop rm` to manage your server list
- **History sorting** — recently used servers appear first
- **Custom SSH user/port** — per-server overrides (defaults to `root` on port `22`)
- **Server backup** — `hop backup` to scp backups from all configured servers
- **Shell completion** — bash and zsh support

## Install

```sh
make install   # builds and copies to ~/bin
```

Requires `fzf`, `tmux`, and Go.

## Usage

```
hop                        Interactive server selection (fzf popup)
hop <name>                 Connect directly to a server by name
hop add                    Add a new server interactively
hop rm <name>              Remove a server
hop backup                 Backup all configured servers
hop completion bash|zsh    Print shell completion script
hop --help                 Show help
```

## Configuration

Servers are stored in `~/.config/hop/servers.json`:

```json
[
  {
    "name": "myserver",
    "ip": "10.0.0.1",
    "color": "green"
  },
  {
    "name": "other",
    "ip": "10.0.0.2",
    "color": "blue",
    "user": "admin",
    "port": 2222
  }
]
```

Available colors: `black`, `red`, `green`, `yellow`, `blue`, `pink`, `magenta`, `cyan`, `white`, `orange`.

The `user` and `port` fields are optional (default: `root`, `22`).

To configure backups, add these optional fields to a server entry:

```json
{
  "name": "myserver",
  "ip": "10.0.0.1",
  "color": "green",
  "backup_remote_path": "/root/backup/latest.sqlite3",
  "backup_local_dir": "$HOME/projects/myserver/backup",
  "backup_name": "myserver.sqlite3"
}
```

`hop backup` will scp the remote file to the local dir, then copy it to `~/Dropbox/backup/` using the backup name. It also backs up the hop config itself.

## Shell completion

```sh
# bash
eval "$(hop completion bash)"

# zsh
eval "$(hop completion zsh)"
```
