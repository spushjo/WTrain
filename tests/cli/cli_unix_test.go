//go:build unix

package cli_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/cli"
)

// TestHelperProcess is the child of TestSignal: it runs the real main entry with real signal handling.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("WTRAIN_TEST_HELPER") != "1" {
		return
	}
	os.Exit(cli.Main([]string{"run"}))
}

func TestSignal(t *testing.T) {
	t.Run("sigterm_exits_0_within_10s", func(t *testing.T) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
		cmd.Env = append(os.Environ(), "WTRAIN_TEST_HELPER=1",
			"WTRAIN_DATA_DIR="+filepath.Join(t.TempDir(), "data"), "WTRAIN_BASE_PATH="+testBase, "WTRAIN_LISTEN=127.0.0.1:0")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatalf("start helper process: %v", err)
		}
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			var line struct{ Msg string }
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Msg == "wtrain started" {
				break
			}
		}
		go func() {
			for sc.Scan() {
			}
		}()

		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatalf("send SIGTERM: %v", err)
		}
		waited := make(chan error, 1)
		go func() { waited <- cmd.Wait() }()
		select {
		case err := <-waited:
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				t.Errorf("wtrain run exited %d after SIGTERM, want 0", exit.ExitCode())
			} else if err != nil {
				t.Errorf("wait for helper: %v", err)
			}
		case <-time.After(10 * time.Second):
			if err := cmd.Process.Kill(); err != nil {
				t.Errorf("kill the helper still running after SIGTERM: %v", err)
			}
			t.Fatal("wtrain run still running 10 s after SIGTERM")
		}
	})
}
