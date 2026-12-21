#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <ctype.h>
#include <errno.h>
#include <stdlib.h>
#include <string.h>

/* A narrow C lexer: enough to find the top-level declarations of a file.
   Comments are dropped, preprocessor lines are dropped after their
   #include is recorded, and brackets must balance. What it rejects is a
   syntax error (TSP-002); the file then adds nothing to its package. */

typedef struct lexer {
    cfile      *f;
    const char *s;
    size_t      n, i;
    int         line;
    size_t      line_start;
    bool        bol; /* only blanks since the line began */
    size_t      capt, capi;
    size_t     *stack; size_t nstack, capstack;
    diags      *d;
} lexer;

static int col_of(const lexer *L, size_t at) { return (int)(at - L->line_start) + 1; }

static void adv(lexer *L) {
    if (L->s[L->i] == '\n') {
        L->line++;
        L->line_start = L->i + 1;
    }
    L->i++;
}

static bool fail(lexer *L, int line, int col, const char *msg) {
    diags_add(L->d, L->f->path, line, col, CODE_SYNTAX, "%s", msg);
    return false;
}

static void push_tok(lexer *L, int kind, size_t start, int line, int col) {
    cfile *f = L->f;
    if (f->ntoks == L->capt) {
        L->capt = L->capt ? L->capt * 2 : 256;
        f->toks = xrealloc(f->toks, L->capt * sizeof *f->toks);
    }
    f->toks[f->ntoks++] = (token){kind, L->s + start, L->i - start, line, col};
}

/* skip_block_comment: L->i is at the slash of a block comment opener. */
static bool skip_block_comment(lexer *L) {
    int line = L->line, col = col_of(L, L->i);
    adv(L);
    adv(L);
    while (L->i + 1 < L->n && !(L->s[L->i] == '*' && L->s[L->i + 1] == '/')) adv(L);
    if (L->i + 1 >= L->n) return fail(L, line, col, "comment not terminated");
    adv(L);
    adv(L);
    return true;
}

static void record_include(lexer *L) {
    char open = L->s[L->i];
    char close = open == '<' ? '>' : '"';
    size_t e = L->i + 1;
    while (e < L->n && L->s[e] != close && L->s[e] != '\n') e++;
    if (e >= L->n || L->s[e] != close) return; /* a macro include or a broken line: not read */
    cfile *f = L->f;
    if (f->nincs == L->capi) {
        L->capi = L->capi ? L->capi * 2 : 16;
        f->incs = xrealloc(f->incs, L->capi * sizeof *f->incs);
    }
    f->incs[f->nincs++] = (include){xstrndup(L->s + L->i + 1, e - L->i - 1), open, L->line, col_of(L, L->i)};
}

/* directive: L->i is at the '#' that starts a line. The logical line is
   dropped; an #include "x" or <x> is recorded first. */
static bool directive(lexer *L) {
    adv(L);
    while (L->i < L->n && (L->s[L->i] == ' ' || L->s[L->i] == '\t')) adv(L);
    size_t w = L->i;
    while (L->i < L->n && (isalnum((unsigned char)L->s[L->i]) || L->s[L->i] == '_')) adv(L);
    if (L->i - w == 7 && memcmp(L->s + w, "include", 7) == 0) {
        while (L->i < L->n && (L->s[L->i] == ' ' || L->s[L->i] == '\t')) adv(L);
        if (L->i < L->n && (L->s[L->i] == '<' || L->s[L->i] == '"')) record_include(L);
    }
    while (L->i < L->n && L->s[L->i] != '\n') {
        if (L->s[L->i] == '\\' && L->i + 1 < L->n && L->s[L->i + 1] == '\n') {
            adv(L);
            adv(L);
        } else if (L->s[L->i] == '\\' && L->i + 2 < L->n && L->s[L->i + 1] == '\r' && L->s[L->i + 2] == '\n') {
            adv(L);
            adv(L);
            adv(L);
        } else if (L->s[L->i] == '/' && L->i + 1 < L->n && L->s[L->i + 1] == '*') {
            if (!skip_block_comment(L)) return false;
        } else if (L->s[L->i] == '/' && L->i + 1 < L->n && L->s[L->i + 1] == '/') {
            while (L->i < L->n && L->s[L->i] != '\n') adv(L);
        } else {
            adv(L);
        }
    }
    return true;
}

static bool quoted(lexer *L, size_t start, int line, int col) {
    char q = L->s[L->i];
    adv(L);
    for (;;) {
        if (L->i >= L->n || L->s[L->i] == '\n')
            return fail(L, line, col, q == '"' ? "string literal not terminated" : "character literal not terminated");
        if (L->s[L->i] == '\\' && L->i + 1 < L->n) {
            adv(L);
            adv(L);
            continue;
        }
        if (L->s[L->i] == q) {
            adv(L);
            break;
        }
        adv(L);
    }
    push_tok(L, q == '"' ? T_STRING : T_CHAR, start, line, col);
    return true;
}

static const char *closer_of(char open) { return open == '(' ? ")" : open == '[' ? "]" : "}"; }

