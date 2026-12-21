#define _POSIX_C_SOURCE 200809L
#include "tangdown.h"

#include <ctype.h>
#include <stdlib.h>
#include <string.h>

#include <tangine/tangine.h>

/* The function contract rules of one package (a folder with .c files):
   TSV-006 duplicate definitions, TSV-007 … TSV-010 the tangine_registry,
   and for custom code TSV-011 I/O. */

static bool is_punct(const token *t, char c) { return t->kind == T_PUNCT && t->len == 1 && t->s[0] == c; }

static bool is_opener(const token *t) { return is_punct(t, '(') || is_punct(t, '[') || is_punct(t, '{'); }

static size_t next_item(const cfile *f, size_t i) { return is_opener(&f->toks[i]) ? f->match[i] + 1 : i + 1; }

/* --- TSV-006 --- */

typedef struct def {
    const char *name;
    cfile      *file;
    size_t      file_idx;
    int         line, col;
    bool        is_static;
} def;

static int cmp_def(const void *pa, const void *pb) {
    const def *a = pa, *b = pb;
    if (a->file_idx != b->file_idx) return a->file_idx < b->file_idx ? -1 : 1;
    if (a->line != b->line) return a->line < b->line ? -1 : 1;
    return (a->col > b->col) - (a->col < b->col);
}

static size_t file_index(const pkg *p, const cfile *f) {
    for (size_t i = 0; i < p->nfiles; i++)
        if (p->files[i] == f) return i;
    return p->nfiles;
}

/* duplicates reports a name defined again: across the package's files
   when both have external linkage, within one file always. The first
   definition is kept. */
static void duplicates(const pkg *p, const cdecls *c, diags *d) {
    size_t n = c->nfuncs + c->nobjs;
    def   *v = xcalloc(n, sizeof *v);
    size_t k = 0;
    for (size_t i = 0; i < c->nfuncs; i++) {
        const cfunc *fn = &c->funcs[i];
        v[k++] = (def){fn->name, fn->file, file_index(p, fn->file), fn->line, fn->col, fn->is_static};
    }
    for (size_t i = 0; i < c->nobjs; i++) {
        const cobj *o = &c->objs[i];
        v[k++] = (def){o->name, o->file, file_index(p, o->file), o->line, o->col, o->is_static};
    }
    qsort(v, n, sizeof *v, cmp_def);
    for (size_t j = 0; j < n; j++) {
        for (size_t i = 0; i < j; i++) {
            if (strcmp(v[i].name, v[j].name) != 0) continue;
            if (v[i].file != v[j].file && (v[i].is_static || v[j].is_static)) continue;
            diags_add(d, v[j].file->path, v[j].line, v[j].col, CODE_DUPLICATE, "%s is defined again in %s; first defined at %s:%d:%d",
                      v[j].name, p->rel, v[i].file->path, v[i].line, v[i].col);
            break;
        }
    }
    free(v);
}

/* --- TSV-007 … TSV-010 --- */

enum { SLOT_NONE, SLOT_IDENT, SLOT_OTHER };

typedef struct entry {
    char         *name;       /* NULL: unreadable */
    const token  *at;         /* the name literal, else the entry's '{' */
    int           slot[2];    /* rule, do_fn */
    char         *ident[2];
    bool          unreadable; /* name known, the rest not (TSV-007) */
    bool          usage_ok;   /* usage is a string literal or NULL */
    char         *usage;
} entry;

typedef struct reader {
    const pkg   *p;
    const cdecls *c;
    diags       *d;
    const char  *reg;   /* registry name */
    bool         known; /* every registered name is known */
    entry       *v;
    size_t       n;
} reader;

/* split_commas gives the comma-separated items of the group whose opener
   is at open: starts[i], ends[i]. An empty last item (trailing comma) is
   dropped. */
static size_t split_commas(const cfile *f, size_t open, size_t **starts, size_t **ends) {
    size_t close = f->match[open];
    size_t cap = close - open + 1;
    *starts = xmalloc(cap * sizeof **starts);
    *ends = xmalloc(cap * sizeof **ends);
    size_t n = 0, s = open + 1;
    for (size_t i = open + 1; i <= close;) {
        if (i == close || is_punct(&f->toks[i], ',')) {
            if (i > s || (i < close)) {
                (*starts)[n] = s;
                (*ends)[n] = i;
                n++;
            }
            s = i + 1;
            i++;
            continue;
        }
        i = next_item(f, i);
    }
    if (n && (*starts)[n - 1] == (*ends)[n - 1]) n--;
    return n;
}

