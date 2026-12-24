package custom

import "regexp"

const (
	duckDBModule = "github.com/tangine/tangmodel/go/pkg/duckdb"
	duckDBDriver = "github.com/duckdb/duckdb-go/v2"
)

// dbImports are the import paths a tangstd function may not use, each
// with its sub-paths (TSV-012): the SQL database access packages. pgx's
// value types (ioImportsAllowed) stay allowed. The database belongs to
// yongol models called by TANGDOWN documents (tangstd README "No Database
// Access", formerly its root test TestNoDBImport).
var dbImports = []string{
	"database/sql",
	"github.com/jackc/pgx",
	"github.com/lib/pq",
	duckDBModule,
	"github.com/duckdb/duckdb-go",
	"github.com/duckdb/duckdb-go-bindings",
	"go.duckdb.org/libduckdb",
}

// dbContractSigns are the independent signs that an interface.yaml makes
// a package's injected store a SQL database (TSV-013), each with the
// reason the message names; any one is a violation. They are the checks
// of tangstd's former root test TestNoDBContract.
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
const dbRoute = "keep SQL access in the model called from TANGDOWN and pass its results to standard functions"
