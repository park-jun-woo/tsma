//ff:func feature=gate type=rule control=iteration dimension=1
//ff:what Run one TSMA detector and carry its factual evidence on the counter
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Violated(ctx toulmin.Context, b toulmin.Backing) (float64, any) {
	id, err := toulmin.Arg[string](ctx, b, "id")
	if err != nil {
		return 1, err
	}
	g, err := toulmin.Arg[gate.Context](ctx, b, "gate")
	if err != nil {
		return 1, err
	}
	for _, r := range tsmagate.New().Rules() {
		if r.Meta.ID != id {
			continue
		}
		fired, fact := r.Check(g)
		if !fired {
			return -1, nil
		}
		fact.Rule = id
		return 1, fact
	}
	return 1, fmt.Errorf("tsma: unknown detector %q", id)
}
