import WebKit
import XCTest
@testable import morning30

@MainActor
final class AppleSignInTests: XCTestCase {
    private let origin = URL(string: "https://morning30.com/")!

    func testOnlyInterceptsTheFirstPartyNativeAppleEntry() throws {
        let client = AppleSignIn(webView: WKWebView(), origin: origin)
        XCTAssertTrue(client.isStartURL(try XCTUnwrap(URL(string: "https://morning30.com/auth/apple/start"))))
        for address in [
            "https://signin.example.org/auth/apple/start", "https://morning30.com:444/auth/apple/start",
            "http://morning30.com/auth/apple/start", "https://account@morning30.com/auth/apple/start",
            "https://morning30.com/auth/apple/start?next=elsewhere", "https://morning30.com/auth/apple/start#other",
            "https://morning30.com/auth/google/start", "https://morning30.com/auth/apple/finish",
        ] {
            XCTAssertFalse(client.isStartURL(try XCTUnwrap(URL(string: address))), address)
        }
    }

    func testRejectsMalformedChallenges() {
        let nonce = String(repeating: "0123456789abcdef", count: 4)
        XCTAssertTrue(AppleSignIn.isValidNonce(nonce))
        for invalid in ["", nonce + "0", String(nonce.dropFirst()), nonce.uppercased(), String(repeating: "x", count: 64)] {
            XCTAssertFalse(AppleSignIn.isValidNonce(invalid))
        }
    }

    func testCredentialsAreSentOnlyInFormBodyToTheFirstPartyFinishEndpoint() throws {
        let request = try XCTUnwrap(AppleSignIn.finishRequest(origin: origin, token: Data("one.two.three".utf8),
                                                              code: Data("A+/=&".utf8)))
        XCTAssertEqual(request.url?.absoluteString, "https://morning30.com/auth/apple/finish")
        XCTAssertEqual(request.httpMethod, "POST")
        XCTAssertEqual(request.value(forHTTPHeaderField: "Content-Type"), "application/x-www-form-urlencoded")
        XCTAssertEqual(request.value(forHTTPHeaderField: "X-Morning30-Auth"), "ios")
        XCTAssertEqual(request.httpBody, Data("identity_token=one.two.three&code=A%2B%2F%3D%26".utf8))
        for invalid in [nil, Data(), Data([0xff])] {
            XCTAssertNil(AppleSignIn.finishRequest(origin: origin, token: invalid, code: Data("code".utf8)))
            XCTAssertNil(AppleSignIn.finishRequest(origin: origin, token: Data("token".utf8), code: invalid))
        }
    }
}
