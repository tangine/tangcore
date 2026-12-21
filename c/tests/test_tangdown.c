#define _GNU_SOURCE
#include "tangdown.h"

#include <dirent.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

/* Tests of tangdown check custom, run from the c/ folder (make test):
   - every case folder of tests/testdata/ gives its expected.txt on stdout
     (one per code, the good examples with none, the sort order),
   - the exit status and stderr of every command form,
   - diags_sort, and
   - the codes against ../go/pkg/custom/codes.yaml, the single source. */

static int failures, tests;

#define CHECK(cond, ...)                                                       \
    do {                                                                       \
        tests++;                                                               \
        if (!(cond)) {                                                         \
            failures++;                                                        \
            fprintf(stderr, "FAIL %s:%d: ", __FILE__, __LINE__);               \
            fprintf(stderr, __VA_ARGS__);                                      \
            fputc('\n', stderr);                                               \
        }                                                                      \
    } while (0)

/* The codes this checker gives (its CODE_ macros) and those it does not,
   each with the reason the report and README give. */
static const char *const emitted[] = {CODE_READ,         CODE_SYNTAX,      CODE_DUPLICATE, CODE_FUNCS_LITERAL, CODE_FUNCS_ENTRY,
                                      CODE_FUNCS_USAGE, CODE_UNREGISTERED, CODE_IO,        CODE_DB_IMPORT,     CODE_DB_CONTRACT};
/* The macro names of emitted, in order: each must be the codes.yaml name
   of its code, case and '_' aside (CODE_DB_IMPORT is CodeDBImport). */
#define NAME(m) #m
static const char *const emitted_names[] = {NAME(CODE_READ),         NAME(CODE_SYNTAX),       NAME(CODE_DUPLICATE),
                                            NAME(CODE_FUNCS_LITERAL), NAME(CODE_FUNCS_ENTRY),  NAME(CODE_FUNCS_USAGE),
                                            NAME(CODE_UNREGISTERED),  NAME(CODE_IO),           NAME(CODE_DB_IMPORT),
                                            NAME(CODE_DB_CONTRACT)};
static const char *const not_emitted[] = {
    "TSP-003", /* specs layout: skipped by the brief */
    "TSP-004", /* specs layout: skipped by the brief */
    "TSP-005", /* nothing in C ignores a _ name */
    "TSP-006", /* C has no import path element rule */
    "TSV-001", /* C has no package clause */
    "TSV-002", /* specs layout: skipped by the brief */
    "TSV-003", /* C has no package main */    "TSV-014", /* Go-only Go-safety check, not ported to C yet */
    "TSV-015", /* Go-only Go-safety check, not ported to C yet */
    "TSV-016", /* Go-only Go-safety check, not ported to C yet */
    "TSV-017", /* Go-only Go-safety check, not ported to C yet */
    "TSV-018", /* Go-only Go-safety check, not ported to C yet */
    "TSV-019", /* Go-only Go-safety check, not ported to C yet */
    "TSV-020", /* Go-only Go-safety check, not ported to C yet */
    "TSV-021", /* Go DoFunc HTTP status analysis */
};

typedef struct run_result { int code; char *out, *err; } run_result;

static char *slurp(FILE *f) {
    fflush(f);
    long n = ftell(f);
    rewind(f);
    char *s = xcalloc((size_t)n + 1, 1);
    if (n > 0 && fread(s, 1, (size_t)n, f) != (size_t)n) s[0] = 0;
    fclose(f);
    return s;
}

static run_result run(int argc, const char **argv) {
    FILE *out = tmpfile(), *err = tmpfile();
    if (!out || !err) {
        perror("tmpfile");
        exit(3);
    }
    run_result r;
    r.code = tangdown_main(argc, (char **)argv, out, err);
    r.out = slurp(out);
    r.err = slurp(err);
    return r;
}

static void run_free(run_result *r) {
    free(r->out);
    free(r->err);
}

static int cmp_str(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }

static void test_cases(void) {
    const char *base = "tests/testdata";
    DIR        *dp = opendir(base);
    CHECK(dp != NULL, "cannot open %s", base);
    if (!dp) return;
    strvec names = {0};
    struct dirent *de;
    while ((de = readdir(dp)))
        if (de->d_name[0] != '.') strvec_push(&names, xstrdup(de->d_name));
    closedir(dp);
    qsort(names.v, names.n, sizeof *names.v, cmp_str);
    for (size_t i = 0; i < names.n; i++) {
        char *dir = path_join(base, names.v[i]);
        char *exp_path = path_join(dir, "expected.txt");
        char *want = read_file(exp_path, NULL);
        CHECK(want != NULL, "%s: no expected.txt", dir);
        if (want) {
            const char *argv[] = {"tangdown", "check", "custom", dir};
            run_result  r = run(4, argv);
            CHECK(strcmp(r.out, want) == 0, "%s: stdout\n--- got\n%s--- want\n%s", dir, r.out, want);
            bool clean = strstr(want, "check 0, ") != NULL;
            CHECK(r.code == (clean ? 0 : 1), "%s: exit %d", dir, r.code);
            if (!clean) {
                char *head = xasprintf("%s: ", dir);
                CHECK(has_prefix(r.err, head) && strstr(r.err, " check diagnostics\n"), "%s: stderr %s", dir, r.err);
                free(head);
            } else {
                CHECK(r.err[0] == 0, "%s: stderr %s", dir, r.err);
            }
            run_free(&r);
        }
        free(want);
        free(exp_path);
        free(dir);
    }
    strvec_free(&names);
}

