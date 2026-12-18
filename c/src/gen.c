#define _POSIX_C_SOURCE 200809L
#include "tango.h"
#include <ctype.h>
#include <dirent.h>
#include <errno.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>

/* The generated translation unit has no dependency on the compiler at run time. */
static const unsigned char runtime[] = {
#include "../build/runtime.inc"
};

typedef struct {
    char *op, *name, *fn, *pkg, *check, *list, *item, *once, *args, *target;
    int line, depth, ref, from, to, end, quant, negate, gate, percent, argc, mark, term;
    bool list_arg;
    double weight, alpha, exponent, retention, rate, recovery, bound;
    bool support, retained, grow, hasrate, recovered, bounded, ceiling;
    int doc;
    char *option_keys[2], *option_subs[2];
    bool cycles;
} statement;

typedef struct {
    FILE *err;
    const char *path;
    strvec strings;
    statement *code;
    int n, base, line, section, parent, index, ko;
    char *subject, *cursor, *tok;
    bool failed;
} parser;

static char *keep(parser *p, char *s) {
    strvec_push(&p->strings, s);
    return s;
}

static void fail(parser *p, const char *msg) {
    if (!p->failed) fprintf(p->err, "%s:%d: %s near %s\n", p->path, p->line, msg, p->tok ? p->tok : "");
    p->failed = true;
}

/* Preserve the opening quote for distinguishing names, literals and keywords. */
static char *advance(parser *p) {
    char *old = p->tok;
    char *s = p->cursor;
    while (isspace((unsigned char)*s)) s++;
    if (!*s) { p->tok = ""; return old; }
    char *a = s++;
    if (*a == 34 || *a == 96) {
        while (*s && *s != *a) {
            if ((unsigned char)*s<32) fail(p,"control character in string");
            if (*a == 34 && *s == 92 && s[1]) {
                if (!strchr("\"\\/bfnrtu", s[1])) fail(p, "invalid escape");
                s++;
            }
            s++;
        }
        if (!*s || (*a == 96 && s == a+1)) fail(p, "unclosed or empty name");
        p->tok = keep(p, xstrndup(a, s-a));
        if (*s) s++;
    } else {
        if (isdigit((unsigned char)*a) || (*a == '-' && isdigit((unsigned char)*s))) {
            while (isdigit((unsigned char)*s) || *s == '.') s++;
        } else if (!strchr("[]{}.,:>%", *a))
            while (*s && !isspace((unsigned char)*s) && !strchr("[]{}.,:>%\x60\"", *s)) s++;
        p->tok = keep(p, xstrndup(a, s-a));
    }
    p->cursor = s;
    return old;
}

static bool eq(const char *a, const char *b) { return a && b && !strcmp(a, b); }
static bool take(parser *p, const char *s) {
    if (!eq(p->tok, s)) return false;
    advance(p);
    return true;
}
static void need(parser *p, const char *s) {
    if (!take(p,s)) fail(p, "unexpected token");
}
static char *name(parser *p) {
    if (*p->tok != 96) { fail(p, "expected name"); return ""; }
    return advance(p)+1;
}
static void particle(parser *p) {
    if (!take(p,"은")) take(p,"는");
}
static void object(parser *p) {
    if (!take(p,"을")) take(p,"를");
}
static char *quote(parser *p, const char *s) {
    if (!s) return "NULL";
    char *q = keep(p, xmalloc(4*strlen(s)+3)), *b = q;
    *b++ = 34;
    for (; *s; s++) {
        unsigned char c = *s;
        if (c == 34 || c == 92 || c == '?' || c < 32) b += sprintf(b,"\\%03o",c);
        else *b++ = c;
    }
    *b++ = 34;
    *b = 0;
    return q;
}
static unsigned hex4(parser *p, char **a) {
    unsigned code=0;
    for (int i=0;i<4;i++) {
        unsigned char c=(*a)[1];
        if (!isxdigit(c)) { fail(p,"invalid Unicode escape"); return 0; }
        code=code*16+(isdigit(c)?c-'0':tolower(c)-'a'+10);
        (*a)++;
    }
    return code;
}

static char *unicode_escape(parser *p, char **a, char *dst) {
    unsigned cp=hex4(p,a);
    if (cp>=0xd800 && cp<=0xdbff && (*a)[1]==92 && (*a)[2]=='u') {
        *a+=2;
        unsigned low=hex4(p,a);
        if (low>=0xdc00 && low<=0xdfff) cp=0x10000+((cp-0xd800)<<10)+(low-0xdc00);
    }
    if (cp==0 || (cp>=0xd800 && cp<=0xdfff)) { fail(p,"unsupported Unicode scalar"); return dst; }
    if (cp<128) *dst++=(char)cp;
    else {
        if (cp<0x800) *dst++=(char)(0xc0|(cp>>6));
        else {
            if (cp<0x10000) *dst++=(char)(0xe0|(cp>>12));
            else { *dst++=(char)(0xf0|(cp>>18)); *dst++=(char)(0x80|((cp>>12)&63)); }
            *dst++=(char)(0x80|((cp>>6)&63));
        }
        *dst++=(char)(0x80|(cp&63));
    }
    return dst;
}

