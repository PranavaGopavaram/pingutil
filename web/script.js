// API Configuration
class APIClient {
    constructor() {
        // Use relative URLs if we're on the same domain, otherwise use the configured endpoint
        const currentHost = window.location.origin;
        this.baseURL = localStorage.getItem('apiEndpoint') || currentHost;
        this.timeout = parseInt(localStorage.getItem('apiTimeout')) || 10000;
        this.authToken = localStorage.getItem('authToken');
        this.authType = localStorage.getItem('authType');
        
        console.log('APIClient initialized:', {
            baseURL: this.baseURL,
            timeout: this.timeout,
            currentHost: currentHost
        });
    }

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const headers = {
            'Content-Type': 'application/json',
            ...options.headers
        };

        console.log('Making request to:', url);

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
            console.error('Request failed:', error);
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

// Ping Graph Class
class PingGraph {
    constructor(canvasId, placeholderId) {
        this.canvas = document.getElementById(canvasId);
        this.placeholder = document.getElementById(placeholderId);
        this.ctx = this.canvas.getContext('2d');
        this.data = [];
        this.maxDataPoints = 50;
        this.margin = { top: 20, right: 20, bottom: 40, left: 60 };
        this.gridLines = 5;
        
        console.log('PingGraph initialized:', { canvasId, placeholderId });
        
        // Set up canvas sizing
        this.resizeCanvas();
        window.addEventListener('resize', () => this.resizeCanvas());
        
        // Clear canvas initially
        this.clear();
    }
    
    resizeCanvas() {
        const container = this.canvas.parentElement;
        const rect = container.getBoundingClientRect();
        
        // Set canvas size with device pixel ratio for crisp rendering
        const dpr = window.devicePixelRatio || 1;
        const displayWidth = rect.width;
        const displayHeight = 300;
        
        this.canvas.width = displayWidth * dpr;
        this.canvas.height = displayHeight * dpr;
        this.canvas.style.width = displayWidth + 'px';
        this.canvas.style.height = displayHeight + 'px';
        
        this.ctx.scale(dpr, dpr);
        
        this.width = displayWidth;
        this.height = displayHeight;
        this.chartWidth = this.width - this.margin.left - this.margin.right;
        this.chartHeight = this.height - this.margin.top - this.margin.bottom;
        
        console.log('Canvas resized:', { width: this.width, height: this.height });
        
        // Redraw if we have data
        if (this.data.length > 0) {
            this.draw();
        }
    }
    
    addDataPoint(sequence, responseTime, success = true) {
        const dataPoint = {
            sequence,
            responseTime: success ? responseTime : null,
            success,
            timestamp: Date.now()
        };
        
        this.data.push(dataPoint);
        
        // Keep only the last maxDataPoints
        if (this.data.length > this.maxDataPoints) {
            this.data.shift();
        }
        
        console.log('Data point added:', dataPoint);
        
        // Hide placeholder and show graph
        this.placeholder.classList.add('hidden');
        
        // Redraw the graph
        this.draw();
    }
    
    clear() {
        this.data = [];
        this.ctx.clearRect(0, 0, this.width, this.height);
        this.placeholder.classList.remove('hidden');
        console.log('Graph cleared');
    }
    
    draw() {
        if (!this.data.length) {
            return;
        }
        
        this.ctx.clearRect(0, 0, this.width, this.height);
        
        // Get successful data points for scaling
        const successfulData = this.data.filter(d => d.success && d.responseTime !== null);
        if (successfulData.length === 0) {
            return;
        }
        
        const minTime = Math.min(...successfulData.map(d => d.responseTime));
        const maxTime = Math.max(...successfulData.map(d => d.responseTime));
        const timeRange = maxTime - minTime || 1; // Prevent division by zero
        const padding = timeRange * 0.1; // Add 10% padding
        
        const yMin = Math.max(0, minTime - padding);
        const yMax = maxTime + padding;
        
        // Draw background
        this.ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue('--surface-color').trim();
        this.ctx.fillRect(0, 0, this.width, this.height);
        
        // Draw grid
        this.drawGrid(yMin, yMax);
        
        // Draw axes
        this.drawAxes(yMin, yMax);
        
        // Draw data lines and points
        this.drawDataLines(yMin, yMax);
        this.drawDataPoints(yMin, yMax);
        
        console.log('Graph drawn with', this.data.length, 'data points');
    }
    
