#include <tangine/tangine.h>

extern const tangine_func_entry *make_entries(void);

const tangine_registry p_funcs = {make_entries(), 0};
