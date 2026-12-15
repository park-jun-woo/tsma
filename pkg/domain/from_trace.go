//ff:func feature=gate type=helper control=iteration dimension=1
//ff:what Preserve surviving evidence in graph order, selecting the first highest-severity root
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func fromTrace(row toulmin.EvalResult) (quest.Verdict, error) {
	v := quest.Verdict{Outcome: quest.OutPass}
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
			if v.Outcome != quest.OutFail {
				v.Outcome = quest.OutFail
				v.RootCause = fact.Rule
			}
		case toulmin.Review:
			if v.Outcome == quest.OutPass {
				v.Outcome = quest.OutReview
				v.RootCause = fact.Rule
			}
		default:
			return v, fmt.Errorf("tsma: missing level for %s", fact.Rule)
		}
	}
	if (row.Verdict > 0) != (v.Outcome == quest.OutPass) {
		return v, fmt.Errorf("tsma: inconsistent submission judgment")
	}
	if v.Outcome != quest.OutPass {
		v.Feedback = walkthrough(v)
	}
	return v, nil
}
