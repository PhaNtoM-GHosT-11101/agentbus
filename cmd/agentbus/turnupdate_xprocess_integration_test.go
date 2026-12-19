//go:build integration

package main

// A running turn's own update across real processes (queue/turnupdate.go,
// runner/turnupdate.go): control, and a runner of its own holding the
// person's folder. Another workspace applies a change into the folder while
// a turn runs in its own copy of it; the running turn gets a note at its
// next model call, calls update_files, gets the folder's file at its next
// call with a note naming it, and its own diff holds only its own edits.
// An Apply of the turn then writes only those into the folder.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/staysup/agentbus/event"

	"github.com/staysup/agentbus/isolation"
)

func claudeMain(prompt string, steps ...string) string {
	b := `{"model":"claude-x","messages":[{"role":"user","content":[{"type":"text","text":"<system-reminder>r</system-reminder>"},{"type":"text","text":"` + prompt + `"}]},` +
		`{"role":"system","content":[{"type":"text","text":"# Environment\nenv\n\nToday's date is d.","cache_control":{"type":"ephemeral"}}]}`
	for _, id := range steps {
		b += `,{"role":"assistant","content":[{"type":"tool_use","id":"` + id + `","name":"Bash","input":{"command":"ls"}}]}` +
			`,{"role":"user","content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"ok"}]}`
	}
	return b + `],"tools":[{"name":"Bash","input_schema":{}}],"stream":true}`
}

