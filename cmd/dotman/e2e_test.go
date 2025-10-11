package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// helper to find a free TCP port
func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// runCmd executes the dotman binary with args and returns stdout/stderr combined.
func runCmd(t *testing.T, bin string, extraEnv []string, args ...string) (string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), extraEnv...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

// waitFor attempts an HTTP GET until success or timeout.
func waitFor(t *testing.T, url string, timeout time.Duration) {
	dead := time.Now().Add(timeout)
	for {
		resp, err := net.DialTimeout("tcp", strings.TrimPrefix(url, "http://"), 200*time.Millisecond)
		if err == nil {
			resp.Close()
			return
		}
		if time.Now().After(dead) {
			t.Fatalf("server not reachable: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestCLIEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e in -short mode")
	}

	// Build binary into temp dir
	buildDir := t.TempDir()
	bin := filepath.Join(buildDir, "dotman-test-binary")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	bOut, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(bOut))
	}

	// Isolated config/auth/data dirs
	tempHome := t.TempDir()
	// dataDir no longer used with plaintext YAML server config
	port := freePort(t)
	portStr := fmt.Sprint(port)

	// Create server.yaml (plaintext YAML; loader will accept plaintext if decryption isn't available)
	cfgPath := filepath.Join(tempHome, "server.yaml")
	yaml := []byte(fmt.Sprintf("hostname: \"%s\"\nport: %d\ntoken: \"%s\"\nbackup_interval: \"1h\"\nmax_backups: 5\nmax_file_size: %d\nmax_request_size: %d\n", "localhost", port, "e2e-token", 2*1024*1024, 10*1024*1024))
	if err := os.WriteFile(cfgPath, yaml, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	// Start server (background context)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := exec.CommandContext(ctx, bin, "serve", "-config", cfgPath)
	// Ensure config dir isolation (linux/macos), windows uses APPDATA via os.UserConfigDir so override
	extraEnv := []string{"DOTMAN_TOKEN=e2e-token"}
	if runtime.GOOS != "windows" {
		extraEnv = append(extraEnv, "HOME="+tempHome, "XDG_CONFIG_HOME="+filepath.Join(tempHome, ".config"))
	} else {
		extraEnv = append(extraEnv, "APPDATA="+filepath.Join(tempHome, "AppData", "Roaming"))
	}
	srv.Env = append(os.Environ(), extraEnv...)
	var srvBuf bytes.Buffer
	srv.Stdout = &srvBuf
	srv.Stderr = &srvBuf
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}

	// Wait until port open
	waitFor(t, fmt.Sprintf("http://127.0.0.1:%s", portStr), 5*time.Second)

	// Helper to run client commands with base & token defaults.
	clientEnv := append(extraEnv, fmt.Sprintf("DOTMAN_TOKEN=%s", "e2e-token"))
	baseFlag := fmt.Sprintf("http://127.0.0.1:%s", portStr)

	must := func(out string, err error) string {
		if err != nil {
			t.Fatalf("cmd failed: %v\nOutput: %s", err, out)
		}
		return out
	}

	// login (store creds) then auth-info
	_ = must(runCmd(t, bin, clientEnv, "login", "-base", baseFlag, "-token", "e2e-token"))
	authInfoOut := must(runCmd(t, bin, clientEnv, "auth-info"))
	if !strings.Contains(authInfoOut, "base") {
		t.Fatalf("auth-info unexpected: %s", authInfoOut)
	}

	// status
	statusOut := must(runCmd(t, bin, clientEnv, "status", "-base", baseFlag))
	if !strings.Contains(statusOut, "\"ok\": true") {
		t.Fatalf("status missing ok: %s", statusOut)
	}

	// Prepare local sample directory for upload
	localDir := filepath.Join(tempHome, "sample")
	if err := os.MkdirAll(localDir, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(localDir, ".zshrc"), []byte("LINE1\r\nLINE2\r\n"), 0o600)
	os.MkdirAll(filepath.Join(localDir, ".oh"), 0o755)
	os.WriteFile(filepath.Join(localDir, ".oh", "c.txt"), []byte("C1"), 0o600)

	// upload
	uploadOut := must(runCmd(t, bin, clientEnv, "upload", "-host", "host1", "-user", "root", "-dir", localDir, "-base", baseFlag))
	if !strings.Contains(uploadOut, "uploaded") {
		t.Fatalf("upload output: %s", uploadOut)
	}

	// list hosts/users/files
	listHosts := must(runCmd(t, bin, clientEnv, "list", "-base", baseFlag))
	if !strings.Contains(listHosts, "host1") {
		t.Fatalf("list hosts missing host1: %s", listHosts)
	}
	listUsers := must(runCmd(t, bin, clientEnv, "list", "-host", "host1", "-base", baseFlag))
	if !strings.Contains(listUsers, "root") {
		t.Fatalf("list users missing root: %s", listUsers)
	}
	listFiles := must(runCmd(t, bin, clientEnv, "list", "-host", "host1", "-user", "root", "-base", baseFlag))
	if !strings.Contains(listFiles, ".zshrc") {
		t.Fatalf("list files missing .zshrc: %s", listFiles)
	}

	// compare (should show extra local none after using local snapshot; just exercise command)
	compareOut := must(runCmd(t, bin, clientEnv, "compare", "-host", "host1", "-user", "root", "-dir", localDir, "-base", baseFlag))
	if !strings.Contains(compareOut, "missing") {
		t.Fatalf("compare output unexpected: %s", compareOut)
	}

	// publish dry-run (should be nothing if already uploaded)
	publishDry := must(runCmd(t, bin, clientEnv, "publish", "-host", "host1", "-user", "root", "-dir", localDir, "-base", baseFlag, "-dry-run"))
	if !strings.Contains(strings.ToLower(publishDry), "nothing") && !strings.Contains(publishDry, "dry_run") {
		t.Fatalf("publish dry-run unexpected: %s", publishDry)
	}

	// install dry-run into new dir
	installDir := filepath.Join(tempHome, "install")
	os.MkdirAll(installDir, 0o755)
	installOut := must(runCmd(t, bin, clientEnv, "install", "-host", "host1", "-user", "root", "-dir", installDir, "-base", baseFlag, "-dry-run"))
	if !strings.Contains(installOut, "dry_run") {
		t.Fatalf("install dry run missing flag: %s", installOut)
	}

	// backup host
	backupOut := must(runCmd(t, bin, clientEnv, "backup", "-host", "host1", "-base", baseFlag))
	if !strings.Contains(backupOut, "backup") {
		t.Fatalf("backup output: %s", backupOut)
	}
	// parse name
	var bo map[string]any
	json.Unmarshal([]byte(backupOut), &bo)
	name, _ := bo["backup"].(string)
	if name == "" {
		t.Fatalf("backup name empty")
	}

	// restore host
	restoreOut := must(runCmd(t, bin, clientEnv, "restore", "-host", "host1", "-name", name, "-base", baseFlag))
	if !strings.Contains(strings.ToLower(restoreOut), "restored") {
		t.Fatalf("restore output: %s", restoreOut)
	}

	// delete dry-run single file
	delDry := must(runCmd(t, bin, clientEnv, "delete", "-host", "host1", "-rel", "root/.zshrc", "-base", baseFlag, "-dry-run"))
	if !strings.Contains(delDry, "dry_run") {
		t.Fatalf("delete dry run: %s", delDry)
	}

	// actual delete
	delReal := must(runCmd(t, bin, clientEnv, "delete", "-host", "host1", "-rel", "root/.zshrc", "-base", baseFlag))
	if !strings.Contains(delReal, "deleted") {
		t.Fatalf("delete real: %s", delReal)
	}

	// local backup & restore (offline) - create small dir
	localSrc := filepath.Join(tempHome, "locsrc")
	os.MkdirAll(localSrc, 0o755)
	os.WriteFile(filepath.Join(localSrc, "a.txt"), []byte("AAA"), 0o600)
	localBackupDir := filepath.Join(tempHome, "locbk")
	lbOut := must(runCmd(t, bin, clientEnv, "local-backup", "-dir", localSrc, "-out", localBackupDir))
	if !strings.Contains(strings.ToLower(lbOut), "local backup created") {
		t.Fatalf("local-backup: %s", lbOut)
	}
	// find produced file
	entries, _ := os.ReadDir(localBackupDir)
	if len(entries) == 0 {
		t.Fatalf("expected local backup file")
	}
	backupFile := filepath.Join(localBackupDir, entries[0].Name())
	localRestoreTarget := filepath.Join(tempHome, "locrestore")
	lrOut := must(runCmd(t, bin, clientEnv, "local-restore", "-file", backupFile, "-dir", localRestoreTarget))
	if !strings.Contains(strings.ToLower(lrOut), "local restore complete") {
		t.Fatalf("local-restore: %s", lrOut)
	}
	if _, err := os.Stat(filepath.Join(localRestoreTarget, "a.txt")); err != nil {
		t.Fatalf("restored file missing")
	}

	// purge all
	purgeAll := must(runCmd(t, bin, clientEnv, "purge-all", "-confirm", "-base", baseFlag))
	if !strings.Contains(purgeAll, "purged") {
		t.Fatalf("purge-all output: %s", purgeAll)
	}

	// logout clears creds
	logoutOut := must(runCmd(t, bin, clientEnv, "logout"))
	if !strings.Contains(strings.ToLower(logoutOut), "removed") {
		t.Fatalf("logout output: %s", logoutOut)
	}

	// kill server and ensure it exits
	cancel()
	done := make(chan error, 1)
	go func() { done <- srv.Wait() }()
	select {
	case <-time.After(3 * time.Second):
		// try hard kill
		_ = srv.Process.Kill()
	case err := <-done:
		// After context cancellation we allow any exit code; only fail if server died before we canceled (not tracked here) or buffer indicates panic.
		_ = err // ignore; server shutdown is best effort in tests
	}
}

// Additional smaller focused e2e variants could be added as needed.
