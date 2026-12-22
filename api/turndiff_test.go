package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/staysup/agentbus/event"
	"github.com/staysup/agentbus/ids"
	"github.com/staysup/agentbus/queue"
	"github.com/staysup/agentbus/workspace"
)

// A turn's files say what truncated means once, the same in the diff as in
// turn.changed, and the number they name is the cap the code keeps
// (0.5.1 F1 P3s, evt_899557aacfd814fe).
func TestTurnFilesTruncatedSaysWhy(t *testing.T) {
	t.Parallel()
	doc := func(v any, field string) string {
		f, _ := reflect.TypeOf(v).FieldByName(field)
		return f.Tag.Get("doc")
	}
	diff, changed := doc(TurnChangesPage{}, "Truncated"), doc(event.TurnChanges{}, "Truncated")
	if !strings.Contains(diff, "past "+strconv.Itoa(workspace.MaxChanges)+",") || !strings.Contains(diff, "count misses some too") {
		t.Errorf("TurnChangesPage.truncated: %s", diff)
	}
	if strings.TrimPrefix(diff, "changes") != strings.TrimPrefix(changed, "files") {
		t.Errorf("the changes route and turn.changed differ:\n%s\n%s", diff, changed)
	}
	if c := doc(TurnChangesPage{}, "Count"); c != doc(event.TurnChanges{}, "Count") || strings.HasPrefix(c, "Every") {
		t.Errorf("count: %s", c)
	}
}

