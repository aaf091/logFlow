package dashboard

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
  <title>Logflow</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body { font-family: 'Segoe UI', system-ui, sans-serif; background: #0f1117; color: #e2e8f0; min-height: 100vh; }
    header { padding: 20px 32px; background: #161b27; border-bottom: 1px solid #2d3748; display: flex; align-items: center; gap: 12px; }
    header h1 { font-size: 1.4rem; font-weight: 700; color: #63b3ed; }
    header span { font-size: 0.75rem; background: #2d3748; color: #a0aec0; padding: 2px 8px; border-radius: 999px; }
    .controls { display: flex; gap: 12px; padding: 20px 32px; background: #161b27; border-bottom: 1px solid #2d3748; flex-wrap: wrap; align-items: center; }
    input, select { background: #1a202c; border: 1px solid #2d3748; color: #e2e8f0; padding: 8px 12px; border-radius: 6px; font-size: 0.875rem; outline: none; }
    input:focus, select:focus { border-color: #63b3ed; }
    input[type="text"] { width: 220px; }
    button { padding: 8px 16px; border-radius: 6px; border: none; font-size: 0.875rem; cursor: pointer; font-weight: 600; }
    .btn-primary { background: #3182ce; color: white; }
    .btn-primary:hover { background: #2b6cb0; }
    .btn-success { background: #276749; color: #9ae6b4; }
    .btn-success.active { background: #22543d; color: #68d391; }
    .btn-danger { background: #742a2a; color: #feb2b2; }
    .stats { display: flex; gap: 16px; padding: 16px 32px; }
    .stat { background: #161b27; border: 1px solid #2d3748; border-radius: 8px; padding: 12px 20px; min-width: 120px; }
    .stat-label { font-size: 0.7rem; color: #718096; text-transform: uppercase; letter-spacing: 0.05em; }
    .stat-value { font-size: 1.5rem; font-weight: 700; margin-top: 2px; }
    .total  { color: #63b3ed; }
    .errors { color: #fc8181; }
    .warns  { color: #f6ad55; }
    .infos  { color: #68d391; }
    .log-container { padding: 0 32px 32px; overflow-x: auto; }
    table { width: 100%; border-collapse: collapse; font-size: 0.8rem; margin-top: 16px; }
    th { text-align: left; padding: 10px 12px; color: #718096; font-weight: 600; text-transform: uppercase; font-size: 0.7rem; letter-spacing: 0.05em; border-bottom: 1px solid #2d3748; }
    td { padding: 10px 12px; border-bottom: 1px solid #1a202c; vertical-align: top; max-width: 500px; word-break: break-word; }
    tr:hover td { background: #161b27; }
    .level { display: inline-block; padding: 2px 8px; border-radius: 4px; font-size: 0.7rem; font-weight: 700; }
    .level-ERROR { background: #742a2a; color: #fc8181; }
    .level-WARN  { background: #7b341e; color: #f6ad55; }
    .level-INFO  { background: #1c4532; color: #68d391; }
    .level-DEBUG { background: #2d3748; color: #a0aec0; }
    .time   { color: #718096; font-size: 0.75rem; white-space: nowrap; }
    .host   { color: #9f7aea; font-size: 0.75rem; }
    .source { color: #4a5568; font-size: 0.75rem; }
    #status { margin-left: auto; font-size: 0.8rem; color: #718096; display: flex; align-items: center; gap: 6px; }
    .dot { width: 8px; height: 8px; border-radius: 50%; background: #718096; }
    .dot.live { background: #68d391; animation: pulse 1.5s infinite; }
    @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.4; } }
    .empty { text-align: center; padding: 60px; color: #4a5568; }
  </style>
</head>
<body>
<header>
  <h1>Logflow</h1>
  <span>Log Aggregation Pipeline</span>
  <div id="status">
    <div class="dot" id="dot"></div>
    <span id="status-text">idle</span>
  </div>
</header>
<div class="controls">
  <input type="text" id="keyword" placeholder="Search messages..." />
  <select id="level">
    <option value="">All Levels</option>
    <option value="ERROR">ERROR</option>
    <option value="WARN">WARN</option>
    <option value="INFO">INFO</option>
    <option value="DEBUG">DEBUG</option>
  </select>
  <input type="text" id="host" placeholder="Filter by host..." />
  <input type="number" id="limit" value="100" min="1" max="1000" style="width:80px" />
  <button class="btn-primary" onclick="fetchLogs()">Search</button>
  <button class="btn-success" id="liveBtn" onclick="toggleLive()">Live</button>
  <button class="btn-danger" onclick="clearFilters()">Clear</button>
</div>
<div class="stats">
  <div class="stat"><div class="stat-label">Total</div><div class="stat-value total" id="s-total">0</div></div>
  <div class="stat"><div class="stat-label">Errors</div><div class="stat-value errors" id="s-error">0</div></div>
  <div class="stat"><div class="stat-label">Warnings</div><div class="stat-value warns" id="s-warn">0</div></div>
  <div class="stat"><div class="stat-label">Info</div><div class="stat-value infos" id="s-info">0</div></div>
</div>
<div class="log-container">
  <table>
    <thead>
      <tr>
        <th>Time</th>
        <th>Level</th>
        <th>Host</th>
        <th>Source</th>
        <th>Message</th>
      </tr>
    </thead>
    <tbody id="log-body">
      <tr><td colspan="5" class="empty">No logs yet.</td></tr>
    </tbody>
  </table>
</div>
<script>
  var liveInterval = null;

  function formatTime(nanos) {
    var ms = nanos / 1e6;
    var d = new Date(ms);
    return d.toLocaleTimeString() + '.' + String(d.getMilliseconds()).padStart(3, '0');
  }

  function levelBadge(level) {
    return '<span class="level level-' + level + '">' + level + '</span>';
  }

  function updateStats(logs) {
    document.getElementById('s-total').textContent = logs.length;
    document.getElementById('s-error').textContent = logs.filter(function(l) { return l.level === 'ERROR'; }).length;
    document.getElementById('s-warn').textContent  = logs.filter(function(l) { return l.level === 'WARN'; }).length;
    document.getElementById('s-info').textContent  = logs.filter(function(l) { return l.level === 'INFO'; }).length;
  }

  function renderLogs(logs) {
    var tbody = document.getElementById('log-body');
    if (!logs || logs.length === 0) {
      tbody.innerHTML = '<tr><td colspan="5" class="empty">No logs found.</td></tr>';
      return;
    }
    var rows = '';
    for (var i = 0; i < logs.length; i++) {
      var l = logs[i];
      rows += '<tr>' +
        '<td class="time">'   + formatTime(l.timestamp) + '</td>' +
        '<td>'                + levelBadge(l.level)     + '</td>' +
        '<td class="host">'   + (l.host   || '-')       + '</td>' +
        '<td class="source">' + (l.source || '-')       + '</td>' +
        '<td>'                + l.message               + '</td>' +
        '</tr>';
    }
    tbody.innerHTML = rows;
    updateStats(logs);
  }

  function fetchLogs() {
    var keyword = document.getElementById('keyword').value;
    var level   = document.getElementById('level').value;
    var host    = document.getElementById('host').value;
    var limit   = document.getElementById('limit').value;

    var params = '';
    if (keyword) params += 'keyword=' + encodeURIComponent(keyword) + '&';
    if (level)   params += 'level='   + encodeURIComponent(level)   + '&';
    if (host)    params += 'host='    + encodeURIComponent(host)    + '&';
    if (limit)   params += 'limit='   + encodeURIComponent(limit);

    setStatus('fetching', false);
    fetch('/logs?' + params)
      .then(function(res) { return res.json(); })
      .then(function(logs) {
        renderLogs(logs);
        setStatus('ok', liveInterval !== null);
      })
      .catch(function() { setStatus('error', false); });
  }

  function toggleLive() {
    if (liveInterval) {
      clearInterval(liveInterval);
      liveInterval = null;
      document.getElementById('liveBtn').textContent = 'Live';
      document.getElementById('liveBtn').classList.remove('active');
      setStatus('idle', false);
    } else {
      fetchLogs();
      liveInterval = setInterval(fetchLogs, 2000);
      document.getElementById('liveBtn').textContent = 'Stop';
      document.getElementById('liveBtn').classList.add('active');
      setStatus('live', true);
    }
  }

  function clearFilters() {
    document.getElementById('keyword').value = '';
    document.getElementById('level').value = '';
    document.getElementById('host').value = '';
    document.getElementById('limit').value = '100';
    fetchLogs();
  }

  function setStatus(text, live) {
    document.getElementById('status-text').textContent = text;
    document.getElementById('dot').className = 'dot' + (live ? ' live' : '');
  }

  fetchLogs();
</script>
</body>
</html>`
