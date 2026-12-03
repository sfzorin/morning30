import AuthenticationServices
import WebKit

extension URL {
    func hasSameWebOrigin(as origin: URL) -> Bool {
        let defaultPort = origin.scheme == "https" ? 443 : 80
        return scheme == origin.scheme && host == origin.host &&
            (port ?? defaultPort) == (origin.port ?? defaultPort) &&
            user == nil && password == nil
    }
}

/// Google authenticates in a system browser. The first-party web view keeps its
/// own guest session and receives the signed-in session on the final POST.
@MainActor
final class GoogleSignIn: NSObject, ASWebAuthenticationPresentationContextProviding {
    private weak var webView: WKWebView?
    private let origin: URL
    private var preparing = false
    private var session: ASWebAuthenticationSession?

    init(webView: WKWebView, origin: URL) {
        self.webView = webView
        self.origin = origin
    }

    func isStartURL(_ url: URL) -> Bool {
        isSameOrigin(url) && url.path == "/auth/google/start"
    }

    private func isSameOrigin(_ url: URL?) -> Bool {
        url?.hasSameWebOrigin(as: origin) == true
    }

    func start(_ url: URL) async {
        guard !preparing, session == nil, let webView, webView.window != nil,
              isStartURL(url), isSameOrigin(webView.url) else { return }
        preparing = true
        defer { preparing = false }
        let linking = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems?
            .contains(URLQueryItem(name: "link", value: "1")) == true
        let path = linking ? "/auth/google/start?link=1" : "/auth/google/start"
        do {
            let result = try await webView.callAsyncJavaScript("""
                const warning = document.querySelector('[data-google-auth-error]');
                if (warning) warning.hidden = true;
                const response = await fetch(path, {
                    credentials: 'same-origin', redirect: 'error',
                    headers: {'X-Morning30-Auth': 'ios'}
                });
                if (!response.ok) return null;
                return (await response.json()).authorization_url;
                """, arguments: ["path": path], in: nil, contentWorld: .defaultClient)
            guard let rawURL = result as? String, let provider = URLComponents(string: rawURL),
                  provider.scheme == "https", provider.host == "accounts.google.com",
                  provider.port == nil || provider.port == 443, provider.user == nil, provider.password == nil,
                  provider.path == "/o/oauth2/v2/auth", let providerURL = provider.url,
                  let state = Self.value("state", in: provider), isSameOrigin(webView.url) else {
                showError()
                return
            }
            let browser = ASWebAuthenticationSession(url: providerURL, callbackURLScheme: "morning30-auth") { [weak self] callback, error in
                Task { @MainActor in self?.finish(callback, error: error, expectedState: state) }
            }
            browser.presentationContextProvider = self
            session = browser
            if !browser.start() {
                session = nil
                showError()
            }
        } catch {
            showError()
        }
    }

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        webView?.window ?? ASPresentationAnchor()
    }

    private func finish(_ callback: URL?, error: Error?, expectedState: String) {
        session = nil
        if let error = error as? ASWebAuthenticationSessionError, error.code == .canceledLogin { return }
        guard let webView, isSameOrigin(webView.url),
              let callback, let request = Self.finishRequest(callback: callback, expectedState: expectedState, origin: origin) else {
            showError()
            return
        }
        webView.load(request)
    }

    static func finishRequest(callback: URL, expectedState: String, origin: URL) -> URLRequest? {
        guard let result = URLComponents(url: callback, resolvingAgainstBaseURL: false),
              result.scheme == "morning30-auth", result.host == "callback",
              result.port == nil, result.user == nil, result.password == nil,
              result.path.isEmpty || result.path == "/", result.fragment == nil,
              let state = value("state", in: result), state == expectedState,
              let finishURL = URL(string: "/auth/google/ios/finish", relativeTo: origin)?.absoluteURL else { return nil }
        let fields = result.queryItems ?? []
        let outcomes = fields.filter { $0.name == "code" || $0.name == "error" }
        guard outcomes.count == 1, let outcome = outcomes.first, let value = outcome.value, !value.isEmpty else { return nil }
        let unreserved = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~")
        guard let encodedState = state.addingPercentEncoding(withAllowedCharacters: unreserved),
              let encodedValue = value.addingPercentEncoding(withAllowedCharacters: unreserved) else { return nil }
        var request = URLRequest(url: finishURL)
        request.httpMethod = "POST"
        request.setValue("application/x-www-form-urlencoded", forHTTPHeaderField: "Content-Type")
        request.httpBody = Data("state=\(encodedState)&\(outcome.name)=\(encodedValue)".utf8)
        return request
    }

    private static func value(_ name: String, in components: URLComponents) -> String? {
        let items = components.queryItems?.filter { $0.name == name }
        guard items?.count == 1, let value = items?.first?.value, !value.isEmpty else { return nil }
        return value
    }

    private func showError() {
        guard let webView, isSameOrigin(webView.url) else { return }
        webView.evaluateJavaScript("document.querySelector('[data-google-auth-error]')?.removeAttribute('hidden')", in: nil, in: .defaultClient) { _ in }
    }
}
