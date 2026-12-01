package pkgforbid_test

import (
	"io/fs"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"

	"github.com/mocoarow/pkgforbid"
)

const (
	missingConfig          = "testdata/config/missing.yaml"
	duplicateKeyConfig     = "testdata/config/duplicate_key.yaml"
	noPackageConfigsConfig = "testdata/config/no_package_configs.yaml"
	invalidPatternConfig   = "testdata/config/invalid_pattern.yaml"
)

// ConfigFile is a package-level variable, so tests calling this must not run in parallel.
func setConfigFile(t *testing.T, path string) {
	t.Helper()
	old := pkgforbid.ConfigFile
	t.Cleanup(func() { pkgforbid.ConfigFile = old })
	pkgforbid.ConfigFile = &path
}

func Test_validatePattern_shouldReturnErrInvalidRequiredPattern_whenPatternIsInvalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		pattern string
	}{
		{name: "empty", pattern: ""},
		{name: "leading slash", pattern: "/a"},
		{name: "trailing slash", pattern: "a/"},
		{name: "empty segment", pattern: "a//b"},
		{name: "double star segment", pattern: "a/**/b"},
		{name: "double star in segment", pattern: "a/foo**"},
		{name: "go-style ellipsis", pattern: "a/..."},
		{name: "bad syntax", pattern: "a/["},
		{name: "slash in class", pattern: "a/[/]"},
		{name: "escaped slash", pattern: `a\/b`},
		{name: "dot segment", pattern: "a/./b"},
		{name: "dot-dot segment", pattern: "a/../b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given, when
			err := pkgforbid.ValidatePattern(tt.pattern)

			// then
			require.ErrorIs(t, err, pkgforbid.ErrInvalidRequiredPattern)
		})
	}
}

func Test_validatePattern_shouldReturnNil_whenPatternIsValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		pattern string
	}{
		{name: "single segment", pattern: "a"},
		{name: "multiple segments", pattern: "a/b"},
		{name: "wildcard segment", pattern: "a/*/b"},
		{name: "char class segment", pattern: "a/b[0-9]"},
		{name: "escaped char segment", pattern: `a/b\*`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given, when
			err := pkgforbid.ValidatePattern(tt.pattern)

			// then
			require.NoError(t, err)
		})
	}
}

func Test_loadConfig_shouldReturnRequiredPackages_whenPatternsAreValid(t *testing.T) {
	// given
	setConfigFile(t, "testdata/config/valid_pattern.yaml")

	// when
	cfg, err := pkgforbid.LoadConfig()

	// then
	require.NoError(t, err)
	require.Equal(t, []string{"c/layer", "c/*/domain"}, pkgforbid.RequiredPackages(cfg))
}

func Test_loadConfig_shouldReturnErrInvalidRequiredPattern_whenPatternIsInvalid(t *testing.T) {
	tests := []struct {
		name       string
		configFile string
	}{
		{name: "empty segment", configFile: invalidPatternConfig},
		{name: "empty pattern", configFile: "testdata/config/empty_pattern.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			setConfigFile(t, tt.configFile)

			// when
			_, err := pkgforbid.LoadConfig()

			// then
			require.ErrorIs(t, err, pkgforbid.ErrInvalidRequiredPattern)
		})
	}
}

func Test_loadConfig_shouldIncludeConfigPath_whenLoadFails(t *testing.T) {
	tests := []struct {
		name       string
		configFile string
	}{
		{name: "missing file", configFile: missingConfig},
		{name: "duplicate key", configFile: duplicateKeyConfig},
		{name: "missing packageConfigs", configFile: noPackageConfigsConfig},
		{name: "invalid required pattern", configFile: invalidPatternConfig},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			setConfigFile(t, tt.configFile)

			// when
			_, err := pkgforbid.LoadConfig()

			// then
			require.ErrorContains(t, err, tt.configFile)
		})
	}
}

func Test_loadConfig_shouldReturnErrNotExist_whenConfigFileIsMissing(t *testing.T) {
	// given
	setConfigFile(t, missingConfig)

	// when
	_, err := pkgforbid.LoadConfig()

	// then
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func Test_loadConfig_shouldReturnLoadErrors_whenConfigHasDuplicateKey(t *testing.T) {
	// given
	setConfigFile(t, duplicateKeyConfig)

	// when
	_, err := pkgforbid.LoadConfig()

	// then
	var loadErrors *yaml.LoadErrors
	require.ErrorAs(t, err, &loadErrors)
}

func Test_loadConfig_shouldReturnValidationErrors_whenPackageConfigsIsMissing(t *testing.T) {
	// given
	setConfigFile(t, noPackageConfigsConfig)

	// when
	_, err := pkgforbid.LoadConfig()

	// then
	var validationErrors validator.ValidationErrors
	require.ErrorAs(t, err, &validationErrors)
}
