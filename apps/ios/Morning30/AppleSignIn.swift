import AuthenticationServices
import WebKit

/// The server binds a one-use nonce to this web view's session. Apple returns
/// the signed nonce and code to the app, which posts them back in the same view.
@MainActor
final class AppleSignIn: NSObject, ASAuthorizationControllerDelegate, ASAuthorizationControllerPresentationContextProviding {
    private weak var webView: WKWebView?
    private let origin: URL
    private var preparing = false
    private var activeController: ASAuthorizationController?

    init(webView: WKWebView, origin: URL) {
        self.webView = webView
        self.origin = origin
    }

    func isStartURL(_ url: URL) -> Bool {
        url.hasSameWebOrigin(as: origin) && url.path == "/auth/apple/start" &&
            url.query == nil && url.fragment == nil
    }

    static func isValidNonce(_ value: String) -> Bool {
        let hex = "0123456789abcdef".utf8
        return value.utf8.count == 64 && value.utf8.allSatisfy { hex.contains($0) }
    }

    func start() async {
        guard !preparing, activeController == nil, let webView, webView.window != nil,
              webView.url?.hasSameWebOrigin(as: origin) == true else { return }
        preparing = true
        defer { preparing = false }
        do {
            let result = try await webView.callAsyncJavaScript("""
                document.querySelector('[data-apple-auth-error]')?.setAttribute('hidden', '');
                const response = await fetch('/auth/apple/start', {
                    method: 'POST', credentials: 'same-origin', redirect: 'error',
                    headers: {'X-Morning30-Auth': 'ios'}
                });
                if (!response.ok) return null;
                return (await response.json()).nonce;
                """, arguments: [:], in: nil, contentWorld: .defaultClient)
            guard let nonce = result as? String, Self.isValidNonce(nonce),
                  webView.window != nil, webView.url?.hasSameWebOrigin(as: origin) == true else {
                showError()
                return
            }
            let request = ASAuthorizationAppleIDProvider().createRequest()
            request.requestedScopes = [.email]
            request.nonce = nonce
            let controller = ASAuthorizationController(authorizationRequests: [request])
            controller.delegate = self
            controller.presentationContextProvider = self
            activeController = controller
            controller.performRequests()
        } catch {
            showError()
        }
    }

    func presentationAnchor(for controller: ASAuthorizationController) -> ASPresentationAnchor {
        webView?.window ?? ASPresentationAnchor()
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithAuthorization authorization: ASAuthorization) {
        guard controller === activeController else { return }
        activeController = nil
        guard let webView, webView.url?.hasSameWebOrigin(as: origin) == true,
              let credential = authorization.credential as? ASAuthorizationAppleIDCredential,
              let request = Self.finishRequest(origin: origin, token: credential.identityToken, code: credential.authorizationCode) else {
            showError()
            return
        }
        webView.load(request)
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithError error: Error) {
        guard controller === activeController else { return }
        activeController = nil
        if let error = error as? ASAuthorizationError, error.code == .canceled { return }
        showError()
    }

    static func finishRequest(origin: URL, token: Data?, code: Data?) -> URLRequest? {
        guard let token, let tokenText = String(data: token, encoding: .utf8), !tokenText.isEmpty,
              let code, let codeText = String(data: code, encoding: .utf8), !codeText.isEmpty,
              let url = URL(string: "/auth/apple/finish", relativeTo: origin)?.absoluteURL else { return nil }
        let unreserved = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~")
        guard let identity = tokenText.addingPercentEncoding(withAllowedCharacters: unreserved),
              let authorization = codeText.addingPercentEncoding(withAllowedCharacters: unreserved) else { return nil }
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue("ios", forHTTPHeaderField: "X-Morning30-Auth")
        request.setValue("application/x-www-form-urlencoded", forHTTPHeaderField: "Content-Type")
        request.httpBody = Data("identity_token=\(identity)&code=\(authorization)".utf8)
        return request
    }

    private func showError() {
        guard let webView, webView.url?.hasSameWebOrigin(as: origin) == true else { return }
        webView.evaluateJavaScript("document.querySelector('[data-apple-auth-error]')?.removeAttribute('hidden')", in: nil, in: .defaultClient) { _ in }
    }
}
