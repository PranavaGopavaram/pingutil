// API Configuration
class APIClient {
    constructor() {
        this.baseURL = localStorage.getItem('apiEndpoint') || 'http://localhost:8080';
        this.timeout = parseInt(localStorage.getItem('apiTimeout')) || 10000;
        this.authToken = localStorage.getItem('authToken');
        this.authType = localStorage.getItem('authType');
    }

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const headers = {
            'Content-Type': 'application/json',
            ...options.headers
        };

        // Add authentication if available
        if (this.authToken && this.authType) {
            if (this.authType === 'jwt') {
                headers['Authorization'] = `Bearer ${this.authToken}`;
            } else if (this.authType === 'apikey') {
                headers['X-API-Key'] = this.authToken;
            }
        }

        const controller = new AbortController();
        const timeoutId = setTimeout(() => controller.abort(), this.timeout);

        try {
            const response = await fetch(url, {
                ...options,
                headers,
                signal: controller.signal
            });

            clearTimeout(timeoutId);

            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }

            return await response.json();
        } catch (error) {
            clearTimeout(timeoutId);
            if (error.name === 'AbortError') {
                throw new Error('Request timeout');
            }
            throw error;
        }
    }

    // API Methods
    async ping(target, count = 4, interval = '1s', timeout = '3s') {
        return await this.request('/api/v1/ping', {
            method: 'POST',
            body: JSON.stringify({
                target,
                count,
                interval,
                timeout
            })
        });
    }

    async getHealth() {
        return await this.request('/api/v1/health');
    }

    async getCapabilities() {
        return await this.request('/api/v1/capabilities');
    }

    async getMetrics() {
        const response = await fetch(`${this.baseURL}/api/v1/metrics`);
        return await response.text();
    }
}

// Global API client instance
const api = new APIClient();

// Application State
class AppState {
    constructor() {
        this.currentSection = 'ping';
        this.isAuthenticated = !!localStorage.getItem('authToken');
        this.userInfo = JSON.parse(localStorage.getItem('userInfo') || '{}');
        this.pingInProgress = false;
        this.autoRefresh = true;
        this.refreshInterval = 5000;
        this.darkMode = localStorage.getItem('darkMode') === 'true';
    }

    setAuthenticated(token, type, userInfo = {}) {
        this.isAuthenticated = true;
        this.userInfo = userInfo;
        localStorage.setItem('authToken', token);
        localStorage.setItem('authType', type);
        localStorage.setItem('userInfo', JSON.stringify(userInfo));
        api.authToken = token;
        api.authType = type;
        this.updateAuthUI();
    }

    logout() {
        this.isAuthenticated = false;
        this.userInfo = {};
        localStorage.removeItem('authToken');
        localStorage.removeItem('authType');
        localStorage.removeItem('userInfo');
        api.authToken = null;
        api.authType = null;
        this.updateAuthUI();
    }

    updateAuthUI() {
        const authBtn = document.getElementById('auth-btn');
        const userMenu = document.getElementById('user-menu');
        const userInfo = document.getElementById('user-info');

        if (this.isAuthenticated) {
            authBtn.style.display = 'none';
            userMenu.classList.remove('hidden');
            userInfo.textContent = this.userInfo.userId || this.userInfo.email || 'Enterprise User';
        } else {
            authBtn.style.display = 'block';
            userMenu.classList.add('hidden');
        }
    }

    setDarkMode(enabled) {
        this.darkMode = enabled;
        localStorage.setItem('darkMode', enabled.toString());
        document.documentElement.setAttribute('data-theme', enabled ? 'dark' : 'light');
    }
}

// Global app state
const appState = new AppState();

// Utility Functions
function showToast(message, type = 'success') {
    const toast = document.getElementById(`${type}-toast`);
    const messageElement = document.getElementById(`${type}-message`);
    
    messageElement.textContent = message;
    toast.classList.add('show');
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 4000);
}

function formatDuration(durationStr) {
    // Parse duration string like "1.234ms" or "123µs"
    const duration = parseFloat(durationStr);
    const unit = durationStr.replace(/[\d.]/g, '');
    
    if (unit === 'ms') {
        return `${duration.toFixed(2)}ms`;
    } else if (unit === 'µs') {
        return `${(duration / 1000).toFixed(2)}ms`;
    } else if (unit === 's') {
        return `${(duration * 1000).toFixed(2)}ms`;
    }
    
    return durationStr;
}

