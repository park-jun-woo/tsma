package coverage

import (
	"testing"

	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/testpath"
)

func TestBuildJavaReportFullyCovered(t *testing.T) {
	cov, err := parseJacoco(testpath.Fixture(t, "java/coverage/jacoco.xml"))
	if err != nil {
		t.Fatal(err)
	}
	ranges := []javaFuncRange{{file: "src/main/java/com/example/Calculator.java", startLine: 5, endLine: 5, funcName: "add"}}
	report := buildJavaReport(ranges, cov, "/proj")

	if !report.AllCovered {
		t.Error("expected AllCovered true for fully covered function")
	}
	if report.TotalPct != 100 {
		t.Errorf("TotalPct = %v, want 100", report.TotalPct)
	}
	if len(report.Uncovered) != 0 {
		t.Errorf("Uncovered = %v, want none", report.Uncovered)
	}
}

func TestBuildJavaReportPartial(t *testing.T) {
	cov, err := parseJacoco(testpath.Fixture(t, "java/coverage/jacoco.xml"))
	if err != nil {
		t.Fatal(err)
	}
	ranges := []javaFuncRange{{file: "src/main/java/com/example/Calculator.java", startLine: 9, endLine: 12, funcName: "classify"}}
	report := buildJavaReport(ranges, cov, "/proj")

	if report.AllCovered {
		t.Error("expected AllCovered false for partially covered function")
	}
	if report.TotalPct <= 0 || report.TotalPct >= 100 {
		t.Errorf("TotalPct = %v, want strictly between 0 and 100", report.TotalPct)
	}
	if len(report.Uncovered) == 0 {
		t.Error("expected uncovered branches/lines to be recorded")
	}
}

func TestBuildJavaReportEmpty(t *testing.T) {
	report := buildJavaReport(nil, nil, "/proj")
	if !report.AllCovered {
		t.Error("AllCovered should be true for empty ranges")
	}
	if report.TotalPct != 0 {
		t.Errorf("TotalPct = %v, want 0", report.TotalPct)
	}
}
