import XCTest

/// Prøver appen mod findfortiden.dk. GitHub spærrer for siden mellem de to prøver, se .github/workflows/app.yml.
@MainActor
final class OfflineTests: XCTestCase {
    private let monument = "Poskær Stenhus"
    private let app = XCUIApplication()

    override func setUp() async throws {
        continueAfterFailure = false
    }

    func testGemmerEtSted() {
        app.launch()
        let search = element("label == 'Søg efter fortidsminder'")
        picture("1-forside")
        search.tap()
        search.typeText("poskær stenhus\n")
        openMonument()
        let save = element("elementType == \(XCUIElement.ElementType.button.rawValue) AND label == 'Gem'")
        save.tap()
        element("label == 'Gemt'")
        // Giv guiden tid til at lægge sig i appen.
        Thread.sleep(forTimeInterval: 20)
        picture("2-gemt")
    }

    func testLaeserStedetUdenNet() {
        app.launch()
        element("label BEGINSWITH 'Gemt'").tap()
        openMonument()
        element("label == 'Fra registeret'")
        picture("3-uden-net")
    }

    private func openMonument() {
        let larger = app.webViews.buttons["Gør listen større"]
        if larger.waitForExistence(timeout: 5) { larger.tap() }
        element("elementType == \(XCUIElement.ElementType.link.rawValue) AND label CONTAINS '\(monument)'").tap()
        element("label == 'Zoom ind'")
    }

    @discardableResult
    private func element(_ format: String) -> XCUIElement {
        let found = app.webViews.descendants(matching: .any).matching(NSPredicate(format: format)).firstMatch
        if !found.waitForExistence(timeout: 60) {
            picture("fejl")
            XCTFail("Fandt ikke \(format)\n\(app.debugDescription)")
        }
        return found
    }

    private func picture(_ name: String) {
        Thread.sleep(forTimeInterval: 3)
        let shot = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        shot.name = name
        shot.lifetime = .keepAlways
        add(shot)
    }
}