// The gateway stores a call's tool.refused before its tool.requested: the
// diff still names the rule on that call, and its command.
func TestTurnDiffKeepsARefusalStoredFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	now := time.Now().UTC()
	for _, ev := range []event.Event{
		{ID: "evt_1", Kind: event.TurnStarted, Time: now, Session: "s1", Turn: "t_1", Text: "push it", Harness: "claude"},
		{ID: "evt_2", Kind: event.ToolRefused, Time: now, Session: "s1", Turn: "t_1", Vendor: "anthropic", ToolID: "toolu_1",
			ToolName: "Bash", ToolInput: json.RawMessage(`{"command":"git push"}`), Rule: "git push"},
		{ID: "evt_3", Kind: event.ToolRequested, Time: now, Session: "s1", Turn: "t_1", Vendor: "anthropic", ToolID: "toolu_1",
			ToolName: "Bash", ToolInput: json.RawMessage(`{"command":"git push"}`)},
	} {
		if _, _, err := e.store.Append(ev); err != nil {
			t.Fatal(err)
		}
	}
	// The diff summarises: one tool call counted, no list embedded.
	resp, body := do(t, e.req(t, "GET", "/api/v0/turns/t_1/diff", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	var d TurnDiff
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatal(err)
	}
	if d.Tools.Count != 1 || d.Files != nil || d.Apply.State != "none" {
		t.Fatalf("diff: %s", body)
	}
	// The tool calls route holds the call, its refusal and its command.
	resp, body = do(t, e.req(t, "GET", "/api/v0/turns/t_1/tools", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tools: %d %s", resp.StatusCode, body)
	}
	var tp TurnToolsPage
	if err := json.Unmarshal([]byte(body), &tp); err != nil {
		t.Fatal(err)
	}
	if tp.Count != 1 || len(tp.Calls) != 1 || tp.Calls[0].RefusedRule != "git push" ||
		len(tp.Calls[0].Commands) != 1 || tp.Calls[0].Commands[0] != "git push" || tp.NextBefore != nil {
		t.Fatalf("tools: %s", body)
	}
}

// A call recorded before #94 holds cost_usd 0 beside cost_complete false. The
// calls list reads it unknown, as the turn's own sum does, while a complete $0
// and an incomplete lower bound keep their number.
func TestTurnCallsOldUnknownCostReadsAbsent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	now := time.Now().UTC()
	zero, part, yes, no := 0.0, 0.25, true, false
	evs := []event.Event{{ID: "evt_0", Kind: event.TurnStarted, Time: now, Session: "s1", Turn: "t_1", Text: "go", Harness: "claude"}}
	for i, c := range []struct {
		usd      *float64
		complete *bool
	}{{&zero, &no}, {&zero, &yes}, {&part, &no}, {&zero, nil}} {
		x := "x-" + strconv.Itoa(i)
		evs = append(evs,
			event.Event{ID: "evt_q" + x, Kind: event.ModelRequested, Time: now, Session: "s1", Turn: "t_1", Exchange: x, Model: "m"},
			event.Event{ID: "evt_r" + x, Kind: event.ModelResponded, Time: now, Session: "s1", Turn: "t_1", Exchange: x, Status: 200,
				CostUSD: c.usd, CostComplete: c.complete})
	}
	for _, ev := range evs {
		if _, _, err := e.store.Append(ev); err != nil {
			t.Fatal(err)
		}
	}
	resp, body := do(t, e.req(t, "GET", "/api/v0/turns/t_1/calls", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	var p TurnCallsPage
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Calls) != 4 {
		t.Fatalf("calls: %s", body)
	}
	show := func(f *float64) string {
		if f == nil {
			return "absent"
		}
		return strconv.FormatFloat(*f, 'f', -1, 64)
	}
	for i, want := range []string{"absent", "0", "0.25", "absent"} {
		if got := show(p.Calls[i].CostUSD); got != want {
			t.Errorf("call %d: cost_usd %s, want %s", i, got, want)
		}
	}
}

// Null cost_usd means nothing has a known cost above $0, not that no call has
// one: an incomplete sum of calls that each cost $0 is null too (#94 review).
func TestCostNullDocSaysAboveZero(t *testing.T) {
	t.Parallel()
	f, _ := reflect.TypeOf(CallsSummary{}).FieldByName("CostUSD")
	if d := f.Tag.Get("doc"); !strings.Contains(d, "known cost above $0") || strings.Contains(d, "none of its calls") {
		t.Errorf("CallsSummary.cost_usd: %s", d)
	}
	f, _ = reflect.TypeOf(ModelCall{}).FieldByName("CostUSD")
	if d := f.Tag.Get("doc"); !strings.Contains(d, "Absent when it is unknown") {
		t.Errorf("ModelCall.cost_usd: %s", d)
	}
}

// The diff summary says a turn was discarded exactly when GET
// /api/v0/turns/{id} does (#424): for the turn a discard dropped, for a turn of
// the same workspace it did not drop, and for a turn of another workspace that
// has the dropped turn's id, which the discard must not mark.
func TestTurnDiffSaysDiscardedAsTheTurnDoes(t *testing.T) {
	e := newEnv(t)
	now := time.Now().UTC()
	for _, ev := range []event.Event{
		{ID: "evt_1", Kind: event.TurnStarted, Time: now, Session: "s1", Workspace: "ws1", Turn: "t_a", Text: "one", Harness: "claude"},
		{ID: "evt_2", Kind: event.TurnStarted, Time: now.Add(time.Second), Session: "s1", Workspace: "ws1", Turn: "t_b", Text: "two", Harness: "claude"},
		{ID: "evt_3", Kind: event.TurnStarted, Time: now.Add(2 * time.Second), Session: "s2", Workspace: "ws2", Turn: "t_b", Text: "three", Harness: "claude"},
		{ID: "evt_4", Kind: event.WorkspaceDiscarded, Time: now.Add(3 * time.Second), Session: "s1", Workspace: "ws1",
			Discarded: &event.Discarded{ResetTo: "base", DroppedTurns: []string{"t_b"}}},
	} {
		if _, _, err := e.store.Append(ev); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		turn, session string
		want          bool
	}{
		{"t_b", "s1", true},  // the turn the discard dropped
		{"t_a", "s1", false}, // the same workspace, not dropped
		{"t_b", "s2", false}, // the same id in another workspace
	} {
		resp, body := do(t, e.req(t, "GET", "/api/v0/turns/"+c.turn+"?session="+c.session, nil))
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("turn %s in %s: %d %s", c.turn, c.session, resp.StatusCode, body)
		}
		var one OneTurn
		if err := json.Unmarshal([]byte(body), &one); err != nil {
			t.Fatal(err)
		}
		resp, body = do(t, e.req(t, "GET", "/api/v0/turns/"+c.turn+"/diff?session="+c.session, nil))
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("diff of %s in %s: %d %s", c.turn, c.session, resp.StatusCode, body)
		}
		var diff map[string]any
		if err := json.Unmarshal([]byte(body), &diff); err != nil {
			t.Fatal(err)
		}
		got, _ := diff["discarded"].(bool)
		if one.Turn.Discarded != c.want || got != c.want {
			t.Errorf("turn %s in %s: GET /turns says discarded %v, its diff %v; want %v on both",
				c.turn, c.session, one.Turn.Discarded, got, c.want)
		}
	}
}

