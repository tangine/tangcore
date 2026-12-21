#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <ctype.h>
#include <stdlib.h>
#include <string.h>

/* The top-level declarations of a lexed .c file: function definitions
   (name, linkage, rule/do shape from the signature) and object
   definitions (name, linkage, whether it is a tangine_registry or a
   tangine_func_entry array, its initializer tokens). Prototypes, typedefs
   and extern declarations define nothing and are skipped. */

static bool is_punct(const token *t, char c) { return t->kind == T_PUNCT && t->len == 1 && t->s[0] == c; }

static bool is_opener(const token *t) { return is_punct(t, '(') || is_punct(t, '[') || is_punct(t, '{'); }

static bool word_in(const token *t, const char *const *words) {
    if (t->kind != T_IDENT) return false;
    for (size_t i = 0; words[i]; i++)
        if (tok_is(t, words[i])) return true;
    return false;
}

static const char *const attr_words[] = {"__attribute__", "__attribute", "__declspec", "__asm__", "__asm", "asm",
                                         "_Alignas", "alignas", NULL};
static const char *const storage_words[] = {"static", "extern", "inline", "__inline", "__inline__", "_Noreturn",
                                            "_Thread_local", "thread_local", "register", "__extension__", NULL};
static const char *const drop_quals[] = {"restrict", "__restrict", "__restrict__", NULL};
static const char *const type_words[] = {"void", "char", "short", "int", "long", "float", "double", "signed",
                                         "unsigned", "_Bool", "bool", "_Complex", "struct", "union", "enum",
                                         "const", "volatile", "restrict", "__restrict", "__restrict__", NULL};
static const char *const tag_words[] = {"struct", "union", "enum", NULL};
static const char *const qual_words[] = {"const", "volatile", NULL};

/* next_item: the index after the item at i (a bracket group is one item). */
static size_t next_item(const cfile *f, size_t i) { return is_opener(&f->toks[i]) ? f->match[i] + 1 : i + 1; }

/* type_string joins the type tokens [from, to) without blanks except
   between two words; attributes, storage classes and restrict are left
   out. strip_name drops a trailing parameter name. */
static char *type_string(const cfile *f, size_t from, size_t to, bool strip_name) {
    size_t *idx = xmalloc((to - from + 1) * sizeof *idx);
    size_t  n = 0;
    for (size_t i = from; i < to;) {
        const token *t = &f->toks[i];
        if (word_in(t, attr_words)) {
            i++;
            if (i < to && is_punct(&f->toks[i], '(')) i = f->match[i] + 1;
            continue;
        }
        if (word_in(t, storage_words) || word_in(t, drop_quals)) {
            i++;
            continue;
        }
        if (is_punct(t, '[') && i + 1 < to && is_punct(&f->toks[i + 1], '[')) { /* [[attribute]] */
            i = f->match[i] + 1;
            continue;
        }
        idx[n++] = i++;
    }
    if (strip_name && n >= 2) {
        const token *last = &f->toks[idx[n - 1]];
        const token *prev = &f->toks[idx[n - 2]];
        bool typed = false;
        for (size_t k = 0; k + 1 < n; k++)
            if (!word_in(&f->toks[idx[k]], qual_words)) typed = true;
        if (last->kind == T_IDENT && !word_in(last, type_words) && !word_in(prev, tag_words) && typed) n--;
    }
    size_t len = 1;
    for (size_t k = 0; k < n; k++) len += f->toks[idx[k]].len + 1;
    char *s = xmalloc(len);
    size_t o = 0;
    for (size_t k = 0; k < n; k++) {
        const token *t = &f->toks[idx[k]];
        if (k && t->kind != T_PUNCT && f->toks[idx[k - 1]].kind != T_PUNCT) s[o++] = ' ';
        memcpy(s + o, t->s, t->len);
        o += t->len;
    }
    s[o] = '\0';
    free(idx);
    return s;
}

static const char *const rule_params[] = {"tangine_context*", "tangine_spec*const*", "size_t", "void*", "double*", "void**"};
static const char *const bool_params[] = {"tangine_context*", "tangine_spec*const*", "size_t", "void*", "bool*", "void**"};
static const char *const bool_params2[] = {"tangine_context*", "tangine_spec*const*", "size_t", "void*", "_Bool*", "void**"};

static bool params_are(char **ps, size_t n, const char *const *want, size_t nwant) {
    if (n != nwant) return false;
    for (size_t i = 0; i < n; i++)
        if (strcmp(ps[i], want[i]) != 0) return false;
    return true;
}

/* shape_of gives the kind of a function from its signature: the
   tangine_verdict_func and tangine_do_func types of tangine.h, or the old
   bool rule (tangine_rule_func), which a tangine_func_entry cannot hold. */
