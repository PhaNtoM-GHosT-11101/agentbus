package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/staysup/agentbus/isolation"
)

// Only up and runner start themselves again in a namespace; AGENTBUS_USERNS
// =off keeps them out, and an overlay's refusal says so.
func TestUsernsOnlyWhereItShould(t *testing.T) {
	t.Parallel()
	env := func(k string) string {
		if k == usernsEnv {
			return usernsOff
		}
		return ""
	}
	for _, args := range [][]string{nil, {"server"}, {"version"}, {"api", "GET", "/api/v0/turns"}, {"up"}, {"runner", "-server", "http://x"}} {
		if code, done := userns(args, env, io.Discard); done || code != 0 {
			t.Fatalf("%v: done %v, code %d", args, done, code)
		}
	}
	if os.Geteuid() == 0 {
		t.Skip("root mounts without a namespace")
	}
	if why := isolation.OverlayWhy(t.TempDir()); !strings.Contains(why, usernsEnv+"="+usernsOff) {
		t.Fatalf("the refusal does not say why there is no namespace: %q", why)
	}
}

// Issue #146: when AppArmor is why there is no namespace, up says in one
// plain line that Copy is on the slow path, why, and the command that lifts
// it. Any other reason keeps the full line.
func TestOutsideLine(t *testing.T) {
	t.Parallel()
	advice := "; AppArmor (Ubuntu 24.04) gives user namespaces only to a program with a profile, and agentbus has none" +
		"; add it, once: curl -fsSL https://example/install.sh | sudo sh -s apparmor /usr/local/bin/agentbus"
	why := "the namespace was made but cannot mount (make-rslave: permission denied)" + advice
	got := outsideLine(why, advice)
	if want := "Copy is on the slow path: each session gets a full copy of its folder, not an overlay" + advice; got != want {
		t.Fatalf("AppArmor: %q, want %q", got, want)
	}
	if strings.Contains(got, "\n") || strings.Contains(got, "make-rslave") {
		t.Fatalf("not one plain line: %q", got)
	}
	other := "a pipe to the child could not be made"
	if got := outsideLine(other, advice); !strings.HasSuffix(got, ": "+other) || strings.Contains(got, "slow path") {
		t.Fatalf("other reason: %q", got)
	}
	if got := outsideLine(other, ""); !strings.HasSuffix(got, ": "+other) {
		t.Fatalf("no advice: %q", got)
	}
}

func TestHostProctagRoundTrip(t *testing.T) {
	t.Parallel()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	parentSock := os.NewFile(uintptr(fds[0]), "parent")
	childSock := os.NewFile(uintptr(fds[1]), "child")
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveProctag(parentSock)
	}()
	t.Cleanup(func() {
		childSock.Close()
		<-done
		parentSock.Close()
	})
	client := newHostProctagClient(childSock)
	if _, err := client(); err != nil {
		t.Fatalf("first client() call failed: %v", err)
	}
	if _, err := client(); err != nil {
		t.Fatalf("second client() call failed: %v", err)
	}
}
