// The file system that Go sees: courses in memory, the player's files in
// localStorage. Go compiled for a browser sends every file call to
// globalThis.fs, which has the shape of Node's fs module.

export const ROOT = "/voyage";
export const PREFIX = "lean-voyage:"; // every page of a github.io account shares one storage

const mine = /^\/voyage\/(save|packs\/[^/]+\/workspace)\/(?!.*\.\.)/;
const temporary = /\/\.voyage-[^/]*$/;
/** Files that must survive closing the tab. */
export const kept = (path: string) => mine.test(path) && !temporary.test(path);

type File = { data: Uint8Array; time: number };
const files = new Map<string, File>();
const folders = new Set<string>(["/", ROOT, ROOT + "/packs"]);
const open = new Map<number, { path: string; file: File | null; at: number; append: boolean }>();
let nextFd = 10;

const encode = new TextEncoder(), decode = new TextDecoder();

const fail = (code: string, what = "") => Object.assign(new Error(`${code} ${what}`), { code });
const tidy = (path: string) => "/" + path.split("/").filter((p) => p && p !== ".").join("/");
const parent = (path: string) => path.slice(0, path.lastIndexOf("/")) || "/";
const addFolders = (path: string) => { for (let p = parent(path); !folders.has(p); p = parent(p)) folders.add(p); };

/** Adds a file that came with the page. */
export function supply(path: string, data: Uint8Array) {
  addFolders(path);
  files.set(path, { data, time: 0 });
}

/** Reads the player's files from the browser. */
export function restore() {
  for (let i = 0; i < localStorage.length; i++) {
    const key = localStorage.key(i)!;
    if (!key.startsWith(PREFIX + "/")) continue;
    const path = key.slice(PREFIX.length), value = localStorage.getItem(key)!;
    if (!kept(path)) continue;
    const cut = value.indexOf("\n");
    addFolders(path);
    files.set(path, { data: encode.encode(value.slice(cut + 1)), time: +value.slice(0, cut) || 0 });
  }
}

function keep(path: string, file: File) {
  try {
    localStorage.setItem(PREFIX + path, file.time + "\n" + decode.decode(file.data));
  } catch {
    throw fail("ENOSPC", path); // the game then says that it could not write
  }
}

/** Every file of the player, for the export button. */
export function progress(): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [path, f] of files) if (kept(path)) out[path.slice(ROOT.length + 1)] = decode.decode(f.data);
  return out;
}

/** Replaces all progress. Nothing changes if it does not fit. */
export function replaceProgress(next: Record<string, string>) {
  const old = Object.keys(localStorage).filter((k) => k.startsWith(PREFIX + "/")).map((k) => [k, localStorage.getItem(k)!]);
  const now = Date.now();
  for (const [k] of old) localStorage.removeItem(k);
  try {
    for (const [path, text] of Object.entries(next)) localStorage.setItem(`${PREFIX}${ROOT}/${path}`, now + "\n" + text);
  } catch (e) {
    for (const k of Object.keys(localStorage)) if (k.startsWith(PREFIX + "/")) localStorage.removeItem(k);
    for (const [k, v] of old) localStorage.setItem(k, v);
    throw e;
  }
}

const stat = (path: string) => {
  const f = files.get(path), folder = folders.has(path);
  if (!f && !folder) throw fail("ENOENT", path);
  const ms = f?.time ?? 0, size = f?.data.length ?? 0;
  return {
    dev: 0, ino: 0, mode: folder ? 0o40755 : 0o100644, nlink: 1, uid: 0, gid: 0, rdev: 0, size, blksize: 4096, blocks: Math.ceil(size / 512),
    atimeMs: ms, mtimeMs: ms, ctimeMs: ms, isDirectory: () => folder,
  };
};
const handle = (fd: number) => open.get(fd) ?? (() => { throw fail("EBADF"); })();

const constants = { O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 0o100, O_EXCL: 0o200, O_TRUNC: 0o1000, O_APPEND: 0o2000, O_DIRECTORY: 0o200000 };