function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function formatUptime(uptimeStr) {
    // Parse Go duration string like "1h23m45s"
    const duration = parseFloat(uptimeStr);
    const unit = uptimeStr.replace(/[\d.]/g, '');
    
    if (unit.includes('h')) {
        return uptimeStr.replace('h', ' hours ').replace('m', ' minutes ').replace('s', ' seconds');
    } else if (unit.includes('m')) {
        return uptimeStr.replace('m', ' minutes ').replace('s', ' seconds');
    } else {
        return uptimeStr.replace('s', ' seconds');
    }
}

// Navigation
function showSection(sectionName) {
    // Hide all sections
    document.querySelectorAll('.section').forEach(section => {
        section.classList.remove('active');
    });
    
    // Remove active class from all nav buttons
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.classList.remove('active');
    });
    
    // Show target section
    const targetSection = document.getElementById(`${sectionName}-section`);
    if (targetSection) {
        targetSection.classList.add('active');
        appState.currentSection = sectionName;
    }
    
    // Add active class to clicked nav button
    const targetBtn = document.querySelector(`[data-section="${sectionName}"]`);
    if (targetBtn) {
        targetBtn.classList.add('active');
    }

    // Load section-specific data
    if (sectionName === 'metrics') {
        loadHealthData();
        loadCapabilitiesData();
    }
}

// Ping Functionality
async function startPing() {
    if (appState.pingInProgress) {
        return;
    }

    const target = document.getElementById('target-input').value.trim();
    const count = parseInt(document.getElementById('count-input').value);
    const interval = document.getElementById('interval-input').value;
    const timeout = document.getElementById('timeout-input').value;

    if (!target) {
        showToast('Please enter a target host or IP address', 'error');
        return;
    }

    appState.pingInProgress = true;
    updatePingStatus('running', 'Pinging...');
    clearPingResults();
    
    const startBtn = document.getElementById('start-ping');
    startBtn.disabled = true;
    startBtn.innerHTML = '<span class="spinner"></span> Running...';

    try {
        const response = await api.ping(target, count, interval, timeout);
        
        if (response.success) {
            displayPingResults(response);
            showToast(`Ping completed to ${target}`, 'success');
        } else {
            throw new Error(response.message || 'Ping failed');
        }
    } catch (error) {
        console.error('Ping error:', error);
        showToast(`Ping failed: ${error.message}`, 'error');
        updatePingStatus('error', 'Error');
    } finally {
        appState.pingInProgress = false;
        startBtn.disabled = false;
        startBtn.innerHTML = 'Start Ping';
        updatePingStatus('ready', 'Ready');
    }
}

function updatePingStatus(status, text) {
    const statusDot = document.getElementById('ping-status');
    const statusText = document.getElementById('ping-status-text');
    
    statusDot.className = 'status-dot';
    if (status === 'running') {
        statusDot.classList.add('active');
    } else if (status === 'error') {
        statusDot.classList.add('error');
    }
    
    statusText.textContent = text;
}

function clearPingResults() {
    const resultsContainer = document.getElementById('ping-results');
    resultsContainer.innerHTML = '<div class="results-placeholder"><svg class="placeholder-icon" viewBox="0 0 24 24" fill="currentColor"><path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/></svg><p>Ping in progress...</p></div>';
    
    // Clear statistics
    updateStatistics({
        packets_sent: 0,
        packets_received: 0,
        packet_loss_percent: 0
    });
}

function displayPingResults(response) {
    const resultsContainer = document.getElementById('ping-results');
    resultsContainer.innerHTML = '';
    
    if (!response.results || response.results.length === 0) {
        resultsContainer.innerHTML = '<div class="results-placeholder"><p>No results received</p></div>';
        return;
    }

    response.results.forEach(result => {
        const resultElement = document.createElement('div');
        resultElement.className = `ping-result ${result.success ? 'success' : 'error'}`;
        
        resultElement.innerHTML = `
            <div class="result-info">
                <div class="result-sequence">Sequence ${result.sequence}</div>
                <div class="result-details">
                    ${result.protocol} • ${result.packet_size || 32} bytes
                    ${result.time_precise ? ' • High Precision' : ''}
                </div>
            </div>
            <div class="result-time ${result.success ? 'success' : 'error'}">
                ${result.success ? formatDuration(result.duration) : result.error || 'Failed'}
            </div>
        `;
        
        resultsContainer.appendChild(resultElement);
    });

    // Update statistics
    updateStatistics(response.stats);
}

