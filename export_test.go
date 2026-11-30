package pkgforbid

var (
	ValidatePattern = validatePattern
	LoadConfig      = loadConfig
)

func RequiredPackages(c *appConfig) []string {
	return c.requiredPackages
}