func TestXProcUpdateDuringATurn(t *testing.T) {
	t.Parallel()
	useFullCopy(t)
	dir := t.TempDir()
	moved, askOut, seenOut := filepath.Join(dir, "moved"), filepath.Join(dir, "ask"), filepath.Join(dir, "seen")
	// told and taken: the vendor saw the note, and the update's answer.
	told, taken := filepath.Join(dir, "told"), filepath.Join(dir, "taken")
	var mu sync.Mutex
	var bodies []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method == http.MethodPost && len(b) > 0 {
			mu.Lock()
			bodies = append(bodies, string(b))
			mu.Unlock()
			if strings.Contains(string(b), "Your folder changed") {
				os.WriteFile(told, []byte("seen"), 0o600)
			}
			if strings.Contains(string(b), "AgentBus took your folder's changes") {
				os.WriteFile(taken, []byte("seen"), 0o600)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, streamedReply)
	}))
	t.Cleanup(upstream.Close)
	seen := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string{}, bodies...)
	}

	steps := map[string]any{
		// The running turn: an edit, a wait while the folder moves, a call
		// (the note comes), update_files, a call (the merge and its answer),
		// a look at its files, a second edit, a last call.
		"one": []map[string]any{
			{"call": json.RawMessage(claudeMain("@PROMPT@"))},
			{"write": "mine.txt=mine\n"},
			{"wait": moved},
			{"call": json.RawMessage(claudeMain("one", "t1")), "until": told},
			{"post": "/api/v0/updates {}", "out": askOut},
			{"call": json.RawMessage(claudeMain("one", "t1", "t2")), "until": taken},
			{"files": seenOut},
			{"write": "mine2.txt=after the update\n"},
			{"call": json.RawMessage(claudeMain("one", "t1", "t2", "t3"))},
		},
		// The other workspace's turn: the change that moves the folder.
		"two": []map[string]any{{"write": "theirs.txt=from the other workspace\n"}},
	}
	raw, _ := json.Marshal(steps)
	x := startServerEnv(t, []string{"AGENTBUS_TEST_UPSTREAM=" + upstream.URL}, "claude")
	x.setAgentEnv("ABTEST_FAKE_STEPS=" + string(raw))
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.txt"), []byte("line1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.addRunner("far", folder)
	fs := x.folders()
	needsCopy(t, fs[0], "Update", func(o isolation.Offered) bool { return o.Update })
	start := func(prompt string) turnStart {
		code, st := x.startTurnX(map[string]any{"agent": "claude", "folder_ref": fs[0].Ref,
			"machine": fs[0].Machine, "prompt": prompt, "isolate": true})
		if code/100 != 2 || st.Turn == "" {
			t.Fatalf("POST /api/v0/turns %q: %d %+v", prompt, code, st)
		}
		return st
	}
	workspaceOf := func(session string) string {
		_, b := x.get("/api/v0/sessions/" + session)
		var s struct {
			Session struct {
				Workspace string `json:"workspace"`
			} `json:"session"`
			Workspace string `json:"workspace"`
		}
		json.Unmarshal(b, &s)
		if s.Workspace == "" {
			s.Workspace = s.Session.Workspace
		}
		if s.Workspace == "" {
			t.Fatalf("session %s names no workspace: %s", session, b)
		}
		return s.Workspace
	}
	apply := func(ws, turn string) *event.Applied {
		code, b := x.post("/api/v0/workspaces/"+ws+"/apply", map[string]any{"turn": turn})
		e := awaitAction(t, x.get, ws, code, b)
		if e.Applied == nil || e.Applied.Result != "applied" {
			t.Fatalf("apply of %s: %+v", turn, e.Applied)
		}
		return e.Applied
	}

	one := start("one")
	waitFor(t, "the running turn's first call", func() bool { return len(seen()) >= 1 })
	two := start("two")
	waitFor(t, "the other turn ended", func() bool { return x.turnState(two.Turn) == "completed" })
	apply(workspaceOf(two.Session), two.Turn)
	if b, err := os.ReadFile(filepath.Join(folder, "theirs.txt")); err != nil || string(b) != "from the other workspace\n" {
		t.Fatalf("the folder did not move: %q, %v", b, err)
	}
	if err := os.WriteFile(moved, []byte("go"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the running turn ended", func() bool { return x.turnState(one.Turn) == "completed" })

	// The calls after the folder moved: the note that it changed, then the
	// update's answer naming the file it took in.
	all := seen()
	var toldAt, answered int = -1, -1
	for i, b := range all {
		if toldAt < 0 && strings.Contains(b, "Your folder changed: 1 file (theirs.txt)") && strings.Contains(b, "update_files") {
			toldAt = i
		}
		if answered < 0 && strings.Contains(b, "AgentBus took your folder's changes into your files: 1 file (theirs.txt).") {
			answered = i
		}
	}
	if toldAt < 0 || answered <= toldAt {
		t.Fatalf("calls: told at %d, answered at %d, of %d; want the note, then the answer", toldAt, answered, len(all))
	}
	if b, _ := os.ReadFile(askOut); !strings.HasPrefix(string(b), "202 ") {
		t.Fatalf("update_files answered %q", b)
	}

	// The agent saw the folder's file beside its own.
	var files map[string]string
	if b, err := os.ReadFile(seenOut); err != nil || json.Unmarshal(b, &files) != nil {
		t.Fatalf("the files the agent saw: %v", err)
	}
	if files["theirs.txt"] != "from the other workspace\n" || files["mine.txt"] != "mine\n" || files["a.txt"] != "line1\n" {
		t.Fatalf("the agent saw %v, want the folder's theirs.txt beside its own mine.txt", files)
	}

	// The turn's diff holds only its own edits, before and after the merge.
	code, b := x.get("/api/v0/turns/" + one.Turn + "/changes")
	var diff struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"changes"`
	}
	if code != 200 || json.Unmarshal(b, &diff) != nil {
		t.Fatalf("GET the turn's diff: %d %s", code, b)
	}
	var paths []string
	for _, f := range diff.Files {
		paths = append(paths, f.Path)
	}
	sort.Strings(paths)
	if strings.Join(paths, ",") != "mine.txt,mine2.txt" {
		t.Fatalf("the turn's diff holds %v, want only its own mine.txt and mine2.txt", paths)
	}

	// The merge is on the record, so the folder's baseline moved with it:
	// the person edits theirs.txt after the merge, and an Apply of the turn
	// writes only the turn's own work, keeping the person's edit. Against
	// the old baseline it would see theirs.txt as the turn's, and refuse.
	if err := os.WriteFile(filepath.Join(folder, "theirs.txt"), []byte("the person's own edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := apply(workspaceOf(one.Session), one.Turn)
	sort.Strings(got.Files)
	if strings.Join(got.Files, ",") != "mine.txt,mine2.txt" {
		t.Fatalf("the apply wrote %v, want only the turn's own files", got.Files)
	}
	for p, want := range map[string]string{"mine.txt": "mine\n", "mine2.txt": "after the update\n", "theirs.txt": "the person's own edit\n", "a.txt": "line1\n"} {
		if b, err := os.ReadFile(filepath.Join(folder, p)); err != nil || string(b) != want {
			t.Errorf("the folder's %s = %q, %v; want %q", p, b, err, want)
		}
	}
}