static char *literal(parser *p) {
    if (*p->tok != 34) { fail(p,"expected quoted string"); return ""; }
    char *s = advance(p)+1, *d = s;
    for (char *a = s; *a; a++) {
        if (*a == 92 && a[1]) {
            a++;
            if (*a=='u') { d=unicode_escape(p,&a,d); continue; }
            if (*a=='b' || *a=='f') { *d++=*a=='b'?'\b':'\f'; continue; }
            *d++ = *a == 'n' ? '\n' : *a == 't' ? '\t' : *a == 'r' ? '\r' : *a;
        } else *d++ = *a;
    }
    *d = 0;
    return s;
}
static char *list_key(parser *p) {
    need(p, p->ko ? "맥락" : "ctx");
    need(p,"[");
    char *key = literal(p);
    need(p,"]");
    if (!*key) fail(p,"empty list key");
    return key;
}
static double number(parser *p, int max) {
    char *s = advance(p), *end, *dot = strchr(s,'.');
    double v = strtod(s,&end);
    if (!isdigit((unsigned char)*s) || *end || !isfinite(v) || v<0 || v>max ||
        (dot && (max == 100 || max == 200 || !dot[1] || strlen(dot+1)>4))) fail(p,"invalid number");
    return p->failed ? 0 : v;
}

static int lookup(parser *p, const char *op, const char *key) {
    int first = eq(op,"case") || eq(op,"provide") ? 1 : p->base+1;
    for (int i=first;i<=p->n;i++)
        if (eq(p->code[i].op,op) && eq(p->code[i].name,key)) return i;
    return 0;
}

static void function(parser *p, statement *s) {
    s->fn = name(p);
    if (!take(p,".")) return;
    int i = lookup(p,"see",s->fn);
    if (!i) fail(p,"unknown reference");
    char *fn = name(p);
    if (i && has_prefix(p->code[i].target,"tangostd/")) {
        s->pkg = p->code[i].target+9;
        if (!*s->pkg || strspn(s->pkg,"abcdefghijklmnopqrstuvwxyz_") != strlen(s->pkg)) fail(p,"invalid standard package");
        s->fn = fn;
    } else s->fn = keep(p,xasprintf("%s.%s",s->fn,fn));
}

/* Compile the value expression into a spec factory, keeping paths late-bound. */
static char *value(parser *p, statement *s, bool out, int depth) {
    if (depth > 32 || p->failed) { fail(p,"invalid literal"); return "NULL"; }
    bool shorthand=eq(p->tok,"judgments") || eq(p->tok,"판정");
    if (shorthand || eq(p->tok,"ctx") || eq(p->tok,"맥락")) {
        char *root="judgments";
        if (shorthand) advance(p);
        else root=list_key(p);
        bool judgment=eq(root,"judgments");
        if (out && judgment) { fail(p,"judgments is read-only"); return "NULL"; }
        char *keys=quote(p,root);
        int n=1;
        while (take(p,"[")) {
            char *field=literal(p);
            if (!*field) fail(p,"empty path field");
            if (judgment && n==2 && !eq(field,"verdict") && !eq(field,"results"))
                fail(p,"unknown judgment field");
            keys=keep(p,xasprintf("%s,%s",keys,quote(p,field)));
            need(p,"]");
            n++;
        }
        if (judgment && n==2 && take(p,".")) {
            char *field=advance(p);
            if (!eq(field,"verdict") && !eq(field,"results")) fail(p,"unknown judgment field");
            keys=keep(p,xasprintf("%s,%s",keys,quote(p,field)));
            n++;
        }
        if ((shorthand && n<2) || n>(judgment?3:2)) fail(p,"invalid context path");
        if (depth || n>2) return keep(p,xasprintf("toulmin_value_ref((const char*[]){%s},%d)",keys,n));
        return keep(p,xasprintf("%s,(const char*[]){%s},%d",out?"toulmin_out_spec":"toulmin_in_spec_path",keys,n));
    }
    if (out) { fail(p,"output requires context path"); return "NULL"; }
    if (*p->tok == 34) return keep(p,xasprintf("toulmin_value_string(%s)",quote(p,literal(p))));
    if (take(p,"true") || take(p,"참")) return "toulmin_value_bool(true)";
    if (take(p,"false") || take(p,"거짓")) return "toulmin_value_bool(false)";
    if (take(p,"nil") || take(p,"null")) return "toulmin_value_nil()";
    if (take(p,"[")) {
        int id = ++p->index;
        char *var = keep(p,xasprintf("v%d",id));
        s->args = keep(p,xasprintf("%s    toulmin_value *%s = toulmin_value_list();\n",s->args,var));
        if (!take(p,"]")) {
            do {
                char *el = value(p,s,false,depth+1);
                s->args = keep(p,xasprintf("%s    toulmin_value_list_append(%s,%s);\n",s->args,var,el));
            } while (!p->failed && take(p,","));
            need(p,"]");
        }
        return var;
    }
    char *a = advance(p), *end;
    errno = 0;
    if (strchr(a,'.')) {
        double v = strtod(a,&end);
        if (*a && !*end && !errno && isfinite(v)) return keep(p,xasprintf("toulmin_value_float(%.17g)",v));
    } else {
        long long v = strtoll(a,&end,10);
        if (*a && !*end && !errno) return keep(p,xasprintf("toulmin_value_int(%lldLL)",v));
    }
    fail(p, "invalid literal");
    return "NULL";
}

