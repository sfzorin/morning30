// Doors attaches handlers to server-rendered controls after parsing the page.
// Keep the first activation of the same live control across that short gap.
(function () {
  var pending;
  function cancel() {
    if (!pending) return;
    pending.observer.disconnect();
    pending = null;
  }
  function activate(event, control, run) {
    var binding = control.getAttribute("data-d0c");
    if (!binding || binding === "applied") {
      cancel();
      return;
    }
    event.preventDefault();
    event.stopImmediatePropagation();
    if (pending && pending.control === control) return;
    cancel();
    var observer = new MutationObserver(function () {
      if (!pending || pending.observer !== observer) return;
      if (control.getAttribute("data-d0c") !== "applied") return;
      cancel();
      if (control.isConnected && !control.disabled) run();
    });
    pending = { control: control, observer: observer };
    observer.observe(control, { attributes: true, attributeFilter: ["data-d0c"] });
  }
  window.addEventListener("submit", function (event) {
    if (event.defaultPrevented) return;
    var form = event.target, button = event.submitter;
    activate(event, form, function () {
      if (!button) form.requestSubmit();
      else if (button.form === form && !button.disabled) form.requestSubmit(button);
    });
  }, true);
  window.addEventListener("change", function (event) {
    var select = event.target;
    if (!event.defaultPrevented && select.matches("select[data-early-change]")) {
      activate(event, select, function () {
        select.dispatchEvent(new Event("change", { bubbles: true }));
      });
    }
  }, true);
  window.addEventListener("click", function (event) {
    if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    var target = event.target.closest && event.target.closest("[data-early-action], a[href], button, input");
    if (target && target.hasAttribute("data-early-action")) {
      activate(event, target, function () { target.click(); });
    } else if (target && pending && pending.control !== target.form) {
      cancel();
    }
  }, true);
  // Editing the form after tapping Submit withdraws the earlier submission.
  window.addEventListener("input", function () { cancel(); }, true);
  window.addEventListener("pagehide", cancel);
})();
