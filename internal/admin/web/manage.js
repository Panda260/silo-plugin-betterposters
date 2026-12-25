"use strict";
const $ = (id) => document.getElementById(id);
let libraries = [];
let running = false;
let timer = 0;

async function call(path, body) {
  const res = await fetch(path, body === undefined ? { cache: "no-store" } : {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (res.status === 401) throw new Error("Your session has ended. Open this page again from Silo.");
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "Request failed (" + res.status + ").");
  return data;
}

function showError(err) {
  $("message").textContent = err ? err.message : "";
  $("message").hidden = !err;
}

function updateButtons() {
  $("start").disabled = running || !libraries.some((l) => l.enabled);
  $("replace-locked").disabled = running;
  $("cancel").hidden = !running;
}

function renderLibraries() {
  const list = $("libraries");
  list.replaceChildren();
  if (!libraries.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = "No movie or series libraries.";
    list.append(li);
  }
  for (const lib of libraries) {
    const box = document.createElement("input");
    box.type = "checkbox";
    box.checked = lib.enabled;
    box.addEventListener("change", () => toggle(lib, box));
    const name = document.createElement("span");
    name.className = "name";
    name.textContent = lib.name;
    if (lib.enabled && !lib.first) {
      const note = document.createElement("small");
      note.textContent = "Another provider comes first, so its posters win on a refresh. Switch off and on again to move BetterPosters to the top.";
      name.append(note);
    }
    const label = document.createElement("label");
    label.append(name, box);
    const li = document.createElement("li");
    li.append(label);
    list.append(li);
  }
  updateButtons();
}

async function toggle(lib, box) {
  const boxes = document.querySelectorAll("#libraries input");
  boxes.forEach((b) => { b.disabled = true; });
  try {
    libraries = (await call("api/libraries", { id: lib.id, enabled: box.checked })).libraries;
    showError(null);
  } catch (err) {
    showError(err);
  }
  renderLibraries();
}

const labels = {
  counting: "Counting titles…",
  running: "Replacing posters…",
  done: "Finished.",
  canceled: "Canceled. Posters replaced so far stay.",
  failed: "Stopped.",
  interrupted: "Interrupted because the plugin was restarted. Start again to finish.",
};

function renderProgress(p) {
  running = p.state === "counting" || p.state === "running";
  $("progress").hidden = p.state === "idle";
  const n = (v) => v.toLocaleString("en");
  $("count").textContent = n(p.done) + " / " + n(p.total) + " posters";
  $("percent").textContent = p.total ? Math.floor((p.done / p.total) * 100) + "%" : "";
  if (p.state === "counting") $("bar").removeAttribute("value");
  else $("bar").value = p.total ? p.done / p.total : 1;
  $("status").textContent = (labels[p.state] || "") + (running && p.current ? " " + p.current : "");
  $("details").textContent = n(p.replaced) + " replaced · " + n(p.no_poster) + " without a btttr.cc poster · " +
    n(p.locked) + " locked · " + n(p.failed) + " failed" + (p.error ? ". Last error: " + p.error : "");
  updateButtons();
}

async function poll() {
  try {
    renderProgress(await call("api/progress"));
  } catch (err) {
    showError(err);
  }
  timer = setTimeout(poll, running ? 1000 : 10000);
}

$("start").addEventListener("click", async () => {
  const locked = $("replace-locked").checked;
  if (!confirm("Replace the posters of all movies and series in the libraries that are on?" +
    (locked ? "\n\nThis includes locked posters, such as ones picked by hand." : "") +
    "\n\nThe old posters are not kept.")) return;
  $("start").disabled = true;
  try {
    showError(null);
    renderProgress(await call("api/backfill/start", { replace_locked: locked }));
    clearTimeout(timer);
    poll();
  } catch (err) {
    showError(err);
    updateButtons();
  }
});

$("cancel").addEventListener("click", async () => {
  try {
    renderProgress(await call("api/backfill/cancel", {}));
  } catch (err) {
    showError(err);
  }
});

(async () => {
  poll();
  try {
    libraries = (await call("api/libraries")).libraries;
    renderLibraries();
  } catch (err) {
    $("libraries").replaceChildren();
    showError(err);
  }
})();
