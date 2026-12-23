//ff:func feature=gate type=test
//ff:what The binding carries test failures through a real judgment, rejecting stale or missing evidence
package domain

import (
	"testing"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/park-jun-woo/tomun/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestVerdict(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("gate", gate.Context{})
	input := tangine.InSpec{Name: "gate", Path: []string{"gate"}}
	backing := tangine.Backing{input, tangine.InSpec{Name: "result", Path: []string{"judgments", "제출 통과"}}, tangine.OutSpec{Name: "verdict", Path: []string{"verdict"}}}
	graph := tangine.NewGraph("제출 통과")
	valid := graph.Rule(func(tangine.Context, tangine.Backing) (float64, any) { return 1, nil })
	failure := graph.Counter(Violated).With(tangine.InSpec{Name: "id", Value: "tests-must-pass"}).With(input).Level(tangine.Fail)
	failure.Attacks(valid)
	if _, _, err := graph.Evaluate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := Verdict(ctx, backing); err == nil {
		t.Fatal("accepted a judgment without evidence")
	}
	if _, _, err := graph.Evaluate(ctx, tangine.EvalOption{Trace: true}); err != nil {
		t.Fatal(err)
	}
	if err := Verdict(ctx, backing); err != nil {
		t.Fatal(err)
	}
	got, err := tangine.Arg[quest.Verdict](ctx, tangine.Backing{tangine.InSpec{Name: "verdict", Path: []string{"verdict"}}}, "verdict")
	if err != nil || got.Outcome != quest.OutFail || got.RootCause != "tests-must-pass" || len(got.Facts) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
}
