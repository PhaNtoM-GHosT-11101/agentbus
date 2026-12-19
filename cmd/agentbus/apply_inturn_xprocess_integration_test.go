//go:build integration

package main

// A Copy workspace across real processes: control, and a runner of its own
// holding the person's folder (#211). t1 changes a.txt and is not applied.
// t2, a later turn of the same workspace, runs and its agent calls
// update_files. While t2 still runs, the person asks to apply t1.
//
// Before the fix the apply ran, the person put a.txt back by hand, and the
// apply of t2 wrote t1's a.txt again over that edit: t2's merge was recorded
// at its end, after the apply, so the folder as the merge read it, without
// a.txt, became the baseline. Now the workspace is not applied while a turn
// that took in the folder runs (409), and once t2 ends one apply carries
// t1's and t2's work. The person's edits stay: one the update took in and the
// person changed again, and a later edit of a file already applied.
//
// TestApplyDuringATurnWithoutAnUpdate is the same steps without update_files:
// the apply of t1 runs during t2, and the apply of t2 writes only t2's file.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/staysup/agentbus/isolation"
)

func TestApplyWaitsForATurnsUpdate(t *testing.T) {
	t.Parallel()
	applyDuringATurn(t, true)
}

func TestApplyDuringATurnWithoutAnUpdate(t *testing.T) {
	t.Parallel()
	applyDuringATurn(t, false)
}

