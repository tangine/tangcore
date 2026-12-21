#define _GNU_SOURCE
#include "tangdown.h"

#include <dirent.h>
#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>

/* The folder walk: every folder with .c files is a package, read with its
   .h files. Hidden entries, testdata/ folders, .md notes and test_*.c /
   test_*.h files (the tangine/c and tangstd/c test convention) are
   ignored. In std code an interface.yaml anywhere is read (TSV-013). */

typedef struct pkgvec { pkg **v; size_t n, cap; } pkgvec;

static int cmp_str(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }

static bool is_source(const char *name) {
    return (has_suffix(name, ".c") || has_suffix(name, ".h")) && !has_prefix(name, "test_");
}

static void walk(const target *t, const char *dir, const char *rel, pkgvec *pkgs, diags *d) {
    DIR *dp = opendir(dir);
    if (!dp) {
        diags_add(d, dir, 0, 0, CODE_READ, "open %s: %s", dir, strerror(errno));
        return;
    }
    strvec names = {0};
    struct dirent *de;
    while ((de = readdir(dp)))
        if (de->d_name[0] != '.') strvec_push(&names, xstrdup(de->d_name));
    closedir(dp);
    if (names.n) qsort(names.v, names.n, sizeof *names.v, cmp_str);
    strvec subdirs = {0}, sources = {0};
    bool   has_c = false;
    for (size_t i = 0; i < names.n; i++) {
        const char *name = names.v[i];
        char       *full = path_join(dir, name);
        struct stat st;
        bool        is_dir = lstat(full, &st) == 0 && S_ISDIR(st.st_mode);
        if (is_dir && strcmp(name, "testdata") != 0) {
            strvec_push(&subdirs, xstrdup(name));
        } else if (!is_dir && strcmp(name, "interface.yaml") == 0 && t->std) {
            db_contract(full, d);
        } else if (!is_dir && is_source(name)) {
            strvec_push(&sources, xstrdup(full));
            if (has_suffix(name, ".c")) has_c = true;
        }
        free(full);
    }
    if (has_c) {
        pkg *p = xcalloc(1, sizeof *p);
        p->dir = xstrdup(dir);
        p->rel = xstrdup(*rel ? rel : ".");
        const char *slash = strrchr(*rel ? rel : t->root_abs, '/');
        p->base = xstrdup(slash ? slash + 1 : (*rel ? rel : t->root_abs));
        p->files = xcalloc(sources.n, sizeof *p->files);
        for (size_t i = 0; i < sources.n; i++) p->files[p->nfiles++] = cfile_load(sources.v[i], d);
        if (pkgs->n == pkgs->cap) pkgs->v = xrealloc(pkgs->v, (pkgs->cap = pkgs->cap ? pkgs->cap * 2 : 16) * sizeof *pkgs->v);
        pkgs->v[pkgs->n++] = p;
    }
    for (size_t i = 0; i < subdirs.n; i++) {
        char *sub = path_join(dir, subdirs.v[i]);
        char *subrel = *rel ? xasprintf("%s/%s", rel, subdirs.v[i]) : xstrdup(subdirs.v[i]);
        walk(t, sub, subrel, pkgs, d);
        free(sub);
        free(subrel);
    }
    strvec_free(&names);
    strvec_free(&subdirs);
    strvec_free(&sources);
}

/* public_header loads include/<name>/<base>.h of the std manifest folder
   for package p (tangstd/c keeps a package's public header there). */
static void public_header(const target *t, pkg *p, diags *d) {
    char *path = xasprintf("%s/include/%s/%s.h", t->marker_dir, t->marker_name, p->base);
    struct stat st;
    if (stat(path, &st) == 0 && S_ISREG(st.st_mode)) {
        size_t rl = strlen(t->root_abs);
        char  *shown = strncmp(path, t->root_abs, rl) == 0 && path[rl] == '/' ? path_join(t->root, path + rl + 1) : xstrdup(path);
        p->public_header = cfile_load(shown, d);
        free(shown);
    }
    free(path);
}

static void add_includes(pkg *p, cfile *f) {
    if (!f || !f->ok) return;
    p->incs = xrealloc(p->incs, (p->nincs + f->nincs + 1) * sizeof *p->incs);
    for (size_t i = 0; i < f->nincs; i++) p->incs[p->nincs++] = (pkg_include){&f->incs[i], f};
}

void check_custom(const char *root, diags *d) {
    target t;
    find_target(root, &t);
    pkgvec pkgs = {0};
    walk(&t, root, "", &pkgs, d);
    for (size_t i = 0; i < pkgs.n; i++) {
        pkg *p = pkgs.v[i];
        if (t.std) public_header(&t, p, d);
        for (size_t k = 0; k < p->nfiles; k++) add_includes(p, p->files[k]);
        add_includes(p, p->public_header);
        check_package(&t, p, d);
    }
    if (t.std) db_import_diags(&t, pkgs.v, pkgs.n, d);
    for (size_t i = 0; i < pkgs.n; i++) {
        pkg *p = pkgs.v[i];
        for (size_t k = 0; k < p->nfiles; k++) cfile_free(p->files[k]);
        cfile_free(p->public_header);
        free(p->files);
        free(p->incs);
        free(p->dir);
        free(p->rel);
        free(p->base);
        free(p);
    }
    free(pkgs.v);
    target_free(&t);
}