static void args(parser *p, statement *s, bool out) {
    need(p,"{");
    if (take(p,"}")) { fail(p,"empty argument block"); return; }
    strvec keys = {0};
    do {
        char *k = advance(p);
        if (!*k || strchr("{}[],:",*k)) fail(p,"invalid argument");
        if (*k == 96) k++;
        if (eq(k,"list")) s->list_arg=true;
        for (size_t i=0;i<keys.n;i++) if (eq(k,keys.v[i])) fail(p,"duplicate argument");
        strvec_push(&keys,xstrdup(k));
        need(p,":");
        char *v = value(p,s,out,0), *sep = strchr(v,',');
        if (has_prefix(v,"toulmin_in_spec_path,") || has_prefix(v,"toulmin_out_spec,")) {
            *sep = 0;
            v = keep(p,xasprintf("%s(%s,%s)",v,quote(p,k),sep+1));
        } else v = keep(p,xasprintf("toulmin_in_spec_value(%s,%s)",quote(p,k),v));
        s->args = keep(p,xasprintf("%s    a[%d] = %s;\n",s->args,s->argc++,v));
    } while (!p->failed && take(p,","));
    need(p,"}");
    strvec_free(&keys);
}

static void strings(parser *p, statement *s) {
    need(p,"[");
    char *items=NULL;
    size_t n=0;
    if (!take(p,"]")) {
        do {
            char *text=quote(p,literal(p));
            items=items?keep(p,xasprintf("%s,%s",items,text)):text;
            n++;
        } while (!p->failed && take(p,","));
        need(p,"]");
    }
    char *array=items?keep(p,xasprintf("(const char*[]){%s}",items)):"NULL";
    s->target=keep(p,xasprintf("toulmin_new_string_list_spec(%s,%s,%zu)",quote(p,s->name),array,n));
}

static void definition(parser *p, statement *s) {
    s->op="definition";
    s->name=name(p);
    if (p->ko) particle(p);
    bool external=p->ko?*p->tok==96:take(p,"reads");
    if (!external) {
        if (!p->ko) need(p,"means");
        strings(p,s);
        if (p->ko) { object(p); need(p,"뜻한다"); }
        return;
    }
    char *loader=name(p);
    if (!eq(loader,"JSON list") && !eq(loader,"JSON 목록")) fail(p,"unknown loader");
    if (p->ko) object(p); else need(p,"from");
    char *file=literal(p);
    if (p->ko) { need(p,"파일에서"); need(p,"읽는다"); }
    if (p->failed || *p->tok || !*file) { fail(p,"invalid file definition"); return; }
    const char *slash=strrchr(p->path,'/');
    if (slash && *file!='/') file=keep(p,xasprintf("%.*s/%s",(int)(slash-p->path),p->path,file));
    size_t len=0;
    char *json=read_file(file,&len);
    if (!json) { fail(p,"cannot read JSON list"); return; }
    if (strlen(json)!=len) fail(p,"invalid JSON list");
    p->cursor=keep(p,json);
    advance(p);
    strings(p,s);
}

/* A Korean function name and a named criterion both start with a name. */
static bool starts_criteria(parser *p) {
    if (*p->tok!=96) return eq(p->tok,"{");
    char *before=p->tok, *cursor=p->cursor;
    advance(p);
    object(p);
    bool term=eq(p->tok,"기준으로") || eq(p->tok,"그리고");
    p->tok=before;
    p->cursor=cursor;
    return term;
}

static void criteria(parser *p, statement *s) {
    bool block=false;
    do {
        if (eq(p->tok,"{")) {
            if (block) { fail(p,"repeated argument block"); return; }
            block=true;
            args(p,s,false);
        } else {
            int i=lookup(p,"definition",name(p));
            if (!i) { fail(p,"undefined criterion"); return; }
            s->args=keep(p,xasprintf("%s    a[%d] = %s;\n",s->args,s->argc++,p->code[i].target));
            s->term=s->argc;
        }
    } while (!p->failed && take(p,p->ko?"그리고":"and"));
}

/* The standard list predicates consume a list InSpec. Preserve the original
   named Spec for custom rules and synthesize that input only if absent. */
static void bind_list(parser *p,statement *s) {
    if (!s->term || s->list_arg) return;
    if (!(eq(s->pkg,"expression") && (eq(s->fn,"IsIn") || eq(s->fn,"IsNotIn"))) &&
        !(eq(s->pkg,"policy") && eq(s->fn,"IsIPInList"))) return;
    int index=s->term-1;
    s->args=keep(p,xasprintf("%s    size_t n = 0;\n"
        "    const char *const *items = toulmin_string_list_spec_items(a[%d], &n);\n"
        "    toulmin_value *list = toulmin_value_list();\n"
        "    for (size_t i=0;i<n;i++) toulmin_value_list_append(list,toulmin_value_string(items[i]));\n"
        "    a[%d] = toulmin_in_spec_value(\"list\",list);\n",s->args,index,s->argc++));
}

