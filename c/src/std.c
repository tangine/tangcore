#define _GNU_SOURCE /* realpath; \s \w \b in glibc regex */
#include "tangdown.h"

#include <dirent.h>
#include <errno.h>
#include <libgen.h>
#include <regex.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>

/* The std side: which code is tangstd (find_target) and its no-database
   rules, TSV-012 (#include) and TSV-013 (interface.yaml). */

/* pc_name returns the Name: of pkg-config template path, NULL if none. */
static char *pc_name(const char *path) {
    char *src = read_file(path, NULL);
    if (!src) return NULL;
    char *name = NULL;
    for (char *line = src; line && *line && !name;) {
        char *nl = strchr(line, '\n');
        if (has_prefix(line, "Name:")) {
            char *v = line + 5;
            char *e = nl ? nl : v + strlen(v);
            while (v < e && (*v == ' ' || *v == '\t')) v++;
            while (e > v && (e[-1] == ' ' || e[-1] == '\t' || e[-1] == '\r')) e--;
            name = xstrndup(v, (size_t)(e - v));
        }
        line = nl ? nl + 1 : NULL;
    }
    free(src);
    return name;
}

static int cmp_str(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }

/* find_target: the nearest folder at or above root holding a pkg-config
   template *.pc.in is the manifest; the code is std when one of its
   templates there says Name: tangstd. No flag decides it. */
void find_target(const char *root, target *t) {
    memset(t, 0, sizeof *t);
    t->root = xstrdup(root);
    char *abs = realpath(root, NULL);
    t->root_abs = abs ? abs : xstrdup(root);
    if (!abs) return;
    char *dir = xstrdup(abs);
    for (;;) {
        DIR *dp = opendir(dir);
        strvec pcs = {0};
        struct dirent *de;
        while (dp && (de = readdir(dp)))
            if (has_suffix(de->d_name, ".pc.in") && strcmp(de->d_name, ".pc.in") != 0) strvec_push(&pcs, xstrdup(de->d_name));
        if (dp) closedir(dp);
        if (pcs.n) qsort(pcs.v, pcs.n, sizeof *pcs.v, cmp_str);
        for (size_t i = 0; i < pcs.n; i++) {
            char *p = path_join(dir, pcs.v[i]);
            struct stat st;
            char *name = stat(p, &st) == 0 && S_ISREG(st.st_mode) ? pc_name(p) : NULL;
            if (name && (!t->marker || strcmp(name, "tangstd") == 0) && !t->std) {
                free(t->marker);
                free(t->marker_name);
                t->marker = xstrdup(p);
                t->marker_name = xstrdup(name);
                t->std = strcmp(name, "tangstd") == 0;
            }
            free(name);
            free(p);
        }
        strvec_free(&pcs);
        if (t->marker) {
            t->marker_dir = dir;
            return;
        }
        if (strcmp(dir, "/") == 0) break;
        char *up = xstrdup(dirname(dir));
        free(dir);
        dir = up;
    }
    free(dir);
}

void target_free(target *t) {
    free(t->root);
    free(t->root_abs);
    free(t->marker);
    free(t->marker_dir);
    free(t->marker_name);
}

/* The Go dbContractSigns in glibc ERE form (as tangstd/c tests/nodb):
   (?m) and Go's default '.' are REG_NEWLINE, (?i) is REG_ICASE, and the
   lazy .+? finds the same first match start as .+. */
static const struct { const char *re; int icase; const char *reason; } signs[] = {
    {"^\\s*-?\\s*query:", 0, "a SQL port (ports[].query)"},
    {"^\\s*canonical_(ddl|queries):", 0, "canonical_ddl or canonical_queries"},
    {"\\b(create|alter|drop)\\s+(table|index)\\b", 1, "a DDL statement"},
    {"\\binsert\\s+into\\b|\\bdelete\\s+from\\b|\\bupdate\\s+\\w+\\s+set\\b|\\bselect\\b.+\\bfrom\\b", 1, "a SQL query statement"},
    {"postgres", 1, "a postgres implementation contract"},
};

