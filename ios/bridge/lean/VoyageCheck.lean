import Lean.Elab.Frontend
import Lean.Elab.Import
import Lean.Language.Lean
import Lean.Util.Path
import Lean.Data.Json

set_option compiler.ignoreBorrowAnnotation true

open Lean Elab Json

namespace VoyageCheck

/-- Ablation / runtime knobs, set from the C bridge via env vars before first check. -/
structure Config where
  /-- Cache imported environments and elaborate against them (Leaner-style). -/
  reuseImports : Bool := true
  /-- Force `Elab.async := false`. -/
  singleThread : Bool := false
  /-- Free previous import regions when the single-slot cache replaces an env (or after a
  non-reuse check). Default off: safer with loadExts; enable for ablation (`-freeRegions`). -/
  freeRegions : Bool := false
  deriving Inhabited

private initialize configRef : IO.Ref Config ← IO.mkRef {}

/-- Single-slot import cache: one leaked Environment at a time. -/
private structure EnvSlot where
  key : String
  env : Environment

private initialize envSlotRef : IO.Ref (Option EnvSlot) ← IO.mkRef none

@[export voyage_set_config]
def voyage_set_config (reuseImports singleThread freeRegions : UInt8) : IO Unit :=
  configRef.set {
    reuseImports := reuseImports != 0
    singleThread := singleThread != 0
    freeRegions := freeRegions != 0
  }

/-- Drop the cached env. Does not call `freeRegions` (may leave regions mapped until process exit). -/
@[export voyage_clear_env_cache]
def voyage_clear_env_cache : IO Unit := do
  envSlotRef.set none

private def collectMessages (snap : Language.SnapshotTree) : MessageLog :=
  snap.getAll.foldl (init := MessageLog.empty) fun messages snapshot =>
    messages ++ snapshot.diagnostics.msgLog

private def setSearchPath (bundleRoot : String) : IO Unit := do
  searchPathRef.set [
    System.FilePath.mk bundleRoot / "lib" / "lean",
    System.FilePath.mk bundleRoot / "lib" / "voyage"
  ]

private def severityStr : MessageSeverity → String
  | .information => "information"
  | .warning => "warning"
  | .error => "error"

private def positionJson (p : Position) : Json :=
  Json.mkObj [("line", p.line), ("column", p.column)]

private def endPosJson (p? : Option Position) : List (String × Json) :=
  match p? with
  | none => []
  | some p => [("endPos", positionJson p)]

private def messageJson (msg : Message) : IO Json := do
  let text ← msg.data.toString
  let kind := msg.kind.toString
  let extra :=
    if kind == "null" || kind.isEmpty then [] else [("kind", Json.str kind)]
  let fields : List (String × Json) := [
    ("severity", Json.str (severityStr msg.severity)),
    ("caption", Json.str msg.caption),
    ("data", Json.str text),
    ("pos", positionJson msg.pos)
  ] ++ endPosJson msg.endPos ++ extra
  pure <| Json.mkObj fields

private structure ScanState where
  hasSorry : Bool := false
  axioms : Array String := #[]

private def mentionsSorry (data kind : String) : Bool :=
  kind == "hasSorry"
    || data.contains "declaration uses `sorry`"
    || data.contains "sorryAx"

private def axiomKey := "depends on axioms: ["

private def parseAxiomBracket (data : String) : List String :=
  if !data.contains axiomKey then []
  else
    match (data.splitOn axiomKey).getLast? with
    | none => []
    | some after =>
      match (String.splitOn after "]").head? with
      | none => []
      | some inside =>
        (String.splitOn inside ",")
          |>.map (fun s => s.trimAscii.toString)
          |>.filter (· ≠ "")

private def scanMessage (st : ScanState) (data kind : String) : ScanState :=
  let st :=
    if mentionsSorry data kind then { st with hasSorry := true } else st
  let names := parseAxiomBracket data
  names.foldl (init := st) fun st name =>
    if name == "sorryAx" then { st with hasSorry := true }
    else if st.axioms.contains name then st
    else { st with axioms := st.axioms.push name }