static void rule(parser *p, statement *s, bool decl) {
    if (p->ko) {
        particle(p);
        if (starts_criteria(p)) {
            criteria(p,s);
            object(p); need(p,"기준으로"); need(p,"하는"); take(p,",");
        }
        if (take(p,"가중치")) { s->weight=number(p,1); take(p,"의"); take(p,","); }
        if (eq(p->tok,"맥락")) {
            s->list=list_key(p); need(p,"의");
            if (take(p,"모든")) { s->quant=1; s->item=name(p); if (!take(p,"이")) need(p,"가"); }
            else { s->quant=2; s->item=name(p); need(p,"중"); need(p,"하나라도"); }
        }
        if (*p->tok == 96) {
            function(p,s);
            if (take(p,"판정")) { s->check=s->fn; s->fn=NULL; }
            need(p,"쓰는");
        }
        if (!decl) {
            if (take(p,"일반")) s->op="general";
            else if (take(p,"반박")) s->op="counter";
            else { need(p,"예외"); s->op="except"; }
        }
        need(p,"규칙이다");
    } else {
        if (decl) need(p,"uses");
        else {
            need(p,"is");
            if (take(p,"an")) { need(p,"except"); s->op="except"; }
            else { need(p,"a"); if (take(p,"counter")) s->op="counter"; else {need(p,"general"); s->op="general";} }
            need(p,"rule");
        }
        if (decl || take(p,"using")) {
            function(p,s);
            if (take(p,"with")) criteria(p,s);
        } else if (take(p,"checking")) {
            s->check = name(p);
            if (take(p,"for")) {
                if (take(p,"all")) s->quant=1;
                else { need(p,"any"); s->quant=2; }
                s->item=name(p); need(p,"in"); s->list=list_key(p);
            }
        }
        if (!decl && take(p,"qualified")) s->weight=number(p,1);
    }
    if ((s->quant && !s->check) || (decl && !s->fn)) fail(p,"expected rule function or checked case");
    if (s->check && s->argc) fail(p,"checked case takes no criteria");
    bind_list(p,s);
    if (decl) return;
    int i = lookup(p,"rule",s->name);
    if (i) {
        if (s->fn || s->check || s->argc) fail(p,"duplicate predicate");
        statement *d = p->code+i;
        s->fn=d->fn; s->pkg=d->pkg; s->args=d->args; s->argc=d->argc;
    } else if (!s->fn && !s->check) s->fn=s->name;
}

static void case_line(parser *p, statement *s) {
    bool negative=take(p,"don't");
    if (!negative && take(p,"do")) { need(p,"not"); negative=true; }
    if (negative) {
        s->op="attack"; s->target=name(p); need(p,"when"); s->name=name(p);
        return;
    }
    s->name=name(p);
    if (p->ko && (take(p,"면") || take(p,"이면"))) {
        s->target=name(p);
        if (take(p,"배제한다")) s->op="supersede";
        else {
            s->op="attack";
            if (!take(p,"무효다")) {
                if(!take(p,"을"))take(p,"를");
                if(take(p,"지지한다")) s->support=true;
                else if(!take(p,"반박한다")){
                    bool pct=eq(p->cursor,"%") || *p->cursor=='%';
                    s->weight=number(p,pct?100:1);
                    if(pct){need(p,"%"); s->weight/=100;}
                    else {take(p,"의"); need(p,"세기로");}
                    if(take(p,"지지한다"))s->support=true;
                    else need(p,pct?"반박한다":"공격한다");
                }
            }
        }
    } else if (take(p,"supersedes")) { s->op="supersede"; s->target=name(p); }
    else if(take(p,"supports")){
        s->op="attack";s->support=true;s->target=name(p);
        if(take(p,"with")){need(p,"force");s->weight=number(p,1);}
    }
    else if (take(p,"attacks")) {
        s->op="attack"; s->target=name(p); need(p,"with"); need(p,"force"); s->weight=number(p,1);
    } else rule(p,s,false);
}

static void action(parser *p, statement *s) {
    if (take(p,"for")) {
        s->op="each"; need(p,"each"); s->item=name(p); need(p,"in"); s->list=list_key(p);
        return;
    }
    if (eq(p->tok,"맥락")) {
        s->op="each"; s->list=list_key(p); need(p,"의"); if (!take(p,"각")) need(p,"모든");
        s->item=name(p); need(p,"에"); need(p,"대하여"); return;
    }
    if(!p->ko && take(p,"execute")){need(p,"system");s->op="execute";s->name=name(p);return;}
    s->op="do";
    bool once = false;
    if (p->ko) {
        if (*p->tok == 96) {
            char *save=p->cursor, *t=p->tok;
            s->check=name(p);
            if(take(p,"시스템을")){need(p,"실행한다");s->op="execute";s->name=s->check;s->check=NULL;return;}
            if (take(p,"확신")) {
                s->percent=(int)number(p,100); need(p,"%");
                if (take(p,"이상이면")) s->gate=1;
                else if (take(p,"초과면")) s->gate=2;
                else if (take(p,"미만이면")) s->gate=3;
                else { need(p,"이하면"); s->gate=4; }
            } else if (take(p,"이") || take(p,"가")) { need(p,"아니면"); s->negate=1; }
            else if (!take(p,"면") && !take(p,"이면")) { p->tok=t; p->cursor=save; s->check=NULL; }
        }
        if (take(p,"한")) { need(p,"번만"); once=true; } else once=take(p,"한번만");
        if (eq(p->tok,"{")) { args(p,s,false); if (!take(p,"로")) need(p,"으로"); }
        function(p,s);
        if (take(p,"해서")) { args(p,s,true); need(p,"에"); need(p,"쓴다"); }
        else need(p,"한다");
    } else {
        need(p,"do"); function(p,s); once=take(p,"once");
        if (take(p,"with")) args(p,s,false);
        if (take(p,"into")) args(p,s,true);
        if (take(p,"when")) {
            s->check=name(p);
            if (take(p,"if")) {
                if (take(p,"at")) {
                    if (take(p,"least")) s->gate=1;
                    else { need(p,"most"); s->gate=4; }
                } else if (take(p,"above")) s->gate=2;
                else { need(p,"less"); need(p,"than"); s->gate=3; }
                s->percent=(int)number(p,100); need(p,"%"); need(p,"certain");
            }
        } else if (take(p,"unless")) { s->negate=1; s->check=name(p); }
    }
    int n=0;
    for (int i=p->parent+1;i<p->n;i++) if (eq(p->code[i].op,"do")) n++;
    if (once) s->once=keep(p,xasprintf("once:%s.%s#%d",p->subject,p->code[p->parent].name,n));
}

