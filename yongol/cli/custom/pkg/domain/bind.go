//ff:func feature=gate type=helper control=sequence
//ff:what Bind the tsma quest definition and generation options to the shared reins workflow
package domain

import (
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Bind(ctx toulmin.Context, b toulmin.Backing) error {
	if err := b.Set(ctx, "def", tsmagate.New()); err != nil {
		return err
	}
	return b.Set(ctx, "opts", tsmagate.LoopOptions())
}
