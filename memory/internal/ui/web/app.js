"use strict";

const els = {
  search: document.getElementById("search-input"),
  searchResults: document.getElementById("search-results"),
  view: document.getElementById("view"),
  panelTitle: document.getElementById("panel-title"),
  tabs: document.getElementById("tabs"),
  detail: document.getElementById("detail"),
  detailBody: document.getElementById("detail-body"),
  detailClose: document.getElementById("detail-close"),
  countRepos: document.getElementById("count-repos"),
  countNodes: document.getElementById("count-nodes"),
  countEdges: document.getElementById("count-edges"),
  countNeedsReview: document.getElementById("count-needs-review"),
};

const state = { view: "needs-review", searchSeq: 0 };

async function getJSON(url) {
  const res = await fetch(url, { headers: { Accept: "application/json" } });
  if (!res.ok) {
    throw new Error("HTTP " + res.status + " for " + url);
  }
  return res.json();
}

function clear(node) {
  while (node.firstChild) {
    node.removeChild(node.firstChild);
  }
}

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) {
    node.className = className;
  }
  if (text !== undefined && text !== null) {
    node.textContent = String(text);
  }
  return node;
}

function statusTag(status) {
  const tag = el("span", "tag " + String(status || ""), status);
  return tag;
}

function fmt(value) {
  if (value === null || value === undefined) {
    return "";
  }
  return String(value);
}

function emptyRow(message) {
  return el("p", "empty", message);
}

function renderTable(container, columns, rows, onRowClick) {
  clear(container);
  if (!rows || rows.length === 0) {
    container.appendChild(emptyRow("No rows."));
    return;
  }
  const table = el("table", "grid");
  const thead = el("thead");
  const headRow = el("tr");
  for (const column of columns) {
    headRow.appendChild(el("th", null, column.label));
  }
  thead.appendChild(headRow);
  table.appendChild(thead);

  const tbody = el("tbody");
  for (const row of rows) {
    const tr = el("tr");
    if (onRowClick) {
      tr.classList.add("clickable");
      tr.addEventListener("click", () => onRowClick(row));
    }
    for (const column of columns) {
      const td = el("td");
      if (column.render) {
        td.appendChild(column.render(row));
      } else {
        td.textContent = fmt(column.value ? column.value(row) : row[column.key]);
      }
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
  container.appendChild(table);
}

function copyButton(text) {
  const button = el("button", "button", "Copy");
  button.type = "button";
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text);
    }
  });
  return button;
}

async function loadSummary() {
  try {
    const summary = await getJSON("/api/summary");
    els.countRepos.textContent = fmt(summary.repos);
    els.countNodes.textContent = fmt(summary.nodes_total);
    els.countEdges.textContent = fmt(summary.edges_total);
    const needsReview = summary.nodes_by_status ? summary.nodes_by_status.needs_review : 0;
    els.countNeedsReview.textContent = fmt(needsReview);
  } catch (err) {
    els.countRepos.textContent = "!";
  }
}

async function showNeedsReview() {
  els.panelTitle.textContent = "Needs Review";
  const data = await getJSON("/api/needs-review");
  renderTable(
    els.view,
    [
      { label: "ID", value: (row) => row.id },
      { label: "Title", value: (row) => row.title },
      { label: "Layer", value: (row) => row.layer },
      { label: "Updated", value: (row) => row.updated_at },
      { label: "CLI", render: (row) => copyButton(row.cli_hint), key: "cli_hint" },
    ],
    data.items,
    (row) => openDetail(row.id)
  );
}

async function showNodes() {
  els.panelTitle.textContent = "Nodes";
  const data = await getJSON("/api/nodes");
  renderTable(
    els.view,
    [
      { label: "ID", value: (row) => row.id },
      { label: "Layer", value: (row) => row.layer },
      { label: "Kind", value: (row) => row.kind },
      { label: "Status", render: (row) => statusTag(row.status) },
      { label: "Title", value: (row) => row.title },
      { label: "Updated", value: (row) => row.updated_at },
    ],
    data.items,
    (row) => openDetail(row.id)
  );
}

async function showEdges() {
  els.panelTitle.textContent = "Edges";
  const data = await getJSON("/api/edges");
  renderTable(
    els.view,
    [
      { label: "Layer", value: (row) => row.layer },
      { label: "Relation", value: (row) => row.relation },
      { label: "From", value: (row) => row.from_id },
      { label: "To", value: (row) => row.to_id },
      { label: "Source", value: (row) => row.source },
    ],
    data.items,
    (row) => openDetail(row.from_id)
  );
}

async function showRepos() {
  els.panelTitle.textContent = "Repositories";
  const data = await getJSON("/api/repos");
  renderTable(
    els.view,
    [
      { label: "Slug", value: (row) => row.slug },
      { label: "Root path", value: (row) => row.root_path },
      { label: "Last SHA", value: (row) => row.last_ingested_sha },
      { label: "Nodes", value: (row) => row.node_count },
      { label: "Updated", value: (row) => row.updated_at },
    ],
    data.items,
    null
  );
}