static void case_property(parser *p, const char *text) {
    statement *head = p->code + p->parent;
    if (p->parent != p->n) { fail(p,"case properties precede numbered steps"); return; }
    if(p->ko && has_prefix(text,"이전")){
        if(head->retained)fail(p,"duplicate retention");
        p->cursor=(char*)text; advance(p);
        if(!take(p,"이전판정을")){need(p,"이전");need(p,"판정을");}
        head->retained=true;head->retention=number(p,100)/100;need(p,"%");need(p,"유지한다");need(p,".");return;
    }
    if (eq(text,p->ko?"순환 가능하다.":"Cycles are allowed.")) {
        if (head->cycles) fail(p,"duplicate cycle declaration");
        head->cycles=true;
        return;
    }
    const char *prefix[] = {p->ko?"알파는 ":"Alpha is ",p->ko?"지수는 ":"Exponent is "};
    for (int i=0;i<2;i++) {
        if (!has_prefix(text,prefix[i])) continue;
        double *slot=i?&head->exponent:&head->alpha;
        if (*slot || head->option_keys[i]) { fail(p,"duplicate case property"); return; }
        const char *num=text+strlen(prefix[i]), *end=num+strspn(num,"0123456789");
        if (has_prefix(num,p->ko?"맥락[":"ctx[")) {
            p->cursor=keep(p,xstrdup(num));
            advance(p);
            head->option_keys[i]=list_key(p);
            if (take(p,"[")) {
                head->option_subs[i]=literal(p);
                if (!*head->option_subs[i]) fail(p,"empty property key");
                need(p,"]");
            }
            if (p->ko) need(p,"이다");
            need(p,".");
            if (*p->tok) fail(p,"trailing case property");
            return;
        }
        if (end==num) break;
        if (*end=='.' && isdigit((unsigned char)end[1])) {
            end++;
            end+=strspn(end,"0123456789");
        }
        if (!eq(end,p->ko?"이다.":".")) break;
        *slot=strtod(num,NULL);
        if (!isfinite(*slot) || *slot<=0) fail(p,"expected positive finite decimal");
        return;
    }
    fail(p,"invalid case property");
}

