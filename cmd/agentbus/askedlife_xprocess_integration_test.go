//go:build integration

package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/staysup/agentbus/event"
)

// askedEnv starts control and a runner of folder, saves a direct lead and a
// copy worker, and has the fake agent's turn with prompt "ask someone" call
// ask_agent for the worker with prompt asked. Its reply goes to
// the file askedWork reads. more is set in the agent's environment first.
func askedEnv(t *testing.T, folder, asked string, more ...string) (x *xproc, lead, worker, out string) {
	t.Helper()
	x = startServer(t, "claude")
	save := func(name, mode string) string {
		t.Helper()
		code, raw := x.post("/api/v0/agents", map[string]any{"name": name, "harness": "claude", "access": "subscription", "mode": mode})
		var a struct {
			ID string `json:"id"`
		}
		if code != 201 || json.Unmarshal(raw, &a) != nil || a.ID == "" {
			t.Fatalf("save %s: %d %s", name, code, raw)
		}
		return a.ID
	}
	lead, worker = save("Lead", "direct"), save("Worker", "copy")
	out = filepath.Join(t.TempDir(), "mcp-out")
	call, _ := json.Marshal(map[string]any{"name": "ask_agent", "arguments": map[string]any{"agent": worker, "prompt": asked}})
	x.setAgentEnv(more...)
	x.setAgentEnv("ABTEST_FAKE_MCP_PROMPT=ask someone", "ABTEST_FAKE_MCP="+string(call), "ABTEST_FAKE_MCP_OUT="+out,
		`ABTEST_FAKE_STDOUT={"type":"result","subtype":"success","result":"done","session_id":"asked-life"}`)
	x.addRunner("far", folder)
	waitWallReport(t, x, "far")
	return x, lead, worker, out
}

// askedWork waits for the asker's ask_agent reply and answers the asked turn,
// session and workspace it names.
func askedWork(t *testing.T, out string) (turn, session, workspace string) {
	t.Helper()
	var b []byte
	waitFor(t, "the ask", func() bool { var err error; b, err = os.ReadFile(out); return err == nil && len(b) > 0 })
	_, body, _ := strings.Cut(string(b), " ")
	var env struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if !strings.HasPrefix(string(b), "200 ") || json.Unmarshal([]byte(body), &env) != nil || env.Result.IsError || len(env.Result.Content) == 0 {
		t.Fatalf("ask_agent: %s", b)
	}
	var r struct{ Turn, Session, Workspace string }
	if err := json.Unmarshal([]byte(env.Result.Content[0].Text), &r); err != nil || r.Workspace == "" {
		t.Fatalf("ask_agent output %q: %v", env.Result.Content[0].Text, err)
	}
	return r.Turn, r.Session, r.Workspace
}

type askedWS struct {
	Mode   string     `json:"mode"`
	Asked  bool       `json:"asked"`
	Closed *time.Time `json:"closed"`
	From   *struct {
		Workspace string `json:"workspace"`
	} `json:"from"`
}

func (x *xproc) askedWS(id string) askedWS {
	x.t.Helper()
	code, raw := x.get("/api/v0/workspaces/" + id)
	var w askedWS
	if code != 200 || json.Unmarshal(raw, &w) != nil {
		x.t.Fatalf("workspace %s: %d %s", id, code, raw)
	}
	return w
}

func (x *xproc) waitTurnEnd(turn, want string) {
	x.t.Helper()
	waitFor(x.t, "turn "+turn+" to end "+want, func() bool {
		s := x.turnState(turn)
		if s != "" && s != want && s != "submitted" && s != "working" && s != "queued" {
			_, why := x.turnOf(turn)
			x.t.Fatalf("turn %s ended %s (%s), want %s", turn, s, why, want)
		}
		return s == want
	})
}

// keptOrClosed reads control's event stream from its start until a put-away
// of workspace ws is decided: true when its copy was kept, false when it was
// put away. From the start, with the store and after=0: without them the
// stream sends only events newer than the connection, so a put-away decided
// before it connected was never seen and the test waited until its
// -timeout (CI run 49647979417, 2026-12-15: 35 minutes on a loaded macOS
// runner, in TestXProcAskedWorkspaceWithNoChangesIsPutAway).
func (x *xproc) keptOrClosed(ws string) bool {
	x.t.Helper()
	code, raw := x.get("/api/v0/sessions")
	var snap struct {
		Store string `json:"store"`
	}
	if code != 200 || json.Unmarshal(raw, &snap) != nil || snap.Store == "" {
		x.t.Fatalf("GET /api/v0/sessions: %d %s", code, raw)
	}
	req, _ := http.NewRequest("GET", x.base+"/api/v0/events?store="+snap.Store+"&after=0", nil)
	req.Header.Set("Authorization", "Bearer "+x.tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		x.t.Fatal(err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 16<<20)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") || !strings.Contains(line, `"workspace":"`+ws+`"`) {
			continue
		}
		switch {
		case strings.Contains(line, `"kind":"workspace.kept"`):
			x.t.Logf("kept: %s", line)
			return true
		case strings.Contains(line, `"kind":"workspace.closed"`):
			return false
		}
	}
	x.t.Fatalf("the event stream ended before a put-away of %s was decided: %v", ws, sc.Err())
	return false
}