static bool is_null(const cfile *f, size_t s, size_t e) {
    return e == s + 1 && (tok_is(&f->toks[s], "NULL") || tok_is(&f->toks[s], "0"));
}

static const char *const entry_fields[] = {"name", "rule", "do_fn", "usage"};

/* read_entry reads one element {name, rule, do_fn, usage} (positional or
   designated) of the entries array of file f. */
static void read_entry(reader *r, const cfile *f, size_t s, size_t e, size_t number) {
    entry en = {0};
    en.at = &f->toks[s];
    en.usage_ok = true;
    if (!(is_punct(&f->toks[s], '{') && f->match[s] + 1 == e)) {
        diags_add(r->d, f->path, en.at->line, en.at->col, CODE_FUNCS_LITERAL,
                  "entry %zu of %s is not a tangine_func_entry literal {name, rule, do_fn, usage}, so its name cannot be read",
                  number, r->reg);
        r->known = false;
        return;
    }
    size_t *fs, *fe;
    size_t  nf = split_commas(f, s, &fs, &fe);
    size_t  from[4] = {0}, to[4] = {0};
    bool    set[4] = {false};
    char   *bad = NULL;
    for (size_t i = 0, pos = 0; i < nf && !bad; i++) {
        size_t a = fs[i], b = fe[i];
        size_t field = pos;
        if (a + 2 < b && is_punct(&f->toks[a], '.') && f->toks[a + 1].kind == T_IDENT && is_punct(&f->toks[a + 2], '=')) {
            field = 4;
            for (size_t k = 0; k < 4; k++)
                if (tok_is(&f->toks[a + 1], entry_fields[k])) field = k;
            if (field == 4) {
                char *fname = tok_str(&f->toks[a + 1]);
                bad = xasprintf("has the unknown field .%s; a tangine_func_entry has name, rule, do_fn and usage", fname);
                free(fname);
                break;
            }
            a += 3;
        }
        if (field >= 4) {
            bad = xstrdup("has more than the four fields name, rule, do_fn and usage");
            break;
        }
        from[field] = a;
        to[field] = b;
        set[field] = true;
        pos = field + 1;
    }
    free(fs);
    free(fe);
    if (set[0]) en.name = decode_strings(f->toks, from[0], to[0]);
    if (set[0] && en.name) en.at = &f->toks[from[0]];
    if (!en.name) {
        diags_add(r->d, f->path, en.at->line, en.at->col, CODE_FUNCS_LITERAL,
                  "entry %zu of %s %s, so its name cannot be read", number, r->reg,
                  bad ? bad : "has a name that is not a string literal");
        free(bad);
        r->known = false;
        return;
    }
    if (bad) {
        diags_add(r->d, f->path, en.at->line, en.at->col, CODE_FUNCS_LITERAL, "Funcs entry %s %s", en.name, bad);
        free(bad);
        en.usage_ok = false;
        en.unreadable = true;
    } else {
        for (int k = 0; k < 2; k++) {
            size_t a = from[k + 1], b = to[k + 1];
            if (!set[k + 1] || a == b || is_null(f, a, b)) continue;
            if (b == a + 2 && is_punct(&f->toks[a], '&')) a++;
            if (b == a + 1 && f->toks[a].kind == T_IDENT) {
                en.slot[k] = SLOT_IDENT;
                en.ident[k] = tok_str(&f->toks[a]);
            } else {
                en.slot[k] = SLOT_OTHER;
            }
        }
        if (set[3] && from[3] < to[3] && !is_null(f, from[3], to[3])) {
            en.usage = decode_strings(f->toks, from[3], to[3]);
            if (!en.usage) {
                diags_add(r->d, f->path, en.at->line, en.at->col, CODE_FUNCS_LITERAL,
                          "Funcs entry %s has a usage that is not a string literal", en.name);
                en.usage_ok = false;
            }
        }
    }
    if (!en.usage) en.usage = xstrdup("");
    r->v = xrealloc(r->v, (r->n + 1) * sizeof *r->v);
    r->v[r->n++] = en;
}

/* sizeof_count reports whether [s, e) counts the elements of array x:
   sizeof x / sizeof x[0] (any parentheses), sizeof x / sizeof *x, or the
   literal element count. */
