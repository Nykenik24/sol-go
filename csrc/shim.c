#include "sol.h"
#include "format/format.h"
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#ifdef __wasm__
#define EXPORT(name) __attribute__((export_name(#name))) name
#else
#define EXPORT(name) name
#endif

// Stable type codes, mirrored in raw.go. Upstream may reorder its enum freely.
enum { W_NULL, W_BOOL, W_INT, W_FLOAT, W_STRING, W_CHAR, W_ARRAY, W_OBJECT };

static sol_error g_err;     // last parse error
static sol_error g_scratch; // accessor errors; Go checks the type first

void *EXPORT(w_alloc)(size_t n) { return malloc(n); }
void EXPORT(w_dealloc)(void *p) { free(p); }
size_t EXPORT(w_strlen)(const char *s) { return s ? strlen(s) : 0; }

// --- parsing and errors ---
sol_value *EXPORT(w_parse)(const char *src) {
  sol_free_error(&g_err);
  memset(&g_err, 0, sizeof g_err);
  sol_value *out = NULL;
  return sol_parse(src, &out, &g_err) ? out : NULL;
}
void EXPORT(w_free)(sol_value *v) { sol_free(v); }

const char *EXPORT(w_err_kind)(void) { return sol_etype2str(g_err.type); }
const char *EXPORT(w_err_message)(void) { return g_err.message; }
const char *EXPORT(w_err_span)(void) { return g_err.span; }
size_t EXPORT(w_err_pos)(void) { return g_err.pos; }
size_t EXPORT(w_err_len)(void) { return g_err.len; }
size_t EXPORT(w_err_line)(void) { return g_err.line; }

// --- reading ---
int EXPORT(w_type)(const sol_value *v) {
  switch (sol_value_type(v)) {
  case SOL_NULL:
    return W_NULL;
  case SOL_BOOL:
    return W_BOOL;
  case SOL_INTEGER:
    return W_INT;
  case SOL_FLOAT:
    return W_FLOAT;
  case SOL_STRING:
    return W_STRING;
  case SOL_CHARACTER:
    return W_CHAR;
  case SOL_ARRAY:
    return W_ARRAY;
  case SOL_OBJECT:
    return W_OBJECT;
  default:
    return -1;
  }
}
int EXPORT(w_bool)(const sol_value *v) {
  return sol_value_get_bool(v, &g_scratch);
}
int64_t EXPORT(w_int)(const sol_value *v) {
  return sol_value_get_int(v, &g_scratch);
}
double EXPORT(w_float)(const sol_value *v) {
  return sol_value_get_float(v, &g_scratch);
}
int EXPORT(w_char)(const sol_value *v) {
  return (unsigned char)sol_value_get_char(v, &g_scratch);
}
const char *EXPORT(w_str_data)(const sol_value *v) {
  return sol_value_get_str(v, &g_scratch).data;
}
size_t EXPORT(w_str_len)(const sol_value *v) {
  return sol_value_get_str(v, &g_scratch).length;
}
sol_array *EXPORT(w_arr)(const sol_value *v) {
  return sol_value_get_arr(v, &g_scratch);
}
sol_object *EXPORT(w_obj)(const sol_value *v) {
  return sol_value_get_obj(v, &g_scratch);
}

size_t EXPORT(w_array_size)(const sol_array *a) { return sol_array_size(a); }
sol_value *EXPORT(w_array_get)(const sol_array *a, size_t i) {
  return sol_array_get(a, i);
}
size_t EXPORT(w_object_size)(const sol_object *o) { return sol_object_size(o); }
sol_entry *EXPORT(w_object_entry)(const sol_object *o, size_t i) {
  return sol_object_geti(o, i);
}
const char *EXPORT(w_entry_key)(const sol_entry *e) { return sol_entry_key(e); }
const sol_value *EXPORT(w_entry_value)(const sol_entry *e) {
  return sol_entry_value(e);
}

// --- building ---
sol_value *EXPORT(w_new_null)(void) { return sol_value_new_null(); }
sol_value *EXPORT(w_new_bool)(int b) { return sol_value_new_bool(b != 0); }
sol_value *EXPORT(w_new_int)(int64_t i) { return sol_value_new_int(i); }
sol_value *EXPORT(w_new_float)(double f) { return sol_value_new_float(f); }
sol_value *EXPORT(w_new_char)(int c) { return sol_value_new_char((char)c); }
sol_value *EXPORT(w_new_str)(const char *s) { return sol_value_new_str(s); }

// ASSUMPTION: an empty format string builds an empty container.
sol_value *EXPORT(w_new_array)(void) { return sol_value_new_arr(""); }
sol_value *EXPORT(w_new_object)(void) { return sol_value_new_obj(""); }

// Both functions below consume `child`: Go must not use or free it afterwards.
// ASSUMPTION: append deep-copies the value (it takes a const pointer).
int EXPORT(w_array_append)(sol_array *a, sol_value *child) {
  int ok = sol_array_append(a, child);
  sol_free(child);
  return ok;
}
// ASSUMPTION: set takes ownership of the value on success, and copies the key.
int EXPORT(w_object_set)(sol_object *o, const char *key, sol_value *child) {
  int ok = sol_object_set(o, key, child);
  sol_free(child);
  return ok;
}

// --- serializing ---
// ASSUMPTION: the returned string is malloc'd and owned by the caller.
char *EXPORT(w_stringify)(sol_value *v, int style) {
  const sol_fmt_options *o = style == 1   ? &SOL_FORMAT_MINI
                             : style == 2 ? &SOL_FORMAT_JSON
                                          : &SOL_FORMAT_DEFAULT;
  return sol_stringify(v, o);
}
char *EXPORT(w_stringify_indent)(sol_value *v, int indent) {
  if (!v || indent < 0)
    return NULL;
  sol_fmt_writer w = {
      .data = NULL,
      .length = 0,
      .capacity = 0,
      .indent = (unsigned int)indent,
      .options = &SOL_FORMAT_DEFAULT,
      .failed = false,
  };
  write_value(&w, v);
  if (w.failed) {
    free(w.data);
    return NULL;
  }
  if (!w.data) {
    w.data = calloc(1, 1);
    if (!w.data)
      return NULL;
  }
  return w.data;
}
