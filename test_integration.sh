#!/bin/bash

echo "🧪 Testing PingUtil Graph Integration"
echo "======================================"

# Test the API endpoint
echo "1. Testing API endpoint..."
curl -s -X POST http://localhost:8080/api/v1/ping \
  -H "Content-Type: application/json" \
  -d '{"target": "8.8.8.8", "count": 3, "interval": "1s", "timeout": "3s"}' \
  | jq '.success, .results | length, .[0].duration'

echo ""
echo "2. Opening web interface for manual testing..."
echo "   → http://localhost:8080/"
echo "   → Test instructions:"
echo "     - Enter '8.8.8.8' as target"
echo "     - Set count to 5"
echo "     - Click 'Start Ping'"
echo "     - Observe the real-time graph display"

# Open the web interface
open "http://localhost:8080/"

echo ""
echo "3. Also opening standalone graph test..."
echo "   → file://$(pwd)/test_graph.html"

# Open the test graph
open "file://$(pwd)/test_graph.html"

echo ""
echo "✅ Test setup complete!"
echo "   Please check both browser windows:"
echo "   1. Main UI: Real ping testing with graph"
echo "   2. Test UI: Standalone graph functionality"