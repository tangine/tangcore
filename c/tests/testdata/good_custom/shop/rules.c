#include "shop.h"
#include <string.h>

tangine_status shop_is_big(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs,
    void *user_data, double *out_verdict, void **out_evidence) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data; (void)out_evidence;
    *out_verdict = 1;
    return TANGINE_OK;
}

static int helper(void) { return 0; }
