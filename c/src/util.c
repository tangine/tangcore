#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <errno.h>
#include <stdarg.h>
#include <stdlib.h>
#include <string.h>

/* An allocation failure is a tangdown bug class of its own: internal error, exit 3. */
static void out_of_memory(void) {
    fputs("tangdown: internal error (please report this bug): out of memory\n", stderr);
    exit(3);
}

void *xmalloc(size_t n) {
    void *p = malloc(n ? n : 1);
    if (!p) out_of_memory();
    return p;
}

void *xcalloc(size_t n, size_t size) {
    void *p = calloc(n ? n : 1, size ? size : 1);
    if (!p) out_of_memory();
    return p;
}

void *xrealloc(void *p, size_t n) {
    void *q = realloc(p, n ? n : 1);
    if (!q) out_of_memory();
    return q;
}

char *xstrdup(const char *s) { return xstrndup(s, strlen(s)); }

char *xstrndup(const char *s, size_t n) {
    char *p = xmalloc(n + 1);
    memcpy(p, s, n);
    p[n] = '\0';
    return p;
}

char *xasprintf(const char *fmt, ...) {
    va_list ap;
    va_start(ap, fmt);
    int n = vsnprintf(NULL, 0, fmt, ap);
    va_end(ap);
    if (n < 0) out_of_memory();
    char *s = xmalloc((size_t)n + 1);
    va_start(ap, fmt);
    vsnprintf(s, (size_t)n + 1, fmt, ap);
    va_end(ap);
    return s;
}

/* path_join joins like Go filepath.Join for the cases the walk needs:
   "." + b is b, a trailing slash of a is not doubled. */
char *path_join(const char *a, const char *b) {
    if (strcmp(a, ".") == 0 || !*a) return xstrdup(b);
    size_t n = strlen(a);
    if (a[n - 1] == '/') return xasprintf("%s%s", a, b);
    return xasprintf("%s/%s", a, b);
}

/* path_clean resolves "." and ".." elements of a slash path lexically. */
char *path_clean(const char *p) {
    bool   abs = p[0] == '/';
    char  *buf = xstrdup(p);
    char **parts = xcalloc(strlen(p) + 1, sizeof *parts);
    size_t n = 0;
    for (char *save = NULL, *s = strtok_r(buf, "/", &save); s; s = strtok_r(NULL, "/", &save)) {
        if (strcmp(s, ".") == 0) continue;
        if (strcmp(s, "..") == 0 && n > 0 && strcmp(parts[n - 1], "..") != 0) { n--; continue; }
        if (strcmp(s, "..") == 0 && abs) continue;
        parts[n++] = s;
    }
    size_t len = 2;
    for (size_t i = 0; i < n; i++) len += strlen(parts[i]) + 1;
    char *out = xmalloc(len);
    out[0] = '\0';
    if (abs) strcat(out, "/");
    for (size_t i = 0; i < n; i++) {
        if (i) strcat(out, "/");
        strcat(out, parts[i]);
    }
    if (!*out) strcat(out, ".");
    free(parts);
    free(buf);
    return out;
}

bool has_suffix(const char *s, const char *suffix) {
    size_t a = strlen(s), b = strlen(suffix);
    return a >= b && memcmp(s + a - b, suffix, b) == 0;
}

bool has_prefix(const char *s, const char *prefix) { return strncmp(s, prefix, strlen(prefix)) == 0; }

char *read_file(const char *path, size_t *len) {
    FILE *f = fopen(path, "rb");
    if (!f) return NULL;
    size_t cap = 4096, n = 0;
    char  *s = xmalloc(cap);
    for (;;) {
        if (n + 1 >= cap) s = xrealloc(s, cap *= 2);
        size_t k = fread(s + n, 1, cap - n - 1, f);
        n += k;
        if (k == 0) break;
    }
    int bad = ferror(f);
    int saved = errno;
    fclose(f);
    if (bad) {
        free(s);
        errno = saved ? saved : EIO;
        return NULL;
    }
    s[n] = '\0';
    if (len) *len = n;
    return s;
}

void strvec_push(strvec *s, char *owned) {
    if (s->n == s->cap) s->v = xrealloc(s->v, (s->cap = s->cap ? s->cap * 2 : 8) * sizeof *s->v);
    s->v[s->n++] = owned;
}

void strvec_free(strvec *s) {
    for (size_t i = 0; i < s->n; i++) free(s->v[i]);
    free(s->v);
    s->v = NULL;
    s->n = s->cap = 0;
}
