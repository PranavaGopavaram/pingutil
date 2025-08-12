# PingUtil Web UI

A modern, responsive web interface for the PingUtil Enterprise network monitoring utility.

## Features

### Core Functionality
- **Real-time Ping Monitoring**: Execute ping operations with customizable parameters
- **Live Results Display**: View ping results in real-time with success/failure indicators
- **Statistics Dashboard**: Comprehensive statistics including packet loss, min/avg/max times
- **Enterprise Authentication**: Support for JWT tokens, API keys, and demo mode

### Enterprise Features
- **Zero-Trust Security**: Multi-method authentication with trust evaluation
- **Compliance Ready**: SOC 2 and GDPR compliance features
- **Performance Tiers**: Basic, Professional, Enterprise, and Custom tier visualization
- **System Monitoring**: Real-time health status and performance metrics

### User Experience
- **Responsive Design**: Works seamlessly on desktop and mobile devices
- **Dark Mode Support**: Toggle between light and dark themes
- **Modern UI**: Clean, professional interface with intuitive navigation
- **Real-time Updates**: Auto-refreshing metrics and live ping results

## Quick Start

### Prerequisites
- PingUtil REST API server running (default: `http://localhost:8080`)
- Modern web browser with JavaScript enabled

### Running the Web UI

1. **Start the PingUtil REST API Server**:
   ```bash
   cd pingutil
   go build -o rest-api ./cmd/rest-api
   ./rest-api
   ```

2. **Access the Web Interface**:
   Open your browser and navigate to: `http://localhost:8080`

3. **Optional: Authentication**:
   - Click "Sign In" to access enterprise features
   - Choose from JWT, API Key, or Demo mode
   - Demo mode provides full UI access without authentication

## Usage Guide

### Basic Ping Operations

1. **Configure Ping Parameters**:
   - Enter target host or IP address
   - Set packet count (1-100)
   - Choose interval (500ms to 5s)
   - Select timeout (1s to 10s)

2. **Execute Ping**:
   - Click "Start Ping" to begin monitoring
   - View real-time results as they arrive
   - Monitor statistics in the dashboard

3. **Analyze Results**:
   - Green indicators show successful pings
   - Red indicators show failed attempts
   - Hover over results for detailed information

### Enterprise Features

1. **Authentication**:
   - **JWT Token**: Paste enterprise JWT token for full access
   - **API Key**: Enter API key for programmatic access
   - **Demo Mode**: Experience all features without authentication

2. **Compliance Dashboard**:
   - View SOC 2 Type II compliance status
   - Monitor GDPR data protection features
   - Access data classification information

3. **Performance Monitoring**:
   - Real-time system health indicators
   - Engine capabilities and performance metrics
   - Timer precision and overhead statistics

### Configuration

1. **API Settings**:
   - Update API endpoint URL if running on different port/host
   - Adjust request timeout for slow networks
   - Settings are saved in browser localStorage

2. **Display Preferences**:
   - Toggle dark mode for comfortable viewing
   - Enable/disable auto-refresh for metrics
   - Customize refresh intervals

## API Integration

The web UI integrates with the following PingUtil REST API endpoints:

- `POST /api/v1/ping` - Execute ping operations
- `GET /api/v1/health` - System health status
- `GET /api/v1/capabilities` - Engine capabilities
- `GET /api/v1/metrics` - Performance metrics

### Authentication Headers

- **JWT**: `Authorization: Bearer <token>`
- **API Key**: `X-API-Key: <key>`
- **Demo**: No authentication required

## Browser Support

- **Chrome/Chromium**: Version 80+
- **Firefox**: Version 75+
- **Safari**: Version 13+
- **Edge**: Version 80+

### Required Features
- ES6+ JavaScript support
- CSS Grid and Flexbox
- Fetch API
- localStorage

## Security Features

- **Content Security**: Proper MIME type handling
- **XSS Protection**: Content sanitization and validation
- **CORS Support**: Configurable cross-origin requests
- **Secure Headers**: X-Frame-Options, X-Content-Type-Options

## Performance

- **Lightweight**: ~150KB total size (HTML + CSS + JS)
- **Fast Loading**: Optimized assets with minimal dependencies
- **Responsive**: Smooth animations with CSS transitions
- **Efficient**: Minimal DOM manipulation and memory usage

## Development

### File Structure
```
web/
├── index.html          # Main HTML template
├── styles.css          # Comprehensive CSS styles
└── script.js           # JavaScript application logic
```

### Key Components
- **Navigation**: Section-based SPA routing
- **Ping Monitor**: Real-time ping execution and results
- **Enterprise Dashboard**: Authentication and compliance features
- **Metrics Viewer**: System health and performance monitoring
- **Settings Panel**: Configuration and preferences

### Customization

1. **Styling**: Modify CSS custom properties in `:root` for theming
2. **Functionality**: Extend JavaScript classes for additional features
3. **Layout**: Update HTML structure for custom sections

## Troubleshooting

### Common Issues

1. **API Connection Failed**:
   - Verify REST API server is running
   - Check API endpoint URL in settings
   - Ensure no firewall blocking connections

2. **Authentication Errors**:
   - Verify JWT token validity and format
   - Check API key permissions and expiration
   - Try demo mode for testing

3. **Ping Failures**:
   - Ensure target host is reachable
   - Check network connectivity
   - Verify ICMP permissions on server

### Browser Console

Enable browser developer tools (F12) to view:
- Network requests and responses
- JavaScript errors and warnings
- Performance metrics and timing

## License

This web interface is part of the PingUtil Enterprise project and follows the same licensing terms.

## Support

- **Enterprise Support**: enterprise@pingutil.dev
- **Community Support**: [GitHub Issues](https://github.com/pingutil/pingutil/issues)
- **Documentation**: [docs.pingutil.dev](https://docs.pingutil.dev)