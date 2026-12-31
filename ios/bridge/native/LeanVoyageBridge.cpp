#include <exception>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string>
#include <vector>
#include <unistd.h>

#include <lean/lean.h>

#include "runtime/thread.h"

#include "LeanVoyageBridge.h"

extern "C" {
lean_object *initialize_voyage__check_VoyageCheck(uint8_t builtin);
void lean_initialize();
void lean_init_task_manager();
void lean_enable_initializer_execution();
void lean_io_mark_end_initialization();
lean_object *voyage_check(b_lean_obj_arg bundleRoot, b_lean_obj_arg source);
lean_object *voyage_run(b_lean_obj_arg bundleRoot, b_lean_obj_arg source);

static std::string g_bridge_output;

static bool ensure_lean_initialized() {
  static bool runtime_initialized = false;
  static bool module_initialized = false;
  static bool task_manager_initialized = false;

  if (!runtime_initialized) {
    lean_initialize();
    runtime_initialized = true;
  }

  if (!task_manager_initialized) {
    lean_init_task_manager();
    task_manager_initialized = true;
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

static std::string json_escape(const std::string &s) {
  std::string o;
  o.reserve(s.size() + 8);
  for (unsigned char c : s) {
    switch (c) {
    case '\\': o += "\\\\"; break;
    case '"': o += "\\\""; break;
    case '\n': o += "\\n"; break;
    case '\r': o += "\\r"; break;
    case '\t': o += "\\t"; break;
    default:
      if (c < 0x20) {
        char buf[8];
        snprintf(buf, sizeof(buf), "\\u%04x", c);
        o += buf;
      } else {
        o += static_cast<char>(c);
      }
    }
  }
  return o;
}

/// `#eval main` prints via the Lean runtime to stdout; fold that into evalOutput.
static void inject_eval_output(std::string &json, const std::string &printed) {
  if (printed.empty()) {
    return;
  }
  std::string field = "\"evalOutput\":\"" + json_escape(printed) + "\"";
  auto pos = json.find("\"evalOutput\"");
  if (pos != std::string::npos) {
    auto colon = json.find(':', pos);
    auto start = json.find_first_not_of(" \t", colon + 1);
    if (start != std::string::npos && json[start] == '"') {
      auto end = start + 1;
      while (end < json.size()) {
        if (json[end] == '\\') {
          end += 2;
          continue;
        }
        if (json[end] == '"') {
          break;
        }
        end++;
      }
      if (end < json.size()) {
        json.replace(pos, end - pos + 1, field);
        return;
      }
    }
  }
  if (!json.empty() && json.back() == '}') {
    json.insert(json.size() - 1, "," + field);
  }
}

static std::string capture_stdout_during(
    lean_object *(*fn)(lean_object *, lean_object *), const char *bundle_root,
    const char *source) {
  std::string json;
  // iOS app sandbox: prefer TMPDIR over /tmp.
  const char *tmpdir = getenv("TMPDIR");
  if (tmpdir == nullptr || tmpdir[0] == '\0') {
    tmpdir = "/tmp";
  }
  std::string tmpl = std::string(tmpdir) + "leanvoyage-stdout-XXXXXX";
  std::vector<char> tmpl_buf(tmpl.begin(), tmpl.end());
  tmpl_buf.push_back('\0');
  int tmp_fd = mkstemp(tmpl_buf.data());
  if (tmp_fd < 0) {
    run_lean_io_string_fn(fn, bundle_root, source, json);
    return json;
  }
  fflush(stdout);
  int saved = dup(STDOUT_FILENO);
  if (dup2(tmp_fd, STDOUT_FILENO) < 0) {
    close(tmp_fd);
    if (saved >= 0) {
      close(saved);
    }
    unlink(tmpl_buf.data());
    run_lean_io_string_fn(fn, bundle_root, source, json);
    return json;
  }
  close(tmp_fd);

  run_lean_io_string_fn(fn, bundle_root, source, json);

  fflush(stdout);
  // Also flush the C FILE* that Lean wrapped at init.
  if (stdout != nullptr) {
    fflush(stdout);
  }
  if (saved >= 0) {
    dup2(saved, STDOUT_FILENO);
    close(saved);
  }

  std::string printed;
  FILE *f = fopen(tmpl_buf.data(), "rb");
  unlink(tmpl_buf.data());
  if (f) {
    char buf[4096];
    size_t n;
    while ((n = fread(buf, 1, sizeof(buf), f)) > 0) {
      printed.append(buf, n);
    }
    fclose(f);
  }
  inject_eval_output(json, printed);
  return json;
}

static const char *run_and_cache(
    lean_object *(*fn)(lean_object *, lean_object *), const char *bundle_root,
    const char *source, bool capture_stdout) {
  if (!ensure_lean_initialized()) {
    g_bridge_output =
        "{\"ok\":false,\"hasSorry\":false,\"axioms\":[],\"messages\":[{\"severity\":\"error\",\"caption\":\"bridge\",\"data\":\"Failed to initialize Lean runtime\",\"pos\":{\"line\":0,\"column\":0}}]}";
    return g_bridge_output.c_str();
  }
  if (capture_stdout) {
    g_bridge_output = capture_stdout_during(fn, bundle_root, source);
  } else {
    g_bridge_output.clear();
    run_lean_io_string_fn(fn, bundle_root, source, g_bridge_output);
  }
  return g_bridge_output.c_str();
}

const char *lean_voyage_check(const char *bundle_root, const char *source) {
  return run_and_cache(voyage_check, bundle_root, source, false);
}

const char *lean_voyage_run(const char *bundle_root, const char *source) {
  // `#eval` already captures stdout via withIsolatedStreams into info messages;
  // VoyageCheck folds that into evalOutput. No C-level stdout redirect needed.
  return run_and_cache(voyage_run, bundle_root, source, false);
}
}
