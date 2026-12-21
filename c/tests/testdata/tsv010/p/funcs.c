#include <tangine/tangine.h>

tangine_status p_is_ok(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TANGINE_OK;
}

tangine_status p_is_hidden(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TANGINE_OK;
}

tangine_error *p_send(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs, void *user_data) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data;
    return NULL;
}

static const tangine_func_entry entries[] = {
    {"IsOk", p_is_ok, NULL, "\nin:\n  amount: int64\n"},
};

const tangine_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
