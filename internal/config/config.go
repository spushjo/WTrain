// Package config reads the WTRAIN_* environment (06-architecture.md, "Configuration").
package config

import (
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Config is the validated environment.
type Config struct {
	Listen         string
	BasePath       string
	DataDir        string
	LogLevel       string
	LogFormat      string
	TLSCertFile    string
	TLSKeyFile     string
	CookieSecure   string
	TrustedProxies []string
	Dev            bool
}

// TLS reports whether the server serves HTTPS itself.
func (c Config) TLS() bool { return c.TLSCertFile != "" }

// InvalidError names the variable that stopped the binary and why.
type InvalidError struct {
	Var    string
	Reason string
}

func (e *InvalidError) Error() string { return e.Var + ": " + e.Reason }

var known = []string{
	"WTRAIN_LISTEN", "WTRAIN_BASE_PATH", "WTRAIN_DATA_DIR", "WTRAIN_LOG_LEVEL", "WTRAIN_LOG_FORMAT",
	"WTRAIN_TLS_CERT_FILE", "WTRAIN_TLS_KEY_FILE", "WTRAIN_COOKIE_SECURE", "WTRAIN_TRUSTED_PROXIES", "WTRAIN_DEV",
}

// The base path is written into <base href>, so it is limited to unreserved URL characters.
var basePathRE = regexp.MustCompile(`^/([A-Za-z0-9._~-]+/)*$`)

// Load parses environ (os.Environ format); an empty value counts as unset.
func Load(environ []string) (Config, error) {
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && v != "" {
			env[k] = v
		}
	}
	get := func(name, def string) string {
		if v, ok := env[name]; ok {
			return v
		}
		return def
	}
	invalid := func(name, format string, args ...any) (Config, error) {
		return Config{}, &InvalidError{Var: name, Reason: fmt.Sprintf(format, args...)}
	}

	var cfg Config
	var err error
	if cfg.Dev, err = strconv.ParseBool(get("WTRAIN_DEV", "false")); err != nil {
		return invalid("WTRAIN_DEV", "must be true or false, got %q", env["WTRAIN_DEV"])
	}

	cfg.Listen = get("WTRAIN_LISTEN", ":8484")
	if _, port, err := net.SplitHostPort(cfg.Listen); err != nil {
		return invalid("WTRAIN_LISTEN", "must be host:port such as :8484 or 127.0.0.1:8484, got %q", cfg.Listen)
	} else if n, err := strconv.Atoi(port); err != nil || n < 0 || n > 65535 {
		return invalid("WTRAIN_LISTEN", "port must be a number from 0 to 65535, got %q", port)
	}

	cfg.BasePath = get("WTRAIN_BASE_PATH", "/")
	if !basePathRE.MatchString(cfg.BasePath) || slices.ContainsFunc(strings.Split(cfg.BasePath, "/"), isDotSegment) {
		return invalid("WTRAIN_BASE_PATH", "must start and end with \"/\" and contain only letters, digits and -._~ between slashes, got %q", cfg.BasePath)
	}

	cfg.DataDir = get("WTRAIN_DATA_DIR", defaultDataDir(cfg.Dev, env["ProgramData"]))

	cfg.LogLevel = get("WTRAIN_LOG_LEVEL", "info")
	if !slices.Contains([]string{"debug", "info", "warn", "error"}, cfg.LogLevel) {
		return invalid("WTRAIN_LOG_LEVEL", "must be debug, info, warn or error, got %q", cfg.LogLevel)
	}
	defFormat := "json"
	if cfg.Dev {
		defFormat = "text"
	}
	cfg.LogFormat = get("WTRAIN_LOG_FORMAT", defFormat)
	if cfg.LogFormat != "json" && cfg.LogFormat != "text" {
		return invalid("WTRAIN_LOG_FORMAT", "must be json or text, got %q", cfg.LogFormat)
	}

	cfg.TLSCertFile, cfg.TLSKeyFile = env["WTRAIN_TLS_CERT_FILE"], env["WTRAIN_TLS_KEY_FILE"]
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile == "" {
		return invalid("WTRAIN_TLS_KEY_FILE", "must be set when WTRAIN_TLS_CERT_FILE is set")
	}
	if cfg.TLSKeyFile != "" && cfg.TLSCertFile == "" {
		return invalid("WTRAIN_TLS_CERT_FILE", "must be set when WTRAIN_TLS_KEY_FILE is set")
	}

	cfg.CookieSecure = get("WTRAIN_COOKIE_SECURE", "auto")
	if !slices.Contains([]string{"auto", "true", "false"}, cfg.CookieSecure) {
		return invalid("WTRAIN_COOKIE_SECURE", "must be auto, true or false, got %q", cfg.CookieSecure)
	}

	for _, cidr := range strings.Split(env["WTRAIN_TRUSTED_PROXIES"], ",") {
		if cidr = strings.TrimSpace(cidr); cidr == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return invalid("WTRAIN_TRUSTED_PROXIES", "must be comma-separated CIDRs such as 10.0.0.0/8, got %q", cidr)
		}
		cfg.TrustedProxies = append(cfg.TrustedProxies, cidr)
	}
	return cfg, nil
}

func isDotSegment(s string) bool { return s == "." || s == ".." }

func defaultDataDir(dev bool, programData string) string {
	switch {
	case dev:
		return "./data"
	case runtime.GOOS == "windows":
		return filepath.Join(programData, "wtrain")
	default:
		return "/var/lib/wtrain"
	}
}

// UnknownVars lists WTRAIN_* names that Load does not read, to catch typos.
func UnknownVars(environ []string) []string {
	var unknown []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "WTRAIN_") && !slices.Contains(known, name) {
			unknown = append(unknown, name)
		}
	}
	return unknown
}
