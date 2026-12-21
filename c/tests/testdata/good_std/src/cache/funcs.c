#include <tangstd/cache.h>

static const tangine_func_entry entries[] = {
    {"Get", NULL, tangstd_cache_get, "\nin:\n  key: string\n"},
};

const tangine_registry tangstd_cache_funcs = {entries, sizeof entries / sizeof entries[0]};
