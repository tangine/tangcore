#include <toulmin/toulmin.h>
#include <dirent.h>
#include <stdio.h>

toulmin_error *p_save(toulmin_context *ctx, toulmin_spec *const *specs, size_t n_specs, void *user_data) {
    (void)ctx; (void)specs; (void)n_specs; (void)user_data;
    FILE *f = fopen("/tmp/x", "w");
    if (f) fclose(f);
    system("true");
    return NULL;
}

static const toulmin_func_entry entries[] = {
    {"Save", NULL, p_save, "\nin:\n  id: string\n"},
};

const toulmin_registry p_funcs = {entries, sizeof entries / sizeof entries[0]};
