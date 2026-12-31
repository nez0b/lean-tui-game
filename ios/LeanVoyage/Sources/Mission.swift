import Foundation

struct Mission: Identifiable, Codable, Hashable {
  var id: String { key }
  let key: String
  let course: String
  let unit: String
  let name: String
  let title: String
  let lesson: String
  let template: String
  let solution: String
  let tests: String
  let contracts: String
  let expectedOutput: String?
  let axioms: [String]
  let ungraded: Bool

  var counts: Bool { !ungraded }
}

struct MissionCatalog: Codable {
  let missions: [Mission]
  let leanToolchain: String
}

enum MissionLoader {
  static func load() throws -> MissionCatalog {
    let urls: [URL?] = [
      Bundle.main.url(forResource: "missions", withExtension: "json"),
      Bundle.main.resourceURL?.appendingPathComponent("missions.json"),
      Bundle.main.bundleURL.appendingPathComponent("missions.json"),
    ]
    guard let url = urls.compactMap({ $0 }).first(where: { FileManager.default.fileExists(atPath: $0.path) }) else {
      throw NSError(domain: "LeanVoyage", code: 1, userInfo: [
        NSLocalizedDescriptionKey: "missions.json missing from app bundle",
      ])
    }
    let data = try Data(contentsOf: url)
    return try JSONDecoder().decode(MissionCatalog.self, from: data)
  }
}
