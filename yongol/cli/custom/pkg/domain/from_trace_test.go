//ff:func feature=gate type=test
//ff:what A failed test and a smell preserve both facts while the failed test controls retries
package domain

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestFromTrace(t *testing.T) {
	row := tangine.EvalResult{Verdict: -1, Trace: []tangine.TraceEntry{
		{Role: "counter", Activated: true, Level: tangine.Review, Evidence: quest.Fact{Rule: "TS-REFL-001"}},
		{Role: "counter", Activated: true, Level: tangine.Fail, Evidence: quest.Fact{Rule: "tests-must-pass"}},
		{Role: "counter", Activated: true, Excluded: true, Level: tangine.Fail, Evidence: quest.Fact{Rule: "branch-coverage-below-100"}},
	}}
	v, err := fromTrace(row)
	if err != nil || v.Outcome != quest.OutFail || v.RootCause != "tests-must-pass" || len(v.Facts) != 2 || !strings.Contains(v.Feedback, "+ TS-REFL-001:") {
		t.Fatalf("%+v, %v", v, err)
	}
	row.Trace = row.Trace[:1]
	if v, err = fromTrace(row); err != nil || v.Outcome != quest.OutReview || v.RootCause != "TS-REFL-001" {
		t.Fatalf("%+v, %v", v, err)
	}
	row.Verdict = 1
	if _, err = fromTrace(row); err == nil {
		t.Fatal("pass despite surviving review counter")
	}
	row.Trace[0].Activated = false
	if v, err = fromTrace(row); err != nil || v.Outcome != quest.OutPass || v.RootCause != "" || len(v.Facts) != 0 {
		t.Fatalf("%+v, %v", v, err)
	}
}
