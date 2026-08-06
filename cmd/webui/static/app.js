const form = document.getElementById("run-form");
const statusEl = document.getElementById("status");
const reportEl = document.getElementById("report");

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  reportEl.innerHTML = "";
  statusEl.textContent = "Running…";

  const fd = new FormData(form);
  const body = {
    scenarios: fd.get("scenarios").trim(),
    baseUrl: fd.get("baseUrl").trim(),
    authConfigPath: fd.get("authConfigPath").trim(),
    maxParallelism: Number(fd.get("maxParallelism")) || 0,
    timeout: fd.get("timeout").trim(),
    dryRun: fd.get("dryRun") === "on",
  };

  const inline = fd.get("authInline").trim();
  if (inline) {
    try {
      body.authInline = JSON.parse(inline);
    } catch (err) {
      statusEl.textContent = "Inline auth JSON is invalid: " + err.message;
      return;
    }
  }

  try {
    const res = await fetch("/api/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    render(await res.json());
    statusEl.textContent = "";
  } catch (err) {
    statusEl.textContent = "Request failed: " + err.message;
  }
});

function el(tag, text, cls) {
  const n = document.createElement(tag);
  if (text !== undefined) n.textContent = text;
  if (cls) n.className = cls;
  return n;
}

function table(headers, rows) {
  const t = el("table");
  const tr = el("tr");
  headers.forEach((h) => tr.appendChild(el("th", h)));
  t.appendChild(tr);
  rows.forEach((cells) => {
    const r = el("tr");
    cells.forEach((c) => {
      const td = el("td");
      if (c instanceof Node) td.appendChild(c);
      else td.textContent = c ?? "";
      r.appendChild(td);
    });
    t.appendChild(r);
  });
  return t;
}

function render(rep) {
  reportEl.appendChild(
    el("div", `Outcome: ${rep.outcome}${rep.dryRun ? " (dry run)" : ""}`, "outcome " + rep.outcome)
  );

  const s = rep.summary || {};
  reportEl.appendChild(table(
    ["Total", "Passed", "Failed", "Skipped"],
    [[s.total ?? 0, s.passed ?? 0, s.failed ?? 0, s.skipped ?? 0]]
  ));

  if (rep.globalErrors?.length) {
    reportEl.appendChild(el("h2", "Global errors"));
    reportEl.appendChild(table(
      ["Kind", "File", "Detail"],
      rep.globalErrors.map((g) => [g.kind, g.file, g.detail])
    ));
  }

  if (rep.results?.length) {
    reportEl.appendChild(el("h2", "Scenarios"));
    reportEl.appendChild(table(
      ["File", "#", "Title", "Status", "Details"],
      rep.results.map((r) => [r.file, r.scenario, r.title, el("span", r.status, r.status), details(r)])
    ));
  }

  if (rep.reportDirectory) {
    reportEl.appendChild(el("p", "Report directory: " + rep.reportDirectory));
  }
}

function details(r) {
  const box = el("div");
  if (r.skipReason) box.appendChild(el("pre", "skipped: " + r.skipReason));
  if (r.transportError) box.appendChild(el("pre", "transport: " + r.transportError));
  (r.diffs || []).forEach((d) => {
    box.appendChild(el("pre", `${d.kind}${d.path ? " " + d.path : ""}: expected ${d.expected}, actual ${d.actual}`));
  });
  return box;
}
