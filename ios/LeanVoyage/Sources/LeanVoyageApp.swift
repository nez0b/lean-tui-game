import SwiftUI

@main
struct LeanVoyageApp: App {
  init() {
    // `simctl launch … -- -testAll|-testSmoke|-testBatch START COUNT`
    let args = CommandLine.arguments
    if args.contains("-testAll") || args.contains("-testSmoke") || args.contains("-testBatch")
      || args.contains("-testMem")
    {
      TestHarness.runAndExit()
    }
  }

  var body: some Scene {
    WindowGroup {
      RootView()
    }
  }
}
