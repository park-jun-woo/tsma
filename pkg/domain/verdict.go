//ff:func feature=gate type=helper control=sequence
//ff:what Convert the already evaluated submission case to a reins verdict
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Verdict(ctx toulmin.Context, b toulmin.Backing) error {
	if _, err := toulmin.Arg[gate.Context](ctx, b, "gate"); err != nil {
		return err
	}
	result, err := toulmin.Arg[map[string]any](ctx, b, "result")
	if err != nil {
		return err
	}
	rows, ok := result["results"].([]toulmin.EvalResult)
	if !ok || len(rows) != 1 || len(rows[0].Trace) == 0 {
		return fmt.Errorf("tsma: expected one traced submission warrant")
	}
	v, err := fromTrace(rows[0])
	if err != nil {
		return err
	}
	return b.Set(ctx, "verdict", v)
}
