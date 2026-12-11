#include <toulmin/toulmin.h>

toulmin_status p_is_ok(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TOULMIN_OK;
}

toulmin_status p_is_old(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, bool *out_activated, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_activated = 1;
    return TOULMIN_OK;
}

toulmin_error *p_save(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs, void *user_data) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data;
    return NULL;
}

static const toulmin_func_entry entries[] = {
    {"IsOk", p_is_ok, NULL, "\nin:\n  amount: int64\n"},
    {"Missing", NULL, NULL, "\nin:\n  amount: int64\n"},
    {"IsGone", p_is_gone, NULL, "\nin:\n  amount: int64\n"},
    {"IsOld", p_is_old, NULL, "\nin:\n  amount: int64\n"},
    {"Save", p_save, NULL, "\nin:\n  amount: int64\n"},
    {"Wrong", p_is_ok, NULL, "\nin:\n  amount: int64\n"},
};

const toulmin_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
