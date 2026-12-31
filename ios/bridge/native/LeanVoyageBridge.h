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

#ifdef __cplusplus
}
#endif

#endif