import Foundation
import Darwin

enum TestHarness {
  /// Full suite. Prefer `-testBatch` with relaunch unless using import-reuse (default).
  static func runAndExit() {
    let args = CommandLine.arguments
    applyConfig(from: args)

    if let i = args.firstIndex(of: "-testMem"), args.count > i + 1,
       let n = Int(args[i + 1]) {
      runMemoryAblation(checks: n)
      return
    }
    if let i = args.firstIndex(of: "-testBatch"), args.count > i + 2,
       let start = Int(args[i + 1]), let count = Int(args[i + 2]) {
      runBatch(start: start, count: count)
      return
    }
    if args.contains("-testSmoke") {
      runBatch(start: 0, count: 5)
      return
    }
    runBatch(start: 0, count: Int.max)
  }

  private static func applyConfig(from args: [String]) {
    // Defaults: reuse on, multi-thread, freeRegions off (safer with loadExts).
    var reuse = 1
    var single = 0
    var freeRegions = 0
    if args.contains("-noReuse") { reuse = 0 }
    if args.contains("-reuse") { reuse = 1 }
    if args.contains("-singleThread") { single = 1 }
    if args.contains("-multiThread") { single = 0 }
    if args.contains("-noFreeRegions") { freeRegions = 0 }
    if args.contains("-freeRegions") { freeRegions = 1 }
    if args.contains("-baselineLeak") {
      // Match phase-1 growth: re-import every check with leakEnv, multi-thread.
      reuse = 0
      single = 0
      freeRegions = 0
    }
    lean_voyage_set_config(Int32(reuse), Int32(single), Int32(freeRegions))
    lean_voyage_reset_mmap_stats()
    print("config reuse=\(reuse) singleThread=\(single) freeRegions=\(freeRegions)")
    fflush(stdout)
  }

  /// Read `phys_footprint` / peak via `task_info` (works in-process on Simulator; no Foundation.Process).
  private static func sampleFootprint(pid _: pid_t) -> (current: UInt64, peak: UInt64)? {
    var info = task_vm_info_data_t()
    var count = mach_msg_type_number_t(
      MemoryLayout<task_vm_info_data_t>.size / MemoryLayout<natural_t>.size
    )
    let kr = withUnsafeMutablePointer(to: &info) { ptr -> kern_return_t in
      ptr.withMemoryRebound(to: integer_t.self, capacity: Int(count)) { intPtr in
        task_info(mach_task_self_, task_flavor_t(TASK_VM_INFO), intPtr, &count)
      }
    }
    guard kr == KERN_SUCCESS else { return nil }
    return (UInt64(info.phys_footprint), UInt64(info.ledger_phys_footprint_peak))
  }

  /// Run `checks` consecutive solution checks in ONE process and print footprint after 1,2,16,50,…
  /// With `-repeatMission`, keeps checking `graded[0]` (same imports) to model interactive re-checks.
  static func runMemoryAblation(checks: Int) {
    do {
      _ = try LeanChecker.ensureLibraryReady()
      let catalog = try MissionLoader.load()
      let graded = catalog.missions.filter(\.counts)
      let repeatSame = CommandLine.arguments.contains("-repeatMission")
      let n = repeatSame ? checks : min(checks, graded.count)
      print("memAblation checks=\(n) repeatMission=\(repeatSame)")
      fflush(stdout)

      let pid = getpid()
      var cold: TimeInterval?
      var warm: [TimeInterval] = []
      var peaks: [Int: UInt64] = [:]
      var currentAt: [Int: UInt64] = [:]
      var solFail = 0

      if let s = sampleFootprint(pid: pid) {
        print("footprint before=\(s.current) peak=\(s.peak)")
      }

      for i in 0..<n {
        autoreleasepool {
          let mission = graded[repeatSame ? 0 : i]
          let sol = LeanChecker.check(mission: mission, source: mission.solution)
          if cold == nil { cold = sol.took } else { warm.append(sol.took) }
          if sol.outcome != .passed {
            solFail += 1
            let msgs = sol.diagnostics.prefix(3).map { "\($0.severity):\($0.pos?.line ?? 0): \($0.data)" }.joined(separator: " | ")
            print("FAIL \(mission.key) \(sol.outcome.rawValue) \(sol.detail) \(msgs)")
          }
        }
        let done = i + 1
        if done == 1 || done == 2 || done == 16 || done == 50 || done == n || done % 25 == 0 {
          if let s = sampleFootprint(pid: pid) {
            currentAt[done] = s.current
            peaks[done] = s.peak
            print("footprint after=\(done) current=\(s.current) peak=\(s.peak)")
            fflush(stdout)
          }
        }
      }

      let warmAvg = warm.isEmpty ? 0 : warm.reduce(0, +) / Double(warm.count)
      let mmap = lean_voyage_get_mmap_stats()
      print(
        """
        === memAblation summary ===
        checks=\(n) solFail=\(solFail)
        cold: \(String(format: "%.3f", cold ?? -1))s
        warm mean: \(String(format: "%.3f", warmAvg))s
        mmap batches=\(mmap.batches) success=\(mmap.mmap_success) fallback=\(mmap.mmap_fallback) files=\(mmap.files_attempted)
        """
      )
      for k in currentAt.keys.sorted() {
        print("point \(k): current=\(currentAt[k]!) peak=\(peaks[k]!)")
      }
      fflush(stdout)
      Foundation.exit(solFail == 0 ? 0 : 1)
    } catch {
      fputs("fatal: \(error)\n", stderr)
      Foundation.exit(2)
    }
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
      let pid = getpid()
      if let s = sampleFootprint(pid: pid) {
        print("footprint before=\(s.current) peak=\(s.peak)")
      }

      for (i, mission) in slice.enumerated() {
        autoreleasepool {
          let sol = LeanChecker.check(mission: mission, source: mission.solution)
          if cold == nil { cold = sol.took } else { warm.append(sol.took) }
          if sol.outcome == .passed { solPass += 1 }
          else {
            solFail += 1
            let msgs = sol.diagnostics.prefix(3).map { "\($0.severity):\($0.pos?.line ?? 0): \($0.data)" }.joined(separator: " | ")
            failures.append("SOLUTION \(mission.key): \(sol.outcome.rawValue) \(sol.detail) \(msgs)")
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
      if let s = sampleFootprint(pid: pid) {
        print("footprint after=\(s.current) peak=\(s.peak)")
      }
      let mmap = lean_voyage_get_mmap_stats()
      print(
        """
        === batch summary \(start)..<\(end) ===
        solutions: pass=\(solPass) fail=\(solFail)
        templates: fail=\(tplFail) unexpectedPass=\(tplPass)
        cold: \(String(format: "%.3f", cold ?? -1))s
        warm mean: \(String(format: "%.3f", warmAvg))s
        wall: \(String(format: "%.1f", Date().timeIntervalSince(wall0)))s
        mmap batches=\(mmap.batches) success=\(mmap.mmap_success) fallback=\(mmap.mmap_fallback) files=\(mmap.files_attempted)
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
