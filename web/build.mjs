// Puts the web version together: node web/build.mjs <Lean files> <output folder> <address>
// The address is the folder of the site it will live in, such as /lean-tui-game.
import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { build } from "esbuild";

const here = import.meta.dirname, [lean, out, base] = process.argv.slice(2);
if (base === undefined || (base && !/^\/[\w./-]*[\w-]$/.test(base))) throw new Error("usage: node web/build.mjs LEAN_FILES OUTPUT /address");
const src = path.join(here, "src"), qed64 = path.join(here, "node_modules", "qed64");
const sha = (b) => crypto.createHash("sha256").update(b).digest("hex");
const write = (name, data) => { const to = path.join(out, name); fs.mkdirSync(path.dirname(to), { recursive: true }); fs.writeFileSync(to, data); };
const wanted = JSON.parse(fs.readFileSync(path.join(here, "lean-files.json"), "utf8"));
const checked = (url, hash) => {
  const b = fs.readFileSync(path.join(lean, path.basename(url)));
  if (sha(b) !== hash) throw new Error(`${path.basename(url)} is not the file it should be`);
  return b;
};

// Lean, packed: 116 MB become 22. QED64 unpacks parts with this manifest version.
const manifest = wanted.runtime;
manifest.schema = "org.lean-browser64.runtime/v2";
for (const file of Object.values(manifest.files)) {
  file.encoding = "gzip";
  file.chunks = await Promise.all(file.chunks.map(async (c) => {
    const raw = checked(c.url, c.sha256);
    const packed = await new Promise((ok, bad) => zlib.gzip(raw, { level: 9 }, (e, b) => (e ? bad(e) : ok(b))));
    const hash = sha(packed), name = path.basename(c.url).replace(/\.[0-9a-f]{20}\./, `.${hash.slice(0, 20)}.`);
    write(`runtime/chunks/${name}`, packed);
    return { url: `${base}/runtime/chunks/${name}`, bytes: packed.length, sha256: hash, decodedBytes: raw.length };
  }));
}
write("runtime/runtime-manifest.json", JSON.stringify(manifest));
for (const s of wanted.snapshots.snapshots) {
  write(s.url.slice(1), checked(s.url, s.digest.replace("sha256:", "")));
  s.url = base + s.url;
}
write("snapshots/index.json", JSON.stringify(wanted.snapshots));
for (const w of JSON.parse(fs.readFileSync(path.join(qed64, "embedding/closure.json"), "utf8")).workers) {
  write(w.serveAs.slice(1), fs.readFileSync(path.join(qed64, w.path)));
}

// QED64 expects to live at the root of a site. Its fixed addresses are moved
// here, and the build stops if a new version of it has them elsewhere.
const moved = {};
await build({
  entryPoints: [path.join(src, "page.ts"), path.join(src, "page.css")],
  bundle: true, minify: true, format: "esm", target: "es2022", outdir: out, logLevel: "warning",
  plugins: [{
    name: "addresses",
    setup(b) {
      b.onLoad({ filter: /qed64\/lib\/.*\.ts$/ }, (a) => {
        const name = path.basename(a.path);
        const contents = fs.readFileSync(a.path, "utf8").replace(/(["'`])\/(workers|runtime|snapshots)\//g, (_, quote, dir) => {
          moved[`${name} ${dir}`] = (moved[`${name} ${dir}`] ?? 0) + 1;
          return `${quote}${base}/${dir}/`;
        });
        return { contents, loader: "ts" };
      });
    },
  }],
});
const expected = { "client.ts workers": 1, "urls.ts workers": 6, "urls.ts runtime": 2, "qed64-boot.ts runtime": 3, "qed64-boot.ts snapshots": 3, "raw-cache.ts workers": 1, "snapshots.ts snapshots": 2 };
for (const k of new Set([...Object.keys(expected), ...Object.keys(moved)])) {
  if (expected[k] !== moved[k]) throw new Error(`QED64 has changed: ${k} is there ${moved[k] ?? 0} times, not ${expected[k] ?? 0}`);
}

for (const f of ["isolate.js", "isolate-sw.js"]) fs.copyFileSync(path.join(src, f), path.join(out, f));
const sizes = Object.fromEntries(["voyage.wasm", "packs/core/manifest.json", "packs/core/helpers.json"].map((f) => [f, fs.statSync(path.join(out, f)).size]));
write("index.html", fs.readFileSync(path.join(src, "index.html"), "utf8").replace("SIZES", JSON.stringify(sizes)));
write(".nojekyll", "");
