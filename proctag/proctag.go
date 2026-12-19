// Package proctag marks the processes of a turn and finds them again. The
// runner sets two variables in the environment of every turn and every
// command it runs: Turn, the turn's id (a command's c_ id), and Workspace,
// the workspace's id. A process keeps its environment across fork, exec,
// setsid and the loss of its parent, so a process that left its turn's
// process tree still carries them. List reads them back from the kernel,
// for processes of this user only: sysctl KERN_PROCARGS2 on macOS (what
// ps -E reads), /proc/<pid>/environ on Linux. GitHub Actions' runner does
// the same with RUNNER_TRACKING_ID (actions/runner, JobExtension.cs).
//
// A turn can start AgentBus itself, such as a scratch agentbus up a builder
// tests with. That runner's own turns and commands carry its turns' tags, and
// a third variable, Within, names the turns it runs inside: the tag of the
// runner's own environment, and whatever that was within. So the outer
// turn's end stops them too, after the inner runner that would have stopped
// them is gone.
//
// A process that clears or replaces its own environment is not found here;
// the runner's process tree (run/proctree.go) still catches most of those.
// The environment read is the one the process was started with: a variable
// it sets or unsets later is not seen, on either system.
//
// It imports nothing of the module, so every package may use it.
package proctag

import (
	"errors"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// The two variables. The runner strips every AGENTBUS_ variable it inherited
// before it sets them, so a turn carries its own, never its runner's. Within
// carries its runner's, when the runner runs inside a turn (Nested).
const (
	Turn      = "AGENTBUS_TURN"
	Workspace = "AGENTBUS_WORKSPACE"
	Within    = "AGENTBUS_WITHIN"
)

// Proc is one tagged process.
type Proc struct {
	PID int
	// Start is when it started, in the system's own unit. It is only
	// compared with another reading of the same pid, so a reused pid is not
	// taken for the process that had it.
	Start           int64
	Turn, Workspace string
	// Within is the turns its turn runs inside, outermost first: the turn of
	// the AgentBus that started its turn, when that ran inside a turn too.
	Within []string
	// Args is the command line it runs (argv), read with its tag: on macOS
	// from the same read, on Linux between two reads of its start time
	// that agree.
	Args []string
	// Started is when it started, on this machine's clock.
	Started time.Time
}

// ErrUnsupported: this system's processes cannot be read.
var ErrUnsupported = errors.New("proctag: processes cannot be read on this system")

// Env is the two variables as environment entries, for a turn or command of
// turn in workspace. An empty value is left out.
func Env(turn, workspace string) []string {
	var out []string
	if turn != "" {
		out = append(out, Turn+"="+turn)
	}
	if workspace != "" {
		out = append(out, Workspace+"="+workspace)
	}
	return out
}

// From is the tag entries env carries. A helper that builds a clean
// environment for a child adds them, so the child stays in its turn.
func From(env []string) []string {
	var out []string
	for _, kv := range env {
		if strings.HasPrefix(kv, Turn+"=") || strings.HasPrefix(kv, Workspace+"=") || strings.HasPrefix(kv, Within+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// Nested is the Within entry for a turn or command a runner starts whose own
// environment is runner: the turns the runner itself runs inside, its own
// Within and then its own Turn. None when the runner carries no tag.
func Nested(runner []string) []string {
	turn, _ := tagOf(runner)
	within := withinOf(runner)
	if turn != "" {
		within = append(within, turn)
	}
	if len(within) == 0 {
		return nil
	}
	return []string{Within + "=" + strings.Join(within, ",")}
}

// Of says whether p belongs to turn: its own tag, or a turn it runs inside.
func (p Proc) Of(turn string) bool {
	return turn != "" && (p.Turn == turn || slices.Contains(p.Within, turn))
}

// withinOf reads Within out of an environment.
func withinOf(env []string) []string {
	var out []string
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, Within+"="); ok {
			out = out[:0]
			for _, t := range strings.Split(v, ",") {
				if t != "" {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

var listOverride atomic.Pointer[func() ([]Proc, error)]

// SetLister replaces the source used by List (and Stop). A Linux service
// running inside its own user namespace installs a callback that queries its
// host-namespace parent, because /proc/<pid>/environ of host or sibling
// user-namespace processes fails EACCES from inside CLONE_NEWUSER.
func SetLister(fn func() ([]Proc, error)) {
	if fn == nil {
		listOverride.Store(nil)
		return
	}
	listOverride.Store(&fn)
}

// List is every running process of this user that carries a tag, but the
// caller itself. A process that cannot be read (it ended since the listing,
// or it is not this user's) is left out.
func List() ([]Proc, error) {
	var (
		ps  []Proc
		err error
	)
	if fn := listOverride.Load(); fn != nil {
		ps, err = (*fn)()
	} else {
		ps, err = list()
	}
	if err != nil {
		return nil, err
	}
	self := os.Getpid()
	out := ps[:0]
	for _, p := range ps {
		if p.PID != self && p.PID > 1 {
			out = append(out, p)
		}
	}
	return out, nil
}

// tagOf reads the two variables out of an environment.
func tagOf(env []string) (turn, workspace string) {
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, Turn+"="); ok {
			turn = v
		} else if v, ok := strings.CutPrefix(kv, Workspace+"="); ok {
			workspace = v
		}
	}
	return turn, workspace
}

// poll is how often Stop reads the processes again while it waits.
const poll = 50 * time.Millisecond

// KillWait is how long Stop goes on sending SIGKILL, after its grace, to
// what still carries the tag, before it gives up and says how many are left.
// A process that SIGKILL does not end at once is stuck in the kernel (such
// as on a hung network disk); nothing a program can do ends it sooner.
const KillWait = time.Second

// StopTakes is the longest Stop can take with grace, but for the time its
// reads of the processes take.
func StopTakes(grace time.Duration) time.Duration { return grace + KillWait + poll }

// lister is List, kill is syscall.Kill, and now and pause are time.Now and
// time.Sleep, or stand-ins in tests.
var (
	lister = List
	kill   = syscall.Kill
	now    = time.Now
	pause  = time.Sleep
)

// Stopped is what Stop did: how many processes it signalled, and how many it
// found still running when it gave up, at grace and KillWait. Left is 0
// when nothing match picks runs any more.
type Stopped struct {
	Signalled, Left int
}

// Stop stops every tagged process match picks, also one that appears while
// it stops (one a process started on its SIGTERM): it reads the processes
// again every poll, and sends SIGTERM to each it has not signalled yet. Once
// grace has passed it sends SIGKILL to every one it still finds, every
// poll. It returns once a read finds none, or when KillWait has passed
// after grace with some still found: those are Left, and the caller says so.
// A process is signalled by the pid and start time of the read that found
// it, so a process that took a pid since an earlier read is signalled as
// itself, by its own tag, never as the one before it. When processes cannot
// be read it stops nothing; a read that fails later ends the stop, with
// what the read before found as Left.
func Stop(match func(Proc) bool, grace time.Duration) Stopped {
	picked := func() (map[int]int64, bool) {
		ps, err := lister()
		if err != nil {
			return nil, false
		}
		m := map[int]int64{}
		for _, p := range ps {
			if match(p) {
				m[p.PID] = p.Start
			}
		}
		return m, true
	}
	var out Stopped
	termed := map[int]int64{}
	killFrom := now().Add(grace)
	giveUp := killFrom.Add(KillWait)
	for {
		found, ok := picked()
		if !ok {
			return out
		}
		out.Left = len(found)
		if len(found) == 0 {
			return out
		}
		t := now()
		if out.Signalled > 0 && !t.Before(giveUp) {
			return out
		}
		for pid, start := range found {
			if s, ok := termed[pid]; !ok || s != start {
				termed[pid] = start
				out.Signalled++
				if t.Before(killFrom) {
					_ = kill(pid, syscall.SIGTERM)
					continue
				}
			}
			if !t.Before(killFrom) {
				_ = kill(pid, syscall.SIGKILL)
			}
		}
		pause(poll)
	}
}
