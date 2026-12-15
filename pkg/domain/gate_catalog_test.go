//ff:func feature=gate type=test
//ff:what Every detector has a matching counter and the same reporting level as the old gate
package domain

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/park-jun-woo/tsma/internal/tsmagate"
)

func TestGateCatalog(t *testing.T) {
	data, err := os.ReadFile("../../yongol/cli/services/quest/Gate.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	rules := tsmagate.New().Rules()
	bindings := regexp.MustCompile(`- .(\w+). uses .domain.\..Violated. with \{id: "([^"]+)"`).FindAllStringSubmatch(doc, -1)
	if len(bindings) != len(rules) {
		t.Fatalf("found %d bindings for %d detectors", len(bindings), len(rules))
	}
	for i, r := range rules {
		name, id := bindings[i][1], bindings[i][2]
		level := strings.ToLower(r.Meta.Level.String())
		if r.Meta.ID != id || !strings.Contains(doc, "`"+name+"` is a counter rule, level "+level+"\n") || !strings.Contains(doc, "don't `valid submission` when `"+name+"`\n") {
			t.Errorf("missing %s counter for %s", level, r.Meta.ID)
		}
	}
}
