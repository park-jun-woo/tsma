//ff:func feature=gate type=test
//ff:what Exercise the generated TSMA CLI against a local deterministic model.
package tsmagate

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// Build once per fixture so scan and loop share only persisted session state.
func runTsma(t *testing.T, backend llm.Backend, session, out string, args ...string) (string, error) {
	t.Helper()
	dir := filepath.Dir(session)
	bin := filepath.Join(dir, "tsma")
	if args[0] == "scan" {
		_, src, _, _ := runtime.Caller(0)
		root := filepath.Join(filepath.Dir(src), "../../../../../..")
		artifacts := filepath.Join(dir, "artifacts")
		gen := exec.CommandContext(t.Context(), "yongl", "gen", "yongol", artifacts)
		gen.Dir = root
		if log, err := gen.CombinedOutput(); err != nil {
			t.Fatalf("yongl gen: %v %s", err, log)
		}
		build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/tsma")
		build.Dir = filepath.Join(artifacts, "backend")
		build.Env = append(os.Environ(), "GOWORK=off")
		if log, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build: %v %s", err, log)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 {
			http.Error(w, "unexpected chat request", 400)
			return
		}
		text, err := backend.Complete(req.Messages[0].Content, req.Messages[1].Content)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": text}})
	}))
	defer server.Close()
	if args[0] == "loop" {
		args = append(args, "--model", "ollama:fixture")
	}
	cmd := exec.CommandContext(t.Context(), bin, append(args, "--session", session, "--out", out)...)
	cmd.Env = append(os.Environ(), "REINS_OLLAMA_URL="+server.URL)
	data, err := cmd.CombinedOutput()
	return string(data), err
}

const classifySrc = "package pkg\n\nfunc Classify(n int) string {\n\tif n > 0 {\n\t\treturn \"pos\"\n\t}\n\treturn \"nonpos\"\n}\n"

const classifyFullTest = "package pkg\n\nimport \"testing\"\n\n" +
	"func TestClassify(t *testing.T) {\n" +
	"\tif Classify(1) != \"pos\" {\n\t\tt.Fatal(\"pos\")\n\t}\n" +
	"\tif Classify(-1) != \"nonpos\" {\n\t\tt.Fatal(\"nonpos\")\n\t}\n}\n"

const classifyPartialTest = "package pkg\n\nimport \"testing\"\n\n" +
	"func TestClassify(t *testing.T) {\n" +
	"\tif Classify(1) != \"pos\" {\n\t\tt.Fatal(\"pos\")\n\t}\n}\n"

// classifyModule writes a minimal Go module with one branching function.
func classifyModule(t *testing.T) string {
	return writeGoPkg(t, map[string]string{
		"go.mod":          "module classifymod\n\ngo 1.22\n",
		"pkg/classify.go": classifySrc,
	})
}

// sessionPaths returns separate session/out paths in their own temp dir so they
// never land in the fixture module (keeping scan's indexing input clean).
func sessionPaths(t *testing.T) (string, string) {
	d := t.TempDir()
	return d + "/session.json", d + "/out.jsonl"
}

// Scenario 1: a complete covering test in one shot → PASS locked on first try.
func TestLoop_FullCoverageOneShot(t *testing.T) {
	root := classifyModule(t)
	chdirTo(t, root) // runner/coverage resolve relative test paths against cwd
	session, out := sessionPaths(t)
	calls := 0
	backend := llm.CallFunc(func(system, user string) (string, error) {
		calls++
		return classifyFullTest, nil
	})

	if _, err := runTsma(t, backend, session, out, "scan", root); err != nil {
		t.Fatalf("scan: %v", err)
	}
	got, err := runTsma(t, backend, session, out, "loop")
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if calls != 1 {
		t.Fatalf("backend called %d times, want 1 (one-shot PASS)", calls)
	}
	if !strings.Contains(got, "-> PASS") {
		t.Fatalf("loop output missing PASS:\n%s", got)
	}
}

