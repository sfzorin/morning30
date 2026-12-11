// Progressive-enhancement UI helpers for morning30:
// - partial HTML swaps ([data-swap]) for links and forms
// - instant slider readouts ([data-unit-tpl]) & background form autosave ([data-autosave])
// - debounced live search ([data-live-search])
// - optimistic AI Coach pending bubble ([data-coach-ask])
// - 30-day editor dirty-draft guard & client JSON download
(function () {
  if (window.__m30UI) return;
  window.__m30UI = true;

  function reexecScripts(root) {
    var scripts = root.querySelectorAll("script");
    for (var i = 0; i < scripts.length; i++) {
      var old = scripts[i];
      var type = (old.getAttribute("type") || "").toLowerCase();
      if (type && type !== "text/javascript" && type !== "application/javascript" && type !== "module") {
        continue;
      }
      var s = document.createElement("script");
      for (var j = 0; j < old.attributes.length; j++) {
        var a = old.attributes[j];
        s.setAttribute(a.name, a.value);
      }
      s.textContent = old.textContent;
      old.parentNode.replaceChild(s, old);
    }
  }

  function samePathUrl(u) {
    try {
      var parsed = new URL(u, location.origin);
      return parsed.pathname + parsed.search + parsed.hash;
    } catch (_) {
      return u;
    }
  }

  function swapHTML(html, opts) {
    opts = opts || {};
    var doc = new DOMParser().parseFromString(html, "text/html");
    var target = (opts.target || "").trim();
    var swapped = false;

    if (target && target !== ".app-lang" && target !== "push" && target !== "replace") {
      var selectors = target.split(",");
      var allMatched = true;
      for (var i = 0; i < selectors.length; i++) {
        var sel = selectors[i].trim();
        if (!sel) continue;
        var cur = document.querySelector(sel);
        var nxt = doc.querySelector(sel);
        if (cur && nxt) {
          cur.replaceWith(nxt);
          reexecScripts(nxt);
          swapped = true;
        } else {
          allMatched = false;
        }
      }
      if (!swapped && !allMatched) target = ".app-lang";
    }

    if (!swapped) {
      var curRoot = document.querySelector(".app-lang");
      var nxtRoot = doc.querySelector(".app-lang");
      if (!curRoot || !nxtRoot) {
        if (opts.url) location.assign(opts.url);
        return;
      }
      if (typeof window.__m30FlushClean === "function") window.__m30FlushClean();
      if (doc.title) document.title = doc.title;
      var lang = nxtRoot.getAttribute("lang");
      var dir = nxtRoot.getAttribute("dir");
      if (lang) curRoot.setAttribute("lang", lang);
      if (dir) curRoot.setAttribute("dir", dir);
      curRoot.innerHTML = nxtRoot.innerHTML;
      reexecScripts(curRoot);
    }

    if (opts.url && opts.history !== "none") {
      var nextUrl = samePathUrl(opts.url);
      var curUrl = location.pathname + location.search + location.hash;
      if (opts.history === "replace") {
        history.replaceState(history.state, "", nextUrl);
      } else if (nextUrl !== curUrl) {
        history.pushState(null, "", nextUrl);
      }
    }

    if (!opts.preserveScroll && opts.history === "push") {
      var hashIdx = (opts.url || "").indexOf("#");
      if (hashIdx >= 0) {
        var id = opts.url.slice(hashIdx + 1);
        var anchor = id && document.getElementById(id);
        if (anchor) { anchor.scrollIntoView(); return; }
      }
      window.scrollTo(0, 0);
    }
  }

  function formParams(form, submitter) {
    var fd = new FormData(form);
    if (submitter && submitter.name) {
      fd.append(submitter.name, submitter.value || "");
    }
    var params = new URLSearchParams();
    fd.forEach(function (v, k) {
      if (typeof v === "string") params.append(k, v);
    });
    return params;
  }

  function submitSwapForm(form, submitter, opts) {
    opts = opts || {};
    var method = (form.getAttribute("method") || "get").toUpperCase();
    var rawAction = (submitter && submitter.getAttribute("formaction")) || form.getAttribute("action") || location.pathname + location.search;
    var actionUrl = new URL(rawAction, location.origin);
    var params = formParams(form, submitter);
    var target = opts.target !== undefined ? opts.target : (form.getAttribute("data-swap") || ".app-lang");
    var historyMode = opts.history || form.getAttribute("data-history") || (target && target !== ".app-lang" && target !== "push" ? "replace" : "push");
    var preserveScroll = opts.preserveScroll !== undefined ? opts.preserveScroll : (form.hasAttribute("data-noscroll") || (target && target !== ".app-lang" && target !== "push"));

    var fetchUrl = actionUrl.pathname + actionUrl.search;
    var init = {
      method: method,
      credentials: "same-origin",
      headers: { "X-M30-Swap": "1", "Accept": "text/html" }
    };
    if (method === "GET") {
      var qs = params.toString();
      fetchUrl = actionUrl.pathname + (qs ? "?" + qs : "");
    } else {
      init.headers["Content-Type"] = "application/x-www-form-urlencoded;charset=UTF-8";
      init.body = params.toString();
    }

    return fetch(fetchUrl, init).then(function (resp) {
      if (!resp.ok && resp.status >= 500) throw new Error("HTTP " + resp.status);
      var finalUrl = resp.redirected ? resp.url : (method === "GET" ? fetchUrl : (historyMode === "none" ? "" : location.pathname + location.search));
      if (resp.redirected && historyMode === "none") {
        historyMode = "replace";
      }
      return resp.text().then(function (html) {
        swapHTML(html, {
          target: target,
          url: finalUrl,
          history: historyMode,
          preserveScroll: preserveScroll
        });
      });
    }).catch(function () {
      if (method === "GET") location.assign(fetchUrl);
    });
  }

  // Click delegation: [data-editor-back], [data-dialog-close], [data-download-draft], a[data-swap]
  document.addEventListener("click", function (e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var el = e.target && e.target.closest ? e.target : null;
    if (!el) return;

    var leaveBtn = el.closest("[data-editor-leave]");
    if (leaveBtn) {
      var dirtyEl = document.querySelector('[data-editor-dirty="1"]');
      if (dirtyEl) dirtyEl.removeAttribute("data-editor-dirty");
      return;
    }

    var closeBtn = el.closest("[data-dialog-close]");
    if (closeBtn) {
      var dlg = closeBtn.closest("dialog");
      if (dlg && typeof dlg.close === "function") {
        e.preventDefault();
        dlg.close();
      }
      return;
    }

    var dlBtn = el.closest("[data-download-draft]");
    if (dlBtn) {
      var draftInput = document.getElementById("editor-draft-json");
      if (draftInput && draftInput.value) {
        e.preventDefault();
        var blob = new Blob([draftInput.value], { type: "application/json" });
        var a = document.createElement("a");
        a.href = URL.createObjectURL(blob);
        a.download = dlBtn.getAttribute("data-download-draft") || "workout.json";
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(function () { URL.revokeObjectURL(a.href); }, 1000);
      }
      return;
    }

    var backLink = el.closest("[data-editor-back]");
    if (backLink && document.querySelector('[data-editor-dirty="1"]')) {
      var discard = document.querySelector("dialog.editor-discard");
      if (discard && typeof discard.showModal === "function") {
        e.preventDefault();
        discard.showModal();
        return;
      }
    }

    var link = el.closest("a[data-swap]");
    if (!link || link.target || link.hasAttribute("download")) return;
    if (link.origin !== location.origin) return;
    e.preventDefault();
    var spec = link.getAttribute("data-swap") || "push";
    var target = (spec === "push" || spec === "replace") ? ".app-lang" : spec;
    var historyMode = link.getAttribute("data-history") || (spec === "replace" ? "replace" : (target === ".app-lang" ? "push" : "replace"));
    var preserveScroll = link.hasAttribute("data-noscroll") || target !== ".app-lang";
    fetch(link.href, {
      method: "GET",
      credentials: "same-origin",
      headers: { "X-M30-Swap": "1", "Accept": "text/html" }
    }).then(function (resp) {
      if (!resp.ok) throw new Error("HTTP " + resp.status);
      return resp.text().then(function (html) {
        swapHTML(html, {
          target: target,
          url: resp.redirected ? resp.url : link.href,
          history: historyMode,
          preserveScroll: preserveScroll
        });
      });
    }).catch(function () {
      location.assign(link.href);
    });
  });

  // Live slider value display ([data-unit-tpl], e.g. "{v} sec") and debounced search ([data-live-search])
  var searchTimer = 0;
  document.addEventListener("input", function (e) {
    var input = e.target;
    if (!input || !input.getAttribute) return;
    var base = input.getAttribute("data-level-base");
    if (base !== null) {
      var lrow = input.closest(".srow") || input.parentElement;
      var lout = lrow && lrow.querySelector("output");
      var lv = Number(input.value) || 0;
      if (lout) lout.textContent = lv === 0 ? base : (lv > 0 ? "+" + (lv * 10) + "%" : (lv * 10) + "%");
    }
    var tpl = input.getAttribute("data-unit-tpl");
    if (tpl) {
      var row = input.closest(".srow") || input.closest(".rest-ctrl") || input.parentElement;
      var out = row && row.querySelector("output");
      if (out) out.textContent = tpl.replace("{v}", input.value);
    }
    if (input.hasAttribute("data-live-search")) {
      var form = input.form;
      if (!form) return;
      clearTimeout(searchTimer);
      searchTimer = setTimeout(function () {
        submitSwapForm(form, null, {
          target: form.getAttribute("data-swap") || "#library-results",
          history: "replace",
          preserveScroll: true
        });
      }, 160);
    }
  });

  // Autosave forms and auto-submit controls on change
  document.addEventListener("change", function (e) {
    var ctrl = e.target;
    if (!ctrl || !ctrl.form) return;
    if (ctrl.type === "file" || ctrl.hasAttribute("data-live-search")) return;
    var form = ctrl.form;
    if (ctrl.hasAttribute("data-autosubmit")) {
      submitSwapForm(form, null, {
        target: ctrl.getAttribute("data-autosubmit") || form.getAttribute("data-swap") || ".app-lang",
        history: form.getAttribute("data-history") || "none",
        preserveScroll: !ctrl.hasAttribute("data-scroll-top")
      });
      return;
    }
    if (form.hasAttribute("data-autosave")) {
      var target = form.getAttribute("data-autosave") || "none";
      if (target === "none") {
        var params = formParams(form, null);
        fetch(form.getAttribute("action") || location.pathname, {
          method: (form.getAttribute("method") || "POST").toUpperCase(),
          credentials: "same-origin",
          headers: {
            "X-M30-Swap": "1",
            "Content-Type": "application/x-www-form-urlencoded;charset=UTF-8"
          },
          body: params.toString()
        }).catch(function () {});
        return;
      }
      submitSwapForm(form, null, {
        target: target,
        history: "none",
        preserveScroll: true
      });
    }
  });

  // Form submit interception: [data-coach-ask] and [data-swap]
  document.addEventListener("submit", function (e) {
    var form = e.target;
    if (!form || !form.getAttribute) return;

    if (form.hasAttribute("data-coach-ask")) {
      e.preventDefault();
      var field = form.querySelector("[name='text']");
      var text = field ? field.value.trim() : "";
      if (!text || form.dataset.busy === "1") return;
      form.dataset.busy = "1";
      var params = formParams(form, e.submitter);
      if (field) field.value = "";

      var thread = document.querySelector(".coach-thread");
      if (thread) {
        var me = document.createElement("div");
        me.className = "bubble me";
        me.textContent = text;
        thread.appendChild(me);

        var wait = document.createElement("div");
        wait.className = "bubble ai typing";
        wait.setAttribute("role", "status");
        wait.innerHTML = "<span></span><span></span><span></span>";
        thread.appendChild(wait);
        wait.scrollIntoView({ block: "end" });
      }

      fetch(form.getAttribute("action") || "/coach/ask", {
        method: "POST",
        credentials: "same-origin",
        headers: {
          "X-M30-Swap": "1",
          "Accept": "text/html",
          "Content-Type": "application/x-www-form-urlencoded;charset=UTF-8"
        },
        body: params.toString()
      }).then(function (resp) {
        return resp.text();
      }).then(function (html) {
        form.dataset.busy = "";
        swapHTML(html, { target: ".app-lang", history: "none", preserveScroll: true });
      }).catch(function () {
        form.dataset.busy = "";
        location.reload();
      });
      return;
    }

    if (form.hasAttribute("data-swap")) {
      e.preventDefault();
      submitSwapForm(form, e.submitter);
    }
  });

  // Back/Forward browser navigation across pushState entries
  window.addEventListener("popstate", function () {
    fetch(location.pathname + location.search, {
      method: "GET",
      credentials: "same-origin",
      headers: { "X-M30-Swap": "1", "Accept": "text/html" }
    }).then(function (resp) {
      if (!resp.ok) throw new Error("HTTP " + resp.status);
      return resp.text();
    }).then(function (html) {
      swapHTML(html, { target: ".app-lang", history: "none", preserveScroll: true });
    }).catch(function () {
      location.reload();
    });
  });

  // Warn before closing tab if 30-day editor has unsaved changes
  window.addEventListener("beforeunload", function (e) {
    if (document.querySelector('[data-editor-dirty="1"]')) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
})();
