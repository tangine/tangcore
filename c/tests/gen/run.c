#include "generated.c"
#include <assert.h>

static int sum;
static toulmin_status contains(toulmin_context *ctx,toulmin_spec *const *a,size_t n,void *ud,double *v,void **ev) {
    (void)ud;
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
    const toulmin_func_entry entries[]={{"score",score,NULL,NULL},{"record",NULL,record,NULL},{"contains",contains,NULL,NULL}};
    toulmin_registry host={entries,3};
    double v;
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
    bool done=false;
    assert(!tango_internal("every","1s",c,&host,&done) && done);
    toulmin_value_list_append(xs,toulmin_value_float(-1));
    assert(!tango_internal("every","1s",c,&host,&done) && !done && sum==2);
    assert(!tango_internal("on","start",c,&host,&done) && sum==3);
    assert(!tango_provide("inspect",c,&host) && sum==13);
    assert(!tango_provide("inspect",c,&host) && sum==13);
    assert(!tango_provide("검사",c,&host) && sum==15);
    assert(!c->get(c,"item") && !c->get(c,"label"));
    toulmin_map_context_destroy(c);
}