static int shape_of(const cfile *f, size_t ret_from, size_t ret_to, size_t open, size_t close) {
    char  *ret = type_string(f, ret_from, ret_to, false);
    char **ps = xcalloc(close - open + 1, sizeof *ps);
    size_t n = 0;
    size_t start = open + 1;
    for (size_t i = open + 1; i <= close;) {
        if (i == close || is_punct(&f->toks[i], ',')) {
            if (i > start) ps[n++] = type_string(f, start, i, true);
            start = i + 1;
            i++;
            continue;
        }
        i = next_item(f, i);
    }
    if (n == 1 && strcmp(ps[0], "void") == 0) {
        free(ps[0]);
        n = 0;
    }
    int shape = SHAPE_NONE;
    if (strcmp(ret, "tangine_status") == 0 && params_are(ps, n, rule_params, 6)) shape = SHAPE_RULE;
    else if (strcmp(ret, "tangine_status") == 0 && (params_are(ps, n, bool_params, 6) || params_are(ps, n, bool_params2, 6)))
        shape = SHAPE_BOOL_RULE;
    else if (strcmp(ret, "tangine_error*") == 0 && params_are(ps, n, rule_params, 4)) shape = SHAPE_DO;
    for (size_t i = 0; i < n; i++) free(ps[i]);
    free(ps);
    free(ret);
    return shape;
}

static bool has_word(const cfile *f, size_t from, size_t to, const char *w) {
    for (size_t i = from; i < to; i = next_item(f, i))
        if (f->toks[i].kind == T_IDENT && tok_is(&f->toks[i], w)) return true;
    return false;
}

/* add_func records the definition whose head is [s, b) and body b..e. */
static void add_func(cfile *f, size_t s, size_t b, size_t e, cdecls *out) {
    size_t open = 0, name = 0;
    bool   found = false;
    for (size_t i = s; i < b;) {
        const token *t = &f->toks[i];
        if (is_punct(t, '(') && i > s && f->toks[i - 1].kind == T_IDENT && !word_in(&f->toks[i - 1], attr_words)) {
            open = i;
            name = i - 1;
            found = true;
            break;
        }
        i = next_item(f, i);
    }
    if (!found) return;
    if (out->nfuncs == out->capf) out->funcs = xrealloc(out->funcs, (out->capf = out->capf ? out->capf * 2 : 32) * sizeof *out->funcs);
    out->funcs[out->nfuncs++] = (cfunc){
        .name = tok_str(&f->toks[name]),
        .file = f,
        .line = f->toks[name].line,
        .col = f->toks[name].col,
        .is_static = has_word(f, s, name, "static"),
        .shape = shape_of(f, s, name, open, f->match[open]),
        .body_start = b,
        .body_end = e,
    };
}

static void add_obj(cdecls *out, cobj o) {
    if (out->nobjs == out->capo) out->objs = xrealloc(out->objs, (out->capo = out->capo ? out->capo * 2 : 32) * sizeof *out->objs);
    out->objs[out->nobjs++] = o;
}

/* add_decl reads the declaration [s, e) (its ';' at e). */
static void add_decl(cfile *f, size_t s, size_t e, cdecls *out) {
    if (s >= e) return;
    if (has_word(f, s, e, "typedef") || tok_is(&f->toks[s], "_Static_assert") || tok_is(&f->toks[s], "static_assert")) return;
    bool   has_eq = false;
    for (size_t i = s; i < e; i = next_item(f, i))
        if (is_punct(&f->toks[i], '=')) has_eq = true;
    if (has_word(f, s, e, "extern") && !has_eq) return;
    size_t spec_end = 0; /* the specifiers: [s, spec_end) of the first declarator */
    bool   first = true;
    bool   is_static = false, spec_registry = false, spec_entry = false;
    for (size_t ss = s; ss < e;) {
        size_t se = ss;
        while (se < e && !is_punct(&f->toks[se], ',')) se = next_item(f, se);
        size_t eq = se;
        for (size_t i = ss; i < se; i = next_item(f, i))
            if (is_punct(&f->toks[i], '=')) { eq = i; break; }
        /* the declarator name */
        size_t name = 0;
        bool   found = false, brackets = false, pointer = false, paren = false;
        size_t last = 0;
        bool   have_last = false;
        for (size_t i = ss; i < eq;) {
            const token *t = &f->toks[i];
            if (word_in(t, attr_words)) {
                i++;
                if (i < eq && is_punct(&f->toks[i], '(')) i = f->match[i] + 1;
                continue;
            }
            if (is_punct(t, '(')) {
                paren = true;
                if (i + 1 < eq && is_punct(&f->toks[i + 1], '*')) { /* (*fp)(...) */
                    for (size_t k = i + 1; k < f->match[i]; k++)
                        if (f->toks[k].kind == T_IDENT && !word_in(&f->toks[k], qual_words)) {
                            name = k;
                            found = true;
                            break;
                        }
                    pointer = true;
                    break;
                }
                found = false; /* a prototype: declares, defines nothing */
                have_last = false;
                break;
            }
            if (is_punct(t, '*')) pointer = true;
            if (is_punct(t, '[') && !(i + 1 < eq && is_punct(&f->toks[i + 1], '['))) brackets = true;
            else if (!is_punct(t, '[')) brackets = false;
            if (!is_punct(t, '[')) {
                last = i;
                have_last = true;
            }
            i = next_item(f, i);
        }
        if (!found && !paren && have_last) {
            const token *t = &f->toks[last];
            if (t->kind == T_IDENT && !word_in(t, type_words) && !word_in(t, storage_words) &&
                !(last > ss && word_in(&f->toks[last - 1], tag_words)) && (!first || last > ss)) {
                name = last;
                found = true;
            }
        }
        if (first) {
            spec_end = found ? name : eq;
            is_static = has_word(f, s, spec_end, "static");
            for (size_t i = s; i < spec_end; i = next_item(f, i)) {
                if (tok_is(&f->toks[i], "tangine_registry")) spec_registry = true;
                if (tok_is(&f->toks[i], "tangine_func_entry")) spec_entry = true;
            }
            /* a '*' in the specifier part belongs to the first declarator */
            first = false;
        }
        if (found) {
            add_obj(out, (cobj){
                .name = tok_str(&f->toks[name]),
                .file = f,
                .line = f->toks[name].line,
                .col = f->toks[name].col,
                .is_static = is_static,
                .is_registry = spec_registry && !pointer && !paren && !brackets,
                .is_entries = spec_entry && !pointer && !paren && brackets,
                .has_init = eq < se,
                .init_start = eq < se ? eq + 1 : se,
                .init_end = se,
            });
        }
        ss = se + 1;
    }
}

