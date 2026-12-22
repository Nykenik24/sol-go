// Native AddressSanitizer check of the shim's memory ownership assumptions.
#include <assert.h>
#include "shim.c"

int main(void) {
    // Parsed values must not point into the input buffer.
    char *src = strdup("{\"k\": [1, \"hi\"]}");
    sol_value *doc = w_parse(src);
    memset(src, 0, strlen(src));
    free(src);
    assert(doc);
    const sol_entry *e = w_object_entry(w_obj(doc), 0);
    assert(strcmp(w_entry_key(e), "k") == 0);
    const sol_value *str = w_array_get(w_arr(w_entry_value(e)), 1);
    assert(w_str_len(str) == 2 && memcmp(w_str_data(str), "hi", 2) == 0);
    w_free(doc);

    // Building: a double free, use-after-free or leak here means an
    // ownership assumption in shim.c is wrong.
    sol_value *root = w_new_object();
    sol_value *arr = w_new_array();
    assert(root && arr);
    assert(w_array_append(w_arr(arr), w_new_str("a string")));
    char *key = strdup("list");
    assert(w_object_set(w_obj(root), key, arr));
    free(key);
    char *out = w_stringify(root, 2);
    assert(out);
    free(out);
    w_free(root);

    sol_value *obj = w_new_object();
    assert(obj);
    assert(w_object_set(w_obj(obj), "a", w_new_int(1)));
    assert(w_object_set(w_obj(obj), "a", w_new_int(2)));
    char *indented = w_stringify_indent(obj, 1);
    assert(indented);
    free(indented);
    w_free(obj);
    sol_free_error(&g_err);
    return 0;
}