func TestWhyNotApplicableDiscarded(t *testing.T) {
	t.Parallel()
	e, q := onEnv(t)
	now := time.Now().UTC()
	ws := ids.WorkspaceID("ws_disc")
	s := ids.SessionID("s_disc")
	r, err := q.RegisterRunner(queue.DefaultTeam, "r", nil, queue.HashToken(queue.NewID("tok_")), nil)
	if err != nil {
		t.Fatal(err)
	}

	mkEndedTurn := func() queue.Job {
		j, _, err := q.Create(queue.DefaultTeam, queue.KindTurn, "", queue.Spec{
			Harness: "claude", Session: s, Workspace: ws, Prompt: "edit",
		}, queue.Links{})
		if err != nil {
			t.Fatal(err)
		}
		taken, at, ok, _, err := q.Take(r.ID, 30*time.Second, queue.LaneInteractive)
		if err != nil || !ok || taken.ID != j.ID {
			t.Fatalf("take %s: ok=%v err=%v", j.ID, ok, err)
		}
		if _, _, err := q.Start(r.ID, at.ID, at.Number, 30*time.Second); err != nil {
			t.Fatal(err)
		}
		if _, _, err := q.AddEvents(r.ID, at.ID, at.Number, 1, []queue.AttemptEvent{{
			Seq: 1, Time: now, Kind: "turn.created",
			Data: json.RawMessage(`{"session":"` + j.Session + `","turn":"` + j.Turn + `"}`),
		}}); err != nil {
			t.Fatal(err)
		}
		ended, err := q.End(r.ID, at.ID, at.Number, queue.Finish{
			Status: queue.Finished, Session: j.Session,
		})
		if err != nil {
			t.Fatal(err)
		}
		return ended
	}
	discJob := mkEndedTurn()
	directJob := mkEndedTurn()
	q.ReadAppliedWith(e.store.Applied)
	sb := true

	for _, ev := range []event.Event{
		{ID: "evt_ws_created", Kind: event.WorkspaceCreated, Time: now, Workspace: string(ws), FolderRef: "fld_0123456789abcdef", Machine: "con_aaaaaaaaaaaaaaaa", Sandbox: &sb},
		{ID: "evt_ts_disc", Kind: event.TurnStarted, Time: now, Session: discJob.Session, Workspace: string(ws), Turn: discJob.Turn, Text: "edit"},
		{ID: "evt_ts_direct", Kind: event.TurnStarted, Time: now, Session: directJob.Session, Workspace: string(ws), Turn: directJob.Turn, Text: "edit"},
		{ID: "evt_ws_disc", Kind: event.WorkspaceDiscarded, Time: now, Workspace: string(ws), Discarded: &event.Discarded{DroppedTurns: []string{discJob.Turn}}},
	} {
		if _, _, err := e.store.Append(ev); err != nil {
			t.Fatal(err)
		}
	}

	if code, out := callAs(t, e, token, "POST", "/api/v0/workspaces/"+string(ws)+"/apply", `{"turn":"`+discJob.Turn+`"}`); code != http.StatusBadRequest || !strings.Contains(out, applyDiscarded) {
		t.Errorf("POST apply discarded turn: %d %s, want 400 containing %q", code, out, applyDiscarded)
	}
	if code, out := callAs(t, e, token, "POST", "/api/v0/workspaces/"+string(ws)+"/apply", `{"turn":"`+directJob.Turn+`"}`); code != http.StatusBadRequest || !strings.Contains(out, applyNotApplicable) {
		t.Errorf("POST apply non-discarded turn: %d %s, want 400 containing %q", code, out, applyNotApplicable)
	}
}
