//ff:func feature=gate type=helper control=iteration dimension=1
//ff:what Keep the existing submission feedback and retry instructions for agents
package domain

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func walkthrough(v quest.Verdict) string {
	level := "Fail"
	if v.Outcome == quest.OutReview {
		level = "Review"
	}
	var root quest.Fact
	var siblings strings.Builder
	for _, fact := range v.Facts {
		if fact.Rule == v.RootCause {
			root = fact
			continue
		}
		fmt.Fprintf(&siblings, "  + %s: remaining side-branch (where=%s expected=%q actual=%q).\n", fact.Rule, fact.Where, fact.Expected, fact.Actual)
	}
	return fmt.Sprintf("%s. root cause = %s (remaining active %s, upstream).\n  Fact: where=%s expected=%q actual=%q\n%s  → to flip the verdict, clear %s.\n", v.Outcome, v.RootCause, level, root.Where, root.Expected, root.Actual, siblings.String(), v.RootCause)
}
