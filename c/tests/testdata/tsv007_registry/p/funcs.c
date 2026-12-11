#include <toulmin/toulmin.h>

extern const toulmin_func_entry *make_entries(void);

const toulmin_registry p_funcs = {make_entries(), 0};
