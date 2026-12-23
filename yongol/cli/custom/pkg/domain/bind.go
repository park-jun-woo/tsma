//ff:func feature=gate type=helper control=sequence
//ff:what Bind the tsma quest definition and generation options to the shared tomun workflow
package domain

import (
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Bind(ctx tangine.Context, b tangine.Backing) error {
	if err := b.Set(ctx, "def", tsmagate.New()); err != nil {
		return err
	}
	return b.Set(ctx, "opts", tsmagate.LoopOptions())
}