void parse_file(cfile *f, cdecls *out) {
    if (!f->ok || f->is_header) return;
    size_t linkage = 0; /* open extern "C" { blocks */
    size_t s = 0;
    for (size_t i = 0; i < f->ntoks;) {
        const token *t = &f->toks[i];
        if (is_punct(t, ';')) {
            add_decl(f, s, i, out);
            s = ++i;
            continue;
        }
        if (is_punct(t, '}') && linkage && i == s) {
            linkage--;
            s = ++i;
            continue;
        }
        if (is_punct(t, '{')) {
            if (i == s + 2 && tok_is(&f->toks[s], "extern") && f->toks[s + 1].kind == T_STRING) {
                linkage++;
                s = ++i;
                continue;
            }
            bool has_eq = false;
            for (size_t k = s; k < i; k = next_item(f, k))
                if (is_punct(&f->toks[k], '=')) has_eq = true;
            if (i > s && is_punct(&f->toks[i - 1], ')') && !has_eq) {
                size_t e = f->match[i];
                add_func(f, s, i, e, out);
                s = i = e + 1;
                continue;
            }
        }
        i = next_item(f, i);
    }
}

void cdecls_free(cdecls *c) {
    for (size_t i = 0; i < c->nfuncs; i++) free(c->funcs[i].name);
    for (size_t i = 0; i < c->nobjs; i++) free(c->objs[i].name);
    free(c->funcs);
    free(c->objs);
    memset(c, 0, sizeof *c);
}

static int hexval(char c) {
    if (c >= '0' && c <= '9') return c - '0';
    if (c >= 'a' && c <= 'f') return c - 'a' + 10;
    if (c >= 'A' && c <= 'F') return c - 'A' + 10;
    return -1;
}

char *decode_strings(const token *toks, size_t i, size_t end) {
    if (i >= end) return NULL;
    size_t cap = 1;
    for (size_t k = i; k < end; k++) {
        if (toks[k].kind != T_STRING) return NULL;
        if (toks[k].s[0] != '"' && !(toks[k].len > 2 && toks[k].s[0] == 'u' && toks[k].s[1] == '8')) return NULL;
        cap += toks[k].len;
    }
    char  *out = xmalloc(cap);
    size_t o = 0;
    for (size_t k = i; k < end; k++) {
        const char *s = toks[k].s;
        size_t      n = toks[k].len;
        size_t      j = 0;
        while (s[j] != '"') j++;
        j++;
        while (j < n - 1) {
            char c = s[j++];
            if (c != '\\') {
                out[o++] = c;
                continue;
            }
            c = s[j++];
            switch (c) {
            case 'n': out[o++] = '\n'; break;
            case 't': out[o++] = '\t'; break;
            case 'r': out[o++] = '\r'; break;
            case 'a': out[o++] = '\a'; break;
            case 'b': out[o++] = '\b'; break;
            case 'f': out[o++] = '\f'; break;
            case 'v': out[o++] = '\v'; break;
            case 'x': {
                int v = 0;
                while (j < n - 1 && hexval(s[j]) >= 0) v = v * 16 + hexval(s[j++]);
                out[o++] = (char)v;
                break;
            }
            default:
                if (c >= '0' && c <= '7') {
                    int v = c - '0';
                    for (int d = 0; d < 2 && j < n - 1 && s[j] >= '0' && s[j] <= '7'; d++) v = v * 8 + (s[j++] - '0');
                    out[o++] = (char)v;
                } else {
                    out[o++] = c; /* \\ \" \' \? */
                }
            }
        }
    }
    out[o] = '\0';
    return out;
}
