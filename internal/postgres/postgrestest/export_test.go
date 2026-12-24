package postgrestest

// TemplateLockID is the advisory lock under which a template is built and
// stale databases are dropped, for a test that must keep both from
// happening.
const TemplateLockID = templateLockID

// StaleAfter is how old a test's database is before another run drops it.
const StaleAfter = staleAfter

var (
	// DatabaseName returns a new name for a test's database created at a
	// given time.
	DatabaseName = databaseName
	// CreatedAt returns when a test's database was created, by its name.
	CreatedAt = createdAt
	// WithDatabase returns a server's URL with its database replaced,
	// however the URL names it.
	WithDatabase = withDatabase
)
