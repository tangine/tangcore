#include "generated.c"
#include <assert.h>
#include <math.h>

static int sum, reads, evaluated;
static toulmin_error *inspect_judgment(toulmin_context *ctx,toulmin_spec *const *a,size_t n,void *ud) {
    (void)ud;
    toulmin_value *record=NULL, *value=NULL, *rows=NULL, *name=NULL, *ev=NULL;
    assert(toulmin_specs_get(ctx,a,n,"record",&record));
    assert(toulmin_specs_get(ctx,a,n,"value",&value) && toulmin_value_as_float(value)==1);
    assert(toulmin_specs_get(ctx,a,n,"rows",&rows) && toulmin_value_len(rows)==1);
    toulmin_value *row=toulmin_value_list_at(rows,0);
    assert(toulmin_value_map_get(row,"name",&name));
    assert(!strcmp(toulmin_value_as_string(name,NULL),reads==2?"등록":"allowed"));
    assert(toulmin_value_map_get(row,"evidence",&ev));
    assert(!strcmp(toulmin_value_as_string(ev,NULL),"red"));
    toulmin_value_release(record); toulmin_value_release(value); toulmin_value_release(rows);
    reads++;
    return NULL;
}
static toulmin_status contains(toulmin_context *ctx,toulmin_spec *const *a,size_t n,void *ud,double *v,void **ev) {
    (void)ud;
    evaluated++;
    size_t count;
    const char *const *items=toulmin_string_list_spec_items(a[0],&count);
    assert(count==3 && !strcmp(items[0],items[2]));
    toulmin_value *x=NULL;
    assert(toulmin_specs_get(ctx,a,n,"value",&x));
    *v=!strcmp(items[0],toulmin_value_as_string(x,NULL)) ? 1 : -1;
    *ev=x;
    return TOULMIN_OK;
}
static toulmin_status score(toulmin_context *ctx, toulmin_spec *const *a, size_t n, void *ud, double *v, void **ev) {
    (void)ud;
    toulmin_value *x=NULL;
    if (!toulmin_specs_get(ctx,a,n,"value",&x)) return TOULMIN_ERR_RULE;
    *v=toulmin_value_as_float(x);
    *ev=x;
    return TOULMIN_OK;
}

static toulmin_error *record(toulmin_context *ctx,toulmin_spec *const *a,size_t n,void *ud) {
    assert(ud==&sum);
    if (ctx->get(ctx,"item")) {
        toulmin_value *v=NULL;
        assert(toulmin_specs_get(ctx,a,n,"value",&v));
        assert(toulmin_value_as_float(v)==toulmin_value_as_float(ctx->get(ctx,"item")));
        toulmin_value_release(v);
    }
    toulmin_value *x=NULL;
    toulmin_error *err=toulmin_arg(ctx,a,n,"label",TOULMIN_VALUE_INT,&x);
    if (!err) sum+=(int)toulmin_value_as_int(x);
    toulmin_value_release(x);
    return err;
}

int main(void) {
    toulmin_context *c=toulmin_map_context_create();
    toulmin_map_context_set_value_destructor(c,toulmin_value_release);
    c->set(c,"host/record",toulmin_value_ptr("host/record",&sum,NULL));
    const toulmin_func_entry entries[]={{"score",score,NULL,NULL},{"record",NULL,record,NULL},{"contains",contains,NULL,NULL},
        {"inspectJudgment",NULL,inspect_judgment,NULL}};
    toulmin_registry host={entries,4};
    assert(!tango_provide("report",c,&host) && evaluated==1 && reads==2);
    assert(!tango_provide("보고",c,&host) && evaluated==2 && reads==3);
    double v;
    double x=.8,y=.4;
    for(int i=0;i<100;i++) {
        double old=x;
        x=(1.5*.8-y*y)/(1.5+y*y);
        y=fmax(0,(1.5*.4-old*old)/(1.5+old*old));
    }
    double expected=2/(1+x*x/1.5)-1;
    assert(!tango_checking("scaled",c,&host,&v) && fabs(v-(2/(1+.64/1.5)-1))<1e-11);
    assert(!tango_checking("advance",c,&host,&v) && fabs(v-expected)<1e-11);
    toulmin_error *missing=tango_checking("전진",c,&host,&v);
    assert(missing);
    toulmin_error_free(missing);
    toulmin_value *tune=toulmin_value_map();
    toulmin_value_map_set(tune,"alpha",toulmin_value_float(1.5));
    c->set(c,"tune",tune);
    c->set(c,"power",toulmin_value_int(2));
    assert(!tango_checking("전진",c,&host,&v) && fabs(v-expected)<1e-11);
    assert(!tango_checking("selection",c,&host,&v) && v==1);
    assert(!tango_checking("등록 여부",c,&host,&v) && v==1);
    toulmin_error *err=tango_provide("inspect",c,&host);
    assert(err);
    toulmin_error_free(err);
    toulmin_value *xs=toulmin_value_list(), *ys=toulmin_value_list();
    c->set(c,"items",xs);
    c->set(c,"labels",ys);
    assert(!tango_checking("good batch",c,&host,&v) && v==1);
    assert(!tango_checking("one good",c,&host,&v) && v==-1);
    toulmin_value_list_append(xs,toulmin_value_float(0.5));
    toulmin_value_list_append(xs,toulmin_value_float(0.75));
    toulmin_value_list_append(ys,toulmin_value_int(2));
    toulmin_value_list_append(ys,toulmin_value_int(3));
    assert(!tango_checking("정상",c,&host,&v) && v==0.5);
    assert(!tango_checking("one good",c,&host,&v) && v==0.75);
    toulmin_value *j=c->get(c,"judgments"), *recorded=NULL, *rows=NULL, *evidence=NULL;
    assert(!toulmin_value_map_get(j,"good",NULL));
    assert(toulmin_value_map_get(j,"one good",&recorded));
    assert(toulmin_value_map_get(recorded,"results",&rows));
    assert(toulmin_value_map_get(toulmin_value_list_at(rows,0),"evidence",&evidence));
    assert(toulmin_value_len(evidence)==2);
    bool done=false;
    assert(!tango_internal("every","1s",c,&host,&done) && done);
    toulmin_value_list_append(xs,toulmin_value_float(-1));
    assert(!tango_internal("every","1s",c,&host,&done) && !done && sum==2);
    assert(!tango_internal("on","start",c,&host,&done) && sum==3);
    assert(!tango_provide("inspect",c,&host) && sum==13);
    assert(!tango_provide("inspect",c,&host) && sum==13);
    assert(!tango_provide("검사",c,&host) && sum==15);
    assert(!toulmin_value_map_get(c->get(c,"judgments"),"good",NULL));
    assert(!c->get(c,"item") && !c->get(c,"label"));
    assert(!tango_provide("실험",c,&host));
    toulmin_value *state=NULL,*result=NULL;
    assert(toulmin_value_map_get(c->get(c,"judgments"),"제어",&state));
    assert(toulmin_value_map_get(state,"verdict",&result));
    assert(fabs(toulmin_value_as_float(result)-.1)<1e-12);
    assert(toulmin_value_map_get(c->get(c,"judgments"),"증폭",&state));
    assert(toulmin_value_map_get(state,"verdict",&result));
    assert(fabs(toulmin_value_as_float(result)-1.44/2.44)<1e-12);
    assert(toulmin_value_map_get(c->get(c,"judgments"),"한도",&state));
    assert(toulmin_value_map_get(state,"verdict",&result));
    assert(fabs(toulmin_value_as_float(result)-1.3/2.3)<1e-12);
    toulmin_map_context_destroy(c);
}
