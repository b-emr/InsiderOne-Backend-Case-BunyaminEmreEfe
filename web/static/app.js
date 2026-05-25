(function () {
  const STORAGE_TOKEN_KEY = "league_access_token";
  const STORAGE_USER_KEY = "league_user";

  const API = {
    state: "/api/v1/league/state",
    login: "/api/v1/auth/login",
    me: "/api/v1/auth/me",
    team: function (id) {
      return "/api/v1/teams/" + id;
    },
    reset: "/api/v1/league/reset",
    playNextWeek: "/api/v1/league/play-next-week",
    playAll: "/api/v1/league/play-all",
    llmAsk: "/api/v1/llm/ask",
  };

  const els = {
    weekLabel: document.getElementById("week-label"),
    authPanel: document.getElementById("auth-panel"),
    authLoggedOut: document.getElementById("auth-logged-out"),
    authLoggedIn: document.getElementById("auth-logged-in"),
    authLoginForm: document.getElementById("auth-login-form"),
    authEmail: document.getElementById("auth-email"),
    authPassword: document.getElementById("auth-password"),
    authLoginError: document.getElementById("auth-login-error"),
    authUserInfo: document.getElementById("auth-user-info"),
    authLogout: document.getElementById("auth-logout"),
    statusMessage: document.getElementById("status-message"),
    tableContainer: document.getElementById("table-container"),
    matchesTitle: document.getElementById("matches-title"),
    matchesContainer: document.getElementById("matches-container"),
    predictionsContainer: document.getElementById("predictions-container"),
    btnNextWeek: document.getElementById("btn-next-week"),
    btnPlayAll: document.getElementById("btn-play-all"),
    btnReset: document.getElementById("btn-reset"),
    teamModal: document.getElementById("team-modal"),
    teamModalTitle: document.getElementById("team-modal-title"),
    teamModalBody: document.getElementById("team-modal-body"),
    teamModalClose: document.getElementById("team-modal-close"),
    llmQuestion: document.getElementById("llm-question"),
    btnLlmAsk: document.getElementById("btn-llm-ask"),
    llmLoading: document.getElementById("llm-loading"),
    llmError: document.getElementById("llm-error"),
    llmAnswer: document.getElementById("llm-answer"),
    llmAnswerText: document.getElementById("llm-answer-text"),
    llmMeta: document.getElementById("llm-meta"),
  };

  let loading = false;
  let llmLoading = false;
  let teamDetailLoading = false;
  let currentTeamId = null;
  let currentUser = null;

  const EDITABLE_TEAM_FIELDS = ["attack_power", "defense_power"];

  const MSG_LOGIN_REQUIRED = "Please login to perform this action.";
  const MSG_FORBIDDEN = "You do not have permission for this action.";
  const MSG_LLM_LOGIN_REQUIRED = "Please login to ask the LLM.";
  const MSG_LLM_FORBIDDEN = "You do not have permission to use this feature.";
  const MSG_LLM_FAILED = "LLM request failed";
  const LLM_BTN_LABEL = "Ask LLM";
  const LLM_BTN_LOADING_LABEL = "Asking...";

  let llmAskBound = false;

  function getToken() {
    return localStorage.getItem(STORAGE_TOKEN_KEY) || "";
  }

  function setToken(token) {
    if (token) {
      localStorage.setItem(STORAGE_TOKEN_KEY, token);
    } else {
      localStorage.removeItem(STORAGE_TOKEN_KEY);
    }
  }

  function isLoggedIn() {
    return !!getToken() && !!currentUser;
  }

  function persistUser(user) {
    if (!getToken()) {
      clearAuthState();
      return;
    }
    currentUser = user || null;
    if (currentUser) {
      localStorage.setItem(STORAGE_USER_KEY, JSON.stringify(currentUser));
    } else {
      localStorage.removeItem(STORAGE_USER_KEY);
    }
    updateAuthUI();
  }

  function loadStoredUser() {
    if (!getToken()) {
      return null;
    }
    try {
      const raw = localStorage.getItem(STORAGE_USER_KEY);
      if (!raw) return null;
      return JSON.parse(raw);
    } catch (_) {
      return null;
    }
  }

  function clearAuthUserDisplay() {
    els.authUserInfo.textContent = "";
    els.authUserInfo.innerHTML = "";
  }

  function updateAuthUI() {
    const loggedIn = isLoggedIn();
    els.authLoggedOut.hidden = loggedIn;
    els.authLoggedIn.hidden = !loggedIn;
    if (loggedIn) {
      els.authUserInfo.innerHTML = "Signed in as " + formatUserLabel(currentUser);
    } else {
      clearAuthUserDisplay();
    }
  }

  function clearAuthState() {
    currentUser = null;
    setToken("");
    localStorage.removeItem(STORAGE_USER_KEY);
    clearAuthUserDisplay();
    updateAuthUI();
  }

  function clearAuth() {
    clearAuthState();
  }

  function ensureLoggedOutIfNoToken() {
    if (!getToken()) {
      clearAuthState();
      return true;
    }
    return false;
  }

  function formatUserLabel(user) {
    if (!user) return "";
    const role = user.role || "user";
    let teamPart = "";
    if (user.team_id != null) {
      teamPart = ' · team #' + user.team_id;
    }
    return (
      '<strong>' +
      escapeHTML(user.email || "") +
      "</strong>" +
      '<span class="auth-user-role"> (' +
      escapeHTML(role) +
      teamPart +
      ")</span>"
    );
  }

  function showAuthLoginError(message) {
    if (!message) {
      els.authLoginError.hidden = true;
      els.authLoginError.textContent = "";
      return;
    }
    els.authLoginError.hidden = false;
    els.authLoginError.textContent = message;
  }

  function apiErrorMessage(status, detail, context) {
    if (context === "llm") {
      if (status === 401) return MSG_LLM_LOGIN_REQUIRED;
      if (status === 403) return MSG_LLM_FORBIDDEN;
      return detail;
    }
    if (status === 401) return MSG_LOGIN_REQUIRED;
    if (status === 403) return MSG_FORBIDDEN;
    return detail;
  }

  function buildFetchHeaders(options) {
    const headers = Object.assign({}, (options && options.headers) || {});
    if (options && options.auth) {
      const token = getToken();
      if (token) {
        headers.Authorization = "Bearer " + token;
      }
    }
    return headers;
  }

  /** Parse JSON from a fetch Response (body may only be read once). */
  async function readResponseJSON(res) {
    const text = await res.text();
    if (!text) {
      return null;
    }
    return JSON.parse(text);
  }

  function setLoading(isLoading) {
    loading = isLoading;
    els.btnNextWeek.disabled = isLoading;
    els.btnPlayAll.disabled = isLoading;
    els.btnReset.disabled = isLoading;
  }

  function getLLMNodes() {
    return {
      question: document.getElementById("llm-question"),
      btn: document.getElementById("btn-llm-ask"),
      loading: document.getElementById("llm-loading"),
      error: document.getElementById("llm-error"),
      answer: document.getElementById("llm-answer"),
      answerText: document.getElementById("llm-answer-text"),
      meta: document.getElementById("llm-meta"),
    };
  }

  function llmHTTPErrorMessage(status, detail) {
    if (status === 401) return MSG_LLM_LOGIN_REQUIRED;
    if (status === 403) return MSG_LLM_FORBIDDEN;
    if (status === 400 || status === 503) {
      return detail || MSG_LLM_FAILED;
    }
    return MSG_LLM_FAILED;
  }

  async function fetchLLMAsk(message) {
    const headers = { "Content-Type": "application/json" };
    const token = getToken();
    if (token) {
      headers.Authorization = "Bearer " + token;
    }

    const res = await fetch(API.llmAsk, {
      method: "POST",
      headers: headers,
      body: JSON.stringify({ message: message }),
    });

    let body = null;
    try {
      body = await readResponseJSON(res);
    } catch (_) {
      /* ignore invalid JSON */
    }

    if (!res.ok) {
      const detail =
        body && body.error ? body.error : res.statusText || MSG_LLM_FAILED;
      throw new Error(llmHTTPErrorMessage(res.status, detail));
    }

    return body;
  }

  function setLLMLoading(isLoading) {
    llmLoading = isLoading;
    const nodes = getLLMNodes();
    if (nodes.btn) {
      nodes.btn.disabled = isLoading;
      nodes.btn.textContent = isLoading ? LLM_BTN_LOADING_LABEL : LLM_BTN_LABEL;
    }
    if (nodes.question) {
      nodes.question.disabled = isLoading;
    }
    if (nodes.loading) {
      nodes.loading.hidden = !isLoading;
    }
  }

  function clearLLMResult() {
    const nodes = getLLMNodes();
    if (nodes.error) {
      nodes.error.hidden = true;
      nodes.error.textContent = "";
    }
    if (nodes.answer) {
      nodes.answer.hidden = true;
    }
    if (nodes.answerText) {
      nodes.answerText.textContent = "";
    }
    if (nodes.meta) {
      nodes.meta.textContent = "";
    }
  }

  function showLLMError(message) {
    const nodes = getLLMNodes();
    if (nodes.answer) {
      nodes.answer.hidden = true;
    }
    if (nodes.error) {
      nodes.error.hidden = false;
      nodes.error.textContent = message || MSG_LLM_FAILED;
    }
  }

  function renderLLMAnswer(data) {
    const nodes = getLLMNodes();
    if (nodes.error) {
      nodes.error.hidden = true;
    }
    if (nodes.answer) {
      nodes.answer.hidden = false;
    }
    if (nodes.answerText) {
      nodes.answerText.textContent = data.answer || "";
    }

    const metaParts = [];
    if (data.provider) {
      metaParts.push("Provider: " + data.provider);
    }
    if (data.model) {
      metaParts.push("Model: " + data.model);
    }
    if (data.current_week != null) {
      metaParts.push("Current week: " + data.current_week);
    }
    if (data.used_predictions === true) {
      metaParts.push("Championship predictions included in context");
    }
    if (nodes.meta) {
      nodes.meta.textContent = metaParts.join(" · ");
    }
  }

  async function askLLM() {
    if (llmLoading) {
      return;
    }

    const nodes = getLLMNodes();
    if (!nodes.question || !nodes.btn) {
      console.warn("[Ask LLM] Panel elements missing; cannot send request.");
      return;
    }

    const message = nodes.question.value.trim();
    if (!message) {
      showLLMError("Please enter a question.");
      return;
    }

    clearLLMResult();
    setLLMLoading(true);
    console.debug("[Ask LLM] POST", API.llmAsk);

    try {
      const data = await fetchLLMAsk(message);
      renderLLMAnswer(data);
    } catch (err) {
      showLLMError(err && err.message ? err.message : MSG_LLM_FAILED);
    } finally {
      setLLMLoading(false);
    }
  }

  function bindAskLLMButton() {
    if (llmAskBound) {
      return;
    }
    const btn = document.getElementById("btn-llm-ask");
    if (!btn) {
      console.warn("[Ask LLM] Button #btn-llm-ask not found.");
      return;
    }
    btn.addEventListener("click", function (event) {
      event.preventDefault();
      void askLLM();
    });
    llmAskBound = true;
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
    options = options || {};
    const headers = buildFetchHeaders(options);
    const fetchOptions = {
      method: options.method || "GET",
      headers: headers,
    };
    if (options.body != null) {
      fetchOptions.body = options.body;
    }

    const res = await fetch(url, fetchOptions);
    if (res.status === 204) {
      return null;
    }

    let body = null;
    try {
      body = await readResponseJSON(res);
    } catch (_) {
      if (!res.ok) {
        throw new Error(
          apiErrorMessage(res.status, res.statusText, options.context)
        );
      }
      return null;
    }

    if (!res.ok) {
      const detail =
        body && body.error ? body.error : res.statusText;
      throw new Error(apiErrorMessage(res.status, detail, options.context));
    }

    return body;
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
        const teamId = standingTeamId(row);
        const clickableClass = teamId != null ? " league-row-clickable" : "";
        const rowAttrs =
          teamId != null
            ? ' data-team-id="' + teamId + '" role="button" tabindex="0" title="View team details"'
            : "";
        const teamName = row.TeamName || row.team_name || "Team";
        return (
          "<tr class=\"league-row" + leaderClass + clickableClass + "\"" + rowAttrs + ">" +
          "<td class=\"col-team\">" + escapeHTML(teamName) + "</td>" +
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

  function standingTeamId(row) {
    if (row.team_id != null) return row.team_id;
    if (row.TeamID != null) return row.TeamID;
    return null;
  }

  function humanizeFieldKey(key) {
    return String(key)
      .replace(/_/g, " ")
      .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
      .replace(/\b\w/g, function (char) {
        return char.toUpperCase();
      });
  }

  function formatFieldValue(value) {
    if (value === null || value === undefined) return "—";
    if (typeof value === "boolean") return value ? "Yes" : "No";
    if (typeof value === "number") {
      if (Number.isInteger(value)) return String(value);
      return String(Math.round(value * 1000) / 1000);
    }
    if (typeof value === "string") return value;
    if (Array.isArray(value)) return value.length ? value.length + " items" : "None";
    if (typeof value === "object") return JSON.stringify(value);
    return String(value);
  }

  function sortedObjectKeys(obj) {
    return Object.keys(obj || {}).sort(function (a, b) {
      return humanizeFieldKey(a).localeCompare(humanizeFieldKey(b));
    });
  }

  function renderFieldSection(title, obj, options) {
    const skip = new Set((options && options.skip) || []);
    const keys = sortedObjectKeys(obj).filter(function (key) {
      return !skip.has(key);
    });
    if (!keys.length) {
      return "";
    }

    const rows = keys
      .map(function (key) {
        return (
          "<tr>" +
          "<th scope=\"row\">" + escapeHTML(humanizeFieldKey(key)) + "</th>" +
          "<td>" + escapeHTML(formatFieldValue(obj[key])) + "</td>" +
          "</tr>"
        );
      })
      .join("");

    return (
      '<section class="team-detail-section">' +
      "<h3>" + escapeHTML(title) + "</h3>" +
      '<div class="table-wrap">' +
      '<table class="team-detail-table">' +
      "<tbody>" + rows + "</tbody></table></div>" +
      "</section>"
    );
  }

  function renderTeamMatches(matches) {
    if (!matches || !matches.length) {
      return (
        '<section class="team-detail-section">' +
        "<h3>Matches</h3>" +
        '<p class="state-empty">No fixtures for this team.</p>' +
        "</section>"
      );
    }

    const cards = matches
      .map(function (match, index) {
        return renderFieldSection("Match " + (index + 1), match);
      })
      .join("");

    return '<section class="team-detail-section"><h3>Matches</h3>' + cards + "</section>";
  }

  function isEditableTeamField(key) {
    return EDITABLE_TEAM_FIELDS.indexOf(key) !== -1;
  }

  function renderTeamEditForm(data) {
    const attack = data.attack_power != null ? data.attack_power : "";
    const defense = data.defense_power != null ? data.defense_power : "";
    return (
      '<section class="team-detail-section team-edit-section">' +
      "<h3>Edit Strength</h3>" +
      '<form id="team-edit-form" class="team-edit-form">' +
      '<label class="team-edit-field">' +
      "<span>Attack Power (1–100)</span>" +
      '<input id="team-edit-attack" name="attack_power" type="number" min="1" max="100" step="1" value="' +
      escapeHTML(String(attack)) +
      '" required />' +
      "</label>" +
      '<label class="team-edit-field">' +
      "<span>Defense Power (1–100)</span>" +
      '<input id="team-edit-defense" name="defense_power" type="number" min="1" max="100" step="1" value="' +
      escapeHTML(String(defense)) +
      '" required />' +
      "</label>" +
      '<p id="team-edit-error" class="team-edit-error" hidden></p>' +
      '<div class="team-edit-actions">' +
      '<button id="team-edit-save" type="submit" class="btn btn-primary">Save</button>' +
      "</div>" +
      "</form>" +
      "</section>"
    );
  }

  function renderTeamDetail(data, teamId) {
    currentTeamId = teamId;
    const profileKeys = sortedObjectKeys(data).filter(function (key) {
      return key !== "standing" && key !== "matches" && !isEditableTeamField(key);
    });
    const profile = {};
    profileKeys.forEach(function (key) {
      profile[key] = data[key];
    });

    const titleName = data.name || data.Name || "Team Details";
    els.teamModalTitle.textContent = titleName;

    els.teamModalBody.innerHTML =
      renderFieldSection("Team Profile", profile) +
      renderTeamEditForm(data) +
      renderFieldSection("Current Statistics", data.standing || {}) +
      renderTeamMatches(data.matches || []);

    const form = document.getElementById("team-edit-form");
    if (form) {
      form.addEventListener("submit", function (event) {
        event.preventDefault();
        saveTeamStrength();
      });
    }
  }

  function showTeamDetailLoading() {
    els.teamModalBody.innerHTML = '<p class="state-loading">Loading team details…</p>';
  }

  function showTeamDetailError(message) {
    els.teamModalBody.innerHTML =
      '<p class="state-error">' + escapeHTML(message) + "</p>";
  }

  function openTeamModal() {
    els.teamModal.hidden = false;
    els.teamModal.setAttribute("aria-hidden", "false");
    document.body.classList.add("modal-open");
    els.teamModalClose.focus();
  }

  function closeTeamModal() {
    els.teamModal.hidden = true;
    els.teamModal.setAttribute("aria-hidden", "true");
    document.body.classList.remove("modal-open");
  }

  async function loadTeamDetail(teamId) {
    teamDetailLoading = true;
    openTeamModal();
    showTeamDetailLoading();
    try {
      const data = await fetchJSON(API.team(teamId));
      renderTeamDetail(data, teamId);
    } catch (err) {
      showTeamDetailError("Could not load team details: " + err.message);
    } finally {
      teamDetailLoading = false;
    }
  }

  function showTeamEditError(message) {
    const errorEl = document.getElementById("team-edit-error");
    if (!errorEl) return;
    if (!message) {
      errorEl.hidden = true;
      errorEl.textContent = "";
      return;
    }
    errorEl.hidden = false;
    errorEl.textContent = message;
  }

  async function refreshLeagueState() {
    const state = await fetchJSON(API.state);
    renderState(state);
  }

  async function saveTeamStrength() {
    if (!currentTeamId) return;

    const attackInput = document.getElementById("team-edit-attack");
    const defenseInput = document.getElementById("team-edit-defense");
    const saveButton = document.getElementById("team-edit-save");
    if (!attackInput || !defenseInput || !saveButton) return;

    const attackPower = Number(attackInput.value);
    const defensePower = Number(defenseInput.value);
    showTeamEditError("");

    if (!Number.isFinite(attackPower) || !Number.isFinite(defensePower)) {
      showTeamEditError("Attack power and defense power must be numbers.");
      return;
    }

    saveButton.disabled = true;
    try {
      const updated = await fetchJSON(API.team(currentTeamId), {
        method: "PUT",
        auth: true,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          attack_power: attackPower,
          defense_power: defensePower,
        }),
      });
      renderTeamDetail(updated, currentTeamId);
      await refreshLeagueState();
      showStatus("Team strength updated.");
    } catch (err) {
      showTeamEditError(err.message);
    } finally {
      saveButton.disabled = false;
    }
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
      await fetchJSON(API.playNextWeek, { method: "POST", auth: true });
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
      await fetchJSON(API.playAll, { method: "POST", auth: true });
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
      await fetchJSON(API.reset, { method: "POST", auth: true });
      await loadState();
      showStatus("League reset.");
    } catch (err) {
      showStatus("Reset failed: " + err.message, true);
      setLoading(false);
    }
  }

  async function login(email, password) {
    showAuthLoginError("");
    const submitButton = els.authLoginForm.querySelector('button[type="submit"]');
    if (submitButton) submitButton.disabled = true;
    try {
      const result = await fetchJSON(API.login, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: email, password: password }),
      });
      setToken(result.access_token || "");
      persistUser(result.user || null);
      els.authPassword.value = "";
      showStatus("Logged in.");
    } catch (err) {
      showAuthLoginError(err.message);
    } finally {
      if (submitButton) submitButton.disabled = false;
    }
  }

  function logout() {
    clearAuthState();
    showAuthLoginError("");
    showStatus("Logged out.");
  }

  async function restoreSession() {
    if (ensureLoggedOutIfNoToken()) {
      return;
    }

    currentUser = loadStoredUser();
    updateAuthUI();

    try {
      const user = await fetchJSON(API.me, { auth: true });
      persistUser(user);
    } catch (_) {
      clearAuthState();
    }
  }

  function bindEventListeners() {
    if (els.authLoginForm) {
      els.authLoginForm.addEventListener("submit", function (event) {
        event.preventDefault();
        login(els.authEmail.value.trim(), els.authPassword.value);
      });
    }
    if (els.authLogout) {
      els.authLogout.addEventListener("click", logout);
    }
    if (els.btnNextWeek) {
      els.btnNextWeek.addEventListener("click", playNextWeek);
    }
    if (els.btnPlayAll) {
      els.btnPlayAll.addEventListener("click", playAll);
    }
    if (els.btnReset) {
      els.btnReset.addEventListener("click", resetLeague);
    }
    bindAskLLMButton();
    if (els.tableContainer) {
      els.tableContainer.addEventListener("click", function (event) {
        const row = event.target.closest("[data-team-id]");
        if (!row || teamDetailLoading) return;
        loadTeamDetail(row.getAttribute("data-team-id"));
      });
      els.tableContainer.addEventListener("keydown", function (event) {
        if (event.key !== "Enter" && event.key !== " ") return;
        const row = event.target.closest("[data-team-id]");
        if (!row || teamDetailLoading) return;
        event.preventDefault();
        loadTeamDetail(row.getAttribute("data-team-id"));
      });
    }
    if (els.teamModalClose) {
      els.teamModalClose.addEventListener("click", closeTeamModal);
    }
    if (els.teamModal) {
      els.teamModal.addEventListener("click", function (event) {
        if (event.target.closest("[data-team-modal-close]")) {
          closeTeamModal();
        }
      });
    }
    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && els.teamModal && !els.teamModal.hidden) {
        closeTeamModal();
      }
    });
  }

  async function init() {
    ensureLoggedOutIfNoToken();
    await restoreSession();
    await loadState();
  }

  function startApp() {
    bindEventListeners();
    void init();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", startApp);
  } else {
    startApp();
  }
})();
