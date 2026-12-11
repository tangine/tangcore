package custom

import "regexp"

// dbImports are the import paths a tangostd function may not use, each
// with its sub-paths (TSV-012): the SQL database access packages. pgx's
// value types (ioImportsAllowed) stay allowed. The database belongs to
// yongol models called by TANGO documents (tangostd README "No Database
// Access", formerly its root test TestNoDBImport).
var dbImports = []string{
	"database/sql",
	"github.com/jackc/pgx",
	"github.com/lib/pq",
}

// dbContractSigns are the independent signs that an interface.yaml makes
// a package's injected store a SQL database (TSV-013), each with the
// reason the message names; any one is a violation. They are the checks
// of tangostd's former root test TestNoDBContract.
var dbContractSigns = []struct {
	re     *regexp.Regexp
	reason string
}{
	{regexp.MustCompile(`(?m)^\s*-?\s*query:`), "a SQL port (ports[].query)"},
	{regexp.MustCompile(`(?m)^\s*canonical_(ddl|queries):`), "canonical_ddl or canonical_queries"},
	{regexp.MustCompile(`(?i)\b(create|alter|drop)\s+(table|index)\b`), "a DDL statement"},
	{regexp.MustCompile(`(?i)\binsert\s+into\b|\bdelete\s+from\b|\bupdate\s+\w+\s+set\b|\bselect\b.+?\bfrom\b`), "a SQL query statement"},
	{regexp.MustCompile(`(?i)postgres`), "a postgres implementation contract"},
}

// dbRoute is the way out every TSV-012 and TSV-013 message ends with.
const dbRoute = "tangostd does not access a database: the database belongs to yongol models called by TANGO documents"
