//ff:func feature=gate type=test
//ff:what The binding carries test failures through a real judgment, rejecting stale or missing evidence
package domain

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestVerdict(t *testing.T) {
	ctx := toulmin.NewContext()
	ctx.Set("gate", gate.Context{})
	input := toulmin.InSpec{Name: "gate", Path: []string{"gate"}}
	backing := toulmin.Backing{input, toulmin.InSpec{Name: "result", Path: []string{"judgments", "제출 통과"}}, toulmin.OutSpec{Name: "verdict", Path: []string{"verdict"}}}
	graph := toulmin.NewGraph("제출 통과")
	valid := graph.Rule(func(toulmin.Context, toulmin.Backing) (float64, any) { return 1, nil })
	failure := graph.Counter(Violated).With(toulmin.InSpec{Name: "id", Value: "tests-must-pass"}).With(input).Level(toulmin.Fail)
	failure.Attacks(valid)
	if _, _, err := graph.Evaluate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := Verdict(ctx, backing); err == nil {
		t.Fatal("accepted a judgment without evidence")
	}
	if _, _, err := graph.Evaluate(ctx, toulmin.EvalOption{Trace: true}); err != nil {
		t.Fatal(err)
	}
	if err := Verdict(ctx, backing); err != nil {
		t.Fatal(err)
	}
	got, err := toulmin.Arg[quest.Verdict](ctx, toulmin.Backing{toulmin.InSpec{Name: "verdict", Path: []string{"verdict"}}}, "verdict")
	if err != nil || got.Outcome != quest.OutFail || got.RootCause != "tests-must-pass" || len(got.Facts) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
}