    drawGrid(yMin, yMax) {
        this.ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue('--border-color').trim();
        this.ctx.lineWidth = 1;
        this.ctx.setLineDash([2, 2]);
        
        // Horizontal grid lines
        for (let i = 0; i <= this.gridLines; i++) {
            const y = this.margin.top + (i / this.gridLines) * this.chartHeight;
            this.ctx.beginPath();
            this.ctx.moveTo(this.margin.left, y);
            this.ctx.lineTo(this.margin.left + this.chartWidth, y);
            this.ctx.stroke();
        }
        
        // Vertical grid lines
        const verticalLines = Math.min(10, this.data.length);
        for (let i = 0; i <= verticalLines; i++) {
            const x = this.margin.left + (i / verticalLines) * this.chartWidth;
            this.ctx.beginPath();
            this.ctx.moveTo(x, this.margin.top);
            this.ctx.lineTo(x, this.margin.top + this.chartHeight);
            this.ctx.stroke();
        }
        
        this.ctx.setLineDash([]);
    }
    
    drawAxes(yMin, yMax) {
        this.ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue('--text-secondary').trim();
        this.ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue('--text-secondary').trim();
        this.ctx.lineWidth = 1;
        this.ctx.font = '12px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';
        
        // Y-axis labels (response time)
        this.ctx.textAlign = 'right';
        this.ctx.textBaseline = 'middle';
        
        for (let i = 0; i <= this.gridLines; i++) {
            const value = yMin + (yMax - yMin) * (1 - i / this.gridLines);
            const y = this.margin.top + (i / this.gridLines) * this.chartHeight;
            const label = value < 1 ? `${(value * 1000).toFixed(0)}µs` : `${value.toFixed(1)}ms`;
            this.ctx.fillText(label, this.margin.left - 10, y);
        }
        
        // X-axis labels (sequence numbers)
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';
        
        const step = Math.max(1, Math.floor(this.data.length / 8));
        for (let i = 0; i < this.data.length; i += step) {
            const x = this.margin.left + (i / (this.data.length - 1)) * this.chartWidth;
            const label = `#${this.data[i].sequence}`;
            this.ctx.fillText(label, x, this.margin.top + this.chartHeight + 10);
        }
        
        // Axis titles
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.font = 'bold 14px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif';
        
        // Y-axis title
        this.ctx.save();
        this.ctx.translate(15, this.height / 2);
        this.ctx.rotate(-Math.PI / 2);
        this.ctx.fillText('Response Time', 0, 0);
        this.ctx.restore();
        
        // X-axis title
        this.ctx.fillText('Sequence', this.margin.left + this.chartWidth / 2, this.height - 10);
    }
    
    drawDataLines(yMin, yMax) {
        const successfulData = this.data.filter(d => d.success && d.responseTime !== null);
        if (successfulData.length < 2) return;
        
        this.ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue('--primary-color').trim();
        this.ctx.lineWidth = 2;
        this.ctx.beginPath();
        
        let firstPoint = true;
        for (let i = 0; i < this.data.length; i++) {
            const point = this.data[i];
            if (!point.success || point.responseTime === null) continue;
            
            const x = this.margin.left + (i / (this.data.length - 1)) * this.chartWidth;
            const y = this.margin.top + this.chartHeight - ((point.responseTime - yMin) / (yMax - yMin)) * this.chartHeight;
            
            if (firstPoint) {
                this.ctx.moveTo(x, y);
                firstPoint = false;
            } else {
                this.ctx.lineTo(x, y);
            }
        }
        
        this.ctx.stroke();
    }
    
    drawDataPoints(yMin, yMax) {
        for (let i = 0; i < this.data.length; i++) {
            const point = this.data[i];
            const x = this.margin.left + (i / (this.data.length - 1)) * this.chartWidth;
            
            if (point.success && point.responseTime !== null) {
                // Successful ping - green dot
                const y = this.margin.top + this.chartHeight - ((point.responseTime - yMin) / (yMax - yMin)) * this.chartHeight;
                this.ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue('--success-color').trim();
                this.ctx.beginPath();
                this.ctx.arc(x, y, 4, 0, 2 * Math.PI);
                this.ctx.fill();
            } else {
                // Failed ping - red X
                const y = this.margin.top + this.chartHeight / 2;
                this.ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue('--error-color').trim();
                this.ctx.lineWidth = 3;
                this.ctx.beginPath();
                this.ctx.moveTo(x - 4, y - 4);
                this.ctx.lineTo(x + 4, y + 4);
                this.ctx.moveTo(x + 4, y - 4);
                this.ctx.lineTo(x - 4, y + 4);
                this.ctx.stroke();
            }
        }
    }
}

// Global ping graph instance
let pingGraph = null;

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
    
