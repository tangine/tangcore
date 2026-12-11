#include "shop.h"

static const toulmin_func_entry entries[] = {
    {"IsBig", shop_is_big, NULL, "\nin:\n  amount: int64\n"},
    {"Charge", NULL, shop_charge, "\nin:\n  id: string\nout:\n  ok: bool\n"},
};

const toulmin_registry shop_funcs = {entries, sizeof entries / sizeof entries[0]};