static bool sizeof_count(const cfile *f, size_t s, size_t e, const char *x, size_t count) {
    if (e == s + 1 && f->toks[s].kind == T_NUMBER) {
        char *num = tok_str(&f->toks[s]);
        char *end;
        unsigned long v = strtoul(num, &end, 0);
        bool ok = (*end == '\0' || *end == 'u' || *end == 'U' || *end == 'l' || *end == 'L') && v == count;
        free(num);
        return ok;
    }
    size_t len = 1;
    for (size_t i = s; i < e; i++) len += f->toks[i].len;
    char  *got = xmalloc(len);
    size_t o = 0;
    for (size_t i = s; i < e; i++) {
        if (is_punct(&f->toks[i], '(') || is_punct(&f->toks[i], ')')) continue;
        memcpy(got + o, f->toks[i].s, f->toks[i].len);
        o += f->toks[i].len;
    }
    got[o] = '\0';
    char *a = xasprintf("sizeof%s/sizeof%s[0]", x, x);
    char *b = xasprintf("sizeof%s/sizeof*%s", x, x);
    bool  ok = strcmp(got, a) == 0 || strcmp(got, b) == 0;
    free(a);
    free(b);
    free(got);
    return ok;
}

static const cobj *find_entries(const cdecls *c, const cfile *f, const token *t) {
    for (size_t i = 0; i < c->nobjs; i++) {
        const cobj *o = &c->objs[i];
        if (o->file == f && o->is_entries && o->has_init && tok_is(t, o->name)) return o;
    }
    return NULL;
}

/* read_registry reads the initializer of registry reg into r. It must be
   {entries, n} (or designated .entries/.n) where entries is a
   tangine_func_entry array of the same file and n counts it, or an empty
   registry {NULL, 0} / {0} / {}. */
static void read_registry(reader *r, const cobj *reg) {
    const cfile *f = reg->file;
    const char  *why = NULL;
    const cobj  *arr = NULL;
    size_t       s = reg->init_start, e = reg->init_end;
    if (!reg->has_init) why = "has no initializer";
    else if (!(is_punct(&f->toks[s], '{') && f->match[s] == e - 1)) why = "is not initialized with a {entries, n} literal";
    size_t *is = NULL, *ie = NULL;
    size_t  ni = why ? 0 : split_commas(f, s, &is, &ie);
    size_t  from[2] = {0}, to[2] = {0};
    bool    set[2] = {false};
    for (size_t i = 0, pos = 0; i < ni && !why; i++) {
        size_t a = is[i], b = ie[i], field = pos;
        if (a + 2 < b && is_punct(&f->toks[a], '.') && is_punct(&f->toks[a + 2], '=')) {
            field = tok_is(&f->toks[a + 1], "entries") ? 0 : tok_is(&f->toks[a + 1], "n") ? 1 : 2;
            a += 3;
        }
        if (field >= 2) {
            why = "is not initialized with a {entries, n} literal";
            break;
        }
        from[field] = a;
        to[field] = b;
        set[field] = true;
        pos = field + 1;
    }
    free(is);
    free(ie);
    bool empty = !why && (!set[0] || is_null(f, from[0], to[0]));
    if (!why && empty && set[1] && !is_null(f, from[1], to[1]) && !(to[1] == from[1] + 1 && tok_is(&f->toks[from[1]], "0")))
        why = "has no entries but a nonzero n";
    if (!why && !empty) {
        if (to[0] == from[0] + 1 && f->toks[from[0]].kind == T_IDENT) arr = find_entries(r->c, f, &f->toks[from[0]]);
        if (!arr) why = "does not point at a tangine_func_entry array defined with an initializer in its file";
    }
    size_t *es = NULL, *ee = NULL, ne = 0;
    if (!why && arr) {
        if (!is_punct(&f->toks[arr->init_start], '{') || f->match[arr->init_start] != arr->init_end - 1)
            why = "points at an array that is not initialized with a {...} list";
        else
            ne = split_commas(f, arr->init_start, &es, &ee);
        if (!why && (!set[1] || !sizeof_count(f, from[1], to[1], arr->name, ne)))
            why = "has an n that is not sizeof entries / sizeof entries[0]";
    }
    if (why) {
        diags_add(r->d, f->path, reg->line, reg->col, CODE_FUNCS_LITERAL,
                  "tangine_registry %s in %s %s, so its entries cannot be read; write {entries, sizeof entries / sizeof entries[0]} "
                  "over a tangine_func_entry array of the same file, or {NULL, 0}",
                  reg->name, r->p->rel, why);
        r->known = false;
    }
    for (size_t i = 0; i < ne && !why; i++) read_entry(r, f, es[i], ee[i], i + 1);
    free(es);
    free(ee);
}

/* snake turns a registered name into snake_case the way tangine/c's
   Registry.Check does: an acronym is one word (VerifyOTP → verify_otp). */
