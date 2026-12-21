#include "generated.c"
#include <assert.h>
#include <math.h>

static int sum, reads, evaluated;
static tangine_error *inspect_judgment(tangine_context *ctx,tangine_spec *const *a,size_t n,void *ud) {
    (void)ud;
    tangine_value *record=NULL, *value=NULL, *rows=NULL, *name=NULL, *ev=NULL;
    assert(tangine_specs_get(ctx,a,n,"record",&record));
    assert(tangine_specs_get(ctx,a,n,"value",&value) && tangine_value_as_float(value)==1);
    assert(tangine_specs_get(ctx,a,n,"rows",&rows) && tangine_value_len(rows)==1);
    tangine_value *row=tangine_value_list_at(rows,0);
    assert(tangine_value_map_get(row,"name",&name));
    assert(!strcmp(tangine_value_as_string(name,NULL),reads==2?"등록":"allowed"));
    assert(tangine_value_map_get(row,"evidence",&ev));
    assert(!strcmp(tangine_value_as_string(ev,NULL),"red"));
    tangine_value_release(record); tangine_value_release(value); tangine_value_release(rows);
    reads++;
    return NULL;
}
static tangine_status contains(tangine_context *ctx,tangine_spec *const *a,size_t n,void *ud,double *v,void **ev) {
    (void)ud;
    evaluated++;
    size_t count;
    const char *const *items=tangine_string_list_spec_items(a[0],&count);
    assert(count==3 && !strcmp(items[0],items[2]));
    tangine_value *x=NULL;
    assert(tangine_specs_get(ctx,a,n,"value",&x));
    *v=!strcmp(items[0],tangine_value_as_string(x,NULL)) ? 1 : -1;
    *ev=x;
    return TANGINE_OK;
}
static tangine_status score(tangine_context *ctx, tangine_spec *const *a, size_t n, void *ud, double *v, void **ev) {
    (void)ud;
    tangine_value *x=NULL;
    if (!tangine_specs_get(ctx,a,n,"value",&x)) return TANGINE_ERR_RULE;
    *v=tangine_value_as_float(x);
    *ev=x;
    return TANGINE_OK;
}

static tangine_error *record(tangine_context *ctx,tangine_spec *const *a,size_t n,void *ud) {
    assert(ud==&sum);
    if (ctx->get(ctx,"item")) {
        tangine_value *v=NULL;
        assert(tangine_specs_get(ctx,a,n,"value",&v));
        assert(tangine_value_as_float(v)==tangine_value_as_float(ctx->get(ctx,"item")));
        tangine_value_release(v);
    }
    tangine_value *x=NULL;
    tangine_error *err=tangine_arg(ctx,a,n,"label",TANGINE_VALUE_INT,&x);
    if (!err) sum+=(int)tangine_value_as_int(x);
    tangine_value_release(x);
    return err;
}

int main(void) {
    tangine_context *c=tangine_map_context_create();
    tangine_map_context_set_value_destructor(c,tangine_value_release);
    c->set(c,"host/record",tangine_value_ptr("host/record",&sum,NULL));
    const tangine_func_entry entries[]={{"score",score,NULL,NULL},{"record",NULL,record,NULL},{"contains",contains,NULL,NULL},
        {"inspectJudgment",NULL,inspect_judgment,NULL}};
    tangine_registry host={entries,4};
    assert(!tangdown_provide("report",c,&host) && evaluated==1 && reads==2);
    assert(!tangdown_provide("보고",c,&host) && evaluated==2 && reads==3);
    double v;
    double x=.8,y=.4;
    for(int i=0;i<100;i++) {
        double old=x;
        y=fmax(0.,y);
        x=(1.5*.8-y*y)/(1.5+y*y);
        y=(1.5*.4-old*old)/(1.5+old*old);
    }
    double expected=2/(1+x*x/1.5)-1;
    assert(!tangdown_checking("scaled",c,&host,&v) && fabs(v-(2/(1+.64/1.5)-1))<1e-11);
    assert(!tangdown_checking("advance",c,&host,&v) && fabs(v-expected)<1e-11);
    tangine_error *missing=tangdown_checking("전진",c,&host,&v);
    assert(missing);
    tangine_error_free(missing);
    tangine_value *tune=tangine_value_map();
    tangine_value_map_set(tune,"alpha",tangine_value_float(1.5));
    c->set(c,"tune",tune);
    c->set(c,"power",tangine_value_int(2));
    assert(!tangdown_checking("전진",c,&host,&v) && fabs(v-expected)<1e-11);
    assert(!tangdown_checking("selection",c,&host,&v) && v==1);
    assert(!tangdown_checking("등록 여부",c,&host,&v) && v==1);
    tangine_error *err=tangdown_provide("inspect",c,&host);
    assert(err);
    tangine_error_free(err);
    tangine_value *xs=tangine_value_list(), *ys=tangine_value_list();
    c->set(c,"items",xs);
    c->set(c,"labels",ys);
    assert(!tangdown_checking("good batch",c,&host,&v) && v==1);
    assert(!tangdown_checking("one good",c,&host,&v) && v==-1);
    tangine_value_list_append(xs,tangine_value_float(0.5));
    tangine_value_list_append(xs,tangine_value_float(0.75));
    tangine_value_list_append(ys,tangine_value_int(2));
    tangine_value_list_append(ys,tangine_value_int(3));
    assert(!tangdown_checking("정상",c,&host,&v) && v==0.5);
    assert(!tangdown_checking("one good",c,&host,&v) && v==0.75);
    tangine_value *j=c->get(c,"judgments"), *recorded=NULL, *rows=NULL, *evidence=NULL;
    assert(!tangine_value_map_get(j,"good",NULL));
    assert(tangine_value_map_get(j,"one good",&recorded));
    assert(tangine_value_map_get(recorded,"results",&rows));
    assert(tangine_value_map_get(tangine_value_list_at(rows,0),"evidence",&evidence));
    assert(tangine_value_len(evidence)==2);
    bool done=false;
    assert(!tangdown_internal("every","1s",c,&host,&done) && done);
    tangine_value_list_append(xs,tangine_value_float(-1));
    assert(!tangdown_internal("every","1s",c,&host,&done) && !done && sum==2);
    assert(!tangdown_internal("on","start",c,&host,&done) && sum==3);
    assert(!tangdown_provide("inspect",c,&host) && sum==13);
    assert(!tangdown_provide("inspect",c,&host) && sum==13);
    assert(!tangdown_provide("검사",c,&host) && sum==15);
    assert(!tangine_value_map_get(c->get(c,"judgments"),"good",NULL));
    assert(!c->get(c,"item") && !c->get(c,"label"));
    tangine_map_context_destroy(c);
}
