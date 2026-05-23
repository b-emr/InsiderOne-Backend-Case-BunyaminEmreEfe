(function () {
  const API = {
    state: "/api/v1/league/state",
    playNextWeek: "/api/v1/league/play-next-week",
    playAll: "/api/v1/league/play-all",
  };

  const els = {
    weekLabel: document.getElementById("week-label"),
    statusMessage: document.getElementById("status-message"),
    tableContainer: document.getElementById("table-container"),
    matchesContainer: document.getElementById("matches-container"),
    predictionsContainer: document.getElementById("predictions-container"),
    btnNextWeek: document.getElementById("btn-next-week"),
    btnPlayAll: document.getElementById("btn-play-all"),
  };

  let loading = false;

  function setLoading(isLoading) {
    loading = isLoading;
    els.btnNextWeek.disabled = isLoading;
    els.btnPlayAll.disabled = isLoading;
  }

  function showStatus(message, isError) {
    if (!message) {
      els.statusMessage.hidden = true;
      els.statusMessage.textContent = "";
      els.statusMessage.classList.remove("error");
      return;
    }
    els.statusMessage.hidden = false;
    els.statusMessage.textContent = message;
    els.statusMessage.classList.toggle("error", !!isError);
  }

  async function fetchJSON(url, options) {
    const res = await fetch(url, options);
    if (!res.ok) {
      let detail = res.statusText;
      try {
        const body = await res.json();
        if (body.error) detail = body.error;
      } catch (_) {
        /* ignore */
      }
      throw new Error(detail);
    }
    if (res.status === 204) return null;
    return res.json();
  }

  function formatScore(homeGoals, awayGoals, status) {
    if (status !== "played" || homeGoals == null || awayGoals == null) {
      return "—";
    }
    return homeGoals + " – " + awayGoals;
  }

  function renderWeekLabel(state) {
    if (state.is_finished) {
      els.weekLabel.textContent = "Season complete";
      return;
    }
    const week = Math.min(state.current_week, 4);
    els.weekLabel.textContent = "Week " + week + " of 4";
  }

  function renderTable(standings) {
    if (!standings || standings.length === 0) {
      els.tableContainer.innerHTML = '<p class="empty">No standings yet.</p>';
      return;
    }

    const rows = standings
      .map(function (row) {
        const leader = row.Rank === 1 ? " leader" : "";
        return (
          "<tr class=\"" + leader + "\">" +
          "<td class=\"num\">" + row.Rank + "</td>" +
          "<td>" + escapeHTML(row.TeamName) + "</td>" +
          "<td class=\"num\">" + row.Played + "</td>" +
          "<td class=\"num\">" + row.Won + "</td>" +
          "<td class=\"num\">" + row.Drawn + "</td>" +
          "<td class=\"num\">" + row.Lost + "</td>" +
          "<td class=\"num\">" + row.GoalsFor + "</td>" +
          "<td class=\"num\">" + row.GoalsAgainst + "</td>" +
          "<td class=\"num\">" + row.GoalDiff + "</td>" +
          "<td class=\"num\">" + row.Points + "</td>" +
          "</tr>"
        );
      })
      .join("");

    els.tableContainer.innerHTML =
      "<table>" +
      "<thead><tr>" +
      "<th>#</th><th>Team</th><th>PL</th><th>W</th><th>D</th><th>L</th>" +
      "<th>GF</th><th>GA</th><th>GD</th><th>Pts</th>" +
      "</tr></thead>" +
      "<tbody>" + rows + "</tbody></table>";
  }

  function renderMatches(matches) {
    if (!matches || matches.length === 0) {
      els.matchesContainer.innerHTML = '<p class="empty">No matches for this week.</p>';
      return;
    }

    const items = matches
      .map(function (m) {
        const score = formatScore(m.HomeGoals, m.AwayGoals, m.Status);
        const scoreClass = m.Status === "played" ? "match-score" : "match-score scheduled";
        return (
          "<li class=\"match-item\">" +
          "<span>" + escapeHTML(m.HomeTeamName) + " vs " + escapeHTML(m.AwayTeamName) + "</span>" +
          "<span class=\"" + scoreClass + "\">" + score + "</span>" +
          "</li>"
        );
      })
      .join("");

    els.matchesContainer.innerHTML = '<ul class="match-list">' + items + "</ul>";
  }

  function renderPredictions(state) {
    let html = "";

    if (state.champion) {
      html +=
        '<div class="champion-banner">Champion: ' +
        escapeHTML(state.champion.team_name) +
        "</div>";
    }

    const preds = state.predictions;
    if (!preds.available) {
      html += '<p class="message">' + escapeHTML(preds.message || "Predictions not available.") + "</p>";
      els.predictionsContainer.innerHTML = html;
      return;
    }

    if (!preds.items || preds.items.length === 0) {
      html += '<p class="empty">No prediction data.</p>';
      els.predictionsContainer.innerHTML = html;
      return;
    }

    const items = preds.items
      .map(function (p) {
        const pct = p.Percentage.toFixed(1);
        return (
          "<li class=\"prediction-item\">" +
          "<span>" + escapeHTML(p.TeamName) + "</span>" +
          "<div class=\"bar-track\"><div class=\"bar-fill\" style=\"width:" + pct + "%\"></div></div>" +
          "<span class=\"prediction-pct\">" + pct + "%</span>" +
          "</li>"
        );
      })
      .join("");

    html += '<ul class="prediction-list">' + items + "</ul>";
    els.predictionsContainer.innerHTML = html;
  }

  function escapeHTML(text) {
    const div = document.createElement("div");
    div.textContent = text;
    return div.innerHTML;
  }

  function updateButtons(state) {
    const disabled = loading || state.is_finished;
    els.btnNextWeek.disabled = disabled;
    els.btnPlayAll.disabled = disabled;
  }

  function renderState(state) {
    renderWeekLabel(state);
    renderTable(state.standings);
    renderMatches(state.current_week_matches);
    renderPredictions(state);
    updateButtons(state);
  }

  async function loadState() {
    setLoading(true);
    showStatus("");
    try {
      const state = await fetchJSON(API.state);
      renderState(state);
    } catch (err) {
      showStatus("Failed to load league state: " + err.message, true);
    } finally {
      setLoading(false);
    }
  }

  async function playNextWeek() {
    setLoading(true);
    showStatus("");
    try {
      await fetchJSON(API.playNextWeek, { method: "POST" });
      await loadState();
      showStatus("Week simulated.");
    } catch (err) {
      showStatus(err.message, true);
      setLoading(false);
    }
  }

  async function playAll() {
    setLoading(true);
    showStatus("");
    try {
      await fetchJSON(API.playAll, { method: "POST" });
      await loadState();
      showStatus("All remaining weeks simulated.");
    } catch (err) {
      showStatus(err.message, true);
      setLoading(false);
    }
  }

  els.btnNextWeek.addEventListener("click", playNextWeek);
  els.btnPlayAll.addEventListener("click", playAll);

  loadState();
})();
