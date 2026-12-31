// Lean for the game: QED64 runs it in a worker, the game talks to it in the
// language server's own messages. What those mean is internal/lean/process_js.go.
import { LspRelay, ResidentSession, installArtifacts, makeEditorPolicy } from "qed64/embed";

export type Progress = (fraction: number | null, words: string) => void;

export async function startLean(progress: Progress, trouble: (why: string) => void) {
  const ui: any = {
    busy() {},
    idle() {},
    progress(_label: string, info: any) {
      if (info?.unit === "bytes" && info.total) progress(info.loaded / info.total, "Loading Lean");
      else progress(null, "Starting Lean");
    },
  };
  const artifacts = await installArtifacts(ui, { overrides: "none" });
  const policy = makeEditorPolicy(artifacts.snapshots);
  const relay = new LspRelay(
    (opts: any) => new ResidentSession({ artifacts, ui, policy, headerText: "" } as any, opts ?? {}),
    {
      status(s: any) {
        (globalThis as any).voyageLeanStatus = s; // for tests
        if (s.lastDeath?.cause?.stage === "runtime" && s.relay === "halted") trouble(s.lastDeath.message);
      },
    },
    () => new Promise((r) => setTimeout(r, 1500)), // the browser needs a moment to free the old one's memory
  );
  addEventListener("pagehide", () => relay.unload(), { once: true });
  addEventListener("pageshow", (e) => { if (e.persisted) location.reload(); });
  relay.clientPort.onmessage = (e: MessageEvent) => (globalThis as any).voyageFromLean?.(JSON.stringify(e.data));
  (globalThis as any).voyageLean = {
    send: (text: string) => relay.clientPort.postMessage(JSON.parse(text)),
    restart() {
      if (!relay.rearm()) relay.restart({});
    },
  };
}