// Scenario 2: a partial test (one branch) then a full test → FAIL then PASS,
// proving the feedback loop converges (coverage drives the retry).
func TestLoop_PartialThenFullConverges(t *testing.T) {
	root := classifyModule(t)
	chdirTo(t, root)
	session, out := sessionPaths(t)
	calls := 0
	backend := llm.CallFunc(func(system, user string) (string, error) {
		calls++
		if calls == 1 {
			return classifyPartialTest, nil // passes but coverage < 100
		}
		return classifyFullTest, nil // retry covers the missing branch
	})

	if _, err := runTsma(t, backend, session, out, "scan", root); err != nil {
		t.Fatalf("scan: %v", err)
	}
	got, err := runTsma(t, backend, session, out, "loop")
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if calls != 2 {
		t.Fatalf("backend called %d times, want 2 (FAIL then PASS)", calls)
	}
	if !strings.Contains(got, "-> FAIL") || !strings.Contains(got, "-> PASS") {
		t.Fatalf("loop output = %q, want a FAIL then a PASS", got)
	}
}

// Scenario 3: a compile-broken test every attempt → tests-must-pass FAIL each
// try until MaxTries locks the item DONE. The loop terminates (no infinite spin).
func TestLoop_BrokenCompileLocksDoneAtMaxTries(t *testing.T) {
	root := classifyModule(t)
	chdirTo(t, root)
	session, out := sessionPaths(t)
	calls := 0
	backend := llm.CallFunc(func(system, user string) (string, error) {
		calls++
		return "package pkg\n\nthis is not valid go\n", nil
	})

	if _, err := runTsma(t, backend, session, out, "scan", root); err != nil {
		t.Fatalf("scan: %v", err)
	}
	got, err := runTsma(t, backend, session, out, "loop")
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if calls != quest.MaxTries {
		t.Fatalf("backend called %d times, want %d (one per try until DONE)", calls, quest.MaxTries)
	}
	if strings.Contains(got, "-> PASS") {
		t.Fatalf("a broken test must never PASS:\n%s", got)
	}
	if !strings.Contains(got, "state DONE") {
		t.Fatalf("expected the item to lock DONE at MaxTries:\n%s", got)
	}
}

// Scenario 4: --max-items 1 processes exactly one TODO even when more remain.
func TestLoop_MaxItemsCapsWork(t *testing.T) {
	root := writeGoPkg(t, map[string]string{
		"go.mod":       "module capmod\n\ngo 1.22\n",
		"pkg/alpha.go": "package pkg\n\nfunc Alpha() int { return 1 }\n",
		"pkg/beta.go":  "package pkg\n\nfunc Beta() int { return 2 }\n",
	})
	chdirTo(t, root)
	session, out := sessionPaths(t)
	const alphaTest = "package pkg\n\nimport \"testing\"\n\nfunc TestAlpha(t *testing.T) { if Alpha() != 1 { t.Fatal(\"x\") } }\n"
	const betaTest = "package pkg\n\nimport \"testing\"\n\nfunc TestBeta(t *testing.T) { if Beta() != 2 { t.Fatal(\"x\") } }\n"
	calls := 0
	backend := llm.CallFunc(func(system, user string) (string, error) {
		calls++
		if strings.Contains(user, "Alpha") {
			return alphaTest, nil
		}
		return betaTest, nil
	})

	if _, err := runTsma(t, backend, session, out, "scan", root); err != nil {
		t.Fatalf("scan: %v", err)
	}
	got, err := runTsma(t, backend, session, out, "loop", "--max-items", "1")
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if calls != 1 {
		t.Fatalf("backend called %d times, want 1 (--max-items 1)", calls)
	}
	if !strings.Contains(got, "processed 1 item(s)") {
		t.Fatalf("expected 'processed 1 item(s)':\n%s", got)
	}
}

func TestLoop_GenerationOutageLeavesItemPending(t *testing.T) {
	root := classifyModule(t)
	chdirTo(t, root)
	session, out := sessionPaths(t)
	calls := 0
	backend := llm.CallFunc(func(system, user string) (string, error) {
		calls++
		return "", errors.New("offline")
	})
	if _, err := runTsma(t, backend, session, out, "scan", root); err != nil {
		t.Fatal(err)
	}
	log, err := runTsma(t, backend, session, out, "loop")
	if err == nil || calls != 3 || !strings.Contains(log, "operational outage") {
		t.Fatalf("breaker: %d %v %s", calls, err, log)
	}
	s, err := quest.Load(session)
	if err != nil || len(s.Items) != 1 || s.Items[0].Tries != 0 || s.Items[0].State != quest.TODO {
		t.Fatalf("session: %v %+v", err, s)
	}
}