static void test_cli(void) {
    {
        const char *argv[] = {"tangdown"};
        run_result  r = run(1, argv);
        CHECK(r.code == 0 && strstr(r.out, "Usage:"), "no command: exit %d", r.code);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "--help"};
        run_result  r = run(4, argv);
        CHECK(r.code == 0 && strstr(r.out, "tangdown check custom [PATH]"), "--help: exit %d", r.code);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "lint"};
        run_result  r = run(2, argv);
        CHECK(r.code == 2 && has_prefix(r.err, "Error: unknown command \"lint\""), "unknown command: exit %d %s", r.code, r.err);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "spec"};
        run_result  r = run(3, argv);
        CHECK(r.code == 2 && has_prefix(r.err, "Error: unknown command \"spec\""), "unknown subcommand: exit %d %s", r.code, r.err);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "a", "b"};
        run_result  r = run(5, argv);
        CHECK(r.code == 2 && has_prefix(r.err, "Error: accepts at most 1 arg(s), received 2\n"), "two args: exit %d %s", r.code, r.err);
        CHECK(r.out[0] == 0, "two args: stdout %s", r.out);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "--strict", "."};
        run_result  r = run(5, argv);
        CHECK(r.code == 2 && has_prefix(r.err, "Error: unknown flag: --strict"), "unknown flag: exit %d %s", r.code, r.err);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "-x"};
        run_result  r = run(4, argv);
        CHECK(r.code == 2 && has_prefix(r.err, "Error: unknown shorthand flag: 'x' in -x"), "unknown shorthand: exit %d %s", r.code, r.err);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "tests/testdata/no-such-folder"};
        run_result  r = run(4, argv);
        CHECK(r.code == 1 && has_prefix(r.err, "stat tests/testdata/no-such-folder: "), "missing path: exit %d %s", r.code, r.err);
        CHECK(r.out[0] == 0, "missing path: stdout %s", r.out);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "tests/testdata/tsp002/p/bad.c"};
        run_result  r = run(4, argv);
        CHECK(r.code == 1 && strcmp(r.err, "tests/testdata/tsp002/p/bad.c: not a folder\n") == 0, "file path: exit %d %s", r.code, r.err);
        run_free(&r);
    }
    {
        const char *argv[] = {"tangdown", "check", "custom", "--", "tests/testdata/good_custom"};
        run_result  r = run(5, argv);
        CHECK(r.code == 0 && strcmp(r.out, "check 0, lint 0\n") == 0, "--: exit %d %s", r.code, r.out);
        run_free(&r);
    }
    {
        /* PATH defaults to "." */
        char *cwd = getcwd(NULL, 0);
        CHECK(cwd && chdir("tests/testdata/tsv010") == 0, "chdir");
        const char *argv[] = {"tangdown", "check", "custom"};
        run_result  r = run(3, argv);
        CHECK(r.code == 1 && has_prefix(r.out, "p/funcs.c:10:16: TSV-010 [check]: ") && strcmp(r.err, ".: 2 check diagnostics\n") == 0,
              "default path: exit %d\n%s%s", r.code, r.out, r.err);
        run_free(&r);
        CHECK(cwd && chdir(cwd) == 0, "chdir back");
        free(cwd);
    }
}

static void test_sort(void) {
    diags d = {0};
    diags_add(&d, "b.c", 1, 1, "TSV-010", "x");
    diags_add(&d, "a.c", 2, 1, "TSV-010", "x");
    diags_add(&d, "a.c", 1, 9, "TSV-010", "x");
    diags_add(&d, "a.c", 1, 2, "TSV-010", "x");
    diags_add(&d, "a.c", 1, 2, "TSV-006", "y");
    diags_add(&d, "a.c", 1, 2, "TSV-006", "a");
    diags_sort(&d);
    const char *want[] = {"a.c:1:2: TSV-006 [check]: a", "a.c:1:2: TSV-006 [check]: y", "a.c:1:2: TSV-010 [check]: x",
                          "a.c:1:9: TSV-010 [check]: x", "a.c:2:1: TSV-010 [check]: x", "b.c:1:1: TSV-010 [check]: x"};
    CHECK(d.n == 6, "sort: %zu diagnostics", d.n);
    for (size_t i = 0; i < d.n && i < 6; i++) {
        FILE *f = tmpfile();
        diag_print(f, &d.v[i]);
        char *got = slurp(f);
        got[strcspn(got, "\n")] = 0;
        CHECK(strcmp(got, want[i]) == 0, "sort %zu: got %s want %s", i, got, want[i]);
        free(got);
    }
    CHECK(strcmp(code_level("TSL-001"), "lint") == 0 && strcmp(code_level("TSV-011"), "check") == 0, "code_level");
    diags_free(&d);
}

