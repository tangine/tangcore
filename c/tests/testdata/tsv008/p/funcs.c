#include <tangine/tangine.h>

tangine_status p_is_ok(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TANGINE_OK;
}

tangine_status p_is_old(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs,
    void *user_data, bool *out_activated, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_activated = 1;
    return TANGINE_OK;
}

tangine_error *p_save(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs, void *user_data) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data;
    return NULL;
}

static const tangine_func_entry entries[] = {
    {"IsOk", p_is_ok, NULL, "\nin:\n  amount: int64\n"},
    {"Missing", NULL, NULL, "\nin:\n  amount: int64\n"},
    {"IsGone", p_is_gone, NULL, "\nin:\n  amount: int64\n"},
    {"IsOld", p_is_old, NULL, "\nin:\n  amount: int64\n"},
    {"Save", p_save, NULL, "\nin:\n  amount: int64\n"},
    {"Wrong", p_is_ok, NULL, "\nin:\n  amount: int64\n"},
};

const tangine_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
