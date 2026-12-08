import UIKit
import WebKit

@main final class DesktopApp: UIResponder, UIApplicationDelegate {
    func application(_ application: UIApplication, configurationForConnecting session: UISceneSession, options: UIScene.ConnectionOptions) -> UISceneConfiguration {
        UISceneConfiguration(name: "Default", sessionRole: session.role)
    }
}

final class DesktopScene: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        scene.sizeRestrictions?.minimumSize = CGSize(width: 480, height: 500)
        scene.title = "morning30"
        let window = UIWindow(windowScene: scene)
        window.rootViewController = UINavigationController(rootViewController: DesktopBrowser())
        window.makeKeyAndVisible()
        self.window = window
    }
}

final class DesktopBrowser: UIViewController, WKNavigationDelegate, WKUIDelegate {
    #if DEBUG
    // Local fixtures for desktop smoke tests; Release always opens the production origin.
    private let origin = ProcessInfo.processInfo.environment["MORNING30_TEST_ORIGIN"].flatMap(URL.init(string:)) ?? URL(string: "https://morning30.com/")!
    #else
    private let origin = URL(string: "https://morning30.com/")!
    #endif
    private let browser: WKWebView = {
        let configuration = WKWebViewConfiguration()
        configuration.applicationNameForUserAgent = "morning30-mac morning30-google-auth/1"
        configuration.mediaTypesRequiringUserActionForPlayback = []
        let view = WKWebView(frame: .zero, configuration: configuration)
        view.allowsBackForwardNavigationGestures = true
        return view
    }()
    private lazy var google = GoogleSignIn(webView: browser, origin: origin)
    private var observations = [NSKeyValueObservation]()
    private lazy var back = barItem("chevron.backward", label: "Back", action: #selector(goBack))
    private lazy var forward = barItem("chevron.forward", label: "Forward", action: #selector(goForward))
    private var failedURL: URL?
    // How long a page may wait for the server's first answer before the error screen.
    private var stall: Timer?
    private let problem = UIStackView()
    private let errorLabel = UILabel()

    private func barItem(_ symbol: String, label: String, action: Selector) -> UIBarButtonItem {
        let item = UIBarButtonItem(image: UIImage(systemName: symbol), style: .plain, target: self, action: action)
        item.accessibilityLabel = NSLocalizedString(label, comment: "Browser navigation")
        return item
    }
    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground
        browser.navigationDelegate = self
        browser.uiDelegate = self
        browser.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(browser)
        title = "morning30"
        navigationItem.leftBarButtonItems = [back, forward]
        navigationItem.rightBarButtonItem = barItem("arrow.clockwise", label: "Reload", action: #selector(reloadPage))
        observations = [browser.observe(\.canGoBack, options: [.initial, .new]) { [weak self] view, _ in self?.back.isEnabled = view.canGoBack },
                        browser.observe(\.canGoForward, options: [.initial, .new]) { [weak self] view, _ in self?.forward.isEnabled = view.canGoForward }]
        problem.axis = .vertical
        problem.spacing = 16
        problem.alignment = .center
        problem.isHidden = true
        problem.translatesAutoresizingMaskIntoConstraints = false
        errorLabel.numberOfLines = 0
        errorLabel.textAlignment = .center
        let retry = UIButton(type: .system)
        retry.setTitle(NSLocalizedString("Try again", comment: "Retry loading morning30"), for: .normal)
        retry.addTarget(self, action: #selector(reloadPage), for: .touchUpInside)
        problem.addArrangedSubview(errorLabel)
        problem.addArrangedSubview(retry)
        view.addSubview(problem)
        NSLayoutConstraint.activate([browser.leadingAnchor.constraint(equalTo: view.leadingAnchor), browser.trailingAnchor.constraint(equalTo: view.trailingAnchor),
                                     browser.topAnchor.constraint(equalTo: view.safeAreaLayoutGuide.topAnchor), browser.bottomAnchor.constraint(equalTo: view.bottomAnchor),
                                     problem.centerYAnchor.constraint(equalTo: view.centerYAnchor), problem.centerXAnchor.constraint(equalTo: view.centerXAnchor),
                                     problem.widthAnchor.constraint(lessThanOrEqualTo: view.layoutMarginsGuide.widthAnchor)])
        browser.load(URLRequest(url: origin))
    }
    override var keyCommands: [UIKeyCommand]? {
        [UIKeyCommand(input: "[", modifierFlags: .command, action: #selector(goBack)), UIKeyCommand(input: "]", modifierFlags: .command, action: #selector(goForward)), UIKeyCommand(input: "r", modifierFlags: .command, action: #selector(reloadPage))]
    }
    @objc private func goBack() { if browser.canGoBack { browser.goBack() } }
    @objc private func goForward() { if browser.canGoForward { browser.goForward() } }
    @objc private func reloadPage() {
        problem.isHidden = true
        browser.isHidden = false
        if let failed = failedURL { failedURL = nil; browser.load(URLRequest(url: failed)) }
        else if browser.url == nil { browser.load(URLRequest(url: origin)) }
        else { browser.reload() }
    }
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction) async -> WKNavigationActionPolicy {
        guard let url = action.request.url else { return .cancel }
        if google.isStartURL(url) {
            if action.sourceFrame.isMainFrame && action.targetFrame?.isMainFrame == true && action.navigationType == .linkActivated {
                Task { await google.start(url) }
            }
            return .cancel
        }
        if url.hasSameWebOrigin(as: origin) {
            if action.targetFrame == nil { browser.load(action.request); return .cancel }
            return .allow
        }
        if url.absoluteString == "about:blank" { return .allow }
        if action.navigationType == .linkActivated, action.sourceFrame.isMainFrame,
           ["https", "http", "mailto"].contains(url.scheme ?? "") { await UIApplication.shared.open(url) }
        return .cancel
    }
    func webView(_ webView: WKWebView, didStartProvisionalNavigation navigation: WKNavigation!) {
        stall?.invalidate()
        stall = Timer.scheduledTimer(withTimeInterval: 15, repeats: false) { [weak self] _ in
            guard let self else { return }
            var info = [String: Any]()
            if let url = self.browser.url { info[NSURLErrorFailingURLErrorKey] = url }
            self.browser.stopLoading()
            self.show(URLError(.timedOut, userInfo: info))
        }
    }
    func webView(_ webView: WKWebView, didCommit navigation: WKNavigation!) { stall?.invalidate() }
    func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) { stall?.invalidate(); show(error) }
    func webView(_ webView: WKWebView, didFail navigation: WKNavigation!, withError error: Error) { show(error) }
    private func show(_ error: Error) {
        let reason = error as NSError
        guard reason.domain == NSURLErrorDomain, reason.code != NSURLErrorCancelled else { return }
        let failed = reason.userInfo[NSURLErrorFailingURLErrorKey] as? URL
        failedURL = failed?.hasSameWebOrigin(as: origin) == true ? failed : nil
        errorLabel.text = error.localizedDescription
        browser.isHidden = true
        problem.isHidden = false
    }
    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        failedURL = nil; problem.isHidden = true; browser.isHidden = false
    }
    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { reloadPage() }
}