static void line(parser *p, char *raw) {
    static const char *en[] = {"","Subject","See","Definitions","Rules","Cases","Systems","Provides","Internal"};
    static const char *ko[] = {"","주제","참조","정의","규칙","사안","시스템","업무","내부"};
    char *a=raw;
    while (*a==' ') a++;
    if (!*a) return;
    if (has_prefix(a,"## tango:")) {
        int i=1;
        for (;i<=8;i++) if (eq(a+9,en[i]) || eq(a+9,ko[i])) break;
        if (i>8 || i<=p->section) { fail(p,"unsupported, repeated or misordered section"); return; }
        p->section=i;
        p->ko=eq(a+9,ko[i]);
        p->parent=0;
        return;
    }
    if (!p->section || *a=='#') return;
    int indent=(int)(a-raw);
    if (!indent && !has_prefix(a,"- ")) {
        if (isdigit((unsigned char)*a)) fail(p,"step must be indented");
        return;
    }
    if (indent==2 && p->parent && p->section==5 && has_prefix(a,"- ")) {
        case_property(p,a+2);
        return;
    }
    if((indent==4||indent==5) && p->ko && p->section==5 && has_prefix(a,"- ")){
        statement *edge=p->code+p->n;
        if(!p->parent||!eq(edge->op,"attack")){fail(p,"expected edge");return;}
        p->cursor=a+2;advance(p);
        if(eq(p->tok,"최소")||eq(p->tok,"최대")){
            if(edge->bounded)fail(p,"duplicate bound");
            edge->bounded=true;edge->ceiling=eq(advance(p),"최대");
            edge->bound=number(p,edge->ceiling?200:100)/100;need(p,"%");need(p,"까지");take(p,".");return;
        }
        need(p,"틱을");if(!take(p,"반복할수록")){need(p,"반복할");need(p,"수록");}
        double v=number(p,100)/100;need(p,"%");
        if(take(p,"회복한다")){
            if(edge->recovered)fail(p,"duplicate recovery");
            edge->recovered=true;edge->recovery=v;
        }else{
            if(edge->hasrate)fail(p,"duplicate or conflicting rate");
            edge->grow=take(p,"강화한다");if(!edge->grow)need(p,"약화한다");
            edge->hasrate=true;edge->rate=v;
        }
        need(p,".");return;
    }
    if (indent && (!p->parent || (indent%2) || !isdigit((unsigned char)*a))) {
        fail(p,"expected indented numbered step"); return;
    }
    if (indent) {
        while (isdigit((unsigned char)*a)) a++;
        if (!has_prefix(a,". ")) { fail(p,"expected numbered step"); return; }
    }
    p->cursor=a+2;
    advance(p);
    statement *s=p->code+(++p->n);
    *s=(statement){.doc=p->base,.line=p->line,.weight=1,.depth=indent/2,.args=""};
    if (indent) {
        if(p->section==6){
            if(indent!=2)fail(p,"nested system step");
            if(p->ko){
                s->name=name(p);
                if(take(p,"판정한다"))s->op="judge";
                else{if(!take(p,"이면"))need(p,"면");need(p,"종료한다");s->op="stop";}
            }else{
                if(take(p,"judge"))s->op="judge";
                else{need(p,"stop");need(p,"if");s->op="stop";}
                s->name=name(p);
            }
            return;
        }
        statement *prev=s-1;
        if (s->depth>32 || s->depth>prev->depth+1 ||
            (s->depth>1 && s->depth>prev->depth && !eq(prev->op,"each"))) {
            fail(p,"invalid nested step"); return;
        }
        if (p->section!=7 && (eq(p->tok,"for") || eq(p->tok,"맥락"))) {
            fail(p,"each requires Provides"); return;
        }
        if (p->section!=8 && *p->tok==96) {
            char *save=p->cursor, *t=p->tok;
            s->name=name(p);
            if (p->ko) particle(p); else take(p,"is");
            if (take(p,p->ko?"필수다":"required")) { s->op="required"; return; }
            p->cursor=save; p->tok=t; s->name=NULL;
        }
        if (p->section==5) case_line(p,s);
        else action(p,s);
        return;
    }
    if (p->section==1) {
        if (p->subject) fail(p,"duplicate subject");
        s->op="subject";
        if (p->ko) {
            need(p,"이"); need(p,"문서는"); p->subject=name(p);
            if (take(p,"의")) p->subject=name(p);
            need(p,"이다");
        } else {
            need(p,"this"); need(p,"document"); need(p,"is"); p->subject=name(p);
            if (take(p,"of")) name(p);
        }
        s->name=p->subject;
    } else if (!p->subject) fail(p,"missing subject");
    else if (p->section==2) {
        s->op="see";
        if (!p->ko) need(p,"see");
        s->name=name(p);
        if (p->ko) particle(p); else need(p,"from");
        s->target=name(p);
        if (p->ko) { take(p,"에서"); need(p,"참조한다"); }
    } else if (p->section==3) definition(p,s);
    else if (p->section==4) {
        s->op="rule"; s->name=name(p); rule(p,s,true);
    } else if(p->section==6){
        p->parent=p->n;s->op="system";
        if(!p->ko)need(p,"System");
        s->name=name(p);
        if(p->ko){need(p,"시스템은");need(p,"최대");}
        else{need(p,"runs");need(p,"for");need(p,"at");need(p,"most");}
        if(strchr(p->tok,'.'))fail(p,"invalid tick limit");
        s->percent=(int)number(p,2147483647);
        if(!s->percent)fail(p,"positive limit required");
        if(p->ko){need(p,"틱");need(p,"동안");}else need(p,"ticks");
    } else if (p->section==5 || p->section==7) {
        p->parent=p->n;
        s->op=p->section==5?"case":"provide";
        if (!p->ko) {
            if (p->section==5) { need(p,"in"); need(p,"case"); need(p,"of"); }
            else need(p,"provides");
        }
        s->name=name(p);
        if (p->ko && p->section==5) { take(p,"의"); need(p,"경우에"); }
        if (p->ko && p->section==7) { object(p); need(p,"한다면"); }
    } else if (p->section==8) {
        p->parent=p->n;
        if (take(p,p->ko?"매":"every")) {
            s->op="every";
            char *num=advance(p), *end;
            double v=strtod(num,&end);
            char *unit=advance(p);
            const char *units[]={"ns","us","ms","s","m","h","second","seconds","minute","minutes","hour","hours",NULL};
            if (p->ko) {
                if (eq(unit,"초마다")) unit="s";
                else if (eq(unit,"분마다")) unit="m";
                else if (eq(unit,"시간마다")) unit="h";
                else fail(p,"invalid interval");
            }
            int k=0;
            while (units[k] && !eq(units[k],unit)) k++;
            if (!units[k] || *end || !isfinite(v) || v<=0) fail(p,"invalid interval");
            s->name=keep(p,xasprintf("%s%s",num,unit));
            if (p->ko) {
                take(p,",");
                if (*p->tok) { s->check=name(p); need(p,"까지"); }
            } else if (take(p,"until")) s->check=name(p);
        } else {
            s->op="on";
            if (!p->ko) need(p,"on");
            s->name=*p->tok==96?name(p):advance(p);
            if (take(p,".")) {
                char *event=*p->tok==96?name(p):advance(p);
                s->name=keep(p,xasprintf("%s.%s",s->name,event));
            }
            if (!*s->name) fail(p,"missing event");
            if (p->ko) { need(p,"발생"); need(p,"시"); }
        }
    } else fail(p,"unsupported definition");
    if (!p->failed && lookup(p,s->op,s->name)!=p->n) fail(p,"duplicate declaration");
}

static bool node(statement *s) {
    return eq(s->op,"general") || eq(s->op,"counter") || eq(s->op,"except");
}
static void visit(parser *p, int i) {
    statement *s=p->code+i;
    if (s->mark==2 || p->failed) return;
    if (s->mark==1) { p->line=s->line; fail(p,"circular case reference"); return; }
    s->mark=1;
    for (int j=i+1;j<s->end;j++) if (p->code[j].ref) visit(p,p->code[j].ref);
    s->mark=2;
}
/* Peel terminal nodes to detect cycles. With cycles enabled, require
   reverse reachability from the sole claim and exclude exception cycles. */
