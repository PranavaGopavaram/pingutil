#!/bin/bash

# PingUtil Web UI Demo Script
# This script starts the REST API server and provides instructions for testing the web UI

set -e

echo "🚀 PingUtil Enterprise Web UI Demo"
echo "=================================="
echo

# Check if the REST API binary exists
if [ ! -f "./rest-api" ]; then
    echo "Building REST API server..."
    go build -o rest-api ./cmd/rest-api
    echo "✅ REST API server built successfully"
    echo
fi

# Check if web files exist
if [ ! -d "./web" ]; then
    echo "❌ Error: Web UI files not found!"
    echo "Please ensure the web/ directory exists with index.html, styles.css, and script.js"
    exit 1
fi

echo "📋 Demo Instructions:"
echo "1. The REST API server will start on http://localhost:8080"
echo "2. Open your web browser and navigate to http://localhost:8080"
echo "3. You'll see the PingUtil Enterprise Web UI"
echo "4. Try the following features:"
echo "   • Ping Monitor: Enter 'google.com' and click 'Start Ping'"
echo "   • Enterprise: Click 'Sign In' and try 'Demo Mode'"
echo "   • Metrics: View real-time system health and capabilities"
echo "   • Settings: Configure API endpoint and preferences"
echo
echo "🔧 Testing Features:"
echo "• Basic ping to google.com or 8.8.8.8"
echo "• Enterprise authentication (use Demo Mode)"
echo "• Dark mode toggle in Settings"
echo "• Real-time metrics and health monitoring"
echo
echo "💡 Tips:"
echo "• Press Ctrl+C to stop the server"
echo "• Check browser console (F12) for debugging"
echo "• Modify web files and refresh browser to see changes"
echo
echo "Starting REST API server with Web UI..."
echo "======================================="

# Start the server
./rest-api 8080