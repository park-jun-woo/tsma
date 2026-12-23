//ff:func feature=gate type=rule control=iteration dimension=1
//ff:what Run one TSMA detector and carry its factual evidence on the counter
package domain

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Violated(ctx tangine.Context, b tangine.Backing) (float64, any) {
	id, err := tangine.Arg[string](ctx, b, "id")
	if err != nil {
		return 1, err
	}
	g, err := tangine.Arg[gate.Context](ctx, b, "gate")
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
