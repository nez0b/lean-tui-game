import { ROOT, install, kept, progress, replaceProgress, restore, supply } from "./files";
import { startLean } from "./lean";
import { openScreen } from "./screen";

const $ = (id: string) => document.getElementById(id)!;
const show = (id: string) => { for (const s of ["loading", "notice", "game"]) $(s).hidden = s !== id; };

function notice(title: string, text: string, button?: [string, () => void]) {
  $("notice-title").textContent = title;
  $("notice-text").textContent = text;
  const b = $("notice-button");
  b.hidden = !button;
  if (button) [b.textContent, b.onclick] = button;
  show("notice");
}
const reload: [string, () => void] = ["Reload", () => location.reload()];

/** What this browser lacks, or null. */
function missing(): string | null {
  const old = "The web version needs a recent desktop browser: Chrome or Edge 133, or Firefox 134, or newer. Safari and phones cannot run it yet. The full game runs in any terminal.";
  if (!navigator.serviceWorker) return isSecureContext ? "This window does not allow what Lean needs. Private windows of some browsers do that: try a normal window." : "This page must be opened over https.";
  try {
    new WebAssembly.Memory({ initial: 1n, maximum: 1n, shared: true, address: "i64" } as any);
  } catch {
    return old;
  }
  return null;
}

async function fetchBytes(url: string, count: (n: number) => void): Promise<Uint8Array> {
  const r = await fetch(url);
  if (!r.ok) throw new Error(`${url}: ${r.status}`);
  const parts: Uint8Array[] = [];
  let n = 0;
  for (const reader = r.body!.getReader(); ;) {
    const { done, value } = await reader.read();
    if (done) break;
    parts.push(value);
    n += value.length;
    count(n);
  }
  const all = new Uint8Array(n);
  let at = 0;
  for (const p of parts) { all.set(p, at); at += p.length; }
  return all;
}

function bar(fraction: number | null, words: string) {
  $("words").textContent = fraction === null ? words + " …" : `${words}  ${Math.floor(fraction * 100)} %`;
  ($("bar") as HTMLProgressElement).value = fraction ?? 1;
}

async function play() {
  show("loading");
  bar(0, "Loading the game");
  install();
  const sizes = JSON.parse($("sizes").textContent!) as Record<string, number>;
  const total = Object.values(sizes).reduce((a, b) => a + b, 0), got: Record<string, number> = {};
  const get = (name: string) => fetchBytes(name, (n) => {
    got[name] = n;
    bar(Math.min(1, Object.values(got).reduce((a, b) => a + b, 0) / total), "Loading the game");
  });
  const names = ["voyage.wasm", "packs/core/manifest.json", "packs/core/helpers.json"];
  const [wasm, ...data] = await Promise.all(names.map(get));
  names.slice(1).forEach((name, i) => supply(`${ROOT}/${name}`, data[i]));
  restore();
  let started = false;
  await startLean((f, words) => { if (!started) bar(f, words); else $("lean").textContent = f === null ? "" : `Lean is loading: ${Math.floor(f * 100)} %`; },
    (why) => notice("Lean could not start", `The files may not have arrived. Check your connection and reload. (${why})`, reload));
  await new Promise<void>((ok, bad) => {
    const s = document.createElement("script");
    s.src = "wasm_exec.js";
    s.onload = () => ok();
    s.onerror = () => bad(new Error("wasm_exec.js did not load"));
    document.head.append(s);
  });
  await document.fonts.ready;
  show("game");
  openScreen($("terminal"), {
    started() { started = true; $("lean").textContent = ""; },
    ended: () => notice("Safe travels", "Your progress is saved in this browser.", ["Play again", () => location.reload()]),
    failed: (why) => notice("The game stopped", `Your progress is saved. (${why})`, reload),
  });
  const go = new (globalThis as any).Go();
  go.env = { VOYAGE_ROOT: ROOT, HOME: ROOT };
  const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
  void go.run(instance);
}

function exportProgress() {
  const blob = new Blob([JSON.stringify({ format: "lean-voyage-progress", version: 1, files: progress() }, null, 1)], { type: "application/json" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = `lean-voyage-progress-${new Date().toISOString().slice(0, 10)}.json`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 10000);
}

/** Checks a progress file. Returns its files, or throws with words for the player. */
export function readProgress(text: string): Record<string, string> {
  let p: any;
  try { p = JSON.parse(text); } catch { throw new Error("This is not a progress file."); }
  if (p?.format !== "lean-voyage-progress" || p.version !== 1 || typeof p.files !== "object" || !p.files) throw new Error("This is not a progress file.");
  for (const [path, value] of Object.entries(p.files)) {
    if (typeof value !== "string" || !kept(`${ROOT}/${path}`)) throw new Error(`The file holds something unexpected: ${path.slice(0, 80)}`);
  }
  if (typeof p.files["save/voyage.json"] === "string") {
    try { JSON.parse(p.files["save/voyage.json"]); } catch { throw new Error("The save inside this file is damaged."); }
  }
  return p.files;
}

let chosen: Record<string, string> | null = null;
function wireButtons() {
  const dialog = $("import") as HTMLDialogElement, input = $("import-file") as HTMLInputElement, yes = $("import-yes") as HTMLButtonElement;
  const refocus = () => (globalThis as any).voyageTerminal?.focus();
  $("export-button").onclick = () => { exportProgress(); refocus(); };
  $("import-button").onclick = () => {
    chosen = null;
    input.value = "";
    yes.disabled = true;
    $("import-says").textContent = "";
    dialog.showModal();
  };
  input.onchange = async () => {
    yes.disabled = true;
    chosen = null;
    const f = input.files?.[0];
    if (!f) return;
    try {
      chosen = readProgress(await f.text());
      $("import-says").textContent = `${Object.keys(chosen).length} files found. They replace all progress in this browser.`;
      yes.disabled = false;
    } catch (e) {
      $("import-says").textContent = (e as Error).message;
    }
  };
  $("import-no").onclick = () => dialog.close();
  dialog.onclose = refocus;
  yes.onclick = () => {
    if (!chosen) return;
    try {
      replaceProgress(chosen);
    } catch {
      $("import-says").textContent = "The browser has no room for this. Nothing was changed.";
      return;
    }
    location.reload();
  };
}

async function main() {
  const lacks = missing();
  if (lacks) return notice("This browser cannot run Lean", lacks);
  if (!crossOriginIsolated) { // isolate.js reloads the page once, with the headers Lean needs
    show("loading");
    bar(null, "Preparing the page");
    setTimeout(() => notice("Lean could not start", "The page did not get the permissions it needs. Reload, or try a normal window without blocking extensions.", reload), 15000);
    return;
  }
  wireButtons();
  // One tab at a time: two would overwrite each other's progress and need twice the memory.
  await navigator.locks.request("lean-voyage", { ifAvailable: true }, async (lock) => {
    if (!lock) return false;
    await run();
    return true;
  }).then((played) => {
    if (played) return;
    notice("Lean Voyage is open in another tab", "Go on there. If you close it, the game starts here.");
    return navigator.locks.request("lean-voyage", run);
  });
}
// Holds the lock for as long as the page lives.
async function run() {
  try {
    await play();
  } catch (e) {
    console.error(e);
    notice("The game could not start", `Check your connection and reload. (${(e as Error).message})`, reload);
  }
  await new Promise(() => {});
}
void main();