void db_contract(const char *path, diags *d) {
    char *src = read_file(path, NULL);
    if (!src) {
        diags_add(d, path, 0, 0, CODE_READ, "open %s: %s", path, strerror(errno));
        return;
    }
    for (size_t i = 0; i < sizeof signs / sizeof signs[0]; i++) {
        regex_t re;
        if (regcomp(&re, signs[i].re, REG_EXTENDED | REG_NEWLINE | (signs[i].icase ? REG_ICASE : 0)) != 0) {
            fprintf(stderr, "tangdown: internal error (please report this bug): bad regex %s\n", signs[i].re);
            exit(3);
        }
        regmatch_t m[1];
        if (regexec(&re, src, 1, m, 0) == 0) {
            int    line = 1;
            size_t ls = 0;
            for (size_t k = 0; k < (size_t)m[0].rm_so; k++)
                if (src[k] == '\n') {
                    line++;
                    ls = k + 1;
                }
            diags_add(d, path, line, (int)((size_t)m[0].rm_so - ls) + 1, CODE_DB_CONTRACT,
                      "interface.yaml declares %s, making an injected store a database; %s", signs[i].reason, db_route);
        }
        regfree(&re);
    }
    free(src);
}

/* dep_of gives the package of the same run that include i of p names:
   <name/X.h> (name the manifest's Name:) is the package folder X, and
   "../X/..." in a package file the sibling folder X. */
static pkg *dep_of(const target *t, pkg **pkgs, size_t n, const pkg *p, const pkg_include *pi) {
    const char *path = pi->inc->path;
    if (t->marker_name) {
        char *pre = xasprintf("%s/", t->marker_name);
        bool  ok = has_prefix(path, pre);
        size_t pl = strlen(pre);
        free(pre);
        if (ok) {
            char *x = xstrndup(path + pl, strcspn(path + pl, "./"));
            pkg  *q = NULL;
            for (size_t i = 0; i < n && !q; i++)
                if (strcmp(pkgs[i]->base, x) == 0) q = pkgs[i];
            free(x);
            return q;
        }
    }
    if (!has_prefix(path, "../") || !strchr(path + 3, '/') || pi->file == p->public_header) return NULL;
    char *x = xstrndup(path + 3, strcspn(path + 3, "/"));
    char *rel0 = xasprintf("%s/../%s", p->rel, x);
    char *rel = path_clean(rel0);
    pkg  *q = NULL;
    for (size_t i = 0; i < n && !q; i++)
        if (strcmp(pkgs[i]->rel, rel) == 0) q = pkgs[i];
    free(x);
    free(rel0);
    free(rel);
    return q;
}

static size_t index_of(pkg **pkgs, size_t n, const pkg *p) {
    for (size_t i = 0; i < n; i++)
        if (pkgs[i] == p) return i;
    return n;
}

/* chain_of: the first include path from q to a database header, as
   "q → … → header", or NULL. */
static char *chain_of(const target *t, pkg **pkgs, size_t n, pkg *q, bool *seen) {
    seen[index_of(pkgs, n, q)] = true;
    for (size_t i = 0; i < q->nincs; i++) {
        const pkg_include *pi = &q->incs[i];
        if (is_db_include(pi->inc->path)) return xasprintf("%s → %s", q->rel, pi->inc->path);
        pkg *r = dep_of(t, pkgs, n, q, pi);
        if (!r || seen[index_of(pkgs, n, r)]) continue;
        char *sub = chain_of(t, pkgs, n, r, seen);
        if (sub) {
            char *c = xasprintf("%s → %s", q->rel, sub);
            free(sub);
            return c;
        }
    }
    return NULL;
}

void db_import_diags(const target *t, pkg **pkgs, size_t n, diags *d) {
    for (size_t i = 0; i < n; i++) {
        pkg *p = pkgs[i];
        for (size_t k = 0; k < p->nincs; k++) {
            const pkg_include *pi = &p->incs[k];
            const include     *inc = pi->inc;
            char              *chain = NULL;
            if (is_db_include(inc->path)) {
                chain = xasprintf("%s → %s", p->rel, inc->path);
            } else {
                pkg *q = dep_of(t, pkgs, n, p, pi);
                if (q && q != p) {
                    bool *seen = xcalloc(n + 1, sizeof *seen);
                    seen[i] = true;
                    char *sub = chain_of(t, pkgs, n, q, seen);
                    if (sub) chain = xasprintf("%s → %s", p->rel, sub);
                    free(sub);
                    free(seen);
                }
            }
            if (!chain) continue;
            diags_add(d, pi->file->path, inc->line, inc->col, CODE_DB_IMPORT, "%s includes %c%s%c, which accesses a database (%s); %s", p->rel,
                      inc->delim, inc->path, inc->delim == '<' ? '>' : '"', chain, db_route);
            free(chain);
        }
    }
}
