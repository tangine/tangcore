#ifndef TANGDOWN_H
#define TANGDOWN_H

/* tangdown check custom for C: checks C host functions (rule, do) against the
   tangine/c function contract by reading the source only. */

#include <stdbool.h>
#include <stddef.h>
#include <stdio.h>

/* --- Diagnostic codes (meanings in ../go/pkg/custom/codes.yaml) --- */
#define CODE_READ          "TSP-001"
#define CODE_SYNTAX        "TSP-002"
#define CODE_DUPLICATE     "TSV-006"
#define CODE_FUNCS_LITERAL "TSV-007"
#define CODE_FUNCS_ENTRY   "TSV-008"
#define CODE_FUNCS_USAGE   "TSV-009"
#define CODE_UNREGISTERED  "TSV-010"
#define CODE_IO            "TSV-011"
#define CODE_DB_IMPORT     "TSV-012"
#define CODE_DB_CONTRACT   "TSV-013"

/* --- util.c --- */
void *xmalloc(size_t n);
void *xcalloc(size_t n, size_t size);
void *xrealloc(void *p, size_t n);
char *xstrdup(const char *s);
char *xstrndup(const char *s, size_t n);
char *xasprintf(const char *fmt, ...) __attribute__((format(printf, 1, 2)));
char *path_join(const char *a, const char *b);
char *path_clean(const char *p);
bool  has_suffix(const char *s, const char *suffix);
bool  has_prefix(const char *s, const char *prefix);
/* read_file: whole file, NUL-terminated; NULL with errno set on failure. */
char *read_file(const char *path, size_t *len);

typedef struct strvec { char **v; size_t n, cap; } strvec;
void strvec_push(strvec *s, char *owned);
void strvec_free(strvec *s);

/* --- diag.c --- */
typedef struct diag {
    char       *file;
    int         line, col; /* 1-based, byte column; 0 = unknown */
    const char *code;
    char       *msg;
} diag;

typedef struct diags { diag *v; size_t n, cap; } diags;

void        diags_add(diags *d, const char *file, int line, int col, const char *code, const char *fmt, ...)
    __attribute__((format(printf, 6, 7)));
void        diags_sort(diags *d);
const char *code_level(const char *code); /* "check" (P, V) or "lint" (L) */
void        diag_print(FILE *w, const diag *x);
void        diags_free(diags *d);

/* --- lex.c --- */
enum { T_IDENT, T_NUMBER, T_STRING, T_CHAR, T_PUNCT };

typedef struct token {
    int         kind;
    const char *s;
    size_t      len;
    int         line, col;
} token;

typedef struct include {
    char *path;  /* without the delimiters */
    char  delim; /* '<' or '"' */
    int   line, col;
} include;

typedef struct cfile {
    char    *path;      /* as shown in diagnostics */
    char    *name;      /* base name */
    bool     is_header; /* .h */
    char    *src;
    size_t   len;
    token   *toks;
    size_t   ntoks;
    size_t  *match;     /* match[i]: index of the closer of opener i (else 0) */
    include *incs;
    size_t   nincs;
    bool     ok;        /* read and lexed without a syntax error */
} cfile;

/* cfile_load reads and lexes path (TSP-001, TSP-002). */
cfile *cfile_load(const char *path, diags *d);
void   cfile_free(cfile *f);
bool   tok_is(const token *t, const char *s);
char  *tok_str(const token *t);

/* --- parse.c --- */
enum { SHAPE_NONE, SHAPE_RULE, SHAPE_DO, SHAPE_BOOL_RULE };

typedef struct cfunc {
    char  *name;
    cfile *file;
    int    line, col;
    bool   is_static;
    int    shape;
    size_t body_start, body_end; /* tokens of the body: '{' .. '}' */
} cfunc;

typedef struct cobj {
    char  *name;
    cfile *file;
    int    line, col;
    bool   is_static;
    bool   is_registry; /* object of type tangine_registry */
    bool   is_entries;  /* array of tangine_func_entry */
    bool   has_init;
    size_t init_start, init_end; /* initializer tokens [start, end) */
} cobj;

typedef struct cdecls {
    cfunc *funcs; size_t nfuncs, capf;
    cobj  *objs;  size_t nobjs,  capo;
} cdecls;

void parse_file(cfile *f, cdecls *out);
void cdecls_free(cdecls *c);
/* decode_strings reads the adjacent string literals toks[i..end) into a
   string; NULL when they are not all string literals. */
char *decode_strings(const token *toks, size_t i, size_t end);

/* --- package.c --- */
typedef struct target {
    bool  std;         /* nearest *.pc.in has Name: tangstd */
    char *marker;      /* that file, NULL when none */
    char *marker_dir;  /* its folder (absolute) */
    char *marker_name; /* its Name: value */
    char *root_abs;    /* the checked folder, absolute */
    char *root;        /* the checked folder as given */
} target;

typedef struct pkg_include {
    include *inc;
    cfile   *file;
} pkg_include;

typedef struct pkg {
    char        *dir;   /* as shown */
    char        *rel;   /* "." or a slash path below the root */
    char        *base;  /* folder name */
    cfile      **files; size_t nfiles; /* .c and .h, by name */
    cfile       *public_header;        /* std: include/<name>/<base>.h, else NULL */
    pkg_include *incs;  size_t nincs;  /* every #include, file by file */
} pkg;

void check_package(const target *t, pkg *p, diags *d);

/* --- io_names.c --- */
extern const char *const io_route;
extern const char *const db_route;
bool        is_io_include(const char *path);
bool        is_db_include(const char *path);
const char *io_call_kind(const char *name); /* "does file I/O", "runs a process" or NULL */

/* --- std.c --- */
void find_target(const char *root, target *t);
void target_free(target *t);
void db_contract(const char *path, diags *d);
void db_import_diags(const target *t, pkg **pkgs, size_t n, diags *d);

/* --- walk.c --- */
/* check_custom checks the folder root (it exists and is a folder). */
void check_custom(const char *root, diags *d);

/* --- cli.c --- */
int tangdown_gen(int argc, char **argv, FILE *out, FILE *err);
int tangdown_main(int argc, char **argv, FILE *out, FILE *err);

#endif
