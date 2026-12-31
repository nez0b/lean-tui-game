import Lean.Elab.Frontend
import Lean.Elab.Import
import Lean.Language.Lean
import Lean.Util.Path
import Lean.Data.Json

set_option compiler.ignoreBorrowAnnotation true

open Lean Elab Json

namespace VoyageCheck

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
  let st :=
    if mentionsSorry data kind && data.contains "sorryAx" then
      { st with hasSorry := true }
    else st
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

/-- Collect `#eval` stdout captured by `IO.FS.withIsolatedStreams`.
Preserve trailing newlines so program missions match `lean --run` / expectedOutput. -/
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
    -- Only strip leading whitespace; trailing `\n` from `IO.println` must stay.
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

private def elaborateSource (bundleRoot input : String) (runMain : Bool) : IO String := do
  try
    setSearchPath bundleRoot
    let opts := Options.empty
    let source :=
      if runMain then input ++ "\n\n#eval main\n" else input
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
    let err := hasError msgs
    let msgJson ← msgs.toList.mapM messageJson
    let evalOut? ← if runMain then
      let out ← evalOutputFrom msgs
      pure (if out.isEmpty then none else some out)
    else
      pure none
    let ok := !err
    let out := toString <| elaborationJson {
      ok
      hasSorry := scan.hasSorry
      axioms := scan.axioms
      messages := msgJson.toArray
      evalOutput := evalOut?
    }
    -- Drop elaboration artifacts before returning so a long harness can GC.
    pure out
  catch e =>
    failJson s!"{e}"

@[export voyage_check]
def voyage_check (bundleRoot : @& String) (input : @& String) : IO String :=
  elaborateSource bundleRoot input (runMain := false)

@[export voyage_run]
def voyage_run (bundleRoot : @& String) (input : @& String) : IO String :=
  elaborateSource bundleRoot input (runMain := true)

end VoyageCheck