function updateStatistics(stats) {
    document.getElementById('packets-sent').textContent = stats.packets_sent || 0;
    document.getElementById('packets-received').textContent = stats.packets_received || 0;
    document.getElementById('packet-loss').textContent = `${(stats.packet_loss_percent || 0).toFixed(1)}%`;
    document.getElementById('min-time').textContent = stats.min_duration ? formatDuration(stats.min_duration) : '--';
    document.getElementById('avg-time').textContent = stats.avg_duration ? formatDuration(stats.avg_duration) : '--';
    document.getElementById('max-time').textContent = stats.max_duration ? formatDuration(stats.max_duration) : '--';
}

// Health and Metrics
async function loadHealthData() {
    try {
        const health = await api.getHealth();
        
        // Update health status
        updateHealthIndicator('service-status', health.status === 'healthy', health.status);
        document.getElementById('system-uptime').textContent = formatUptime(health.uptime);
        document.getElementById('system-version').textContent = health.version;
        document.getElementById('about-version').textContent = health.version;
        
    } catch (error) {
        console.error('Failed to load health data:', error);
        updateHealthIndicator('service-status', false, 'Unavailable');
        document.getElementById('system-uptime').textContent = 'Unknown';
        document.getElementById('system-version').textContent = 'Unknown';
    }
}

async function loadCapabilitiesData() {
    try {
        const capabilities = await api.getCapabilities();
        
        // Update capabilities
        const engine = capabilities.engine || {};
        const performance = capabilities.performance || {};
        
        document.getElementById('timer-precision').textContent = 
            engine.timer_precision ? formatDuration(engine.timer_precision.toString()) : 'Unknown';
        document.getElementById('icmp-support').textContent = 
            engine.icmp_support ? 'Supported' : 'Not Available';
        document.getElementById('raw-socket-support').textContent = 
            engine.raw_socket_support ? 'Available' : 'Requires Privileges';
        document.getElementById('platform-info').textContent = 
            engine.platform || 'Unknown';
        
        // Update performance metrics
        document.getElementById('timer-overhead').textContent = 
            performance.timer_overhead_ns ? `${performance.timer_overhead_ns}` : '--';
        
    } catch (error) {
        console.error('Failed to load capabilities data:', error);
        // Set default values for unavailable data
        document.getElementById('timer-precision').textContent = 'Unknown';
        document.getElementById('icmp-support').textContent = 'Unknown';
        document.getElementById('raw-socket-support').textContent = 'Unknown';
        document.getElementById('platform-info').textContent = 'Unknown';
    }
}

function updateHealthIndicator(elementId, isHealthy, value) {
    const element = document.getElementById(elementId);
    const indicator = element.closest('.health-item').querySelector('.health-indicator');
    
    indicator.className = 'health-indicator';
    if (isHealthy) {
        indicator.classList.add('healthy');
    } else {
        indicator.classList.add('error');
    }
    
    element.textContent = value;
}

// Authentication
function showAuthDialog() {
    document.getElementById('auth-modal').classList.add('active');
}

function closeAuthDialog() {
    document.getElementById('auth-modal').classList.remove('active');
}

async function authenticateJWT() {
    const token = document.getElementById('jwt-token').value.trim();
    
    if (!token) {
        showToast('Please enter a JWT token', 'error');
        return;
    }

    try {
        // Store token and test with health endpoint
        api.authToken = token;
        api.authType = 'jwt';
        
        const health = await api.getHealth();
        
        // If successful, store authentication
        appState.setAuthenticated(token, 'jwt', { userId: 'JWT User' });
        closeAuthDialog();
        showToast('JWT authentication successful', 'success');
        
    } catch (error) {
        api.authToken = null;
        api.authType = null;
        showToast('JWT authentication failed', 'error');
    }
}

async function authenticateAPIKey() {
    const apiKey = document.getElementById('api-key').value.trim();
    
    if (!apiKey) {
        showToast('Please enter an API key', 'error');
        return;
    }

    try {
        // Store API key and test with health endpoint
        api.authToken = apiKey;
        api.authType = 'apikey';
        
        const health = await api.getHealth();
        
        // If successful, store authentication
        appState.setAuthenticated(apiKey, 'apikey', { userId: 'API User' });
        closeAuthDialog();
        showToast('API key authentication successful', 'success');
        
    } catch (error) {
        api.authToken = null;
        api.authType = null;
        showToast('API key authentication failed', 'error');
    }
}

function authenticateDemo() {
    // Demo mode - no actual authentication
    appState.setAuthenticated('demo-token', 'demo', { userId: 'Demo User' });
    closeAuthDialog();
    showToast('Demo mode activated', 'success');
}

function logout() {
    appState.logout();
    showToast('Logged out successfully', 'success');
}