const calls: Record<string, (...args: any[]) => unknown> = {
  open(path: string, flags: number) {
    path = tidy(path);
    if (folders.has(path)) {
      if (flags & 3) throw fail("EISDIR", path);
      open.set(++nextFd, { path, file: null, at: 0, append: false });
      return nextFd;
    }
    let file = files.get(path);
    if (flags & constants.O_DIRECTORY) throw fail(file ? "ENOTDIR" : "ENOENT", path);
    if (file && flags & constants.O_CREAT && flags & constants.O_EXCL) throw fail("EEXIST", path);
    if (!file) {
      if (!(flags & constants.O_CREAT)) throw fail("ENOENT", path);
      if (!folders.has(parent(path))) throw fail("ENOENT", path);
      files.set(path, (file = { data: new Uint8Array(), time: Date.now() }));
    } else if (flags & constants.O_TRUNC) {
      file.data = new Uint8Array();
    }
    open.set(++nextFd, { path, file, at: 0, append: !!(flags & constants.O_APPEND) });
    return nextFd;
  },
  close(fd: number) {
    handle(fd);
    open.delete(fd);
  },
  read(fd: number, buf: Uint8Array, offset: number, length: number, position: number | null) {
    const h = handle(fd);
    if (!h.file) throw fail("EISDIR", h.path);
    const from = position ?? h.at, part = h.file.data.subarray(from, from + length);
    buf.set(part, offset);
    if (position === null) h.at += part.length;
    return part.length;
  },
  write(fd: number, buf: Uint8Array, offset: number, length: number, position: number | null) {
    if (fd === 1 || fd === 2) {
      console.log(decode.decode(buf.slice(offset, offset + length)).trimEnd());
      return length;
    }
    const h = handle(fd);
    if (!h.file) throw fail("EISDIR", h.path);
    const from = h.append ? h.file.data.length : position ?? h.at;
    const data = new Uint8Array(Math.max(h.file.data.length, from + length));
    data.set(h.file.data);
    data.set(buf.subarray(offset, offset + length), from);
    const next = { data, time: Date.now() };
    if (kept(h.path)) keep(h.path, next);
    Object.assign(h.file, next);
    if (position === null) h.at = from + length;
    return length;
  },
  fsync() {},
  fstat: (fd: number) => stat(handle(fd).path),
  stat: (path: string) => stat(tidy(path)),
  lstat: (path: string) => stat(tidy(path)),
  mkdir(path: string) {
    path = tidy(path);
    if (folders.has(path) || files.has(path)) throw fail("EEXIST", path);
    if (!folders.has(parent(path))) throw fail("ENOENT", path);
    folders.add(path);
  },
  readdir(path: string) {
    path = tidy(path);
    if (!folders.has(path)) throw fail(files.has(path) ? "ENOTDIR" : "ENOENT", path);
    const start = path === "/" ? "/" : path + "/", names = new Set<string>();
    for (const p of [...files.keys(), ...folders]) if (p.startsWith(start) && p !== path) names.add(p.slice(start.length).split("/")[0]);
    return [...names];
  },
  rename(from: string, to: string) {
    from = tidy(from);
    to = tidy(to);
    const file = files.get(from);
    if (!file) throw fail("ENOENT", from);
    if (!folders.has(parent(to))) throw fail("ENOENT", to);
    if (folders.has(to)) throw fail("EISDIR", to);
    if (from === to) return;
    if (kept(to)) keep(to, file);
    files.set(to, file);
    files.delete(from);
    if (kept(from)) localStorage.removeItem(PREFIX + from);
  },
  unlink(path: string) {
    path = tidy(path);
    if (!files.delete(path)) throw fail(folders.has(path) ? "EPERM" : "ENOENT", path);
    if (kept(path)) localStorage.removeItem(PREFIX + path);
  },
  rmdir(path: string) {
    path = tidy(path);
    if (!folders.has(path)) throw fail(files.has(path) ? "ENOTDIR" : "ENOENT", path);
    if ((calls.readdir(path) as string[]).length) throw fail("ENOTEMPTY", path);
    folders.delete(path);
  },
  chmod() {},
  fchmod() {},
  utimes() {},
};
for (const name of ["chown", "fchown", "lchown", "link", "symlink", "readlink", "truncate", "ftruncate"]) {
  calls[name] = () => { throw fail("ENOSYS", name); };
}

/** Puts the files where Go looks for them. Call it before wasm_exec.js runs. */
export function install() {
  const fs: Record<string, unknown> = {
    constants,
    writeSync: (fd: number, buf: Uint8Array) => calls.write(fd, buf, 0, buf.length, null),
  };
  for (const [name, call] of Object.entries(calls)) {
    fs[name] = (...args: any[]) => {
      const done = args.pop() as (err: unknown, value?: unknown) => void;
      let value: unknown;
      try {
        value = call(...args);
      } catch (err) {
        // A full or blocked storage throws errors that Go does not know.
        return done((err as { code?: string }).code ? err : fail("EIO", String(err)));
      }
      done(null, value);
    };
  }
  (globalThis as any).fs = fs;
}
