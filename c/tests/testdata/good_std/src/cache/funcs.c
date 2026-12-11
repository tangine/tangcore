#include <tangostd/cache.h>

static const toulmin_func_entry entries[] = {
    {"Get", NULL, tangostd_cache_get, "\nin:\n  key: string\n"},
};

const toulmin_registry tangostd_cache_funcs = {entries, sizeof entries / sizeof entries[0]};
