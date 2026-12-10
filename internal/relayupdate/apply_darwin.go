//go:build darwin

package relayupdate

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// swapScript waits for this process to end, puts the new app where the
// old one was (the old one is kept until the move succeeds), clears the
// quarantine flag and opens the new app.
const swapScript = `#!/bin/sh
pid="$1"; old="$2"; new="$3"; tmp="$4"
i=0
while kill -0 "$pid" 2>/dev/null; do
  i=$((i+1)); [ "$i" -gt 300 ] && break
  sleep 0.2
done
rm -rf "$old.relay-old"
if mv "$old" "$old.relay-old"; then
  if mv "$new" "$old"; then
    rm -rf "$old.relay-old"
  else
    mv "$old.relay-old" "$old"
  fi
fi
xattr -dr com.apple.quarantine "$old" 2>/dev/null
rm -rf "$tmp"
open "$old"
`

func bundle() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	for p := exe; p != "/" && p != "."; p = filepath.Dir(p) {
		if strings.HasSuffix(p, ".app") {
			return p, nil
		}
	}
	return "", errors.New("Relay Launcher is not running from an .app")
}

// apply unpacks the downloaded zip beside the running app (the same
// volume, so the swap is a rename) and leaves the swap to a script that
// runs once this process has quit.
func apply(zip string) error {
	app, err := bundle()
	if err != nil {
		return err
	}
	parent := filepath.Dir(app)
	tmp, err := os.MkdirTemp(parent, ".relay-update-")
	if err != nil {
		return fmt.Errorf("cannot write to %s; move Relay Launcher to Applications or update by hand: %w", parent, err)
	}
	if out, err := exec.Command("/usr/bin/ditto", "-x", "-k", zip, tmp).CombinedOutput(); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("unpacking the update: %v %s", err, strings.TrimSpace(string(out)))
	}
	var fresh string
	entries, _ := os.ReadDir(tmp)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			fresh = filepath.Join(tmp, e.Name())
			break
		}
	}
	if fresh == "" {
		os.RemoveAll(tmp)
		return errors.New("the update has no app inside")
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", fresh).CombinedOutput(); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("the update's app signature is broken: %s", strings.TrimSpace(string(out)))
	}
	script := filepath.Join(tmp, "swap.sh")
	if err := os.WriteFile(script, []byte(swapScript), 0o755); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	cmd := exec.Command("/bin/sh", script, strconv.Itoa(os.Getpid()), app, fresh, tmp)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	return cmd.Process.Release()
}
