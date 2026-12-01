package pkgforbid

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path"
	"strings"

	"github.com/go-playground/validator/v10"
	"go.yaml.in/yaml/v4"
	"golang.org/x/tools/go/analysis"
)

var (
	appValidator = validator.New()

	// ErrInvalidRequiredPattern is returned when a requiredPackages entry is malformed.
	ErrInvalidRequiredPattern = errors.New("invalid required package pattern")

	ConfigFile *string

	Dependencies map[string]map[string]bool

	Analyzer = &analysis.Analyzer{
		Name: "pkgforbid",
		Doc:  "pkgforbid",
		Run:  run,
	}
)

func trimQuotes(s string) string {
	if len(s) >= 2 {
		switch {
		case s[0] == '"' && s[len(s)-1] == '"':
			return s[1 : len(s)-1]
		case s[0] == '\'' && s[len(s)-1] == '\'':
			return s[1 : len(s)-1]
		}
	}
	return s
}

type filePackageConfig struct {
	ForbiddenPackages []string `yaml:"forbiddenPackages" validate:"required"`
}

type fileConfig struct {
	PackageConfigs   map[string]filePackageConfig `yaml:"packageConfigs" validate:"required"`
	RequiredPackages []string                     `yaml:"requiredPackages"`
	Debug            bool                         `yaml:"debug"`
}

type appPackageConfig struct {
	forbiddenPackages map[string]bool
}

type appConfig struct {
	packageConfigs   map[string]appPackageConfig
	requiredPackages []string
	debug            bool
}

func validatePattern(pattern string) error {
	for segment := range strings.SplitSeq(pattern, "/") {
		// These never appear in an import path, and "**" and "..." look recursive
		// but would silently match one segment or nothing.
		if segment == "" || segment == "." || segment == ".." ||
			strings.Contains(segment, "**") || strings.Contains(segment, "...") {
			return fmt.Errorf("%w: %q", ErrInvalidRequiredPattern, pattern)
		}
		// Segments are matched one by one, so each must be a valid pattern on its own.
		if _, err := path.Match(segment, ""); err != nil {
			return fmt.Errorf("%w: %q: %w", ErrInvalidRequiredPattern, pattern, err)
		}
	}
	return nil
}

func matchesPattern(pattern, pkgPath string) bool {
	patternSegments := strings.Split(pattern, "/")
	pkgSegments := strings.Split(pkgPath, "/")
	if len(pkgSegments) < len(patternSegments) {
		return false
	}
	matched, err := path.Match(pattern, strings.Join(pkgSegments[:len(patternSegments)], "/"))
	return err == nil && matched
}

func isTestPackage(pkg *types.Package) bool {
	return strings.HasSuffix(pkg.Name(), "_test") ||
		(pkg.Name() == "main" && strings.HasSuffix(pkg.Path(), ".test"))
}

func (c *appConfig) isRequired(pkg *types.Package) bool {
	if isTestPackage(pkg) {
		return false
	}
	for _, pattern := range c.requiredPackages {
		if matchesPattern(pattern, pkg.Path()) {
			return true
		}
	}
	return false
}

func loadConfig() (*appConfig, error) {
	configFilePath := "pkgforbid.yaml"
	if ConfigFile != nil {
		configFilePath = *ConfigFile
	}

	confContent, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	fileConfig := fileConfig{}
	if err := yaml.Unmarshal(confContent, &fileConfig); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", configFilePath, err)
	}

	if err := appValidator.Struct(&fileConfig); err != nil {
		return nil, fmt.Errorf("validate config %s: %w", configFilePath, err)
	}

	packageConfigs := map[string]appPackageConfig{}
	for importer, filePackageConfig := range fileConfig.PackageConfigs {
		appPackageConfig := appPackageConfig{
			forbiddenPackages: make(map[string]bool),
		}
		for _, importee := range filePackageConfig.ForbiddenPackages {
			appPackageConfig.forbiddenPackages[importee] = true
		}
		packageConfigs[importer] = appPackageConfig
	}

	for _, pattern := range fileConfig.RequiredPackages {
		if err := validatePattern(pattern); err != nil {
			return nil, fmt.Errorf("requiredPackages in %s: %w", configFilePath, err)
		}
	}

	appConfig := appConfig{
		packageConfigs:   packageConfigs,
		requiredPackages: fileConfig.RequiredPackages,
		debug:            fileConfig.Debug,
	}

	return &appConfig, nil
}

func run(pass *analysis.Pass) (interface{}, error) {
	appConfig, err := loadConfig()
	if err != nil {
		return nil, err
	}

	if appConfig.debug {
		fmt.Println("---")
	}

	_run := func(packageConfig appPackageConfig, importerPackage string) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(*ast.ImportSpec); ok {
					importedPackage := trimQuotes(x.Path.Value)

					if _, ok := packageConfig.forbiddenPackages[importedPackage]; ok {
						pass.Reportf(x.Pos(), "imported forbidden package: %s", importedPackage)
					} else if appConfig.debug {
						fmt.Printf("%s is not forbidden in %s\n", importedPackage, importerPackage)
					}

					path := fmt.Sprintf("%s,%s", importerPackage, importedPackage)
					for dep := range Dependencies[path] {
						if _, ok := packageConfig.forbiddenPackages[dep]; ok {
							pass.Reportf(x.Pos(), "imported forbidden package: %s", dep)
						} else if appConfig.debug {
							fmt.Printf("%s is not forbidden in %s\n", dep, importerPackage)
						}
					}
				}
				return true
			})
		}
	}

	found := false
	srcs := make([]string, 0)
	srcs = append(srcs, pass.Pkg.Path())
	if pass.Pkg.Name() == "main" {
		srcs = append(srcs, pass.Pkg.Name())
	}

	for _, src := range srcs {
		if packageConfig, ok := appConfig.packageConfigs[src]; ok {
			found = true
			_run(packageConfig, src)
		}
	}

	if !found && appConfig.debug {
		fmt.Printf("config for %s is not found\n", pass.Pkg.Path())
	}

	if !found && appConfig.isRequired(pass.Pkg) && len(pass.Files) > 0 {
		pass.Reportf(pass.Files[0].Name.Pos(), "package %s is not registered in packageConfigs", pass.Pkg.Path())
	}

	return nil, nil
}