// Enterprise Feature Dialogs (placeholders)
function showRBACDialog() {
    showToast('RBAC management interface would open here', 'success');
}

function showAuditDialog() {
    showToast('Audit log viewer would open here', 'success');
}

// Settings
function saveSettings() {
    const apiEndpoint = document.getElementById('api-endpoint').value.trim();
    const apiTimeout = document.getElementById('api-timeout').value;
    
    if (apiEndpoint) {
        localStorage.setItem('apiEndpoint', apiEndpoint);
        api.baseURL = apiEndpoint;
    }
    
    localStorage.setItem('apiTimeout', apiTimeout);
    api.timeout = parseInt(apiTimeout);
    
    showToast('Settings saved successfully', 'success');
}

function toggleDarkMode() {
    const darkMode = document.getElementById('dark-mode').checked;
    appState.setDarkMode(darkMode);
}

function toggleAutoRefresh() {
    appState.autoRefresh = document.getElementById('auto-refresh').checked;
    
    if (appState.autoRefresh && appState.currentSection === 'metrics') {
        startAutoRefresh();
    }
}

function startAutoRefresh() {
    if (!appState.autoRefresh) return;
    
    const interval = parseInt(document.getElementById('refresh-interval').value);
    
    setTimeout(() => {
        if (appState.autoRefresh && appState.currentSection === 'metrics') {
            loadHealthData();
            loadCapabilitiesData();
            startAutoRefresh(); // Continue the cycle
        }
    }, interval);
}

// Event Listeners
document.addEventListener('DOMContentLoaded', function() {
    // Initialize authentication UI
    appState.updateAuthUI();
    
    // Initialize dark mode
    if (appState.darkMode) {
        document.getElementById('dark-mode').checked = true;
        document.documentElement.setAttribute('data-theme', 'dark');
    }
    
    // Load settings
    const savedEndpoint = localStorage.getItem('apiEndpoint');
    if (savedEndpoint) {
        document.getElementById('api-endpoint').value = savedEndpoint;
    }
    
    const savedTimeout = localStorage.getItem('apiTimeout');
    if (savedTimeout) {
        document.getElementById('api-timeout').value = savedTimeout;
    }

    // Navigation event listeners
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.addEventListener('click', function() {
            const section = this.getAttribute('data-section');
            showSection(section);
        });
    });

    // Authentication event listeners
    document.getElementById('auth-btn').addEventListener('click', showAuthDialog);
    document.getElementById('logout-btn').addEventListener('click', logout);

    // Auth modal tabs
    document.querySelectorAll('.auth-tab').forEach(tab => {
        tab.addEventListener('click', function() {
            const authType = this.getAttribute('data-auth');
            
            // Update tab active state
            document.querySelectorAll('.auth-tab').forEach(t => t.classList.remove('active'));
            this.classList.add('active');
            
            // Update panel active state
            document.querySelectorAll('.auth-panel').forEach(p => p.classList.remove('active'));
            document.getElementById(`${authType}-auth`).classList.add('active');
        });
    });

    // Ping form event listeners
    document.getElementById('start-ping').addEventListener('click', startPing);
    
    // Allow Enter key to start ping
    document.getElementById('target-input').addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            startPing();
        }
    });

    // Health refresh button
    document.getElementById('refresh-health').addEventListener('click', function() {
        loadHealthData();
        loadCapabilitiesData();
    });

    // Close modal when clicking outside
    document.getElementById('auth-modal').addEventListener('click', function(e) {
        if (e.target === this) {
            closeAuthDialog();
        }
    });

    // Load initial data
    if (appState.currentSection === 'metrics') {
        loadHealthData();
        loadCapabilitiesData();
    }

    // Start auto-refresh if enabled
    if (appState.autoRefresh && appState.currentSection === 'metrics') {
        startAutoRefresh();
    }

    // Check if API is available
    api.getHealth().then(() => {
        showToast('Connected to PingUtil API', 'success');
    }).catch(() => {
        showToast('Unable to connect to PingUtil API. Check settings.', 'error');
    });
});

// Global functions for HTML onclick handlers
window.showAuthDialog = showAuthDialog;
window.closeAuthDialog = closeAuthDialog;
window.authenticateJWT = authenticateJWT;
window.authenticateAPIKey = authenticateAPIKey;
window.authenticateDemo = authenticateDemo;
window.showRBACDialog = showRBACDialog;
window.showAuditDialog = showAuditDialog;
window.saveSettings = saveSettings;
window.toggleDarkMode = toggleDarkMode;
window.toggleAutoRefresh = toggleAutoRefresh;