static char *snake(const char *name) {
    size_t n = strlen(name);
    char  *s = xmalloc(n * 2 + 1);
    size_t k = 0;
    for (size_t i = 0; i < n; i++) {
        unsigned char c = (unsigned char)name[i];
        if (isupper(c) && i > 0) {
            unsigned char p = (unsigned char)name[i - 1];
            unsigned char nx = (unsigned char)name[i + 1];
            if (islower(p) || isdigit(p) || (isupper(p) && islower(nx))) s[k++] = '_';
        }
        s[k++] = (char)tolower(c);
    }
    s[k] = '\0';
    return s;
}

static bool sym_matches(const char *sym, const char *sn) {
    size_t a = strlen(sym), b = strlen(sn);
    if (a == b) return strcmp(sym, sn) == 0;
    return a > b && sym[a - b - 1] == '_' && strcmp(sym + a - b, sn) == 0;
}

static const cfunc *find_func(const cdecls *c, const char *name) {
    const cfunc *found = NULL;
    for (size_t i = 0; i < c->nfuncs; i++)
        if (strcmp(c->funcs[i].name, name) == 0 && (!found || (found->is_static && !c->funcs[i].is_static))) found = &c->funcs[i];
    return found;
}

static const char *const neither =
    "which is neither a rule tangine_status f(tangine_context *, tangine_spec *const *, size_t, void *, double *, void **) "
    "nor a do tangine_error *f(tangine_context *, tangine_spec *const *, size_t, void *)";

/* entry_kind gives the kind (SHAPE_RULE, SHAPE_DO) of entry en, or
   SHAPE_NONE with why set (to follow "Funcs entry <name>"). */
static int entry_kind(const reader *r, const entry *en, char **why) {
    static const char *const slot_names[2] = {"rule", "do_fn"};
    int k = en->slot[0] != SLOT_NONE ? 0 : 1;
    if (en->slot[0] == SLOT_NONE && en->slot[1] == SLOT_NONE) {
        *why = xstrdup("has neither rule nor do_fn; set exactly one");
        return SHAPE_NONE;
    }
    if (en->slot[0] != SLOT_NONE && en->slot[1] != SLOT_NONE) {
        *why = xstrdup("sets both rule and do_fn; set exactly one");
        return SHAPE_NONE;
    }
    const char *slot = slot_names[k];
    const char *id = en->ident[k];
    int         want = k == 0 ? SHAPE_RULE : SHAPE_DO;
    char       *sn = snake(en->name);
    const cfunc *fn = id ? find_func(r->c, id) : NULL;
    int         kind = SHAPE_NONE;
    if (en->slot[k] == SLOT_OTHER)
        *why = xasprintf("has a %s that is not the name of a function of this package", slot);
    else if (!sym_matches(id, sn))
        *why = xasprintf("has %s %s; the C function name must be %s or end in _%s", slot, id, sn, sn);
    else if (!fn)
        *why = xasprintf("has %s %s, which is not a function defined in this package", slot, id);
    else if (fn->is_static)
        *why = xasprintf("has %s %s, which is static, so the host cannot link it", slot, id);
    else if (fn->shape == want)
        kind = want;
    else if (fn->shape == SHAPE_RULE || fn->shape == SHAPE_DO)
        *why = xasprintf("has %s %s, which is a %s function; put it in %s", slot, id, fn->shape == SHAPE_RULE ? "rule" : "do",
                         fn->shape == SHAPE_RULE ? "rule" : "do_fn");
    else if (fn->shape == SHAPE_BOOL_RULE)
        *why = xasprintf("has %s %s, which has the old bool rule signature (bool *out_activated); a tangine_func_entry holds "
                         "a verdict rule (double *out_verdict)", slot, id);
    else
        *why = xasprintf("has %s %s, %s", slot, id, neither);
    free(sn);
    return kind;
}

static void check_entry(const reader *r, const entry *en) {
    if (en->unreadable) return;
    const cfile *f = NULL;
    for (size_t i = 0; i < r->p->nfiles && !f; i++)
        if (en->at >= r->p->files[i]->toks && en->at < r->p->files[i]->toks + r->p->files[i]->ntoks) f = r->p->files[i];
    char *why = NULL;
    int   kind = entry_kind(r, en, &why);
    if (why) {
        diags_add(r->d, f->path, en->at->line, en->at->col, CODE_FUNCS_ENTRY, "Funcs entry %s %s", en->name, why);
        free(why);
    }
    if (!en->usage_ok) return;
    tangine_usage  u;
    tangine_error *err = tangine_parse_usage(en->usage, &u);
    if (err) {
        diags_add(r->d, f->path, en->at->line, en->at->col, CODE_FUNCS_USAGE, "Funcs entry %s has an invalid Usage: %s", en->name,
                  tangine_error_message(err));
        tangine_error_free(err);
        return;
    }
    if (kind == SHAPE_RULE && u.has_out)
        diags_add(r->d, f->path, en->at->line, en->at->col, CODE_FUNCS_USAGE, "Funcs entry %s has an invalid Usage: a rule has no out:",
                  en->name);
    tangine_usage_free(&u);
}

