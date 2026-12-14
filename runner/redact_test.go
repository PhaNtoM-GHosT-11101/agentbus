package runner

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/staysup/agentbus/queue"
	"github.com/staysup/agentbus/redact"
)

// Codex round 4, #2: what a runner sends control has every credential it
// handled hidden in every string value, whatever its key: a finish's result
// holds a command's output, which is no event field. Made up.
func TestCallHidesKnownInEveryValue(t *testing.T) {
	const key = "FAKErunnerWire0123456789abcdef"
	redact.Known.Remember(key)
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
	}))
	defer srv.Close()
	body := map[string]any{"result": map[string]any{"output": "printed " + key}, "kind": key, "turn": key}
	if _, err := callErr(t.Context(), srv.Client(), srv.URL, "tok", body, nil, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "FAKErunnerWire") || !strings.Contains(got, "printed [hidden]") {
		t.Fatalf("sent %s", got)
	}
}

// A kept finish on disk must hide every credential the runner handled and
// AgentBus's own key shapes (abp_), just as callErr hides what goes over the
// wire: before unkeep deletes the file, or after a stop while control is
// away, nothing in Finishes may hold a plaintext secret.
func TestKeepHidesSecretsOnDisk(t *testing.T) {
	const knownKey = "FAKErunnerKept0123456789abcdef"
	const unseenABP = "abp_0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	redact.Known.Remember(knownKey)
	dir := t.TempDir()
	r := &Runner{cfg: Config{Finishes: dir, Logf: t.Logf}}
	at := &attempt{
		r:       r,
		job:     queue.Job{ID: "job_1", Kind: queue.KindTurn, Turn: "t_1"},
		a:       queue.Attempt{ID: "att_1", Job: "job_1", Number: 1},
		pending: []queue.AttemptEvent{{Seq: 1, Kind: "run.ended", Data: json.RawMessage(`{"note":"` + knownKey + `"}`)}},
	}
	f := queue.Finish{
		Status: queue.Finished,
		Result: json.RawMessage(`{"output":"made: ` + unseenABP + ` and ` + knownKey + `"}`),
	}
	r.keep(at, f)
	raw, err := os.ReadFile(r.keptPath(at.a.ID))
	if err != nil {
		t.Fatalf("read kept finish: %v", err)
	}
	got := string(raw)
	if strings.Contains(got, "FAKErunnerKept") || strings.Contains(got, unseenABP[4:20]) {
		t.Fatalf("kept finish leaked secret on disk: %s", got)
	}
	if !strings.Contains(got, "made: [hidden] and [hidden]") {
		t.Fatalf("kept finish missing redacted output: %s", got)
	}
}
