package api

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Fynx Dashboard</title>
    <style>
        :root {
            --bg-primary: #0f172a;
            --bg-secondary: #1e293b;
            --bg-tertiary: #334155;
            --text-primary: #f1f5f9;
            --text-secondary: #94a3b8;
            --accent: #3b82f6;
            --accent-hover: #2563eb;
            --success: #22c55e;
            --warning: #f59e0b;
            --error: #ef4444;
            --critical: #dc2626;
            --border: #475569;
        }
        
        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: var(--bg-primary);
            color: var(--text-primary);
            min-height: 100vh;
        }
        
        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 20px;
        }
        
        header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 20px 0;
            border-bottom: 1px solid var(--border);
            margin-bottom: 30px;
        }
        
        .logo {
            font-size: 24px;
            font-weight: bold;
            color: var(--accent);
        }
        
        .status {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        .status-dot {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            background: var(--success);
        }
        
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .card {
            background: var(--bg-secondary);
            border-radius: 12px;
            padding: 20px;
            border: 1px solid var(--border);
        }
        
        .card-title {
            font-size: 14px;
            color: var(--text-secondary);
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        
        .card-value {
            font-size: 32px;
            font-weight: bold;
        }
        
        .card-subtitle {
            font-size: 12px;
            color: var(--text-secondary);
            margin-top: 5px;
        }
        
        .section {
            margin-bottom: 30px;
        }
        
        .section-title {
            font-size: 18px;
            margin-bottom: 15px;
            display: flex;
            align-items: center;
            gap: 10px;
        }
        
        .playground {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        
        @media (max-width: 900px) {
            .playground {
                grid-template-columns: 1fr;
            }
        }
        
        .input-area, .output-area {
            background: var(--bg-secondary);
            border-radius: 12px;
            padding: 20px;
            border: 1px solid var(--border);
        }
        
        textarea {
            width: 100%;
            min-height: 200px;
            background: var(--bg-tertiary);
            border: 1px solid var(--border);
            border-radius: 8px;
            padding: 15px;
            color: var(--text-primary);
            font-family: inherit;
            font-size: 14px;
            resize: vertical;
            margin-bottom: 15px;
        }
        
        textarea:focus {
            outline: none;
            border-color: var(--accent);
        }
        
        button {
            background: var(--accent);
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 8px;
            font-size: 14px;
            font-weight: 500;
            cursor: pointer;
            transition: background 0.2s;
        }
        
        button:hover {
            background: var(--accent-hover);
        }
        
        button:disabled {
            opacity: 0.5;
            cursor: not-allowed;
        }
        
        .results {
            background: var(--bg-tertiary);
            border-radius: 8px;
            padding: 15px;
            min-height: 200px;
            overflow: auto;
        }
        
        .label {
            display: inline-flex;
            align-items: center;
            gap: 8px;
            padding: 6px 12px;
            border-radius: 6px;
            font-size: 13px;
            margin: 4px;
        }
        
        .label.info { background: #1e40af; }
        .label.low { background: #166534; }
        .label.medium { background: #b45309; }
        .label.high { background: #c2410c; }
        .label.critical { background: #991b1b; }
        
        .evidence-item {
            background: var(--bg-secondary);
            border-radius: 8px;
            padding: 12px;
            margin-bottom: 10px;
            border-left: 3px solid var(--accent);
        }
        
        .evidence-path {
            font-weight: 500;
            margin-bottom: 5px;
        }
        
        .evidence-rationale {
            font-size: 13px;
            color: var(--text-secondary);
        }
        
        .evidence-span {
            font-family: monospace;
            background: var(--bg-tertiary);
            padding: 2px 6px;
            border-radius: 4px;
            font-size: 12px;
            margin-top: 8px;
            display: inline-block;
        }
        
        .packs-list {
            display: grid;
            gap: 15px;
        }
        
        .pack-item {
            background: var(--bg-secondary);
            border-radius: 12px;
            padding: 20px;
            border: 1px solid var(--border);
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .pack-info h3 {
            margin-bottom: 5px;
        }
        
        .pack-meta {
            font-size: 13px;
            color: var(--text-secondary);
        }
        
        .pack-badge {
            background: var(--bg-tertiary);
            padding: 4px 10px;
            border-radius: 4px;
            font-size: 12px;
        }
        
        .tabs {
            display: flex;
            gap: 10px;
            margin-bottom: 20px;
            border-bottom: 1px solid var(--border);
            padding-bottom: 10px;
        }
        
        .tab {
            background: transparent;
            color: var(--text-secondary);
            padding: 8px 16px;
            border-radius: 6px;
        }
        
        .tab.active {
            background: var(--accent);
            color: white;
        }
        
        pre {
            background: var(--bg-tertiary);
            padding: 15px;
            border-radius: 8px;
            overflow: auto;
            font-size: 12px;
            line-height: 1.5;
        }
        
        code {
            font-family: 'Monaco', 'Menlo', monospace;
        }
        
        .empty-state {
            text-align: center;
            padding: 40px;
            color: var(--text-secondary);
        }
        
        .loading {
            display: inline-block;
            width: 20px;
            height: 20px;
            border: 2px solid var(--bg-tertiary);
            border-top-color: var(--accent);
            border-radius: 50%;
            animation: spin 1s linear infinite;
        }
        
        @keyframes spin {
            to { transform: rotate(360deg); }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <div class="logo">Fynx</div>
            <div class="status">
                <span class="status-dot"></span>
                <span id="status-text">Connected</span>
            </div>
        </header>
        
        <div class="grid">
            <div class="card">
                <div class="card-title">Requests Today</div>
                <div class="card-value" id="requests-count">-</div>
                <div class="card-subtitle">Total API requests</div>
            </div>
            <div class="card">
                <div class="card-title">Texts Classified</div>
                <div class="card-value" id="texts-count">-</div>
                <div class="card-subtitle">Content items processed</div>
            </div>
            <div class="card">
                <div class="card-title">Avg Latency</div>
                <div class="card-value" id="latency">-</div>
                <div class="card-subtitle">Response time</div>
            </div>
            <div class="card">
                <div class="card-title">Packs Loaded</div>
                <div class="card-value" id="packs-count">-</div>
                <div class="card-subtitle">Active policy packs</div>
            </div>
        </div>
        
        <div class="section">
            <div class="section-title">Classification Playground</div>
            <div class="playground">
                <div class="input-area">
                    <textarea id="input-text" placeholder="Enter text to classify...">Buy now! Limited offer! Call me at 555-1234 for exclusive deals!</textarea>
                    <div style="display: flex; gap: 10px; align-items: center;">
                        <button onclick="classify()" id="classify-btn">Classify</button>
                        <label style="font-size: 13px; color: var(--text-secondary);">
                            <input type="checkbox" id="include-matched" checked> Include matched text
                        </label>
                    </div>
                </div>
                <div class="output-area">
                    <div class="card-title">Results</div>
                    <div class="results" id="results">
                        <div class="empty-state">Enter text and click Classify</div>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="section">
            <div class="section-title">Loaded Packs</div>
            <div class="packs-list" id="packs-list">
                <div class="empty-state">Loading...</div>
            </div>
        </div>
        
        <div class="section">
            <div class="section-title">API Example</div>
            <div class="tabs">
                <button class="tab active" onclick="showTab('curl')">cURL</button>
                <button class="tab" onclick="showTab('python')">Python</button>
                <button class="tab" onclick="showTab('node')">Node.js</button>
            </div>
            <div id="code-examples">
                <pre id="curl-example"><code>curl -X POST ${window.location.origin}/v1/classify \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{"text": "Your text here", "include_matched_text": true}'</code></pre>
                <pre id="python-example" style="display:none"><code>import requests

response = requests.post(
    "${window.location.origin}/v1/classify",
    headers={"X-API-Key": "your-api-key"},
    json={
        "text": "Your text here",
        "include_matched_text": True
    }
)
result = response.json()
print(result["labels"])</code></pre>
                <pre id="node-example" style="display:none"><code>const response = await fetch("${window.location.origin}/v1/classify", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "X-API-Key": "your-api-key"
  },
  body: JSON.stringify({
    text: "Your text here",
    include_matched_text: true
  })
});
const result = await response.json();
console.log(result.labels);</code></pre>
            </div>
        </div>
    </div>
    
    <script>
        // Fetch metrics on load
        async function fetchMetrics() {
            try {
                const res = await fetch('/metrics');
                const text = await res.text();
                
                const metrics = {};
                text.split('\n').forEach(line => {
                    if (line && !line.startsWith('#')) {
                        const [key, value] = line.split(' ');
                        metrics[key] = parseFloat(value);
                    }
                });
                
                document.getElementById('requests-count').textContent = 
                    metrics.fynx_requests_total?.toLocaleString() || '0';
                document.getElementById('texts-count').textContent = 
                    metrics.fynx_texts_classified_total?.toLocaleString() || '0';
                document.getElementById('latency').textContent = 
                    (metrics.fynx_latency_avg_ms?.toFixed(1) || '0') + 'ms';
                document.getElementById('packs-count').textContent = 
                    metrics.fynx_packs_loaded || '0';
            } catch (e) {
                console.error('Failed to fetch metrics:', e);
            }
        }
        
        // Fetch packs
        async function fetchPacks() {
            try {
                const res = await fetch('/v1/packs');
                const data = await res.json();
                
                const list = document.getElementById('packs-list');
                if (data.packs && data.packs.length > 0) {
                    list.innerHTML = data.packs.map(pack => ` + "`" + `
                        <div class="pack-item">
                            <div class="pack-info">
                                <h3>${pack.name || pack.id}</h3>
                                <div class="pack-meta">
                                    ${pack.rule_count} rules | Version ${pack.version} | Channel: ${pack.channel || 'stable'}
                                </div>
                            </div>
                            <span class="pack-badge">${pack.id}</span>
                        </div>
                    ` + "`" + `).join('');
                } else {
                    list.innerHTML = '<div class="empty-state">No packs loaded</div>';
                }
            } catch (e) {
                console.error('Failed to fetch packs:', e);
            }
        }
        
        // Classify text
        async function classify() {
            const text = document.getElementById('input-text').value;
            const includeMatched = document.getElementById('include-matched').checked;
            const btn = document.getElementById('classify-btn');
            const results = document.getElementById('results');
            
            if (!text.trim()) {
                results.innerHTML = '<div class="empty-state">Please enter some text</div>';
                return;
            }
            
            btn.disabled = true;
            btn.innerHTML = '<span class="loading"></span>';
            
            try {
                const res = await fetch('/v1/classify', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        text: text,
                        include_matched_text: includeMatched
                    })
                });
                
                const data = await res.json();
                
                if (data.labels && data.labels.length > 0) {
                    let html = '<div style="margin-bottom: 15px;">';
                    data.labels.forEach(label => {
                        html += ` + "`" + `<span class="label ${label.severity}">${label.path} (${label.severity})</span>` + "`" + `;
                    });
                    html += '</div>';
                    
                    if (data.evidence && data.evidence.length > 0) {
                        html += '<div class="card-title" style="margin-top: 15px;">Evidence</div>';
                        data.evidence.forEach(ev => {
                            html += ` + "`" + `
                                <div class="evidence-item">
                                    <div class="evidence-path">${ev.path} - ${ev.rule_id}</div>
                                    <div class="evidence-rationale">${ev.rationale}</div>
                                    ${ev.spans && ev.spans.length > 0 ? ev.spans.map(s => 
                                        ` + "`" + `<span class="evidence-span">${s.text || ` + "`" + `[${s.start}-${s.end}]` + "`" + `}</span>` + "`" + `
                                    ).join(' ') : ''}
                                </div>
                            ` + "`" + `;
                        });
                    }
                    
                    results.innerHTML = html;
                } else {
                    results.innerHTML = '<div class="empty-state" style="color: var(--success);">No issues found - content is clean!</div>';
                }
                
                // Refresh metrics
                fetchMetrics();
            } catch (e) {
                results.innerHTML = ` + "`" + `<div class="empty-state" style="color: var(--error);">Error: ${e.message}</div>` + "`" + `;
            } finally {
                btn.disabled = false;
                btn.textContent = 'Classify';
            }
        }
        
        // Tab switching
        function showTab(tab) {
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('#code-examples pre').forEach(p => p.style.display = 'none');
            event.target.classList.add('active');
            document.getElementById(tab + '-example').style.display = 'block';
        }
        
        // Initialize
        fetchMetrics();
        fetchPacks();
        setInterval(fetchMetrics, 30000);
    </script>
</body>
</html>`
