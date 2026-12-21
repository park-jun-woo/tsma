//ff:func feature=gate type=helper control=iteration dimension=1
//ff:what Preserve surviving evidence in graph order, selecting the first highest-severity root
package domain

import (
	"fmt"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func fromTrace(row toulmin.EvalResult) (quest.Verdict, error) {
	v := quest.Verdict{Outcome: quest.OutPass}
	var failures, reviews []string
	for _, entry := range row.Trace {
		if entry.Role != "counter" || entry.Excluded || !entry.Activated {
			continue
		}
		if err, ok := entry.Evidence.(error); ok {
			return v, err
		}
		fact, ok := entry.Evidence.(quest.Fact)
		if !ok || fact.Rule == "" {
			return v, fmt.Errorf("tsma: missing evidence for %s", entry.Name)
		}
		v.Facts = append(v.Facts, fact)
		switch entry.Level {
		case toulmin.Fail:
			failures = append(failures, fact.Rule)
		case toulmin.Review:
			reviews = append(reviews, fact.Rule)
		default:
			return v, fmt.Errorf("tsma: missing level for %s", fact.Rule)
		}
	}
	ctx := toulmin.NewContext()
	ctx.Set("failures", len(failures))
	decision, _ := tsmagate.CheckingPreferFailure(ctx, nil)
	if decision > 0 {
		v.Outcome = quest.OutFail
		v.RootCause = failures[0]
	} else if len(reviews) > 0 {
		v.Outcome = quest.OutReview
		v.RootCause = reviews[0]
	}
	if (row.Verdict > 0) != (v.Outcome == quest.OutPass) {
		return v, fmt.Errorf("tsma: inconsistent submission judgment")
	}
	if v.Outcome != quest.OutPass {
		v.Feedback = walkthrough(v)
	}
	return v, nil
}
