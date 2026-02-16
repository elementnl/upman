let autoRefresh = true;

async function fetchStatus() {
    try {
        const response = await fetch('/api/status');
        if (!response.ok) {
            throw new Error(`HTTP error ${response.status}`);
        }
        const data = await response.json();
        renderStatus(data);
        updateLastRefresh();
    } catch (error) {
        console.error('Failed to fetch status:', error);
        showError('Failed to load status data');
    }
}

function renderStatus(data) {
    const { checks, summary } = data;

    document.getElementById('summary-total').textContent = summary.total;
    document.getElementById('summary-up').textContent = summary.up;
    document.getElementById('summary-down').textContent = summary.down;

    const container = document.getElementById('checks-container');
    container.innerHTML = '';

    if (checks.length === 0) {
        container.innerHTML = '<div class="no-checks">No checks configured</div>';
        return;
    }

    checks.forEach(check => {
        const card = createCheckCard(check);
        container.appendChild(card);
    });
}

function createCheckCard(check) {
    const card = document.createElement('div');
    card.className = 'check-card';

    const statusClass = check.status === 'up' ? 'success' : check.status === 'down' ? 'error' : 'unknown';
    const statusEmoji = check.status === 'up' ? '🟢' : check.status === 'down' ? '🔴' : '⚪';

    const lastCheck = check.last_check ? new Date(check.last_check).toLocaleString() : 'Never';
    const latency = check.latency_ms > 0 ? `${check.latency_ms}ms` : '-';
    const uptime = check.uptime_24h ? `${check.uptime_24h.toFixed(2)}%` : '-';

    card.innerHTML = `
        <div class="check-header">
            <div class="check-status ${statusClass}">
                <span class="status-indicator">${statusEmoji}</span>
                <span class="status-text">${check.status.toUpperCase()}</span>
            </div>
            <div class="check-latency">${latency}</div>
        </div>
        <div class="check-name">${escapeHtml(check.name)}</div>
        <div class="check-url">${escapeHtml(check.url)}</div>
        <div class="check-footer">
            <div class="check-stat">
                <span class="stat-label">Uptime (24h)</span>
                <span class="stat-value">${uptime}</span>
            </div>
            <div class="check-stat">
                <span class="stat-label">Last Check</span>
                <span class="stat-value">${lastCheck}</span>
            </div>
        </div>
        ${check.tags && check.tags.length > 0 ? `
            <div class="check-tags">
                ${check.tags.map(tag => `<span class="tag">${escapeHtml(tag)}</span>`).join('')}
            </div>
        ` : ''}
    `;

    return card;
}

function updateLastRefresh() {
    const now = new Date();
    document.getElementById('last-update').textContent = now.toLocaleTimeString();
}

function showError(message) {
    const container = document.getElementById('checks-container');
    container.innerHTML = `<div class="error-message">${escapeHtml(message)}</div>`;
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

fetchStatus();

setInterval(() => {
    if (autoRefresh) {
        fetchStatus();
    }
}, 30000);

document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') {
        fetchStatus();
    }
});