private def scanLog (msgs : MessageLog) : IO ScanState := do
  msgs.toList.foldlM (init := ({} : ScanState)) fun st msg => do
    let data ← msg.data.toString
    let kind := msg.kind.toString
    pure (scanMessage st data kind)

private def hasError (msgs : MessageLog) : Bool :=
  msgs.toList.any fun msg => msg.severity == .error

/-- Collect `#eval` stdout captured by `IO.FS.withIsolatedStreams`. -/
private def evalOutputFrom (msgs : MessageLog) : IO String := do
  let mut out := ""
  for msg in msgs.toList do
    unless msg.severity == .information do
      continue
    let data ← msg.data.toString
    if data.contains "depends on axioms:" then
      continue
    if data.startsWith "info:" || data.startsWith "warning:" || data.startsWith "error:" then
      continue
    let cleaned := data.trimAsciiStart.toString
    if cleaned.isEmpty then
      continue
    out := out ++ cleaned
  pure out

private structure ElabResult where
  ok : Bool
  hasSorry : Bool
  axioms : Array String
  messages : Array Json
  evalOutput : Option String := none

private def elaborationJson (res : ElabResult) : Json :=
  let fields : List (String × Json) := [
    ("ok", res.ok),
    ("hasSorry", res.hasSorry),
    ("axioms", Json.arr (res.axioms.map Json.str)),
    ("messages", Json.arr res.messages)
  ]
  let fields :=
    match res.evalOutput with
    | none => fields
    | some s => fields ++ [("evalOutput", Json.str s)]
  Json.mkObj fields

private def failJson (msg : String) : IO String :=
  pure <| toString <| Json.mkObj [
    ("ok", false),
    ("hasSorry", false),
    ("axioms", Json.arr #[]),
    ("messages", Json.arr #[Json.mkObj [
      ("severity", "error"),
      ("caption", "voyage_check"),
      ("data", msg),
      ("pos", Json.mkObj [("line", 0), ("column", 0)])
    ]])
  ]

private def mkOpts (cfg : Config) : Options :=
  let opts := Options.empty
  let opts := if cfg.singleThread then Elab.async.set opts false else opts
  opts

private def importKey (imports : Array Import) : String :=
  String.intercalate ";" (imports.toList.map fun i =>
    s!"{i.module}:{i.isMeta}:{i.isExported}:{i.importAll}")

/--
Leaner-style reuse with a **single** cached Environment keyed by the mission import header.

Re-checking the same mission (or any mission with the same imports, e.g. all intro files)
reuses one leaked env and stays flat in `phys_footprint`. Switching to a different import
set replaces the slot. Optionally (`Config.freeRegions`) we unmap the previous env's olean
regions so the next import can mmap at fixed addresses again; that path is fragile with
`loadExts := true` after many swaps (seen as intermittent EXC_BAD_ACCESS), so the app
default leaves previous regions mapped and accepts growth when navigating the course chain.
-/
private unsafe def getSharedEnv (imports : Array Import) (opts : Options) : IO Environment := do
  let key := importKey imports
  let cfg ← configRef.get
  match ← envSlotRef.get with
  | some slot =>
    if slot.key == key then
      return slot.env
    envSlotRef.set none
    if cfg.freeRegions then
      slot.env.freeRegions
  | none => pure ()
  let env ← importModules (leakEnv := true) (loadExts := true) imports opts
  envSlotRef.set (some { key, env })
  return env

