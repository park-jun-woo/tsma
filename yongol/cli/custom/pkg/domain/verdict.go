//ff:func feature=gate type=helper control=sequence
//ff:what Convert the already evaluated submission case to a tomun verdict
package domain

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Verdict(ctx tangine.Context, b tangine.Backing) error {
	if _, err := tangine.Arg[gate.Context](ctx, b, "gate"); err != nil {
		return err
	}
	result, err := tangine.Arg[map[string]any](ctx, b, "result")
	if err != nil {
		return err
	}
	rows, ok := result["results"].([]tangine.EvalResult)
	if !ok || len(rows) != 1 || len(rows[0].Trace) == 0 {
		return fmt.Errorf("tsma: expected one traced submission warrant")
	}
	v, err := fromTrace(rows[0])
	if err != nil {
		return err
	}
	return b.Set(ctx, "verdict", v)
}
