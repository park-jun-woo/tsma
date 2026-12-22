//ff:func feature=gate type=test
//ff:what Every detector has a matching counter and the same reporting level as the old gate
package domain

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/testpath"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/tsmagate"
)

func TestGateCatalog(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(testpath.Root(t), "yongol/cli/services/quest/Gate.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	rules := tsmagate.New().Rules()
	bindings := regexp.MustCompile(`- .(\w+). [은는] \{id: "([^"]+)".*\.\x60Violated\x60 쓰는 규칙이다`).FindAllStringSubmatch(doc, -1)
	if len(bindings) != len(rules) {
		t.Fatalf("found %d bindings for %d detectors", len(bindings), len(rules))
	}
	for i, r := range rules {
		name, id := bindings[i][1], bindings[i][2]
		level := map[string]string{"fail": "실패", "review": "검토"}[strings.ToLower(r.Meta.Level.String())]
		if level == "" || r.Meta.ID != id || !regexp.MustCompile("`"+name+"` [은는] "+level+"를 보고하는 반박 규칙이다").MatchString(doc) || !regexp.MustCompile("`"+name+"` (이)?면 `valid submission` 무효다").MatchString(doc) {
			t.Errorf("missing %s counter for %s", level, r.Meta.ID)
		}
	}
}