/-- Stock path: `Language.Lean.process` (re-imports every call, leakEnv:=true). -/
private def elaborateFreshLeak (source : String) (opts : Options) : IO (MessageLog × ScanState) := do
  let inputCtx := Parser.mkInputContext source "<input>"
  let setup stx := do
    return .ok {
      imports := stx.imports
      isModule := stx.isModule
      mainModuleName := `VoyageMissionInput
      opts
      trustLevel := 0
      plugins := #[]
    }
  let snap ← Language.Lean.process setup none { inputCtx with }
  let msgs := snap |> Language.toSnapshotTree |> collectMessages
  let scan ← scanLog msgs
  pure (msgs, scan)

/-- Re-import each check but free compacted regions afterwards (`Environment.freeRegions`). -/
private unsafe def elaborateFreshFree (source : String) (opts : Options) : IO (MessageLog × ScanState) := do
  let inputCtx := Parser.mkInputContext source "<input>"
  let (header, parserState, headerMsgs) ← Parser.parseHeader inputCtx
  if headerMsgs.hasErrors then
    let scan ← scanLog headerMsgs
    return (headerMsgs, scan)
  let imports := HeaderSyntax.imports header
  -- Non-module mission files match processHeaderCore's default: OLeanLevel.private.
  -- loadExts must be false before freeRegions (see Environment.withImportModules):
  -- extension state can retain pointers into compacted regions.
  let env ← importModules (leakEnv := false) (loadExts := false) imports opts
  try
    let cmdState := Command.mkState env headerMsgs opts
    let cmdState := { cmdState with env := env.setMainModule `VoyageMissionInput }
    let frontendState ← Lean.Elab.IO.processCommands inputCtx parserState cmdState
    let msgs := frontendState.commandState.messages
    let scan ← scanLog msgs
    pure (msgs, scan)
  finally
    -- Unmap this check's import regions. Safe because leakEnv := false.
    env.freeRegions

/--
Reuse a shared imported Environment; elaborate only the body after the header.
Per-check command state is dropped; import regions stay alive in the cache.
-/
private unsafe def elaborateReuse (source : String) (opts : Options) : IO (MessageLog × ScanState) := do
  let inputCtx := Parser.mkInputContext source "<input>"
  let (header, parserState, headerMsgs) ← Parser.parseHeader inputCtx
  if headerMsgs.hasErrors then
    let scan ← scanLog headerMsgs
    return (headerMsgs, scan)
  let imports := HeaderSyntax.imports header
  let env ← getSharedEnv imports opts
  -- Fresh command state derived from the shared import env; decls from this check
  -- live only in this state and become unreachable when we return.
  let cmdState := Command.mkState env headerMsgs opts
  let cmdState := { cmdState with env := env.setMainModule `VoyageMissionInput }
  -- `IO.processCommands` lives in `Lean.Elab`, not `Lean.Elab.Frontend`.
  let frontendState ← Lean.Elab.IO.processCommands inputCtx parserState cmdState
  let msgs := frontendState.commandState.messages
  let scan ← scanLog msgs
  -- Intentionally do NOT call Environment.freeRegions: that would unmap the shared
  -- import regions. Dropping `frontendState` releases per-check heap objects.
  pure (msgs, scan)

private unsafe def elaborateSource (bundleRoot input : String) (runMain : Bool) : IO String := do
  try
    setSearchPath bundleRoot
    let cfg ← configRef.get
    let opts := mkOpts cfg
    let source :=
      if runMain then input ++ "\n\n#eval main\n" else input
    let (msgs, scan) ←
      if cfg.reuseImports then
        elaborateReuse source opts
      else if cfg.freeRegions then
        elaborateFreshFree source opts
      else
        elaborateFreshLeak source opts
    let err := hasError msgs
    let msgJson ← msgs.toList.mapM messageJson
    let evalOut? ← if runMain then
      let out ← evalOutputFrom msgs
      pure (if out.isEmpty then none else some out)
    else
      pure none
    pure <| toString <| elaborationJson {
      ok := !err
      hasSorry := scan.hasSorry
      axioms := scan.axioms
      messages := msgJson.toArray
      evalOutput := evalOut?
    }
  catch e =>
    failJson s!"{e}"

@[export voyage_check]
unsafe def voyage_check (bundleRoot : @& String) (input : @& String) : IO String :=
  elaborateSource bundleRoot input (runMain := false)

@[export voyage_run]
unsafe def voyage_run (bundleRoot : @& String) (input : @& String) : IO String :=
  elaborateSource bundleRoot input (runMain := true)

end VoyageCheck
