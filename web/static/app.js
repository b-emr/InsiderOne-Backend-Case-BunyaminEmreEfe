(function () {
  const API = {
    state: "/api/v1/league/state",
    reset: "/api/v1/league/reset",
    playNextWeek: "/api/v1/league/play-next-week",
    playAll: "/api/v1/league/play-all",
  };

  const els = {
    weekLabel: document.getElementById("week-label"),
    statusMessage: document.getElementById("status-message"),
    tableContainer: document.getElementById("table-container"),
    matchesTitle: document.getElementById("matches-title"),
    matchesContainer: document.getElementById("matches-container"),
    predictionsContainer: document.getElementById("predictions-container"),
    btnNextWeek: document.getElementById("btn-next-week"),
    btnPlayAll: document.getElementById("btn-play-all"),
    btnReset: document.getElementById("btn-reset"),
  };

  let loading = false;

  function setLoading(isLoading) {
    loading = isLoading;
    els.btnNextWeek.disabled = isLoading;
    els.btnPlayAll.disabled = isLoading;
    els.btnReset.disabled = isLoading;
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

  function escapeHTML(text) {
    const div = document.createElement("div");
    div.textContent = text;
    return div.innerHTML;
  }

  const TOTAL_WEEKS = 6;

  function displayWeek(state) {
    if (state.is_finished) {
      return TOTAL_WEEKS;
    }
    return state.current_week;
  }

  function weekTitle(week) {
    if (week <= 0) {
      return "Match Results";
    }
    const suffixes = ["th", "st", "nd", "rd"];
    const mod100 = week % 100;
    const suffix = suffixes[(mod100 - 20) % 10] || suffixes[mod100] || suffixes[0];
    return week + suffix + " Week Match Result";
  }

  function isMatchPlayed(match) {
    return (
      match.Status === "played" &&
      match.HomeGoals != null &&
      match.AwayGoals != null
    );
  }

  function showMatchesLoading() {
    els.matchesTitle.textContent = "Match Results";
    els.matchesContainer.innerHTML =
      '<p class="state-loading">Loading matches…</p>';
  }

  function showMatchesError(message) {
    els.matchesTitle.textContent = "Match Results";
    els.matchesContainer.innerHTML =
      '<p class="state-error">' + escapeHTML(message) + "</p>";
  }

  function renderWeekMatches(state) {
    const week = displayWeek(state);
    if (week <= 0) {
      els.matchesTitle.textContent = "Match Results";
      els.matchesContainer.innerHTML =
        '<p class="state-empty">No matches played yet.</p>';
      return;
    }

    els.matchesTitle.textContent = weekTitle(week);

    const matches = state.current_week_matches;
    if (!matches || matches.length === 0) {
      els.matchesContainer.innerHTML =
        '<p class="state-empty">No matches played yet.</p>';
      return;
    }

    const rows = matches
      .map(function (match) {
        const home = escapeHTML(match.HomeTeamName);
        const away = escapeHTML(match.AwayTeamName);
        if (isMatchPlayed(match)) {
          const score =
            match.HomeGoals + " - " + match.AwayGoals;
          return (
            "<tr class=\"match-row\">" +
            "<td class=\"match-home\">" + home + "</td>" +
            "<td class=\"match-score\">" + score + "</td>" +
            "<td class=\"match-away\">" + away + "</td>" +
            "</tr>"
          );
        }
        return (
          "<tr class=\"match-row match-row-scheduled\">" +
          "<td class=\"match-home\">" + home + "</td>" +
          "<td class=\"match-vs\">vs</td>" +
          "<td class=\"match-away\">" + away + "</td>" +
          "</tr>"
        );
      })
      .join("");

    els.matchesContainer.innerHTML =
      '<div class="table-wrap">' +
      '<table class="match-table">' +
      "<tbody>" + rows + "</tbody></table></div>";
  }

  function renderWeekLabel(state) {
    if (state.is_finished) {
      els.weekLabel.textContent = "Season complete";
      return;
    }
    if (state.current_week <= 0) {
      els.weekLabel.textContent = "Ready to start — Week 0 of " + TOTAL_WEEKS;
      return;
    }
    els.weekLabel.textContent =
      "Week " + state.current_week + " of " + TOTAL_WEEKS;
  }

  function showTableLoading() {
    els.tableContainer.innerHTML = '<p class="state-loading">Loading standings…</p>';
  }

  function showTableError(message) {
    els.tableContainer.innerHTML =
      '<p class="state-error">' + escapeHTML(message) + "</p>";
  }

  function renderTable(standings) {
    if (!standings || standings.length === 0) {
      els.tableContainer.innerHTML =
        '<p class="state-empty">No standings yet.</p>';
      return;
    }

    const rows = standings
      .map(function (row, index) {
        const leaderClass = index === 0 ? " leader" : "";
        return (
          "<tr class=\"league-row" + leaderClass + "\">" +
          "<td class=\"col-team\">" + escapeHTML(row.TeamName) + "</td>" +
          "<td class=\"col-num col-pts\">" + row.Points + "</td>" +
          "<td class=\"col-num\">" + row.Played + "</td>" +
          "<td class=\"col-num\">" + row.Won + "</td>" +
          "<td class=\"col-num\">" + row.Drawn + "</td>" +
          "<td class=\"col-num\">" + row.Lost + "</td>" +
          "<td class=\"col-num\">" + formatGoalDiff(row.GoalDiff) + "</td>" +
          "</tr>"
        );
      })
      .join("");

    els.tableContainer.innerHTML =
      '<div class="table-wrap">' +
      '<table class="league-table">' +
      "<thead><tr>" +
      "<th>Team</th>" +
      "<th class=\"col-num\">PTS</th>" +
      "<th class=\"col-num\">P</th>" +
      "<th class=\"col-num\">W</th>" +
      "<th class=\"col-num\">D</th>" +
      "<th class=\"col-num\">L</th>" +
      "<th class=\"col-num\">GD</th>" +
      "</tr></thead>" +
      "<tbody>" + rows + "</tbody></table></div>";
  }

  function formatGoalDiff(value) {
    if (value > 0) return "+" + value;
    return String(value);
  }

  function formatProbability(value) {
    const rounded = Math.round(value * 10) / 10;
    if (Number.isInteger(rounded)) {
      return String(rounded) + "%";
    }
    return rounded.toFixed(1) + "%";
  }

  function predictionsUnavailableMessage(state) {
    return (
      state.predictions.message ||
      "Predictions will be available after week 4."
    );
  }

  function showPredictionsLoading() {
    els.predictionsContainer.innerHTML =
      '<p class="state-loading">Loading predictions…</p>';
  }

  function showPredictionsError(message) {
    els.predictionsContainer.innerHTML =
      '<p class="state-error">' + escapeHTML(message) + "</p>";
  }

  function renderChampion(champion) {
    els.predictionsContainer.innerHTML =
      '<div class="champion-result">' +
      '<p class="champion-kicker">Champion</p>' +
      '<p class="champion-name">' + escapeHTML(champion.team_name) + "</p>" +
      "</div>";
  }

  function renderPredictionTable(items) {
    const rows = items
      .map(function (item, index) {
        const leaderClass = index === 0 ? " prediction-leader" : "";
        return (
          "<tr class=\"prediction-row" + leaderClass + "\">" +
          "<td class=\"prediction-team\">" + escapeHTML(item.TeamName) + "</td>" +
          "<td class=\"prediction-pct\">" + formatProbability(item.Percentage) + "</td>" +
          "</tr>"
        );
      })
      .join("");

    els.predictionsContainer.innerHTML =
      '<div class="table-wrap">' +
      '<table class="prediction-table">' +
      "<thead><tr>" +
      "<th>Team</th>" +
      "<th class=\"col-pct\">Probability</th>" +
      "</tr></thead>" +
      "<tbody>" + rows + "</tbody></table></div>";
  }

  function renderPredictions(state) {
    if (state.is_finished) {
      if (state.champion && state.champion.team_name) {
        renderChampion(state.champion);
      } else {
        els.predictionsContainer.innerHTML =
          '<p class="state-empty">Season complete.</p>';
      }
      return;
    }

    if (state.current_week < 4) {
      els.predictionsContainer.innerHTML =
        '<p class="state-empty">' +
        escapeHTML(predictionsUnavailableMessage(state)) +
        "</p>";
      return;
    }

    const preds = state.predictions;
    if (preds.available && preds.items && preds.items.length > 0) {
      renderPredictionTable(preds.items);
      return;
    }

    els.predictionsContainer.innerHTML =
      '<p class="state-empty">' +
      escapeHTML(predictionsUnavailableMessage(state)) +
      "</p>";
  }

  function updateButtons(state) {
    const seasonOver = state.is_finished;
    els.btnNextWeek.disabled = loading || seasonOver;
    els.btnPlayAll.disabled = loading || seasonOver;
    els.btnReset.disabled = loading;
  }

  function renderState(state) {
    renderWeekLabel(state);
    renderTable(state.standings);
    renderWeekMatches(state);
    renderPredictions(state);
    updateButtons(state);
  }

  async function loadState() {
    setLoading(true);
    showStatus("");
    showTableLoading();
    showMatchesLoading();
    showPredictionsLoading();
    try {
      const state = await fetchJSON(API.state);
      renderState(state);
    } catch (err) {
      showTableError("Could not load league table.");
      showMatchesError("Could not load match results.");
      showPredictionsError("Could not load predictions.");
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

  async function resetLeague() {
    setLoading(true);
    showStatus("");
    try {
      await fetchJSON(API.reset, { method: "POST" });
      await loadState();
      showStatus("League reset.");
    } catch (err) {
      showStatus("Reset failed: " + err.message, true);
      setLoading(false);
    }
  }

  els.btnNextWeek.addEventListener("click", playNextWeek);
  els.btnPlayAll.addEventListener("click", playAll);
  els.btnReset.addEventListener("click", resetLeague);

  loadState();
})();
