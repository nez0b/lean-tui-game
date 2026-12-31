(async () => {
  const key = "isolate-tries";
  if (crossOriginIsolated) { sessionStorage.removeItem(key); return; }
  const n = +(sessionStorage.getItem(key) || 0);
  if (!navigator.serviceWorker || n >= 3) return;
  await navigator.serviceWorker.register("isolate-sw.js");
  await navigator.serviceWorker.ready;
  if (!navigator.serviceWorker.controller) await new Promise((r) => { navigator.serviceWorker.addEventListener("controllerchange", r, { once: true }); setTimeout(r, 3000); });
  sessionStorage.setItem(key, n + 1);
  location.reload();
})();