static bool bracket(lexer *L) {
    cfile *f = L->f;
    size_t idx = f->ntoks - 1;
    char   c = f->toks[idx].s[0];
    if (c == '(' || c == '[' || c == '{') {
        if (L->nstack == L->capstack) L->stack = xrealloc(L->stack, (L->capstack = L->capstack ? L->capstack * 2 : 64) * sizeof *L->stack);
        L->stack[L->nstack++] = idx;
        return true;
    }
    if (c != ')' && c != ']' && c != '}') return true;
    const token *t = &f->toks[idx];
    if (L->nstack == 0) {
        char msg[64];
        snprintf(msg, sizeof msg, "unexpected %c", c);
        return fail(L, t->line, t->col, msg);
    }
    const token *o = &f->toks[L->stack[L->nstack - 1]];
    if (closer_of(o->s[0])[0] != c) {
        char *msg = xasprintf("unexpected %c; the %c at line %d column %d is not closed", c, o->s[0], o->line, o->col);
        fail(L, t->line, t->col, msg);
        free(msg);
        return false;
    }
    L->nstack--;
    if (f->match) f->match[L->stack[L->nstack]] = idx;
    return true;
}

static bool is_string_prefix(const char *s, size_t n) {
    return (n == 1 && (s[0] == 'L' || s[0] == 'u' || s[0] == 'U')) || (n == 2 && s[0] == 'u' && s[1] == '8');
}

static bool lex(lexer *L) {
    while (L->i < L->n) {
        char c = L->s[L->i];
        char nx = L->i + 1 < L->n ? L->s[L->i + 1] : '\0';
        if (c == '\n') {
            adv(L);
            L->bol = true;
            continue;
        }
        if (c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v' || c == '\0') {
            adv(L);
            continue;
        }
        if (c == '/' && nx == '*') {
            if (!skip_block_comment(L)) return false;
            continue;
        }
        if (c == '/' && nx == '/') {
            while (L->i < L->n && L->s[L->i] != '\n') adv(L);
            continue;
        }
        if (c == '#' && L->bol) {
            if (!directive(L)) return false;
            continue;
        }
        if (c == '\\' && (nx == '\n' || nx == '\r')) { /* line splice */
            adv(L);
            if (L->s[L->i] == '\r') adv(L);
            if (L->i < L->n && L->s[L->i] == '\n') adv(L);
            continue;
        }
        L->bol = false;
        size_t start = L->i;
        int    line = L->line, col = col_of(L, L->i);
        if (isalpha((unsigned char)c) || c == '_') {
            while (L->i < L->n && (isalnum((unsigned char)L->s[L->i]) || L->s[L->i] == '_')) adv(L);
            if (L->i < L->n && (L->s[L->i] == '"' || L->s[L->i] == '\'') && is_string_prefix(L->s + start, L->i - start)) {
                if (!quoted(L, start, line, col)) return false;
                continue;
            }
            push_tok(L, T_IDENT, start, line, col);
            continue;
        }
        if (isdigit((unsigned char)c) || (c == '.' && isdigit((unsigned char)nx))) {
            while (L->i < L->n) {
                char k = L->s[L->i];
                char p = L->s[L->i - 1];
                if (isalnum((unsigned char)k) || k == '_' || k == '.' || k == '\'' ||
                    ((k == '+' || k == '-') && (p == 'e' || p == 'E' || p == 'p' || p == 'P')))
                    adv(L);
                else
                    break;
            }
            push_tok(L, T_NUMBER, start, line, col);
            continue;
        }
        if (c == '"' || c == '\'') {
            if (!quoted(L, start, line, col)) return false;
            continue;
        }
        adv(L);
        if (c == '-' && nx == '>') adv(L);
        push_tok(L, T_PUNCT, start, line, col);
        if (!bracket(L)) return false;
    }
    if (L->nstack) {
        const token *o = &L->f->toks[L->stack[L->nstack - 1]];
        char msg[64];
        snprintf(msg, sizeof msg, "%c is never closed by %s", o->s[0], closer_of(o->s[0]));
        return fail(L, o->line, o->col, msg);
    }
    return true;
}

cfile *cfile_load(const char *path, diags *d) {
    cfile *f = xcalloc(1, sizeof *f);
    f->path = xstrdup(path);
    const char *slash = strrchr(path, '/');
    f->name = xstrdup(slash ? slash + 1 : path);
    f->is_header = has_suffix(f->name, ".h");
    f->src = read_file(path, &f->len);
    if (!f->src) {
        diags_add(d, path, 0, 0, CODE_READ, "open %s: %s", path, strerror(errno));
        return f;
    }
    lexer L = {.f = f, .s = f->src, .n = f->len, .line = 1, .bol = true, .d = d};
    /* match is sized after lexing; a first pass counts the tokens */
    bool ok = lex(&L);
    if (ok) {
        f->match = xcalloc(f->ntoks + 1, sizeof *f->match);
        /* second pass to fill match: re-run the bracket walk over the tokens */
        size_t *st = xmalloc((f->ntoks + 1) * sizeof *st);
        size_t  ns = 0;
        for (size_t i = 0; i < f->ntoks; i++) {
            if (f->toks[i].kind != T_PUNCT) continue;
            char c = f->toks[i].s[0];
            if (c == '(' || c == '[' || c == '{') st[ns++] = i;
            else if (c == ')' || c == ']' || c == '}') f->match[st[--ns]] = i;
        }
        free(st);
    }
    free(L.stack);
    f->ok = ok;
    return f;
}

void cfile_free(cfile *f) {
    if (!f) return;
    for (size_t i = 0; i < f->nincs; i++) free(f->incs[i].path);
    free(f->incs);
    free(f->toks);
    free(f->match);
    free(f->src);
    free(f->name);
    free(f->path);
    free(f);
}

bool tok_is(const token *t, const char *s) {
    size_t n = strlen(s);
    return t->len == n && memcmp(t->s, s, n) == 0;
}

char *tok_str(const token *t) { return xstrndup(t->s, t->len); }
