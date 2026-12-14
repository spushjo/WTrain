package config

import (
	"errors"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("base_path_must_start_and_end_with_slash", func(t *testing.T) {
		for _, bad := range []string{"k3d9x2qv", "/k3d9x2qv", "k3d9x2qv/", "//", "/a//b/", "/../", "/a b/", `/"><script>/`} {
			_, err := Load([]string{"WTRAIN_BASE_PATH=" + bad})
			var invalid *InvalidError
			if !errors.As(err, &invalid) {
				t.Fatalf("base path %q was accepted (err = %v), want an InvalidError", bad, err)
			}
			if invalid.Var != "WTRAIN_BASE_PATH" {
				t.Errorf("base path %q blamed %s, want WTRAIN_BASE_PATH", bad, invalid.Var)
			}
			if !strings.Contains(err.Error(), "WTRAIN_BASE_PATH") || !strings.Contains(err.Error(), "/") {
				t.Errorf("message %q does not name the variable and the slash rule", err.Error())
			}
		}
		for _, good := range []string{"/", "/k3d9x2qv/", "/a/b-c_d.e~/"} {
			cfg, err := Load([]string{"WTRAIN_BASE_PATH=" + good})
			if err != nil {
				t.Fatalf("base path %q was refused: %v", good, err)
			}
			if cfg.BasePath != good {
				t.Errorf("base path %q loaded as %q", good, cfg.BasePath)
			}
		}
	})

	t.Run("unset_variables_take_the_documented_defaults", func(t *testing.T) {
		cfg, err := Load(nil)
		if err != nil {
			t.Fatalf("empty environment refused: %v", err)
		}
		if cfg.Listen != ":8484" || cfg.BasePath != "/" || cfg.LogLevel != "info" || cfg.LogFormat != "json" || cfg.CookieSecure != "auto" {
			t.Errorf("defaults = %+v, want listen :8484, base /, level info, format json, cookie auto", cfg)
		}
	})

	t.Run("dev_mode_switches_data_dir_and_log_format", func(t *testing.T) {
		cfg, err := Load([]string{"WTRAIN_DEV=true"})
		if err != nil {
			t.Fatalf("WTRAIN_DEV=true refused: %v", err)
		}
		if cfg.DataDir != "./data" || cfg.LogFormat != "text" {
			t.Errorf("dev data dir %q and log format %q, want ./data and text", cfg.DataDir, cfg.LogFormat)
		}
	})

	t.Run("invalid_values_name_their_variable", func(t *testing.T) {
		cases := map[string][]string{
			"WTRAIN_LISTEN":          {"WTRAIN_LISTEN=8484"},
			"WTRAIN_LOG_LEVEL":       {"WTRAIN_LOG_LEVEL=verbose"},
			"WTRAIN_LOG_FORMAT":      {"WTRAIN_LOG_FORMAT=xml"},
			"WTRAIN_TLS_KEY_FILE":    {"WTRAIN_TLS_CERT_FILE=/etc/wtrain/cert.pem"},
			"WTRAIN_COOKIE_SECURE":   {"WTRAIN_COOKIE_SECURE=yes"},
			"WTRAIN_TRUSTED_PROXIES": {"WTRAIN_TRUSTED_PROXIES=10.0.0.0/8,proxy"},
			"WTRAIN_DEV":             {"WTRAIN_DEV=maybe"},
		}
		for want, env := range cases {
			_, err := Load(env)
			var invalid *InvalidError
			if !errors.As(err, &invalid) || invalid.Var != want {
				t.Errorf("environment %v: err = %v, want an InvalidError for %s", env, err, want)
			}
		}
	})

	t.Run("trusted_proxies_are_split_into_cidrs", func(t *testing.T) {
		cfg, err := Load([]string{"WTRAIN_TRUSTED_PROXIES= 10.0.0.0/8 ,fd00::/8"})
		if err != nil {
			t.Fatalf("valid CIDR list refused: %v", err)
		}
		if strings.Join(cfg.TrustedProxies, "|") != "10.0.0.0/8|fd00::/8" {
			t.Errorf("trusted proxies = %q, want [10.0.0.0/8 fd00::/8]", cfg.TrustedProxies)
		}
	})
}

func TestUnknownVars(t *testing.T) {
	got := UnknownVars([]string{"WTRAIN_LISTEN=:1", "WTRAIN_BASEPATH=/x/", "PATH=/bin", "WTRAIN_DEV=false"})
	if strings.Join(got, ",") != "WTRAIN_BASEPATH" {
		t.Errorf("unknown vars = %q, want only the typo WTRAIN_BASEPATH", got)
	}
}
