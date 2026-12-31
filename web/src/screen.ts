// The terminal on the page.
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { Unicode11Addon } from "@xterm/addon-unicode11";
import { WebglAddon } from "@xterm/addon-webgl";

const MIN_COLS = 80, MIN_ROWS = 24;

export function openScreen(box: HTMLElement, on: { started(): void; ended(): void; failed(why: string): void }) {
  const term = new Terminal({
    allowProposedApi: true, // for unicode11
    fontFamily: '"JetBrains Mono", "SF Mono", Menlo, Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace',
    fontSize: 15,
    scrollback: 0,
    convertEol: true, // without a real terminal, Bubble Tea counts on this
    cursorBlink: false,
    macOptionIsMeta: false, // Option types symbols on many keyboards
    theme: { background: "#0b0e1a", foreground: "#d7dcf0" },
  });
  const fit = new FitAddon();
  term.loadAddon(fit);
  term.loadAddon(new Unicode11Addon());
  term.unicode.activeVersion = "11";
  term.open(box);
  try {
    const gl = new WebglAddon();
    gl.onContextLoss(() => gl.dispose());
    term.loadAddon(gl);
  } catch { /* the slower built-in drawing works too */ }

  const g = globalThis as any, encode = new TextEncoder();
  // As large a letter as fits the smallest usable game window.
  const resize = () => {
    for (let size = 15; size >= 8; size--) {
      term.options.fontSize = size;
      const d = fit.proposeDimensions();
      if (d && d.cols >= MIN_COLS && d.rows >= MIN_ROWS) break;
    }
    fit.fit();
  };
  resize();
  let waiting = 0;
  new ResizeObserver(() => { clearTimeout(waiting); waiting = setTimeout(resize, 60) as unknown as number; }).observe(box);
  term.onResize(({ cols, rows }) => {
    g.voyageScreen.cols = cols;
    g.voyageScreen.rows = rows;
    g.voyageResize?.(cols, rows);
  });
  term.onData((s) => g.voyageKeys?.(encode.encode(s)));
  term.onBinary((s) => g.voyageKeys?.(Uint8Array.from(s, (c) => c.charCodeAt(0))));
  // Keys the game uses that the browser would take.
  term.attachCustomKeyEventHandler((e) => {
    if (e.type === "keydown" && (/^F([1-8])$/.test(e.key) || (e.ctrlKey && !e.altKey && !e.metaKey && /^[a-z/]$/i.test(e.key) && !/^v$/i.test(e.key)))) e.preventDefault();
    // Ctrl+V: let the browser paste instead of sending a control character.
    return !(e.ctrlKey && !e.shiftKey && !e.altKey && !e.metaKey && e.key.toLowerCase() === "v");
  });
  // The game copies with the terminal's clipboard command.
  term.parser.registerOscHandler(52, (data) => {
    const code = data.slice(data.indexOf(";") + 1);
    if (code && code !== "?") {
      try {
        void navigator.clipboard.writeText(new TextDecoder().decode(Uint8Array.from(atob(code), (c) => c.charCodeAt(0)))).catch(() => {});
      } catch { /* not base64: nothing to copy */ }
    }
    return true;
  });
  g.voyageScreen = {
    cols: term.cols, rows: term.rows,
    write: (bytes: Uint8Array) => term.write(bytes),
    started() { on.started(); term.focus(); },
    ended() {
      // The game is over; nothing reads these any more.
      g.voyageKeys = g.voyageResize = g.voyageFromLean = undefined;
      on.ended();
    },
    failed: on.failed,
  };
  g.voyageTerminal = term; // for tests
  return term;
}
