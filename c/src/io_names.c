#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <string.h>

/* io_route is the way out every TSV-011 message ends with (the Go text). */
const char *const io_route =
    "a custom function only computes on the values it receives: read and write the database through a model, "
    "call an external API through a yongl import client, and use files, sessions, caches and the like through "
    "tangstd functions, all called from TANGDOWN";

/* db_route is the way out every TSV-012 and TSV-013 message ends with. */
const char *const db_route =
    "tangstd does not access a database: the database belongs to yongol models called by TANGDOWN documents";

static bool in_list(const char *path, const char *const *exact, const char *const *prefix) {
    for (size_t i = 0; exact[i]; i++)
        if (strcmp(path, exact[i]) == 0) return true;
    for (size_t i = 0; prefix[i]; i++)
        if (has_prefix(path, prefix[i])) return true;
    return false;
}

/* The C SQL client headers (libpq, SQLite, MySQL/MariaDB, ODBC): the list
   of tangstd/c tests/nodb/test_nodb.c (is_db_include). */
static const char *const db_exact[] = {"libpq-fe.h", "sqlite3.h", "mysql.h", "sql.h", "sqlext.h", NULL};
static const char *const db_prefix[] = {"libpq/", "postgresql/", "mysql/", "mariadb/", NULL};

bool is_db_include(const char *path) { return in_list(path, db_exact, db_prefix); }

/* The headers a custom function may not include (TSV-011), the C side of
   Go's ioImports: the database clients above, Redis, network clients and
   servers (sockets, name lookup, libcurl, gRPC, AWS), processes, and the
   headers whose whole purpose is walking or watching files and folders
   (the old file helpers, as Go's io/ioutil). Headers that mix I/O with
   pure helpers stay allowed, as Go's os and net do: stdio.h, stdlib.h,
   unistd.h, fcntl.h, sys/stat.h (their file and process functions are
   io_call_kind's) and arpa/inet.h, netinet/in.h (address conversion). */
static const char *const io_exact[] = {
    "libpq-fe.h", "sqlite3.h", "mysql.h", "sql.h", "sqlext.h",        /* database */
    "hiredis.h",                                                        /* Redis */
    "sys/socket.h", "netdb.h", "sys/un.h", "ifaddrs.h",                 /* network */
    "spawn.h", "sys/wait.h",                                            /* process */
    "dirent.h", "ftw.h", "fts.h", "glob.h",                             /* files */
    "sys/inotify.h", "sys/sendfile.h",
    NULL};
static const char *const io_prefix[] = {
    "libpq/", "postgresql/", "mysql/", "mariadb/", "hiredis/",
    "curl/", "grpc/", "aws/",
    NULL};

bool is_io_include(const char *path) { return in_list(path, io_exact, io_prefix); }

/* The functions of the C library and POSIX that open, read, write, list,
   create, remove or change files and folders, or run a process (TSV-011),
   the C side of Go's osFileFuncs and os/exec. */
static const char *const file_funcs[] = {
    "fopen", "freopen", "fdopen", "tmpfile", "tmpnam", "mkstemp", "mkdtemp", "remove", "rename", "renameat",
    "open", "openat", "creat", "opendir", "fdopendir", "mkdir", "mkdirat", "rmdir", "unlink", "unlinkat",
    "stat", "lstat", "fstatat", "access", "chdir", "truncate", "ftruncate", "symlink", "link", "readlink",
    "chmod", "chown", "lchown", "realpath", "mkfifo",
    NULL};
static const char *const process_funcs[] = {
    "system", "popen", "fork", "vfork", "execl", "execlp", "execle", "execv", "execvp", "execvpe",
    "posix_spawn", "posix_spawnp",
    NULL};

const char *io_call_kind(const char *name) {
    for (size_t i = 0; file_funcs[i]; i++)
        if (strcmp(name, file_funcs[i]) == 0) return "does file I/O";
    for (size_t i = 0; process_funcs[i]; i++)
        if (strcmp(name, process_funcs[i]) == 0) return "runs a process";
    return NULL;
}
