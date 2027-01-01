#include <exception>
#include <stdio.h>
#include <string>

#include <lean/lean.h>

#include "runtime/thread.h"

#include "LeanVoyageBridge.h"

extern "C" {
lean_object *initialize_voyage__check_VoyageCheck(uint8_t builtin);
void lean_initialize();
void lean_init_task_manager();
void lean_init_task_manager_using(unsigned num_workers);
void lean_enable_initializer_execution();
void lean_io_mark_end_initialization();
lean_object *voyage_check(b_lean_obj_arg bundleRoot, b_lean_obj_arg source);
lean_object *voyage_run(b_lean_obj_arg bundleRoot, b_lean_obj_arg source);
// @[export] IO functions: Lean emits these without an explicit world argument.
lean_object *voyage_set_config(uint8_t reuseImports, uint8_t singleThread, uint8_t freeRegions);
lean_object *voyage_clear_env_cache(void);

// Defined in library/module.cpp (patched).
void lean_voyage_mmap_stats_get(uint64_t *batches, uint64_t *success, uint64_t *fallback,
                                uint64_t *files);
void lean_voyage_mmap_stats_reset(void);

static std::string g_bridge_output;
static int g_reuse_imports = 1;
static int g_single_thread = 0;
static int g_free_regions = 0;
static bool g_task_manager_initialized = false;

static bool ensure_lean_initialized() {
  static bool runtime_initialized = false;
  static bool module_initialized = false;

  if (!runtime_initialized) {
    lean_initialize();
    runtime_initialized = true;
  }

  if (!g_task_manager_initialized) {
    if (g_single_thread) {
      // num_workers=0 leaves g_task_manager null and breaks promises used by elaboration.
      // Cap at 1 worker and also set Elab.async=false via voyage_set_config.
      lean_init_task_manager_using(1);
    } else {
      lean_init_task_manager();
    }
    g_task_manager_initialized = true;
  }

  lean_enable_initializer_execution();
  lean::initialize_thread();

  if (!module_initialized) {
    lean_object *init = initialize_voyage__check_VoyageCheck(1);
    if (lean_io_result_is_error(init)) {
      lean_dec_ref(init);
      return false;
    }
    lean_dec_ref(init);
    lean_io_mark_end_initialization();
    module_initialized = true;

    // Apply default config after module init.
    lean_object *cfg = voyage_set_config(static_cast<uint8_t>(g_reuse_imports != 0),
                                         static_cast<uint8_t>(g_single_thread != 0),
                                         static_cast<uint8_t>(g_free_regions != 0));
    if (lean_io_result_is_error(cfg)) {
      lean_dec_ref(cfg);
      return false;
    }
    lean_dec_ref(cfg);
  }

  return true;
}

static void run_lean_io_string_fn(
    lean_object *(*fn)(lean_object *, lean_object *), const char *bundle_root,
    const char *source, std::string &out) {
  try {
    lean_object *bundle_root_obj = lean_mk_string(bundle_root);
    lean_object *source_obj = lean_mk_string(source);
    lean_object *result = fn(bundle_root_obj, source_obj);
    if (lean_io_result_is_error(result)) {
      out = "{\"ok\":false,\"hasSorry\":false,\"axioms\":[],\"messages\":[{\"severity\":\"error\",\"caption\":\"bridge\",\"data\":\"Lean IO call failed\",\"pos\":{\"line\":0,\"column\":0}}]}";
    } else {
      const char *text = lean_string_cstr(lean_io_result_get_value(result));
      out = text == nullptr ? "" : text;
    }
    lean_dec_ref(result);
  } catch (const std::exception &ex) {
    out = std::string("{\"ok\":false,\"hasSorry\":false,\"axioms\":[],\"messages\":[{\"severity\":\"error\",\"caption\":\"bridge\",\"data\":\"Native exception: ") +
          (ex.what() == nullptr ? "unknown" : ex.what()) + "\"}]}";
  } catch (...) {
    out = "{\"ok\":false,\"hasSorry\":false,\"axioms\":[],\"messages\":[{\"severity\":\"error\",\"caption\":\"bridge\",\"data\":\"Native exception\"}]}";
  }
}

static const char *run_and_cache(lean_object *(*fn)(lean_object *, lean_object *),
                                 const char *bundle_root, const char *source) {
  if (!ensure_lean_initialized()) {
    g_bridge_output =
        "{\"ok\":false,\"hasSorry\":false,\"axioms\":[],\"messages\":[{\"severity\":\"error\",\"caption\":\"bridge\",\"data\":\"Failed to initialize Lean runtime\",\"pos\":{\"line\":0,\"column\":0}}]}";
    return g_bridge_output.c_str();
  }
  g_bridge_output.clear();
  run_lean_io_string_fn(fn, bundle_root, source, g_bridge_output);
  return g_bridge_output.c_str();
}

const char *lean_voyage_check(const char *bundle_root, const char *source) {
  return run_and_cache(voyage_check, bundle_root, source);
}

const char *lean_voyage_run(const char *bundle_root, const char *source) {
  return run_and_cache(voyage_run, bundle_root, source);
}

void lean_voyage_set_config(int reuse_imports, int single_thread, int free_regions) {
  g_reuse_imports = reuse_imports != 0;
  g_single_thread = single_thread != 0;
  g_free_regions = free_regions != 0;
  if (!ensure_lean_initialized()) {
    return;
  }
  lean_object *cfg = voyage_set_config(static_cast<uint8_t>(g_reuse_imports != 0),
                                       static_cast<uint8_t>(g_single_thread != 0),
                                       static_cast<uint8_t>(g_free_regions != 0));
  lean_dec_ref(cfg);
  lean_object *clr = voyage_clear_env_cache();
  lean_dec_ref(clr);
}

void lean_voyage_clear_env_cache(void) {
  if (!ensure_lean_initialized()) {
    return;
  }
  lean_object *clr = voyage_clear_env_cache();
  lean_dec_ref(clr);
}

lean_voyage_mmap_stats lean_voyage_get_mmap_stats(void) {
  lean_voyage_mmap_stats s{};
  lean_voyage_mmap_stats_get(&s.batches, &s.mmap_success, &s.mmap_fallback, &s.files_attempted);
  return s;
}

void lean_voyage_reset_mmap_stats(void) { lean_voyage_mmap_stats_reset(); }
}
