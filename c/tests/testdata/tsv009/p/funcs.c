#include <toulmin/toulmin.h>

toulmin_status p_is_ok(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TOULMIN_OK;
}

toulmin_status p_is_big(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TOULMIN_OK;
}

static const toulmin_func_entry entries[] = {
    {"IsOk", p_is_ok, NULL, "\nin:\n  a: [\n"},
    {"IsBig", p_is_big, NULL, "\nin:\n  a: int64\nout:\n  b: bool\n"},
};

const toulmin_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
