// Package config loads the optional sonk config file.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// names are the config file names looked for, in order of precedence.
var names = []string{
	".sonk.yml", ".sonk.yaml",
	"sonk.yml", "sonk.yaml",
}

// Config holds the settings read from the config file. Add a field with a
// mapstructure tag for each key, and its default in setDefaults.
type Config struct {
	// Host is the ssh destination of the router. It has no default.
	Host string `mapstructure:"host"`
	// RemoteFile is the UCI file on the router holding the static leases
	// and DNS records.
	RemoteFile string `mapstructure:"remote_file"`
	// DHCPFile is the local copy of RemoteFile.
	DHCPFile string `mapstructure:"dhcp_file"`
	// SSHConfigFile is the ssh config generated from DHCPFile.
	SSHConfigFile string `mapstructure:"ssh_config_file"`
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("remote_file", "/etc/config/dhcp")
	v.SetDefault("dhcp_file", "dhcp")
	v.SetDefault("ssh_config_file", "ssh_config")
}

// Load reads the config file from the current directory or, failing that,
// the repository root, then the user config directory (see userConfigDir).
// No config file is not an error: the defaults apply.
func Load() (Config, error) {
	v := viper.New()
	setDefaults(v)

	dirs := []string{"."}
	if root := repoRoot(); root != "" {
		dirs = append(dirs, root)
	}
	if dir := userConfigDir(); dir != "" {
		dirs = append(dirs, dir)
	}
	if path := find(dirs...); path != "" {
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config %s: %w", path, err)
		}
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", v.ConfigFileUsed(), err)
	}
	c.DHCPFile = expandHome(c.DHCPFile)
	c.SSHConfigFile = expandHome(c.SSHConfigFile)
	return c, nil
}

// userConfigDir returns $XDG_CONFIG_HOME/sonk, or ~/.config/sonk when the
// variable is unset or not an absolute path. os.UserConfigDir is not used
// because it ignores XDG_CONFIG_HOME on macOS.
func userConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "sonk")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "sonk")
}

// expandHome replaces a leading "~" in path with the user's home directory,
// since paths from the config file never pass through a shell.
func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// find returns the first config file found in dirs, or "" if none.
// Directories are searched in order, and only the first file found is used.
func find(dirs ...string) string {
	for _, dir := range dirs {
		for _, name := range names {
			p := filepath.Join(dir, name)
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	return ""
}

// repoRoot returns the nearest parent directory holding a .git entry, or ""
// when the current directory is not inside a Git repository.
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