static void check_edges(parser *p,int start,const char *kind) {
    statement *a=p->code;
    int end=a[start].end;
    bool cycles=a[start].cycles && eq(kind,"attack");
    int *seen=xrealloc(NULL,(size_t)(end-start)*sizeof *seen);
    int count=0, claim=0;
    for (int i=start+1;i<end;i++) {
        seen[i-start]=0;
        if (!node(a+i)) continue;
        bool terminal=true;
        for (int j=start+1;j<end;j++)
            if (eq(a[j].op,kind) && a[j].from==i) terminal=false;
        if (terminal) { seen[i-start]=1; count++; claim=i; }
    }
    if (eq(kind,"attack") && (count!=1 || !eq(a[claim].op,"general"))) fail(p,"expected one terminal general rule");
    bool changed=true;
    while (changed) {
        changed=false;
        for (int i=start+1;i<end;i++) {
            if (!node(a+i) || seen[i-start]) continue;
            bool ready=!cycles;
            for (int j=start+1;j<end;j++) {
                if (!eq(a[j].op,kind) || a[j].from!=i) continue;
                if (cycles && seen[a[j].to-start]) ready=true;
                if (!cycles && !seen[a[j].to-start]) ready=false;
            }
            if (ready) { seen[i-start]=1; changed=true; }
        }
    }
    for (int i=start+1;i<end;i++)
        if (node(a+i) && !seen[i-start]) fail(p,"forbidden or closed cycle");
    for (int i=start+1;cycles && i<end;i++) {
        if (!eq(a[i].op,"except")) continue;
        memset(seen,0,(size_t)(end-start)*sizeof *seen);
        seen[i-start]=1;
        changed=true;
        while (changed && !p->failed) {
            changed=false;
            for (int j=start+1;j<end;j++) {
                if (!eq(a[j].op,kind) || !seen[a[j].from-start]) continue;
                if (a[j].to==i) fail(p,"exception in cycle");
                if (!seen[a[j].to-start]) {seen[a[j].to-start]=1; changed=true;}
            }
        }
    }
    free(seen);
}

static void validate(parser *p) {
    int parent=0;
    for (int i=1;i<=p->n && !p->failed;i++) {
        statement *s=p->code+i;
        p->line=s->line;
        if (eq(s->op,"system") || eq(s->op,"case") || eq(s->op,"provide") || eq(s->op,"every") || eq(s->op,"on") || eq(s->op,"each")) {
            if (!s->depth) parent=i;
            int j=i+1;
            while (j<=p->n && p->code[j].depth>s->depth) j++;
            if (j==i+1) fail(p,"empty body");
            s->end=j;
        }
        if(eq(s->op,"system")){
            int regular=0,stop=0;
            for(int j=i+1;j<s->end;j++){
                statement *part=p->code+j;
                part->ref=lookup(p,"case",part->name);
                if(!part->ref)fail(p,"unknown system case");
                for(int k=i+1;k<j;k++)if(part->ref==p->code[k].ref)fail(p,"duplicate participant");
                if(eq(part->op,"stop"))stop++;else regular++;
            }
            if(!regular||!stop)fail(p,"system requires ordinary and stop cases");
        }
        if(eq(s->op,"execute")){
            for(int j=1;j<=p->n;j++)if(p->code[j].doc==s->doc&&eq(p->code[j].op,"system")&&eq(p->code[j].name,s->name))s->ref=j;
            if(!s->ref)fail(p,"unknown system");
        }
        if(s->bounded && (!s->hasrate || s->grow!=s->ceiling || (s->grow?s->bound<s->weight:s->bound>s->weight)))fail(p,"invalid tick bound");
        if (eq(s->item,"judgments")) fail(p,"judgments is read-only");
        if (s->check) {
            s->ref=lookup(p,"case",s->check);
            if (!s->ref) fail(p,"unknown case");
        }
        if (node(s)) for (int k=parent+1;k<i;k++)
            if (node(p->code+k) && eq(s->name,p->code[k].name)) fail(p,"duplicate node");
        if (eq(s->op,"attack") || eq(s->op,"supersede")) {
            for (int j=parent+1;j<p->code[parent].end;j++) {
                if (!node(p->code+j)) continue;
                if (eq(p->code[j].name,s->name)) s->from=j;
                if (eq(p->code[j].name,s->target)) s->to=j;
            }
            if (!s->from || !s->to) fail(p,"invalid edge");
        }
    }
    if (!parent || !p->subject) fail(p,"missing subject or case/endpoint");
    for (int i=1;i<=p->n && !p->failed;i++) if (eq(p->code[i].op,"case")) {
        p->line=p->code[i].line;
        check_edges(p,i,"attack");
        check_edges(p,i,"supersede");
        visit(p,i);
    }
}