const views = {
  "needs-review": showNeedsReview,
  nodes: showNodes,
  edges: showEdges,
  repos: showRepos,
};

async function renderView(name) {
  state.view = name;
  for (const button of els.tabs.querySelectorAll(".tab")) {
    button.classList.toggle("active", button.dataset.view === name);
  }
  try {
    await views[name]();
  } catch (err) {
    clear(els.view);
    els.view.appendChild(emptyRow("Failed to load: " + err.message));
  }
}

function metaRow(term, value) {
  const frag = document.createDocumentFragment();
  frag.appendChild(el("dt", null, term));
  frag.appendChild(el("dd", null, fmt(value)));
  return frag;
}

async function openDetail(id) {
  els.detail.classList.remove("hidden");
  clear(els.detailBody);
  els.detailBody.appendChild(emptyRow("Loading..."));
  try {
    const data = await getJSON("/api/node?id=" + encodeURIComponent(id));
    renderDetail(data);
  } catch (err) {
    clear(els.detailBody);
    els.detailBody.appendChild(emptyRow("Failed to load: " + err.message));
  }
}

function renderDetail(data) {
  clear(els.detailBody);
  const node = data.node || {};

  const head = el("div", "detail-head");
  head.appendChild(el("div", "detail-title", fmt(node.title || node.id)));
  els.detailBody.appendChild(head);
  els.detailBody.appendChild(statusTag(node.status));

  const meta = el("dl", "meta");
  meta.appendChild(metaRow("id", node.id));
  meta.appendChild(metaRow("layer", node.layer));
  meta.appendChild(metaRow("kind", node.kind));
  meta.appendChild(metaRow("repo", node.repo_slug));
  meta.appendChild(metaRow("source", node.source));
  meta.appendChild(metaRow("verified_commit", node.verified_commit));
  meta.appendChild(metaRow("created_at", node.created_at));
  meta.appendChild(metaRow("updated_at", node.updated_at));
  els.detailBody.appendChild(meta);

  els.detailBody.appendChild(el("div", "body-text", fmt(node.body)));

  const impact = data.impact || {};
  const impactLine = el("div", "empty");
  const l1 = impact.layer1 ? (impact.layer1.commits || []).length + (impact.layer1.docs || []).length : 0;
  const l2 = impact.layer2
    ? (impact.layer2.invariants || []).length +
      (impact.layer2.gotchas || []).length +
      (impact.layer2.runbooks || []).length +
      (impact.layer2.incidents || []).length
    : 0;
  const l3 = impact.layer3 && impact.layer3.nodes ? impact.layer3.nodes.length : 0;
  impactLine.textContent = "Impact: L1=" + l1 + " L2=" + l2 + " L3=" + l3;
  els.detailBody.appendChild(impactLine);

  appendLinks("Outgoing", data.outgoing, "target");
  appendLinks("Incoming", data.incoming, "source");
}

function appendLinks(title, items, key) {
  if (!items || items.length === 0) {
    return;
  }
  els.detailBody.appendChild(el("div", "detail-title", title));
  const list = el("ul", "link-list");
  for (const item of items) {
    const other = item[key];
    const li = el("li", null, fmt(other && (other.title || other.id)));
    li.addEventListener("click", () => {
      if (other && other.id) {
        openDetail(other.id);
      }
    });
    list.appendChild(li);
  }
  els.detailBody.appendChild(list);
}

let searchTimer = null;

async function runSearch(raw) {
  const query = raw.trim();
  if (query === "") {
    els.searchResults.classList.add("hidden");
    clear(els.searchResults);
    return;
  }
  const seq = ++state.searchSeq;
  try {
    const data = await getJSON("/api/search?q=" + encodeURIComponent(query));
    if (seq !== state.searchSeq) {
      return;
    }
    els.searchResults.classList.remove("hidden");
    renderTable(
      els.searchResults,
      [
        { label: "ID", value: (row) => row.id },
        { label: "Layer", value: (row) => row.layer },
        { label: "Status", render: (row) => statusTag(row.status) },
        { label: "Title", value: (row) => row.title },
      ],
      data.items,
      (row) => openDetail(row.id)
    );
  } catch (err) {
    els.searchResults.classList.remove("hidden");
    clear(els.searchResults);
    els.searchResults.appendChild(emptyRow("Search failed: " + err.message));
  }
}

function wire() {
  for (const button of els.tabs.querySelectorAll(".tab")) {
    button.addEventListener("click", () => renderView(button.dataset.view));
  }
  els.search.addEventListener("input", () => {
    if (searchTimer) {
      clearTimeout(searchTimer);
    }
    searchTimer = setTimeout(() => runSearch(els.search.value), 200);
  });
  els.detailClose.addEventListener("click", () => {
    els.detail.classList.add("hidden");
  });
}

wire();
loadSummary();
renderView(state.view);