static bool registered(const reader *r, const char *fn) {
    for (size_t i = 0; i < r->n; i++)
        for (int k = 0; k < 2; k++)
            if (r->v[i].ident[k] && strcmp(r->v[i].ident[k], fn) == 0) return true;
    for (size_t i = 0; i < r->n; i++) { /* an unreadable entry registers its name: match it as tangine does */
        if (!r->v[i].unreadable) continue;
        char *sn = snake(r->v[i].name);
        bool  ok = sym_matches(fn, sn);
        free(sn);
        if (ok) return true;
    }
    return false;
}

static void registry(const pkg *p, const cdecls *c, diags *d) {
    reader      r = {.p = p, .c = c, .d = d, .known = true};
    const cobj *reg = NULL;
    for (size_t i = 0; i < c->nobjs; i++) {
        const cobj *o = &c->objs[i];
        if (!o->is_registry || o->is_static) continue;
        if (!reg) {
            reg = o;
            continue;
        }
        if (strcmp(o->name, reg->name) == 0) continue; /* TSV-006 already */
        diags_add(d, o->file->path, o->line, o->col, CODE_DUPLICATE,
                  "tangine_registry %s is a second registry in %s; first registry %s at %s:%d:%d; a package registers its functions in one",
                  o->name, p->rel, reg->name, reg->file->path, reg->line, reg->col);
    }
    if (reg) {
        r.reg = reg->name;
        read_registry(&r, reg);
    }
    for (size_t i = 0; i < r.n; i++) check_entry(&r, &r.v[i]);
    for (size_t i = 0; i < c->nfuncs && r.known; i++) {
        const cfunc *fn = &c->funcs[i];
        if (fn->is_static || (fn->shape != SHAPE_RULE && fn->shape != SHAPE_DO) || registered(&r, fn->name)) continue;
        diags_add(d, fn->file->path, fn->line, fn->col, CODE_UNREGISTERED,
                  "exported %s function %s is not in the tangine_registry of %s; TANGDOWN calls only the functions registered there",
                  fn->shape == SHAPE_RULE ? "rule" : "do", fn->name, p->rel);
    }
    for (size_t i = 0; i < r.n; i++) {
        free(r.v[i].name);
        free(r.v[i].ident[0]);
        free(r.v[i].ident[1]);
        free(r.v[i].usage);
    }
    free(r.v);
}

/* --- TSV-011 --- */

static void io(const pkg *p, const cdecls *c, diags *d) {
    for (size_t i = 0; i < p->nincs; i++) {
        const include *inc = p->incs[i].inc;
        if (!is_io_include(inc->path)) continue;
        diags_add(d, p->incs[i].file->path, inc->line, inc->col, CODE_IO, "%s includes %c%s%c, which does database, network, process or file I/O; %s",
                  p->rel, inc->delim, inc->path, inc->delim == '<' ? '>' : '"', io_route);
    }
    for (size_t i = 0; i < c->nfuncs; i++) {
        const cfunc *fn = &c->funcs[i];
        const cfile *f = fn->file;
        for (size_t k = fn->body_start + 1; k + 1 < fn->body_end; k++) {
            const token *t = &f->toks[k];
            if (t->kind != T_IDENT || !is_punct(&f->toks[k + 1], '(')) continue;
            const token *prev = &f->toks[k - 1];
            if (is_punct(prev, '.') || tok_is(prev, "->")) continue;
            char       *name = tok_str(t);
            const char *what = io_call_kind(name);
            if (what) diags_add(d, f->path, t->line, t->col, CODE_IO, "%s calls %s, which %s; %s", p->rel, name, what, io_route);
            free(name);
        }
    }
}

void check_package(const target *t, pkg *p, diags *d) {
    cdecls c = {0};
    for (size_t i = 0; i < p->nfiles; i++) parse_file(p->files[i], &c);
    duplicates(p, &c, d);
    registry(p, &c, d);
    if (!t->std) io(p, &c, d);
    cdecls_free(&c);
}