static void emit(parser *p, FILE *out) {
    fwrite(runtime,1,sizeof runtime,out);
    for (int i=1;i<=p->n;i++) {
        statement *s=p->code+i;
        if (s->pkg) fprintf(out,"#include <tangostd/%s.h>\n",s->pkg);
        if (s->argc) fprintf(out,"static void tg_args%d(toulmin_spec **a) {\n%s}\n",i,s->args);
    }
    fputs("static const tg_instruction tg_ops[] = {\n    {0},\n",out);
    for (int i=1;i<=p->n;i++) {
        statement *s=p->code+i;
        fprintf(out,"    {.op=%s, .name=%s, .fn=%s, .list=%s, .item=%s, .once=%s,\n"
            "     .ref=%d, .from=%d, .to=%d, .end=%d, .quant=%d, .negate=%d, .gate=%d, .percent=%d, .weight=%.17g",
            quote(p,s->op),quote(p,s->name),quote(p,s->fn),quote(p,s->list),quote(p,s->item),quote(p,s->once),
            s->ref,s->from,s->to,s->end,s->quant,s->negate,s->gate,s->percent,s->weight);
        if(s->support)fputs(", .support=true",out);
        if(s->hasrate||s->recovered)fprintf(out,", .adaptive=true,.grow=%d,.rate=%.17g,.recovery=%.17g,.bound=%.17g",s->grow,s->rate,s->recovery,s->bounded?s->bound:(s->grow?2.:0.));
        if (eq(s->op,"case")) fprintf(out,", .options={.method=%s,.alpha=%.17g,.n=%.17g,.retention=%.17g}",
                s->cycles?"TOULMIN_RECURSIVE":"TOULMIN_MATRIX",s->alpha,s->exponent,s->retention);
        for (int j=0;j<2;j++) if (s->option_keys[j])
            fprintf(out,", .option_keys[%d]=%s, .option_subs[%d]=%s",j,quote(p,s->option_keys[j]),j,quote(p,s->option_subs[j]));
        if (s->pkg) fprintf(out,", .registry=&tangostd_%s_funcs, .binding=\"tangostd/%s\"",s->pkg,s->pkg);
        else if (s->fn) fprintf(out,", .binding=%s",quote(p,keep(p,xasprintf("host/%s",s->fn))));
        if (s->argc) fprintf(out,", .argc=%d, .args=tg_args%d",s->argc,i);
        fputs("},\n",out);
    }
    fputs("};\nstatic const tg_instruction *tg_code(void) { return tg_ops; }\n"
          "static size_t tg_count(void) { return sizeof tg_ops / sizeof *tg_ops; }\n"
          "toulmin_error *tango_checking(const char *name, toulmin_context *ctx, const toulmin_registry *host, double *v) {\n"
          "    if (!ctx || !name || !v) return toulmin_errorf(\"invalid case arguments\");\n"
          "    for (size_t i=1;i<tg_count();i++) if (!strcmp(tg_ops[i].op,\"case\") && !strcmp(tg_ops[i].name,name))\n"
          "        return tg_judge((int)i,ctx,host,v);\n"
          "    return toulmin_errorf(\"unknown case: %s\",name);\n}\n"
          "toulmin_error *tango_provide(const char *name, toulmin_context *ctx, const toulmin_registry *host) {\n"
          "    if (!ctx || !name) return toulmin_errorf(\"invalid endpoint arguments\");\n"
          "    for (size_t i=1;i<tg_count();i++) if (!strcmp(tg_ops[i].op,\"provide\") && !strcmp(tg_ops[i].name,name))\n"
          "        return tg_steps((int)i,ctx,ctx,host,\"\");\n"
          "    return toulmin_errorf(\"unknown endpoint: %s\",name);\n}\n",out);
}

static int is_doc(const struct dirent *e) {
    return has_suffix(e->d_name, ".tango.md");
}

static int generate(const char *path, const char *dest, FILE *out, FILE *err) {
    parser p={.err=err,.path=path};
    strvec files={0};
    struct stat st;
    if (stat(path,&st)) { fprintf(err,"%s: %s\n",path,strerror(errno)); return 1; }
    if (S_ISDIR(st.st_mode)) {
        struct dirent **names=NULL;
        int n=scandir(path,&names,is_doc,alphasort);
        if (n<=0) { fprintf(err,"%s: no TANGEUL documents\n",path); free(names); return 1; }
        for (int i=0;i<n;i++) {
            strvec_push(&files,path_join(path,names[i]->d_name));
            free(names[i]);
        }
        free(names);
    } else strvec_push(&files,xstrdup(path));
    for (size_t file=0;file<files.n && !p.failed;file++) {
        p.path=files.v[file];
        p.base=p.n;
        p.line=p.section=p.parent=0;
        p.subject=NULL;
        size_t len;
        char *src=read_file(p.path,&len);
        if (!src) { fail(&p,"cannot read document"); break; }
        if (strlen(src)!=len) fail(&p,"embedded NUL");
        size_t count=2+p.n;
        for (size_t i=0;i<len;i++) if (src[i]=='\n') count++;
        p.code=xrealloc(p.code,count*sizeof *p.code);
        char *next=src;
        while (next && !p.failed) {
            char *a=next;
            next=strchr(a,'\n');
            if (next) *next++=0;
            size_t n=strlen(a);
            while (n && isspace((unsigned char)a[n-1])) a[--n]=0;
            p.line++;
            p.tok="";
            line(&p,a);
            if (*p.tok) fail(&p,"trailing tokens");
        }
        free(src);
        if (!p.parent || !p.subject) fail(&p,"missing subject or case/endpoint");
    }
    if (!p.failed) validate(&p);
    if (!p.failed && dest && !has_suffix(dest,".c")) {
        if (mkdir(dest,0755) && errno!=EEXIST) fail(&p,"cannot create output directory");
        dest=keep(&p,path_join(dest,"tango_gen.c"));
    }
    if (!p.failed) {
        FILE *f=dest?fopen(dest,"w"):out;
        if (!f) fail(&p,"cannot open output");
        else {
            emit(&p,f);
            if (ferror(f)) fail(&p,"write failed");
            if (dest && fclose(f)) fail(&p,"close failed");
        }
    }
    strvec_free(&files);
    free(p.code);
    strvec_free(&p.strings);
    return p.failed?1:0;
}

int tango_gen(int argc, char **argv, FILE *out, FILE *err) {
    const char *path=NULL,*dest=NULL;
    const char *usage="Usage: tango gen PATH [-t c] [-o OUT]\n";
    for (int i=2;i<argc;i++) {
        if (eq(argv[i],"-h") || eq(argv[i],"--help")) { fputs(usage,out); return 0; }
        if ((eq(argv[i],"-t") || eq(argv[i],"--target")) && i+1<argc) {
            if (!eq(argv[++i],"c")) { fputs(usage,err); return 2; }
        } else if ((eq(argv[i],"-o") || eq(argv[i],"--out")) && i+1<argc) dest=argv[++i];
        else if (!path && argv[i][0]!='-') path=argv[i];
        else { fputs(usage,err); return 2; }
    }
    if (!path) { fputs(usage,err); return 2; }
    return generate(path,dest,out,err);
}
