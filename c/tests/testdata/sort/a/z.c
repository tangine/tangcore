#include <toulmin/toulmin.h>

toulmin_status a_is_z(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TOULMIN_OK;
}

toulmin_status a_is_y(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TOULMIN_OK;
}
