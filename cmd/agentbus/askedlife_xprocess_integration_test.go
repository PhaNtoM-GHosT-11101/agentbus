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

// askedEnv starts control and a runner of folder, saves a direct lead, a copy
// worker and a sandbox checker, and has the fake agent's turn with prompt
// "ask someone" call ask_agent for agent with prompt asked. Its reply goes to
// the file askedWork reads. more is set in the agent's environment first.
func askedEnv(t *testing.T, folder, asked string, agent func(lead, worker, checker string) string, more ...string) (x *xproc, lead, worker, checker, out string) {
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
	lead, worker, checker = save("Lead", "direct"), save("Worker", "copy"), save("Checker", "sandbox")
	out = filepath.Join(t.TempDir(), "mcp-out")
	call, _ := json.Marshal(map[string]any{"name": "ask_agent", "arguments": map[string]any{"agent": agent(lead, worker, checker), "prompt": asked}})
	x.setAgentEnv(more...)
	x.setAgentEnv("ABTEST_FAKE_MCP_PROMPT=ask someone", "ABTEST_FAKE_MCP="+string(call), "ABTEST_FAKE_MCP_OUT="+out,
		`ABTEST_FAKE_STDOUT={"type":"result","subtype":"success","result":"done","session_id":"asked-life"}`)
	x.addRunner("far", folder)
	waitWallReport(t, x, "far")
	return x, lead, worker, checker, out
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
// put away.
func (x *xproc) keptOrClosed(ws string) bool {
	x.t.Helper()
	req, _ := http.NewRequest("GET", x.base+"/api/v0/events", nil)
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
	folder := t.TempDir()
	x, lead, worker, _, out := askedEnv(t, folder, "do the work", func(_, w, _ string) string { return w })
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
	useFullCopy(t)
	folder := t.TempDir()
	x, lead, _, _, out := askedEnv(t, folder, "do the work", func(_, w, _ string) string { return w },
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
	folder := t.TempDir()
	x, lead, _, _, out := askedEnv(t, folder, "do the work", func(_, w, _ string) string { return w },
		"ABTEST_FAKE_WAIT="+filepath.Join(t.TempDir(), "never"), "ABTEST_FAKE_WAIT_PROMPT=do the work")
	fs := x.folders()
	if code, st := x.startTurnX(map[string]any{"agent": lead, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "isolate": false}); code/100 != 2 {
		t.Fatalf("the lead's turn: %d %+v", code, st)
	}
	turn, _, ws := askedWork(t, out)
	waitFor(t, "the asked turn to run", func() bool { return x.turnState(turn) == "working" })
	if code, raw := x.post("/api/v0/turns/"+turn+"/stop", map[string]any{}); code/100 != 2 {
		t.Fatalf("stop: %d %s", code, raw)
	}
	if x.keptOrClosed(ws) {
		t.Fatal("a stopped ask with nothing to apply was kept")
	}
}

// A copy builder asks a sandbox checker. The checker runs in a sandbox
// workspace made from the builder's copy as it was at the ask, so it sees the
// builder's unapplied change, which the folder does not hold.
func TestXProcSandboxAskSeesTheBuildersUnappliedWork(t *testing.T) {
	folder := t.TempDir()
	report := filepath.Join(t.TempDir(), "files.jsonl")
	x, _, worker, _, out := askedEnv(t, folder, "look", func(_, _, c string) string { return c },
		"ABTEST_FAKE_WRITE_FIRST=built.txt=builder", "ABTEST_FAKE_WRITE_PROMPT=ask someone",
		"ABTEST_FAKE_FILES="+report, "ABTEST_FAKE_FILES_PROMPT=look")
	fs := x.folders()
	if code, st := x.startTurnX(map[string]any{"agent": worker, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "mode": "copy"}); code/100 != 2 {
		t.Fatalf("the builder's turn: %d %+v", code, st)
	}
	turn, _, ws := askedWork(t, out)
	if w := x.askedWS(ws); w.Mode != "sandbox" || !w.Asked || w.From == nil {
		t.Fatalf("the asked workspace: %+v, want an asked sandbox made from the builder's copy", w)
	}
	x.waitTurnEnd(turn, "completed")
	if _, err := os.Stat(filepath.Join(folder, "built.txt")); err == nil {
		t.Fatal("the builder's change reached the folder")
	}
	// Only the checker's turn reports what it found (ABTEST_FAKE_FILES_PROMPT).
	b, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Files map[string]string `json:"files"`
	}
	if lines := strings.Split(strings.TrimSpace(string(b)), "\n"); len(lines) != 1 || json.Unmarshal([]byte(lines[0]), &s) != nil || s.Files["built.txt"] != "builder" {
		t.Fatalf("the checker did not see the builder's change: %s", b)
	}
}

// An asked sandbox workspace made from a copy (a fork) whose turn changed
// files keeps its copy: unlike a fork a person makes, its work waits for a
// discard, as any copy's does.
func TestXProcAskedForkWithChangesStays(t *testing.T) {
	folder := t.TempDir()
	x, _, worker, _, out := askedEnv(t, folder, "look", func(_, _, c string) string { return c },
		"ABTEST_FAKE_WRITE=checked.txt=checker", "ABTEST_FAKE_WRITE_PROMPT=look")
	fs := x.folders()
	if code, st := x.startTurnX(map[string]any{"agent": worker, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "mode": "copy"}); code/100 != 2 {
		t.Fatalf("the builder's turn: %d %+v", code, st)
	}
	turn, _, ws := askedWork(t, out)
	if w := x.askedWS(ws); w.From == nil || !w.Asked {
		t.Fatalf("the asked workspace: %+v, want an asked fork", w)
	}
	x.waitTurnEnd(turn, "completed")
	if !x.keptOrClosed(ws) {
		t.Fatal("an asked fork with changes was put away")
	}
}

// A fork made for an ask does not need its source once it is made. A copy
// builder asks a sandbox checker, whose turn changes nothing, so its copy is
// put away. Then the builder's copy goes (applied and closed; a put-away
// removes it the same way), or is discarded, which keeps the copy but not the
// checkpoint the fork was made at. A later turn in the asked session still
// runs, in a fresh copy of the folder: the applied work is there, the
// discarded work is not.
func TestXProcAskedForkRunsAfterItsSourceIsGone(t *testing.T) {
	for _, c := range []struct {
		name string
		end  func(x *xproc, src string)
		want string
	}{
		{"applied and closed", func(x *xproc, src string) {
			if e := x.act(src, "apply", map[string]any{}); e.Applied == nil || e.Applied.Result != "applied" {
				t.Fatalf("apply the builder's work: %+v", e)
			}
			x.closeWorkspace(src)
		}, "builder"},
		{"discarded", func(x *xproc, src string) {
			if e := x.act(src, "discard", map[string]any{}); e.Kind != event.WorkspaceDiscarded {
				t.Fatalf("discard the builder's work: %+v", e)
			}
		}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "discarded" {
				useFullCopy(t)
			}
			folder := t.TempDir()
			report := filepath.Join(t.TempDir(), "files.jsonl")
			x, _, worker, checker, out := askedEnv(t, folder, "look", func(_, _, c string) string { return c },
				"ABTEST_FAKE_WRITE_FIRST=built.txt=builder", "ABTEST_FAKE_WRITE_PROMPT=ask someone",
				"ABTEST_FAKE_FILES="+report, "ABTEST_FAKE_FILES_PROMPT=again")
			fs := x.folders()
			if code, st := x.startTurnX(map[string]any{"agent": worker, "folder_ref": fs[0].Ref, "machine": fs[0].Machine, "prompt": "ask someone", "mode": "copy"}); code/100 != 2 {
				t.Fatalf("the builder's turn: %d %+v", code, st)
			}
			turn, session, ws := askedWork(t, out)
			w := x.askedWS(ws)
			if w.From == nil {
				t.Fatalf("the asked workspace: %+v, want a fork", w)
			}
			src := w.From.Workspace
			x.waitTurnEnd(turn, "completed")
			if x.keptOrClosed(ws) {
				t.Fatal("the checker's fork with nothing to apply was kept")
			}
			c.end(x, src)

			code, again := x.startTurnX(map[string]any{"session": session, "agent": checker, "prompt": "again"})
			if code/100 != 2 {
				t.Fatalf("a later turn in the asked session: %d %+v", code, again)
			}
			x.waitTurnEnd(again.Turn, "completed")
			b, err := os.ReadFile(report)
			if err != nil {
				t.Fatal(err)
			}
			var seen struct {
				Files map[string]string `json:"files"`
			}
			if json.Unmarshal([]byte(strings.TrimSpace(string(b))), &seen) != nil || seen.Files["built.txt"] != c.want {
				t.Fatalf("the later turn saw built.txt = %q, want %q: %s", seen.Files["built.txt"], c.want, b)
			}
		})
	}
}