    // Clear the graph
    if (pingGraph) {
        pingGraph.clear();
    }
    
    console.log('Ping results and graph cleared');
}

function displayPingResults(response) {
    const resultsContainer = document.getElementById('ping-results');
    resultsContainer.innerHTML = '';
    
    if (!response.results || response.results.length === 0) {
        resultsContainer.innerHTML = '<div class="results-placeholder"><p>No results received</p></div>';
        return;
    }

    console.log('Displaying ping results:', response.results.length, 'results');
    console.log('Graph instance available:', !!pingGraph);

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
        
        // Add data point to graph
        if (pingGraph) {
            let responseTime = null;
            if (result.success && result.duration) {
                // Parse duration string to milliseconds
                responseTime = parseDurationToMs(result.duration);
            }
            
            console.log('📊 Adding graph data point:', {
                sequence: result.sequence,
                responseTime,
                success: result.success,
                rawDuration: result.duration
            });
            
            pingGraph.addDataPoint(result.sequence, responseTime, result.success);
        } else {
            console.warn('⚠️ PingGraph not available - skipping graph update');
        }
    });

    // Update statistics
    updateStatistics(response.stats);
}

function parseDurationToMs(durationStr) {
    // Parse duration string like "1.234ms" or "123µs" or "1.5s"
    const duration = parseFloat(durationStr);
    const unit = durationStr.replace(/[\d.]/g, '');
    
    if (unit === 'ms') {
        return duration;
    } else if (unit === 'µs' || unit === 'us') {
        return duration / 1000;
    } else if (unit === 's') {
        return duration * 1000;
    } else if (unit === 'ns') {
        return duration / 1000000;
    }
    
    // Default to treating as milliseconds
    return duration;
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

async function authenticateLogin() {
    const username = document.getElementById('username').value.trim();
    const password = document.getElementById('password').value.trim();
    
    if (!username || !password) {
        showToast('Please enter both username and password', 'error');
        return;
    }

    try {
        // For demo purposes, accept any credentials and simulate JWT auth
        // In a real implementation, this would call an auth endpoint
        const mockToken = btoa(`${username}:${password}:${Date.now()}`);
        
        // Store token and test with health endpoint
        api.authToken = mockToken;
        api.authType = 'jwt';
        
        // Test the connection
        await api.getHealth();
        
        // If successful, store authentication
        appState.setAuthenticated(mockToken, 'jwt', { 
            userId: username,
            email: `${username}@enterprise.local`
        });
        closeAuthDialog();
        showToast(`Welcome ${username}! Authentication successful`, 'success');
        
    } catch (error) {
        // Even if API call fails, allow demo login for UI testing
        const mockToken = btoa(`${username}:${password}:${Date.now()}`);
        appState.setAuthenticated(mockToken, 'jwt', { 
            userId: username,
            email: `${username}@enterprise.local`
        });
        closeAuthDialog();
        showToast(`Welcome ${username}! (Demo mode - API connection failed)`, 'success');
    }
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
    
    // Redraw graph with new theme colors
    if (pingGraph && pingGraph.data.length > 0) {
        setTimeout(() => {
            pingGraph.draw();
        }, 100); // Small delay to ensure CSS variables are updated
    }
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
    
    // Initialize ping graph
    try {
        pingGraph = new PingGraph('ping-graph', 'graph-placeholder');
        console.log('✅ Ping graph initialized successfully');
    } catch (error) {
        console.error('❌ Failed to initialize ping graph:', error);
    }
    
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
    console.log('Testing API connection to:', api.baseURL);
    api.getHealth().then((data) => {
        console.log('API connection successful:', data);
        showToast('Connected to PingUtil API', 'success');
    }).catch((error) => {
        console.error('API connection failed:', error);
        console.log('API baseURL:', api.baseURL);
        showToast(`Unable to connect to PingUtil API: ${error.message}`, 'error');
    });
});

// Global functions for HTML onclick handlers
window.showAuthDialog = showAuthDialog;
window.closeAuthDialog = closeAuthDialog;
window.authenticateLogin = authenticateLogin;
window.authenticateJWT = authenticateJWT;
window.authenticateAPIKey = authenticateAPIKey;
window.authenticateDemo = authenticateDemo;
window.showRBACDialog = showRBACDialog;
window.showAuditDialog = showAuditDialog;
window.saveSettings = saveSettings;
window.toggleDarkMode = toggleDarkMode;
window.toggleAutoRefresh = toggleAutoRefresh;