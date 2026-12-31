import Foundation

enum TestHarness {
  /// Full suite leaks Lean environments across checks in one process (observed
  /// ~GB growth on Simulator). Prefer `-testBatch START COUNT` with relaunch,
  /// or `-testAll` which walks every mission but may jetsam on device.
  static func runAndExit() {
    let args = CommandLine.arguments
    if let i = args.firstIndex(of: "-testBatch"), args.count > i + 2,
       let start = Int(args[i + 1]), let count = Int(args[i + 2]) {
      runBatch(start: start, count: count)
      return
    }
    if args.contains("-testSmoke") {
      runBatch(start: 0, count: 5)
      return
    }
    // Default -testAll: batch size 8 via internal loop with GC hints is still
    // leaky; run everything and hope Simulator has RAM (report may jetsam).
    runBatch(start: 0, count: Int.max)
  }

  static func runBatch(start: Int, count: Int) {
    do {
      _ = try LeanChecker.ensureLibraryReady()
      let catalog = try MissionLoader.load()
      let graded = catalog.missions.filter(\.counts)
      let end = min(graded.count, start + count)
      guard start < graded.count else {
        print("batch empty start=\(start) total=\(graded.count)")
        Foundation.exit(0)
      }
      let slice = Array(graded[start..<end])
      print("batch \(start)..<\(end) of \(graded.count)")

      var solPass = 0, solFail = 0, tplFail = 0, tplPass = 0
      var failures: [String] = []
      var cold: TimeInterval?
      var warm: [TimeInterval] = []
      let wall0 = Date()

      for (i, mission) in slice.enumerated() {
        autoreleasepool {
          let sol = LeanChecker.check(mission: mission, source: mission.solution)
          if cold == nil { cold = sol.took } else { warm.append(sol.took) }
          if sol.outcome == .passed { solPass += 1 }
          else {
            solFail += 1
            failures.append("SOLUTION \(mission.key): \(sol.outcome.rawValue) \(sol.detail)")
          }

          let tpl = LeanChecker.check(mission: mission, source: mission.template)
          warm.append(tpl.took)
          if tpl.outcome == .passed {
            tplPass += 1
            failures.append("TEMPLATE passed \(mission.key)")
          } else {
            tplFail += 1
          }
        }
        if i % 5 == 0 {
          print("progress \(start + i)/\(graded.count) solPass=\(solPass) solFail=\(solFail)")
          fflush(stdout)
        }
      }

      let warmAvg = warm.isEmpty ? 0 : warm.reduce(0, +) / Double(warm.count)
      print(
        """
        === batch summary \(start)..<\(end) ===
        solutions: pass=\(solPass) fail=\(solFail)
        templates: fail=\(tplFail) unexpectedPass=\(tplPass)
        cold: \(String(format: "%.3f", cold ?? -1))s
        warm mean: \(String(format: "%.3f", warmAvg))s
        wall: \(String(format: "%.1f", Date().timeIntervalSince(wall0)))s
        """
      )
      for f in failures.prefix(40) { print(f) }
      fflush(stdout)
      Foundation.exit(solFail == 0 && tplPass == 0 ? 0 : 1)
    } catch {
      fputs("fatal: \(error)\n", stderr)
      Foundation.exit(2)
    }
  }
}