// 0.6.15: a direct lead asks a copy worker. The ask opens in a copy workspace
// of the same folder, made for it and marked asked. Its turn ends with
// nothing to apply, so its copy is put away at once; a later turn in the same
// session makes a fresh copy and still runs.
func TestXProcAskedWorkspaceWithNoChangesIsPutAway(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	x, lead, worker, out := askedEnv(t, folder, "do the work")
	fs := x.folders()
	code, st := x.startTurnX(map[string]any{"agent": lead, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "isolate": false})
	if code/100 != 2 {
		t.Fatalf("the lead's turn: %d %+v", code, st)
	}
	turn, session, ws := askedWork(t, out)
	if w := x.askedWS(ws); w.Mode != "copy" || !w.Asked || w.From != nil {
		t.Fatalf("the asked workspace: %+v, want an asked copy of the folder", w)
	}
	x.waitTurnEnd(turn, "completed")
	if x.keptOrClosed(ws) {
		t.Fatal("an asked workspace with nothing to apply was kept")
	}
	if x.askedWS(ws).Closed == nil {
		t.Fatal("the put-away did not close the copy")
	}
	// Read again now that the put-away is surely on the record before the
	// stream connects: the read starts at the record's start, so it still
	// finds it (before, it waited for an event that had already passed).
	if x.keptOrClosed(ws) {
		t.Fatal("a second read of the put-away found the copy kept")
	}
	code, again := x.startTurnX(map[string]any{"session": session, "agent": worker, "prompt": "again"})
	if code/100 != 2 {
		t.Fatalf("a later turn in the asked session: %d %+v", code, again)
	}
	x.waitTurnEnd(again.Turn, "completed")
}

// An asked turn that changes files keeps its copy until they are applied or
// discarded, as a person's copy does: the put-away its end queued keeps it.
// A discard settles it, and the copy then goes.
func TestXProcAskedWorkspaceWithChangesStays(t *testing.T) {
	t.Parallel()
	useFullCopy(t)
	folder := t.TempDir()
	x, lead, _, out := askedEnv(t, folder, "do the work",
		"ABTEST_FAKE_WRITE=made.txt=worker", "ABTEST_FAKE_WRITE_PROMPT=do the work")
	fs := x.folders()
	if code, st := x.startTurnX(map[string]any{"agent": lead, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "isolate": false}); code/100 != 2 {
		t.Fatalf("the lead's turn: %d %+v", code, st)
	}
	turn, _, ws := askedWork(t, out)
	x.waitTurnEnd(turn, "completed")
	if !x.keptOrClosed(ws) {
		t.Fatal("an asked workspace with unapplied changes was put away")
	}
	if x.askedWS(ws).Closed != nil {
		t.Fatal("the kept copy is closed")
	}
	if _, err := os.Stat(filepath.Join(folder, "made.txt")); err == nil {
		t.Fatal("the asked copy agent wrote to the folder")
	}
	if e := x.act(ws, "discard", map[string]any{}); e.Kind != event.WorkspaceDiscarded {
		t.Fatalf("discard: %+v", e)
	}
}

// A stopped ask with nothing to apply is put away too.
func TestXProcStoppedAskIsPutAway(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	ran := filepath.Join(t.TempDir(), "ran")
	x, lead, _, out := askedEnv(t, folder, "do the work",
		"ABTEST_FAKE_WAIT="+filepath.Join(t.TempDir(), "never"), "ABTEST_FAKE_WAIT_PROMPT=do the work",
		"ABTEST_FAKE_FILES="+ran, "ABTEST_FAKE_FILES_PROMPT=do the work")
	fs := x.folders()
	if code, st := x.startTurnX(map[string]any{"agent": lead, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "isolate": false}); code/100 != 2 {
		t.Fatalf("the lead's turn: %d %+v", code, st)
	}
	turn, _, ws := askedWork(t, out)
	// The asked turn's agent runs, so its copy was made: a turn reads working
	// from control's start, before its copy is made, and one stopped then has
	// no copy to put away (it ends kept, saying so). Waiting for working
	// alone hung 1 run in 13 here before turn.ended named the job's
	// workspace (12-16), and failed every run after it under load.
	waitFor(t, "the asked turn's agent to run in its copy", func() bool { _, err := os.Stat(ran); return err == nil })
	if code, raw := x.post("/api/v0/turns/"+turn+"/stop", map[string]any{}); code/100 != 2 {
		t.Fatalf("stop: %d %s", code, raw)
	}
	if x.keptOrClosed(ws) {
		t.Fatal("a stopped ask with nothing to apply was kept")
	}
}
