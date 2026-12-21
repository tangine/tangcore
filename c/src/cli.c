#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <errno.h>
#include <string.h>
#include <sys/stat.h>

/* The command surface of Go's tangdown check custom: only "check custom
   [PATH]". Exit status: 0 success (lint only too), 1 a check diagnostic or
   an input/I/O problem, 2 a usage mistake, 3 an internal error. */

static const char *const root_usage =
    "Usage:\n"
    "  tangdown [command]\n"
    "\n"
    "Available Commands:\n"
    "  check       Check host functions\n"
    "  gen         Generate C from TANGEUL Markdown\n"
    "\n"
    "Flags:\n"
    "  -h, --help   help for tangdown\n";

static const char *const check_usage =
    "Usage:\n"
    "  tangdown check [command]\n"
    "\n"
    "Available Commands:\n"
    "  custom      Check C host functions (rule, do) against the function contract\n"
    "\n"
    "Flags:\n"
    "  -h, --help   help for check\n";

static const char *const custom_usage =
    "Usage:\n"
    "  tangdown check custom [PATH] [flags]\n"
    "\n"
    "Flags:\n"
    "  -h, --help   help for custom\n";

static const char *const custom_long =
    "Check the C host functions (rule and do) under PATH against the tangine/c\n"
    "function contract: the tangine_registry of each package (every exported\n"
    "rule or do function registered, every entry a rule or do function of the\n"
    "package, usage valid) and the target's own rule. Only the source is read:\n"
    "nothing is built or run.\n"
    "\n"
    "PATH (\".\" when omitted) is a folder: one package (a folder with .c files)\n"
    "or a tree of them, read recursively.\n"
    "\n"
    "The target is decided by the nearest pkg-config template (*.pc.in) at or\n"
    "above PATH, with no flag: Name: tangstd is std and may not access a\n"
    "database (TSV-012 includes, TSV-013 interface.yaml contracts); any other\n"
    "code is custom and may not do I/O (TSV-011).\n"
    "\n"
    "Every diagnostic is one line on stdout, sorted by file, line, column and\n"
    "code, followed by a count:\n"
    "\n"
    "  file:line:col: CODE [level]: message\n"
    "  check N, lint M\n"
    "\n"
    "With a check diagnostic the exit status is 1.\n"
    "\n";

static int usage_error(FILE *err, const char *usage, const char *msg, const char *arg) {
    fprintf(err, "Error: ");
    fprintf(err, msg, arg);
    fprintf(err, "\n%s", usage);
    return 2;
}

static bool is_help(const char *a) { return strcmp(a, "-h") == 0 || strcmp(a, "--help") == 0; }

static int unknown_flag(FILE *err, const char *usage, const char *a) {
    if (a[1] != '-') {
        char msg[64];
        snprintf(msg, sizeof msg, "unknown shorthand flag: '%c' in %%s", a[1]);
        return usage_error(err, usage, msg, a);
    }
    return usage_error(err, usage, "unknown flag: %s", a);
}

static int run(const char *path, FILE *out, FILE *err) {
    struct stat st;
    if (stat(path, &st) != 0) {
        fprintf(err, "stat %s: %s\n", path, strerror(errno));
        return 1;
    }
    if (!S_ISDIR(st.st_mode)) {
        fprintf(err, "%s: not a folder\n", path);
        return 1;
    }
    diags d = {0};
    check_custom(path, &d);
    diags_sort(&d);
    size_t checks = 0, lints = 0;
    for (size_t i = 0; i < d.n; i++) {
        diag_print(out, &d.v[i]);
        if (strcmp(code_level(d.v[i].code), "check") == 0) checks++;
        else lints++;
    }
    fprintf(out, "check %zu, lint %zu\n", checks, lints);
    diags_free(&d);
    if (checks > 0) {
        fprintf(err, "%s: %zu check diagnostics\n", path, checks);
        return 1;
    }
    return 0;
}

int tangdown_main(int argc, char **argv, FILE *out, FILE *err) {
    if (argc >= 2 && !strcmp(argv[1], "gen")) return tangdown_gen(argc, argv, out, err);
    if (argc < 2 || is_help(argv[1])) {
        fprintf(out, "tangdown checks host functions against the tangine function contract.\n\n%s", root_usage);
        return 0;
    }
    if (strcmp(argv[1], "check") != 0) {
        if (argv[1][0] == '-' && argv[1][1]) return unknown_flag(err, root_usage, argv[1]);
        return usage_error(err, root_usage, "unknown command \"%s\" for \"tangdown\"", argv[1]);
    }
    if (argc < 3 || is_help(argv[2])) {
        fprintf(out, "Check host functions.\n\n%s", check_usage);
        return 0;
    }
    if (strcmp(argv[2], "custom") != 0) {
        if (argv[2][0] == '-' && argv[2][1]) return unknown_flag(err, check_usage, argv[2]);
        return usage_error(err, check_usage, "unknown command \"%s\" for \"tangdown check\"", argv[2]);
    }
    const char *pos[2] = {NULL, NULL};
    int         npos = 0;
    bool        dashdash = false;
    for (int i = 3; i < argc; i++) {
        const char *a = argv[i];
        if (!dashdash && strcmp(a, "--") == 0) {
            dashdash = true;
        } else if (!dashdash && is_help(a)) {
            fprintf(out, "%s%s", custom_long, custom_usage);
            return 0;
        } else if (!dashdash && a[0] == '-' && a[1]) {
            return unknown_flag(err, custom_usage, a);
        } else {
            if (npos < 2) pos[npos] = a;
            npos++;
        }
    }
    if (npos > 1) {
        char msg[80];
        snprintf(msg, sizeof msg, "accepts at most 1 arg(s), received %d%%s", npos);
        return usage_error(err, custom_usage, msg, "");
    }
    return run(npos ? pos[0] : ".", out, err);
}
