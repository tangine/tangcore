#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <stdarg.h>
#include <stdlib.h>
#include <string.h>

void diags_add(diags *d, const char *file, int line, int col, const char *code, const char *fmt, ...) {
    va_list ap;
    va_start(ap, fmt);
    int n = vsnprintf(NULL, 0, fmt, ap);
    va_end(ap);
    char *msg = xmalloc(n < 0 ? 1 : (size_t)n + 1);
    va_start(ap, fmt);
    vsnprintf(msg, n < 0 ? 1 : (size_t)n + 1, fmt, ap);
    va_end(ap);
    if (d->n == d->cap) d->v = xrealloc(d->v, (d->cap = d->cap ? d->cap * 2 : 16) * sizeof *d->v);
    d->v[d->n++] = (diag){xstrdup(file), line, col, code, msg};
}

static int cmp_int(int a, int b) { return (a > b) - (a < b); }

/* Order: file, line, column, code, then message (the brief's tie-break). */
static int cmp_diag(const void *pa, const void *pb) {
    const diag *a = pa, *b = pb;
    int c = strcmp(a->file, b->file);
    if (!c) c = cmp_int(a->line, b->line);
    if (!c) c = cmp_int(a->col, b->col);
    if (!c) c = strcmp(a->code, b->code);
    if (!c) c = strcmp(a->msg, b->msg);
    return c;
}

void diags_sort(diags *d) {
    if (d->n > 1) qsort(d->v, d->n, sizeof *d->v, cmp_diag);
}

/* The level follows the kind letter of TS<P|V|L>-NNN: P and V check, L lint. */
const char *code_level(const char *code) { return code[2] == 'L' ? "lint" : "check"; }

void diag_print(FILE *w, const diag *x) {
    fprintf(w, "%s:%d:%d: %s [%s]: %s\n", x->file, x->line, x->col, x->code, code_level(x->code), x->msg);
}

void diags_free(diags *d) {
    for (size_t i = 0; i < d->n; i++) {
        free(d->v[i].file);
        free(d->v[i].msg);
    }
    free(d->v);
    d->v = NULL;
    d->n = d->cap = 0;
}