/* same_name compares a macro name and a codes.yaml name, case and '_' aside. */
static bool same_name(const char *a, const char *b) {
    for (;;) {
        while (*a == '_') a++;
        while (*b == '_') b++;
        if ((*a | 0x20) != (*b | 0x20)) return false;
        if (!*a) return true;
        a++;
        b++;
    }
}

static bool in(const char *const *list, size_t n, const char *code) {
    for (size_t i = 0; i < n; i++)
        if (strcmp(list[i], code) == 0) return true;
    return false;
}

/* test_codes reads codes.yaml (entries "- code: X", "retired: true"): every
   code the checker gives is a live code there, and the live codes are
   exactly the given ones and the not-given ones. */
static void test_codes(void) {
    const char *path = "../go/pkg/custom/codes.yaml";
    char       *src = read_file(path, NULL);
    CHECK(src != NULL, "cannot read %s", path);
    if (!src) return;
    strvec live = {0}, retired = {0}, codes = {0}, names = {0};
    char  *cur = NULL;
    bool   cur_retired = false;
    for (char *line = src; line;) {
        char *nl = strchr(line, '\n');
        if (nl) *nl = 0;
        if (has_prefix(line, "- code: ")) {
            if (cur) strvec_push(cur_retired ? &retired : &live, cur);
            cur = xstrdup(line + 8);
            cur_retired = false;
            strvec_push(&codes, xstrdup(cur));
            strvec_push(&names, xstrdup(""));
        } else if (has_prefix(line, "  name: ") && names.n) {
            free(names.v[names.n - 1]);
            names.v[names.n - 1] = xstrdup(line + 8);
        } else if (has_prefix(line, "  retired: true")) {
            cur_retired = true;
        }
        line = nl ? nl + 1 : NULL;
    }
    if (cur) strvec_push(cur_retired ? &retired : &live, cur);
    size_t ne = sizeof emitted / sizeof emitted[0], nn = sizeof not_emitted / sizeof not_emitted[0];
    CHECK(live.n + retired.n == 27, "codes.yaml has %zu codes", live.n + retired.n);
    for (size_t i = 0; i < ne; i++)
        CHECK(in((const char *const *)live.v, live.n, emitted[i]), "emitted %s is not a live code of codes.yaml", emitted[i]);
    for (size_t i = 0; i < nn; i++) {
        CHECK(in((const char *const *)live.v, live.n, not_emitted[i]), "not-emitted %s is not a live code of codes.yaml", not_emitted[i]);
        CHECK(!in(emitted, ne, not_emitted[i]), "%s is both emitted and not", not_emitted[i]);
    }
    for (size_t i = 0; i < live.n; i++)
        CHECK(in(emitted, ne, live.v[i]) || in(not_emitted, nn, live.v[i]), "live code %s is neither emitted nor listed as not emitted", live.v[i]);
    for (size_t i = 0; i < ne; i++) {
        const char *name = NULL;
        for (size_t k = 0; k < codes.n; k++)
            if (strcmp(codes.v[k], emitted[i]) == 0) name = names.v[k];
        CHECK(name && same_name(emitted_names[i], name), "%s is %s here but %s in codes.yaml", emitted[i], emitted_names[i], name ? name : "missing");
    }
    /* every emitted code has a case folder whose expected output gives it */
    for (size_t i = 0; i < ne; i++) {
        const char *c = emitted[i]; /* TSV-006 -> tests/testdata/tsv006 */
        char *exp = xasprintf("tests/testdata/%c%c%c%s/expected.txt", c[0] | 0x20, c[1] | 0x20, c[2] | 0x20, c + 4);
        char *got = read_file(exp, NULL);
        CHECK(got && strstr(got, emitted[i]), "%s: no case gives %s", exp, emitted[i]);
        free(got);
        free(exp);
    }
    strvec_free(&live);
    strvec_free(&retired);
    strvec_free(&codes);
    strvec_free(&names);
    free(src);
}

int main(void) {
    test_cases();
    test_cli();
    test_sort();
    test_codes();
    printf("%d tests, %d failures\n", tests, failures);
    return failures ? 1 : 0;
}
