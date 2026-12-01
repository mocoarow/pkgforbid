package pkgforbid_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mocoarow/pkgforbid"
)

const (
	requiredConfig     = "testdata/config/required.yaml"
	requiredMainConfig = "testdata/config/required_main.yaml"
	defaultConfig      = "testdata/config/default.yaml"
)

// Expected diagnostics are written as "// want" comments in testdata.
func runAnalyzer(t *testing.T, configFile, pkg string) {
	t.Helper()
	setConfigFile(t, configFile)
	analysistest.Run(t, analysistest.TestData(), pkgforbid.Analyzer, pkg)
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenPackageMatchesRequiredPattern(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/unregistered")
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenPackageIsUnderRequiredPattern(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/unregistered/sub")
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenPatternHasWildcard(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/wild/domain")
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenDirNameEndsWithTest(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/e2e_test")
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenPackageHasInternalTest(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/unregint")
}

func Test_Analyzer_shouldReportUnregisteredPackage_whenMainPackageIsNotRegistered(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/cmdunreg")
}

func Test_Analyzer_shouldNotReport_whenPackageIsRegistered(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/registered")
}

func Test_Analyzer_shouldNotReport_whenPackageIsOutsideRequiredPatterns(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layerx")
}

func Test_Analyzer_shouldNotReport_whenPatternHasMoreSegmentsThanPackage(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/deep")
}

func Test_Analyzer_shouldNotReport_whenPackageIsExternalTest(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/exttest")
}

func Test_Analyzer_shouldNotReport_whenPackageIsTestMain(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredConfig, "c/layer/inttest")
}

func Test_Analyzer_shouldNotReport_whenMainPackageIsRegisteredAsMain(t *testing.T) {
	// given, when, then
	runAnalyzer(t, requiredMainConfig, "c/layer/cmd")
}

func Test_Analyzer_shouldNotReport_whenRequiredPackagesIsEmpty(t *testing.T) {
	// given, when, then
	runAnalyzer(t, defaultConfig, "c/layer/plain")
}
