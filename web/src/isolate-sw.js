// Adds the two headers that a static host cannot send (after coi-serviceworker, MIT).
self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (e) => e.waitUntil(self.clients.claim()));
self.addEventListener("fetch", (e) => {
  if (e.request.cache === "only-if-cached" && e.request.mode !== "same-origin") return;
  e.respondWith((async () => {
    const r = await fetch(e.request);
    if (r.status === 0) return r;
    const h = new Headers(r.headers);
    // fetch() has already unpacked the body, so these two no longer describe it.
    h.delete("Content-Encoding");
    h.delete("Content-Length");
    h.set("Cross-Origin-Opener-Policy", "same-origin");
    h.set("Cross-Origin-Embedder-Policy", "require-corp");
    h.set("Cross-Origin-Resource-Policy", "same-origin");
    return new Response([101, 204, 205, 304].includes(r.status) ? null : r.body, { status: r.status, statusText: r.statusText, headers: h });
  })());
});
