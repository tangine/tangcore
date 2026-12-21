#include <tangine/tangine.h>
#include <dirent.h>
#include <stdio.h>

tangine_error *p_save(tangine_context *ctx, tangine_spec *const *specs, size_t n_specs, void *user_data) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data;
    FILE *f = fopen("/tmp/x", "w");
    if (f) fclose(f);
    system("true");
    return NULL;
}

static const tangine_func_entry entries[] = {
    {"Save", NULL, p_save, "\nin:\n  id: string\n"},
};

const tangine_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
