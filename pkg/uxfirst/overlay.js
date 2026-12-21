// Annotation overlay injected by `auto ux serve`. It lives in a shadow root
// so the prototype's styles do not reach it, and it is never written into
// the prototype file. Note text is always set with textContent.
(function () {
  "use strict";
  var me = document.currentScript;
  var token = me.getAttribute("data-ux-token");
  var page = me.getAttribute("data-ux-page") || "index.html";
  var review = me.getAttribute("data-ux-review");
  var choice = me.getAttribute("data-ux-choice") || page;
  var screens = me.getAttribute("data-ux-screens");
  var host = document.createElement("div");
  host.setAttribute("data-ux-overlay", "");
  host.style.cssText = "position:fixed;inset:0;pointer-events:none;z-index:2147483647";
  document.documentElement.appendChild(host);
  var root = host.attachShadow({ mode: "open" });
  root.innerHTML =
    "<style>" +
    ".bar{position:fixed;right:12px;bottom:12px;max-width:calc(100vw - 48px);max-height:50vh;overflow:auto;display:flex;flex-wrap:wrap;overflow-wrap:anywhere;gap:8px;align-items:center;pointer-events:auto;" +
    "font:13px/1.4 system-ui,sans-serif;background:#111;color:#fff;padding:8px 10px;border-radius:8px;box-shadow:0 4px 16px rgba(0,0,0,.3)}" +
    "details{flex-basis:100%;max-width:560px;white-space:pre-wrap}summary{cursor:pointer;color:#ffda86}" +
    "button{font:inherit;border:0;border-radius:6px;padding:6px 10px;cursor:pointer;background:#333;color:#fff}" +
    "button:disabled{cursor:default;opacity:.65}.summary{flex-basis:100%;max-width:560px;white-space:pre-wrap}button.on{background:#2563eb}button.ok{background:#16a34a}" +
    ".hl{position:fixed;border:2px solid #2563eb;background:rgba(37,99,235,.08);pointer-events:none;display:none}" +
    ".pin{position:fixed;width:22px;height:22px;border-radius:11px;background:#dc2626;color:#fff;font:12px/22px system-ui;" +
    "text-align:center;pointer-events:auto;cursor:default}" +
    ".panel{position:fixed;width:280px;background:#fff;color:#111;border:1px solid #ccc;border-radius:8px;padding:10px;" +
    "pointer-events:auto;font:13px/1.4 system-ui,sans-serif;box-shadow:0 4px 16px rgba(0,0,0,.2);display:none}" +
    "textarea{width:100%;box-sizing:border-box;height:80px;font:inherit}" +
    ".row{display:flex;gap:6px;justify-content:flex-end;margin-top:6px}.msg{max-width:260px}" +
    "</style>" +
    "<div class='hl'></div><div class='pins'></div>" +
    "<div class='panel'><div class='target'></div><textarea placeholder='What should change here?'></textarea>" +
    "<div class='row'><button class='cancel'>Cancel</button><button class='save on'>Save note</button></div></div>" +
    "<div class='bar'><strong class='summary'></strong><details><summary>Screen evidence</summary><div class='evidence'></div></details><span class='msg' role='status'>UX review</span><button class='annotate'>Annotate</button>" +
    "<button class='approve ok'>Approve</button></div>";
  var $ = function (sel) { return root.querySelector(sel); };
  var hl = $(".hl"), pins = $(".pins"), panel = $(".panel"), msg = $(".msg");
  var annotating = false, target = null, notes = [];

  function say(text) { msg.textContent = text; }

  function api(method, url, body) {
    var opts = { method: method, headers: {} };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.headers["X-UX-Token"] = token;
      opts.body = JSON.stringify(body);
    }
    return fetch(url, opts).then(function (r) {
      return r.text().then(function (t) {
        var data = {};
        try { data = JSON.parse(t); } catch (e) { data = { error: t }; }
        if (!r.ok) { throw new Error(data.error || t || r.statusText); }
        return data;
      });
    });
  }

  // selectorOf builds a selector that survives small edits: an id, a
  // data-testid, or an nth-of-type path from the nearest ancestor with an id.
  function selectorOf(el) {
    if (el === document.documentElement || el === document.body) { return el.tagName.toLowerCase(); }
    var parts = [];
    while (el && el.nodeType === 1 && el !== document.documentElement) {
      if (el.id && document.querySelectorAll("#" + CSS.escape(el.id)).length === 1) {
        parts.unshift("#" + CSS.escape(el.id));
        break;
      }
      var tid = el.getAttribute("data-testid");
      if (tid) {
        parts.unshift("[data-testid=\"" + CSS.escape(tid) + "\"]");
        break;
      }
      var tag = el.tagName.toLowerCase(), i = 1, sib = el;
      while ((sib = sib.previousElementSibling)) { if (sib.tagName === el.tagName) { i++; } }
      parts.unshift(tag + ":nth-of-type(" + i + ")");
      el = el.parentElement;
    }
    return parts.join(" > ");
  }

  function snippetOf(el) {
    var text = (el.innerText || el.textContent || el.getAttribute("aria-label") || el.getAttribute("alt") || "");
    return text.replace(/\s+/g, " ").trim().slice(0, 200);
  }

  function find(note) {
    try {
      var el = document.querySelector(note.selector);
      if (el) { return el; }
    } catch (e) { /* a selector from an older page may not parse */ }
    if (!note.snippet) { return null; }
    // The server keeps a shortened snippet ending in "…"; match its start.
    var want = note.snippet.replace(/…$/, "");
    if (!want) { return null; }
    var all = document.body.querySelectorAll("*");
    for (var i = all.length - 1; i >= 0; i--) {
      if (snippetOf(all[i]).indexOf(want) === 0) { return all[i]; }
    }
    return null;
  }

  function drawPins() {
    pins.textContent = "";
    notes.forEach(function (n, i) {
      if (n.page && n.page !== page) { return; }
      var el = find(n);
      if (!el) { return; }
      var r = el.getBoundingClientRect();
      var pin = document.createElement("div");
      pin.className = "pin";
      pin.textContent = String(i + 1);
      pin.title = n.text;
      pin.style.left = Math.max(0, r.left - 11) + "px";
      pin.style.top = Math.max(0, r.top - 11) + "px";
      pins.appendChild(pin);
    });
    say(notes.length + " open note(s)");
  }

  function load() {
    return api("GET", "/__ux/notes").then(function (d) { notes = d.notes || []; drawPins(); })
      .catch(function (e) { say("Notes unavailable: " + e.message); });
  }

  function overlayEvent(e) { return e.composedPath().indexOf(host) >= 0; }

  document.addEventListener("mousemove", function (e) {
    if (!annotating || overlayEvent(e) || panel.style.display === "block") { return; }
    var r = e.target.getBoundingClientRect();
    hl.style.cssText = "display:block;left:" + r.left + "px;top:" + r.top + "px;width:" + r.width + "px;height:" + r.height + "px";
  }, true);

  document.addEventListener("click", function (e) {
    if (!annotating || overlayEvent(e)) { return; }
    e.preventDefault();
    e.stopPropagation();
    target = e.target;
    var r = target.getBoundingClientRect();
    panel.style.display = "block";
    panel.style.left = Math.min(window.innerWidth - 300, Math.max(8, r.left)) + "px";
    panel.style.top = Math.min(window.innerHeight - 180, r.bottom + 8) + "px";
    $(".target").textContent = "Note on: " + (snippetOf(target).slice(0, 60) || selectorOf(target));
    $("textarea").value = "";
    $("textarea").focus();
  }, true);

  $(".cancel").addEventListener("click", function () { panel.style.display = "none"; });

  $(".save").addEventListener("click", function () {
    var text = $("textarea").value.trim();
    if (!text || !target) { return; }
    api("POST", "/__ux/notes", { page: page, selector: selectorOf(target), snippet: snippetOf(target), text: text })
      .then(function (saved) { panel.style.display = "none"; notes.push(saved); drawPins(); say("Note saved"); })
      .catch(function (e) { say("Not saved: " + e.message); });
  });

  $(".annotate").addEventListener("click", function () {
    annotating = !annotating;
    this.classList.toggle("on", annotating);
    hl.style.display = "none";
    say(annotating ? "Click an element to leave a note" : notes.length + " open note(s)");
  });

  var approve = $(".approve");
  function show(state, selected) {
    $(".summary").textContent = (screens || "No screens in scope") + " · " + (selected || choice) + " · " + state;
    approve.disabled = !screens || !review || state === "approved" || state === "waived" || state === "Reload required";
    approve.textContent = state === "approved" ? "Approved" : state === "waived" ? "Waived" : "Approve";
  }
  function refreshStatus() {
    if (document.hidden) { return; }
    api("GET", "/__ux/status").then(function (s) {
      if (s.review !== review) { show("Reload required"); return; }
      var rows = s.evidence || [];
      var gaps = rows.filter(function (row) { return row.state !== "observed"; });
      $("summary").textContent = "Screen evidence" + (gaps.length ? " · " + gaps.map(function (row) {
        return row.screen + ": " + row.state;
      }).join(", ") : "");
      $(".evidence").textContent = rows.map(function (row) {
        return [row.screen + ": " + row.state].concat(row.details || []).join("\n");
      }).join("\n\n");
      show(s.state, s.choice);
    }).catch(function () { if (!approve.disabled) { say("Review server unavailable"); } });
  }
  show(me.getAttribute("data-ux-state"));
  approve.addEventListener("click", function (event) {
    if (!event.isTrusted || approve.disabled) { return; }
    approve.disabled = true;
    api("POST", "/__ux/approve", { review: review, page: page })
      .then(function (data) { show("approved", data.choice); say("Approval recorded"); })
      .catch(function (e) { say("Not approved: " + e.message); refreshStatus(); });
  });
  refreshStatus();
  window.addEventListener("focus", refreshStatus);
  window.setInterval(refreshStatus, 5000);

  window.addEventListener("scroll", drawPins, true);
  window.addEventListener("resize", drawPins);
  load();
})();
