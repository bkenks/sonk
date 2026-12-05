# sonk

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Built with Charm](https://img.shields.io/badge/built%20with-Charm-ff5fd2)](https://charm.land)

A small CLI that syncs the static hostnames and DNS records from an OpenWrt router and turns them into an ssh config.

- `sonk sync` copies the router's DHCP config to this machine over ssh.
- `sonk ssh-config` generates a `Host` entry for every machine in it.

## Install

With [mise](https://mise.jdx.dev):

```shell
mise use -g go:github.com/bkenks/sonk
```

With Go:

```shell
go install github.com/bkenks/sonk@latest
```

Requires `ssh` on your `PATH`, and key-based access to the router. `diff` is used when available.

## Usage

### `sonk sync`

Reads `/etc/config/dhcp` from the router, which on OpenWrt holds the static leases (`config host`), the local DNS records (`config domain`) and the CNAMEs (`config cname`).

1. Fetches the file with `ssh <host> cat`, since the router's dropbear has no sftp-server or rsync.
2. Refuses to continue if the result has no UCI sections, so an empty or truncated fetch never replaces a good copy.
3. Prints a diff against the local copy, then replaces it. If nothing changed, the local copy is left alone.

| Flag             | Description                    |
| ---------------- | ------------------------------ |
| `--host`         | ssh destination of the router  |
| `--remote-file`  | File to read on the router     |
| `-o`, `--output` | Local file to write            |

### `sonk ssh-config`

Generates an ssh config fragment from the file written by `sonk sync`.

- Each static lease becomes a block for `<name>.<domain>`, using the domain from the `dnsmasq` section.
- Each DNS record that is not already a static lease gets its own block.
- Each CNAME is added as an alias on the block it points at.

Every block matches both the short name and the FQDN, connects to the FQDN, and carries the router's tag and IP as a comment:

```
# NAS (192.168.30.20)
Host nas-01 nas-01.lan.example.com nas nas.lan.example.com
    HostName nas-01.lan.example.com
```

| Flag             | Description                  |
| ---------------- | ---------------------------- |
| `-i`, `--input`  | Synced router file to read   |
| `-o`, `--output` | ssh config file to write     |

Use the result by adding an `Include` line near the top of `~/.ssh/config`:

```
Include /path/to/ssh_config
```

## Configuration

sonk reads an optional YAML config file from the current directory or, failing that, the repository root, then `$XDG_CONFIG_HOME/sonk` (`~/.config/sonk` when `XDG_CONFIG_HOME` is unset). The first file found is used, with these names tried in each directory in this order:

`.sonk.yml`, `.sonk.yaml`, `sonk.yml`, `sonk.yaml`

Flags take precedence over the config file. Relative paths are resolved from the current directory. A leading `~` in `dhcp_file` and `ssh_config_file` expands to your home directory.

| Key               | Default            | Description                                   |
| ----------------- | ------------------ | --------------------------------------------- |
| `host`            | none (required)    | ssh destination of the router                 |
| `remote_file`     | `/etc/config/dhcp` | File to read on the router                    |
| `dhcp_file`       | `dhcp`             | Local copy written by `sonk sync`             |
| `ssh_config_file` | `ssh_config`       | ssh config written by `sonk ssh-config`       |

Example:

```yaml
host: sparky
dhcp_file: ~/.local/share/sonk/dhcp
ssh_config_file: ~/.ssh/config.d/sonk.conf
```

## Development

See the [dev guide](docs/dev-guide.md).

## Credits

- [Charm](https://charm.land) provides the terminal UI: [fang](https://github.com/charmbracelet/fang) for help and errors and [log](https://github.com/charmbracelet/log) for output.
- [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper) handle the commands and configuration.
