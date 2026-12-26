package runner

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/staysup/agentbus/integration"
	"github.com/staysup/agentbus/jobs"
	"github.com/staysup/agentbus/queue"
	"github.com/staysup/agentbus/testwait"
)

// A call a heartbeat names is made once, however often it is named, and its answer
// is sent. One that is named no more is ended, and so is every one as the attempt is.
func TestALocalCallIsMadeOnce(t *testing.T) {
	var reads atomic.Int64
	answers, held, gone := make(chan jobs.LocalAnswered, 4), make(chan struct{}, 4), make(chan struct{}, 4)
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		if strings.HasSuffix(r.URL.Path, "/hold") {
			held <- struct{}{}
			<-r.Context().Done()
			gone <- struct{}{}
			return
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer local.Close()
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(jobs.ReplyHeader, jobs.ReplyControl)
		if r.Method == "GET" {
			reads.Add(1)
			at := "/mcp"
			if strings.Contains(r.URL.Path, "lc_hold") {
				at = "/hold"
			}
			_ = json.NewEncoder(w).Encode(integration.LocalCall{Endpoint: local.URL + at, Tool: "look"})
			return
		}
		var a jobs.LocalAnswered
		_ = json.NewDecoder(r.Body).Decode(&a)
		answers <- a
		w.WriteHeader(http.StatusNoContent)
	}))
	defer control.Close()
	// Each call that was made logs one line, also after it was ended. The test waits
	// for all of them and never hands out t.Logf: a call may outlive the test.
	logged := make(chan struct{}, 8)
	r := &Runner{cfg: Config{Queue: control.URL, Logf: func(string, ...any) { logged <- struct{}{} }}}
	at := &attempt{r: r, a: queue.Attempt{ID: "t_1", Number: 3}, cancel: make(chan struct{}), stale: make(chan struct{})}
	runs := localRuns{}

	runs.heard(context.Background(), at, []string{"lc_a"})
	if a := testwait.Recv(t, "the answer", answers); a.Number != 3 || a.Answer.Failed != integration.LocalRefused {
		t.Fatalf("%+v", a)
	}
	// Named again, as by a heartbeat answered before the answer came. Another call,
	// after it, shows that nothing more came of the first.
	runs.heard(context.Background(), at, []string{"lc_a"})
	runs.heard(context.Background(), at, []string{"lc_a", "lc_hold1"})
	testwait.Recv(t, "the held call", held)
	runs.heard(context.Background(), at, nil)
	testwait.Recv(t, "the end of a call nobody waits for", gone)
	runs.heard(context.Background(), at, []string{"lc_hold2"})
	testwait.Recv(t, "the next held call", held)
	runs.end()
	testwait.Recv(t, "the end of the attempt's calls", gone)
	for range 3 {
		testwait.Recv(t, "a call's log line", logged)
	}
	if n := reads.Load(); n != 3 || len(answers) != 0 {
		t.Fatalf("%d reads, want 3; %d more answers", n, len(answers))
	}
}
