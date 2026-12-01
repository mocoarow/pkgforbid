package pkgforbid_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mocoarow/pkgforbid"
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
		{name: "empty segment", configFile: "testdata/config/invalid_pattern.yaml"},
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