func applyDuringATurn(t *testing.T, update bool) {
	if update {
		useFullCopy(t)
	}
	dir := t.TempDir()
	reached, resume, taken := filepath.Join(dir, "reached"), filepath.Join(dir, "resume"), filepath.Join(dir, "taken")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		// The update's answer reaches the agent with its next model call.
		if strings.Contains(string(b), "AgentBus took your folder's changes") {
			os.WriteFile(taken, []byte("seen"), 0o600)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, streamedReply)
	}))
	t.Cleanup(upstream.Close)

	t2 := []map[string]any{{"call": json.RawMessage(claudeMain("@PROMPT@"))}}
	if update {
		// update_files is one step: POST /api/v0/updates with the turn's token.
		t2 = append(t2, map[string]any{"post": "/api/v0/updates {}", "out": filepath.Join(dir, "asked")},
			map[string]any{"call": json.RawMessage(claudeMain("t2", "t1")), "until": taken})
	} else {
		t2 = append(t2, map[string]any{"call": json.RawMessage(claudeMain("t2", "t1"))})
	}
	t2 = append(t2,
		map[string]any{"files": reached}, // tells the test t2 got this far
		map[string]any{"wait": resume},
		map[string]any{"write": "d.txt=later\n"},
		map[string]any{"call": json.RawMessage(claudeMain("t2", "t1", "t2"))})
	steps := map[string]any{
		"t1": []map[string]any{{"write": "a.txt=ours\n"}},
		"t2": t2,
		"t3": []map[string]any{{"write": "e.txt=third\n"}},
	}
	raw, _ := json.Marshal(steps)
	x := startServerEnv(t, []string{"AGENTBUS_TEST_UPSTREAM=" + upstream.URL}, "claude")
	x.setAgentEnv("ABTEST_FAKE_STEPS=" + string(raw))
	folder := t.TempDir()
	for p, c := range map[string]string{"a.txt": "0\n", "b.txt": "b0\n"} {
		if err := os.WriteFile(filepath.Join(folder, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	x.addRunner("far", folder)
	fs := x.folders()
	if update {
		needsCopy(t, fs[0], "Update", func(o isolation.Offered) bool { return o.Update })
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(folder, p))
		if err != nil {
			return "<absent>"
		}
		return string(b)
	}
	edit := func(p, c string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	apply := func(ws string, body map[string]any) []string {
		t.Helper()
		code, b := x.post("/api/v0/workspaces/"+ws+"/apply", body)
		e := awaitAction(t, x.get, ws, code, b)
		if e.Applied == nil || e.Applied.Result != "applied" {
			t.Fatalf("apply %v: %+v", body, e.Applied)
		}
		files := append([]string(nil), e.Applied.Files...)
		sort.Strings(files)
		return files
	}

	// t1 runs in a Copy workspace and is not applied.
	code, first := x.startTurnX(map[string]any{"agent": "claude", "folder_ref": fs[0].Ref,
		"machine": fs[0].Machine, "prompt": "t1", "isolate": true})
	if code/100 != 2 || first.Turn == "" {
		t.Fatalf("POST /api/v0/turns t1: %d %+v", code, first)
	}
	waitFor(t, "t1 ended", func() bool { return x.turnState(first.Turn) == "completed" })
	_, b := x.get("/api/v0/sessions/" + first.Session)
	var sess struct {
		Session struct {
			Workspace string `json:"workspace"`
		} `json:"session"`
	}
	if json.Unmarshal(b, &sess) != nil || sess.Session.Workspace == "" {
		t.Fatalf("GET the session: %s", b)
	}
	ws := sess.Session.Workspace

	// The person edits b.txt before t2 asks for the folder: an update takes
	// that edit in.
	edit("b.txt", "b1\n")

	// t2, a later turn of the same workspace, in a second session of it.
	code, sb := x.post("/api/v0/sessions", map[string]any{"workspace": ws})
	var second struct {
		Session string `json:"session"`
	}
	if code/100 != 2 || json.Unmarshal(sb, &second) != nil || second.Session == "" {
		t.Fatalf("POST /api/v0/sessions: %d %s", code, sb)
	}
	code, later := x.startTurnX(map[string]any{"session": second.Session, "agent": "claude", "prompt": "t2"})
	if code/100 != 2 || later.Turn == "" {
		t.Fatalf("POST /api/v0/turns t2: %d %+v", code, later)
	}
	waitFor(t, "t2 to reach its wait", func() bool { _, err := os.Stat(reached); return err == nil })

	if update {
		// While t2 runs, having taken in the folder: no apply of the
		// workspace and no preview, and nothing is written.
		code, b := x.post("/api/v0/workspaces/"+ws+"/apply", map[string]any{"turn": first.Turn})
		if code != http.StatusConflict || !strings.Contains(string(b), "took in your folder") {
			t.Fatalf("apply of t1 while t2 took in the folder: %d %s, want 409", code, b)
		}
		if code, b := x.get("/api/v0/workspaces/" + ws + "/changes?fresh=true"); code != http.StatusConflict {
			t.Fatalf("preview while t2 took in the folder: %d %s, want 409", code, b)
		}
		if read("a.txt") != "0\n" {
			t.Fatalf("a.txt = %q after a refused apply", read("a.txt"))
		}
	} else {
		// Without an update, the apply of t1 runs beside t2, and the
		// person puts a.txt back by hand.
		if got := apply(ws, map[string]any{"turn": first.Turn}); strings.Join(got, ",") != "a.txt" || read("a.txt") != "ours\n" {
			t.Fatalf("apply of t1 wrote %v, a.txt = %q", got, read("a.txt"))
		}
		edit("a.txt", "0\n")
	}
	// The person changes b.txt again after the update took b1 in.
	edit("b.txt", "b2\n")
	os.WriteFile(resume, []byte("go"), 0o600)
	waitFor(t, "t2 ended", func() bool { return x.turnState(later.Turn) == "completed" })

	// One apply of the workspace: t2's own d.txt, and t1's a.txt when it was
	// not applied yet. b.txt keeps the person's b2.
	got := apply(ws, map[string]any{})
	want, wantA := "d.txt", "0\n"
	if update {
		want, wantA = "a.txt,d.txt", "ours\n"
	}
	if strings.Join(got, ",") != want || read("a.txt") != wantA || read("d.txt") != "later\n" || read("b.txt") != "b2\n" {
		t.Fatalf("the apply after t2 wrote %v; a.txt %q, d.txt %q, b.txt %q; want %s, a.txt %q, d.txt, b.txt b2",
			got, read("a.txt"), read("d.txt"), read("b.txt"), want, wantA)
	}
	// Applying again writes nothing.
	code, b = x.post("/api/v0/workspaces/"+ws+"/apply", map[string]any{})
	if code != http.StatusOK || !strings.Contains(string(b), `"already":true`) {
		t.Fatalf("apply again: %d %s, want 200 already", code, b)
	}

	// A later edit of a file already applied stays: the next turn's apply
	// writes only its own file.
	edit("a.txt", "the person's\n")
	code, third := x.startTurnX(map[string]any{"session": second.Session, "agent": "claude", "prompt": "t3"})
	if code/100 != 2 || third.Turn == "" {
		t.Fatalf("POST /api/v0/turns t3: %d %+v", code, third)
	}
	waitFor(t, "t3 ended", func() bool { return x.turnState(third.Turn) == "completed" })
	if got := apply(ws, map[string]any{}); strings.Join(got, ",") != "e.txt" || read("a.txt") != "the person's\n" || read("b.txt") != "b2\n" {
		t.Fatalf("the apply of t3 wrote %v; a.txt %q, b.txt %q", got, read("a.txt"), read("b.txt"))
	}
}
