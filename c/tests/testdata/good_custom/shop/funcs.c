#include "shop.h"

static const tangine_func_entry entries[] = {
    {"IsBig", shop_is_big, NULL, "\nin:\n  amount: int64\n"},
    {"Charge", NULL, shop_charge, "\nin:\n  id: string\nout:\n  ok: bool\n"},
};

const tangine_registry shop_funcs = {entries, sizeof entries / sizeof entries[0]};
