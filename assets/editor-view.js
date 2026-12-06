// Capture choices before the editor is hydrated. Only a row disclosure can be
// carried across a day switch. Every other operation belongs to its displayed day.
(function () {
  const editors = new WeakMap();

  function state(root) {
    if (!editors.has(root)) {
      const draft = root.querySelector(".editor-draft");
      editors.set(root, { sequence: Number(draft?.dataset.viewSequence || 0), choice: null, send: null, observer: null });
    }
    return editors.get(root);
  }

  function show(root, busy) {
    root.toggleAttribute("data-view-pending", busy);
    const draft = root.querySelector(".editor-draft");
    if (draft) draft.setAttribute("aria-busy", String(busy));
    const status = root.querySelector(".editor-view-status");
    const select = root.querySelector("[data-editor-choice]");
    const text = busy && select ? (select.selectedOptions[0]?.textContent || "") + "…" : "";
    if (status && status.textContent !== text) status.textContent = text;
  }

  function confirmed(root, st) {
    const draft = root.querySelector(".editor-draft");
    if (!st.choice || !draft) return false;
    return draft.dataset.view === st.choice.view && Number(draft.dataset.viewSequence) === st.choice.sequence;
  }

  function finish(root, st) {
    st.choice = null;
    st.observer?.disconnect();
    st.observer = null;
    show(root, false);
  }

  async function send(root, st, item, retry) {
    if (!root.isConnected || st.choice !== item || !st.send) return;
    try {
      await st.send(item);
    } catch (error) {
      if (!root.isConnected || st.choice !== item) return;
      if (retry && (error.kind === "network" || error.kind === "server")) {
        if (navigator.onLine) send(root, st, item, false);
        else window.addEventListener("online", () => send(root, st, item, false), {once: true});
      } else {
        if (error.kind === "unauthorized") return; // Doors restores the expired page.
        const draft = root.querySelector(".editor-draft");
        if (draft) root.querySelector("[data-editor-choice]").value = draft.dataset.view;
        finish(root, st);
      }
    }
  }

  function choose(root, row) {
    const st = state(root);
    const select = root.querySelector("[data-editor-choice]");
    const phase = row?.closest("[data-phase]")?.dataset.phase || "";
    st.choice = {view: select.value, sequence: ++st.sequence, phase, index: row ? Number(row.dataset.editorIndex) : -1};
    if (!st.observer) {
      st.observer = new MutationObserver(() => {
        if (confirmed(root, st)) finish(root, st);
        else if (st.choice) show(root, true);
      });
      st.observer.observe(root, {childList: true, subtree: true, attributes: true, attributeFilter: ["data-view-sequence", "data-view"]});
    }
    show(root, true);
    send(root, st, st.choice, true);
  }

  window.addEventListener("m30:editor-ready", event => {
    const root = event.target;
    const st = state(root);
    st.send = event.detail;
    if (st.choice) send(root, st, st.choice, true);
  });

  window.addEventListener("change", event => {
    if (event.target.hasAttribute?.("data-editor-choice")) {
      choose(event.target.closest(".program-editor"));
      return;
    }
    if (event.target.closest?.(".program-editor[data-view-pending] .editor-draft")) {
      event.stopImmediatePropagation();
    }
  }, true);

  window.addEventListener("click", event => {
    const root = event.target.closest?.(".program-editor[data-view-pending]");
    if (!root || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    if (!event.target.closest(".editor-draft, .editor-save button")) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    const row = event.target.closest(".editor-row[data-editor-index]");
    if (row) choose(root, row);
  }, true);

  window.addEventListener("submit", event => {
    if (event.target.closest?.(".program-editor[data-view-pending]")) {
      event.preventDefault();
      event.stopImmediatePropagation();
    }
  }, true);
})();
