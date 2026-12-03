import WebKit
import XCTest
@testable import morning30

@MainActor
final class GoogleSignInTests: XCTestCase {
    private let origin = URL(string: "https://morning30.com/")!

    func testInterceptsOnlyTheFirstPartyStartEndpoint() {
        let view = WKWebView()
        let signIn = GoogleSignIn(webView: view, origin: origin)
        XCTAssertTrue(signIn.isStartURL(URL(string: "https://morning30.com/auth/google/start?link=1")!))
        for address in [
            "https://example.com/auth/google/start", "http://morning30.com/auth/google/start",
            "https://morning30.com:444/auth/google/start", "https://morning30.com/auth/google/callback",
        ] {
            XCTAssertFalse(signIn.isStartURL(URL(string: address)!), address)
        }
    }

    func testFinishesOnOurSiteAndPreservesFormValues() throws {
        for (outcome, value) in [("code", "A+B &/=;"), ("error", "access_denied")] {
            var callback = URLComponents(string: "morning30-auth://callback")!
            callback.queryItems = [URLQueryItem(name: "state", value: "same"), URLQueryItem(name: outcome, value: value)]
            let request = try XCTUnwrap(GoogleSignIn.finishRequest(callback: try XCTUnwrap(callback.url), expectedState: "same", origin: origin))
            XCTAssertEqual(request.url?.absoluteString, "https://morning30.com/auth/google/ios/finish")
            XCTAssertEqual(request.httpMethod, "POST")
            XCTAssertEqual(request.value(forHTTPHeaderField: "Content-Type"), "application/x-www-form-urlencoded")
            let body = try XCTUnwrap(String(data: try XCTUnwrap(request.httpBody), encoding: .utf8))
            XCTAssertEqual(body, outcome == "code" ? "state=same&code=A%2BB%20%26%2F%3D%3B" : "state=same&error=access_denied")
        }
    }

    func testRejectsUnrelatedOrAmbiguousCallbacks() {
        for address in [
            "https://callback?state=same&code=ok",
            "morning30-auth://other?state=same&code=ok",
            "morning30-auth://callback/extra?state=same&code=ok",
            "morning30-auth://user@callback?state=same&code=ok",
            "morning30-auth://callback:443?state=same&code=ok",
            "morning30-auth://callback?state=wrong&code=ok",
            "morning30-auth://callback?code=ok",
            "morning30-auth://callback?state=same&state=same&code=ok",
            "morning30-auth://callback?state=same&code=ok&code=another",
            "morning30-auth://callback?state=same&code=ok&error=access_denied",
            "morning30-auth://callback?state=same&code=",
            "morning30-auth://callback?state=same&code=ok#more",
        ] {
            XCTAssertNil(GoogleSignIn.finishRequest(callback: URL(string: address)!, expectedState: "same", origin: origin), address)
        }
    }
}
