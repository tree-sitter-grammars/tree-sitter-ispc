import XCTest
import SwiftTreeSitter
import TreeSitterIspc

final class TreeSitterIspcTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_ispc())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading ISPC grammar")
    }
}
