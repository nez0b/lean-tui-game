#ifndef LEAN_VOYAGE_BRIDGE_H
#define LEAN_VOYAGE_BRIDGE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/// Run `voyage_check` against bundled Lean libs. Returns a UTF-8 JSON string (thread-local buffer).
const char *lean_voyage_check(const char *bundle_root, const char *source);

/// Elaborate `source` with an appended `#eval main`; JSON may include `evalOutput`.
const char *lean_voyage_run(const char *bundle_root, const char *source);

/// Ablation knobs: reuseImports / singleThread / freeRegions are 0 or 1. Clears env cache.
void lean_voyage_set_config(int reuse_imports, int single_thread, int free_regions);

/// Clear the shared import Environment cache (does not unmap already-leaked regions).
void lean_voyage_clear_env_cache(void);

/// Olean loader counters (process-wide). Reset with lean_voyage_reset_mmap_stats.
typedef struct {
  uint64_t batches;
  uint64_t mmap_success;
  uint64_t mmap_fallback;
  uint64_t files_attempted;
} lean_voyage_mmap_stats;

lean_voyage_mmap_stats lean_voyage_get_mmap_stats(void);
void lean_voyage_reset_mmap_stats(void);

#ifdef __cplusplus
}
#endif

#endif
