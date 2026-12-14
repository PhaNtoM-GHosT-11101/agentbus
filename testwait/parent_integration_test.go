//go:build integration

package testwait

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/staysup/agentbus/racetest"
)

// A fake agent's wait ends once the process that started it has gone, even
// when the wait begins after that (review t_66453fc3f7c70680: each wait read
// its parent again, read pid 1 once the runner had gone, and waited for
// good). The test starts a middle process, which starts the waiter and
// ends; the waiter's second wait must end without its file.
func TestWaitEndsWhenItsParentHasGone(t *testing.T) {
	switch os.Getenv("TESTWAIT_ROLE") {
	case "middle":
		cmd := exec.Command(os.Args[0], "-test.run=^TestWaitEndsWhenItsParentHasGone$")
		cmd.Env = append(os.Environ(), "TESTWAIT_ROLE=waiter")
		if err := cmd.Start(); err != nil {
			os.Exit(2)
		}
		// Written whole, then renamed into place: the test never reads a
		// file half written.
		pid := os.Getenv("TESTWAIT_PID")
		if os.WriteFile(pid+".tmp", []byte(strconv.Itoa(cmd.Process.Pid)), 0o600) != nil || os.Rename(pid+".tmp", pid) != nil {
			cmd.Process.Kill()
			os.Exit(2)
		}
		ForFile(os.Getenv("TESTWAIT_MIDDLE_GO")) // ends once the test lets it
		os.Exit(0)
	case "waiter":
		// Signal after package init so parent (var parent = os.Getppid()) has
		// already captured the middle process before the middle exits.
		_ = os.WriteFile(os.Getenv("TESTWAIT_READY"), nil, 0o600)
		ForFile(os.Getenv("TESTWAIT_FIRST")) // released while the middle runs
		ForFile(os.Getenv("TESTWAIT_NEVER")) // begins after the middle has gone
		os.WriteFile(os.Getenv("TESTWAIT_DONE"), nil, 0o600)
		os.Exit(0)
	}
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n) }
	middle := exec.Command(os.Args[0], "-test.run=^TestWaitEndsWhenItsParentHasGone$")
	// The middle, and the waiter it starts with this environment, skip the
	// race exit pause (racetest).
	middle.Env = racetest.Env(append(os.Environ(), "TESTWAIT_ROLE=middle", "TESTWAIT_PID="+at("pid"),
		"TESTWAIT_READY="+at("ready"), "TESTWAIT_MIDDLE_GO="+at("middle"), "TESTWAIT_FIRST="+at("first"),
		"TESTWAIT_NEVER="+at("never"), "TESTWAIT_DONE="+at("done")))
	if err := middle.Start(); err != nil {
		t.Fatal(err)
	}
	Until(t, "the waiter's pid", func() bool { _, err := os.Stat(at("pid")); return err == nil })
	b, err := os.ReadFile(at("pid"))
	waiter, perr := strconv.Atoi(string(b))
	// Only a real process's pid is signalled: 0 or a negative pid would
	// reach a whole process group, this test's own included.
	if err != nil || perr != nil || waiter <= 1 {
		t.Fatalf("the waiter's pid file holds %q (%v, %v)", b, err, perr)
	}
	t.Cleanup(func() { syscall.Kill(waiter, syscall.SIGKILL) })
	// Wait until the waiter process itself has initialized (and captured middle
	// as its parent) before letting middle exit. Under -race with a user
	// subreaper (systemd --user), middle exiting while waiter is still starting
	// leaves var parent holding the subreaper PID (> 1) instead of middle.
	Until(t, "the waiter to start", func() bool { _, err := os.Stat(at("ready")); return err == nil })
	// The middle ends first; then the waiter's first wait is let go, so its
	// second begins with its parent already gone.
	os.WriteFile(at("middle"), nil, 0o600)
	if err := middle.Wait(); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(at("first"), nil, 0o600)
	Until(t, "the waiter to stop waiting once its parent had gone", func() bool {
		_, err := os.Stat(at("done"))
		return err == nil
	})
}
