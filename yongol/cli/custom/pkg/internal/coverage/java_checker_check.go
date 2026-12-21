//ff:func feature=coverage type=implementation control=sequence
//ff:what Runs the Java build tool with JaCoCo and computes per-function coverage from jacoco.xml
package coverage

import (
	"fmt"

	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/match"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/model"
	"github.com/park-jun-woo/tsma/yongol/cli/custom/pkg/internal/runner"
)

// Check runs the project's tests with JaCoCo (via Maven or Gradle) and maps the
// resulting jacoco.xml onto the given function's line range. It branches on the
// detected build tool and requires a working JDK + build tool + JaCoCo plugin.
// The match is unused: JaCoCo measures the whole test run regardless of the
// matched file (behavior unchanged).
func (c *JavaChecker) Check(projectRoot string, _ match.TestMatch, fn *model.Function) (*Report, error) {
	moduleRoot := runner.NearestModuleRoot(projectRoot, fn.File)
	buildTool := detectJavaBuildTool(moduleRoot)
	if buildTool == "" {
		return nil, fmt.Errorf("no java build tool detected: expected pom.xml (Maven) or build.gradle(.kts) (Gradle) in %s", moduleRoot)
	}

	bin, err := findJavaTool(projectRoot, buildTool)
	if err != nil {
		return nil, err
	}

	args := buildJavaCoverageArgs(buildTool)
	if err := runJavaCoverage(bin, moduleRoot, args); err != nil {
		return nil, fmt.Errorf("java coverage failed: %w", err)
	}

	reportPath := jacocoReportPath(moduleRoot, buildTool)
	cov, err := parseJacoco(reportPath)
	if err != nil {
		return nil, fmt.Errorf("parse jacoco xml: %w", err)
	}

	ranges := collectJavaRanges(fn)

	return buildJavaReport(ranges, cov, projectRoot), nil
}
