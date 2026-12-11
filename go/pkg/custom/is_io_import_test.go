//ff:func feature=custom type=test control=iteration dimension=1
//ff:what isIOImport — DB·네트워크·프로세스·옛 파일 도우미·Redis·AWS 경로와 그 하위는 금지, pgx pgtype과 그 하위, os·io·fmt, 이름만 비슷한 경로는 허용
package custom

import "testing"

func TestIsIOImport(t *testing.T) {
	for path, want := range map[string]bool{
		"database/sql":                            true,
		"database/sql/driver":                     true,
		"github.com/jackc/pgx":                    true,
		"github.com/jackc/pgx/v5":                 true,
		"github.com/jackc/pgx/v5/pgxpool":         true,
		"github.com/jackc/pgx/v4/pgtype":          true,
		"github.com/jackc/pgx/v5/pgtype":          false,
		"github.com/jackc/pgx/v5/pgtype/zeronull": false,
		"github.com/lib/pq":                       true,
		"net/http":                                true,
		"net/http/httptest":                       true,
		"net/rpc/jsonrpc":                         true,
		"net/smtp":                                true,
		"google.golang.org/grpc/credentials":      true,
		"os/exec":                                 true,
		"io/ioutil":                               true,
		"github.com/redis/go-redis/v9":            true,
		"github.com/go-redis/redis/v8":            true,
		"github.com/aws/aws-sdk-go/service/s3":    true,
		"github.com/aws/aws-sdk-go-v2/service/s3": true,
		"os":        false,
		"io":        false,
		"io/fs":     false,
		"fmt":       false,
		"net/url":   false,
		"net/httpx": false,
		"github.com/toulminhq/toulmin/go/pkg/toulmin": false,
	} {
		if got := isIOImport(path); got != want {
			t.Errorf("isIOImport(%q) = %v, want %v", path, got, want)
		}
	}
}
