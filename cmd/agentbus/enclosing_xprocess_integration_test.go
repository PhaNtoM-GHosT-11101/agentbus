//go:build integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #428, across processes: control, and a runner of its own holding a folder
// inside a git repo (mono/services/api). The turn edits a tracked
// build/docker/Dockerfile, adds entry.sh beside it, and writes a .pyc the
// repo ignores. The turn's changes and the apply hold the Dockerfile and
// entry.sh, never the .pyc. Before, the changes held main.py and the .pyc,
// and the apply left the Dockerfile as it was and wrote the .pyc.
func TestXProcFolderInsideRepoApplies(t *testing.T) {
	t.Parallel()
	useFullCopy(t)
	mono := t.TempDir()
	gitRun(t, mono, "init", "-q")
	for p, c := range map[string]string{
		".gitignore":                                        "__pycache__/\n*.pyc\n",
		"services/api/app/main.py":                          "x=1\n",
		"services/api/build/docker/Dockerfile":              "FROM python:3.12\n",
		"services/api/app/__pycache__/main.cpython-312.pyc": "v1",
	} {
		full := filepath.Join(mono, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitRun(t, mono, "add", "-A")
	gitRun(t, mono, "-c", "commit.gpgSign=false", "commit", "-q", "-m", "init")
	folder := filepath.Join(mono, "services", "api")

	steps := map[string]any{"edit": []map[string]any{{"write": "app/main.py=x=2\n;" +
		"app/__pycache__/main.cpython-312.pyc=agent;" +
		"build/docker/Dockerfile=FROM python:3.13\n;" +
		"build/docker/entry.sh=exec uvicorn\n"}}}
	raw, _ := json.Marshal(steps)
	x := startServerEnv(t, nil, "claude")
	x.setAgentEnv("ABTEST_FAKE_STEPS="+string(raw),
		`ABTEST_FAKE_STDOUT={"type":"result","session_id":"inside-repo","result":"done"}`)
	x.startCopyRunner(t, "far", folder)
	f := x.folders()[0]
	code, turn := x.startTurnX(map[string]any{"agent": "claude", "folder_ref": f.Ref, "machine": f.Machine,
		"prompt": "edit", "isolate": true})
	if code/100 != 2 || turn.Turn == "" {
		t.Fatalf("turn: %d %+v", code, turn)
	}
	waitFor(t, "the turn to end", func() bool {
		s := x.turnState(turn.Turn)
		return s == "completed" || s == "failed"
	})
	if s := x.turnState(turn.Turn); s != "completed" {
		_, raw := x.get("/api/v0/turns/" + turn.Turn)
		t.Fatalf("the turn ended %s: %s", s, raw)
	}
	code, craw := x.get("/api/v0/turns/" + turn.Turn + "/changes")
	var ch struct {
		Changes []struct {
			Path string `json:"path"`
		} `json:"changes"`
	}
	if code != 200 || json.Unmarshal(craw, &ch) != nil {
		t.Fatalf("changes: %d %s", code, craw)
	}
	var paths []string
	for _, c := range ch.Changes {
		paths = append(paths, c.Path)
	}
	if got, want := strings.Join(paths, ","), "app/main.py,build/docker/Dockerfile,build/docker/entry.sh"; !sameSet(got, want) {
		t.Fatalf("the turn's changes: %s, want %s (%s)", got, want, craw)
	}

	_, sraw := x.get("/api/v0/sessions/" + turn.Session)
	var s struct {
		Session struct {
			Workspace string `json:"workspace"`
		} `json:"session"`
		Workspace string `json:"workspace"`
	}
	json.Unmarshal(sraw, &s)
	ws := s.Workspace
	if ws == "" {
		ws = s.Session.Workspace
	}
	if ws == "" {
		t.Fatalf("session %s names no workspace: %s", turn.Session, sraw)
	}
	e := x.act(ws, "apply", map[string]any{"turn": turn.Turn})
	if e.Applied == nil || e.Applied.Result != "applied" {
		t.Fatalf("apply: %+v", e)
	}
	if got, want := strings.Join(e.Applied.Files, ","), "app/main.py,build/docker/Dockerfile,build/docker/entry.sh"; !sameSet(got, want) {
		t.Fatalf("applied %s, want %s", got, want)
	}
	for p, c := range map[string]string{
		"app/main.py":                          "x=2\n",
		"build/docker/Dockerfile":              "FROM python:3.13\n",
		"build/docker/entry.sh":                "exec uvicorn\n",
		"app/__pycache__/main.cpython-312.pyc": "v1",
	} {
		b, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(p)))
		if err != nil || string(b) != c {
			t.Errorf("folder %s: %q (%v), want %q", p, b, err, c)
		}
	}
}

// sameSet says whether two comma lists hold the same items.
func sameSet(a, b string) bool {
	m := map[string]int{}
	for _, s := range strings.Split(a, ",") {
		m[s]++
	}
	for _, s := range strings.Split(b, ",") {
		m[s]--
	}
	for _, n := range m {
		if n != 0 {
			return false
		}
	}
	return true
}
