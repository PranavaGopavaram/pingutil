# 🚀 PingUtil - Complete Beginner's Guide

Welcome! This guide will help you understand, install, and run the PingUtil project from scratch, even if you're completely new to programming or network tools.

## 📋 Table of Contents
1. [What is PingUtil?](#what-is-pingutil)
2. [Why Would You Use It?](#why-would-you-use-it)
3. [Prerequisites & Setup](#prerequisites--setup)
4. [Installation Guide](#installation-guide)
5. [Getting Started - Command Line](#getting-started---command-line)
6. [Running the Web API](#running-the-web-api)
7. [Understanding the Output](#understanding-the-output)
8. [Common Use Cases](#common-use-cases)
9. [Troubleshooting](#troubleshooting)
10. [Next Steps](#next-steps)

## 🎯 What is PingUtil?

**PingUtil** is a network monitoring tool that helps you check if other computers or websites on the internet are reachable and how fast they respond. Think of it like sending a "hello" message to another computer and timing how long it takes to get a "hello back" response.

### Simple Analogy
Imagine you're shouting across a canyon to see if someone is there:
- **Ping** = Your shout
- **Response** = The echo coming back
- **Response Time** = How long the echo takes to return
- **Packet Loss** = If some of your shouts don't get an echo back

### What Makes PingUtil Special?
- **Enterprise-Grade**: Built for professional use with advanced features
- **High Precision**: Measures response times very accurately (down to microseconds)
- **Cross-Platform**: Works on Windows, macOS, and Linux
- **Web API**: Can be used by other programs and websites
- **Security**: Built with enterprise security standards

## 🤔 Why Would You Use It?

### Common Scenarios:
1. **Check if a website is down**: "Is Google.com working?"
2. **Test your internet connection**: "Is my internet working properly?"
3. **Monitor network performance**: "How fast is my connection to the office server?"
4. **Troubleshoot connectivity issues**: "Why can't I reach this website?"
5. **Enterprise monitoring**: Monitor multiple servers and services automatically

### Who Uses It:
- **IT Professionals**: Monitor company networks and servers
- **Web Developers**: Test if their websites are accessible
- **Network Engineers**: Diagnose network problems
- **Home Users**: Check internet connectivity issues
- **Students**: Learn about networking and internet infrastructure

## 💻 Prerequisites & Setup

### What You Need:

#### 1. **Operating System**
- **Windows 10/11** (recommended)
- **macOS 10.15 or later**
- **Linux** (Ubuntu 20.04+ or similar)

#### 2. **Go Programming Language**
PingUtil is written in Go, so you need to install Go first.

**Check if Go is already installed:**
```bash
go version
```

If you see a version number (like `go version go1.21.0`), you're good to go! If not, follow the installation steps below.

#### 3. **Terminal/Command Prompt Access**
- **Windows**: Command Prompt, PowerShell, or Windows Terminal
- **macOS**: Terminal app
- **Linux**: Terminal/Console

#### 4. **Internet Connection**
You'll need internet to download the project and test it.

## 🔧 Installation Guide

### Step 1: Install Go

#### For Windows:
1. Visit [https://golang.org/dl/](https://golang.org/dl/)
2. Download the Windows installer (.msi file)
3. Run the installer and follow the prompts
4. Restart your computer
5. Open Command Prompt and run `go version` to verify

#### For macOS:
1. Visit [https://golang.org/dl/](https://golang.org/dl/)
2. Download the macOS installer (.pkg file)
3. Run the installer
4. Open Terminal and run `go version` to verify

#### For Linux (Ubuntu/Debian):
```bash
sudo apt update
sudo apt install golang-go
go version
```

### Step 2: Download PingUtil

#### Option A: If you have Git installed
```bash
git clone https://github.com/pingutil/pingutil.git
cd pingutil
```

#### Option B: Download ZIP file
1. Go to the project's GitHub page
2. Click the green "Code" button
3. Select "Download ZIP"
4. Extract the ZIP file to a folder
5. Open terminal/command prompt in that folder

### Step 3: Build PingUtil

Once you're in the pingutil directory:

```bash
# Install dependencies
go mod download

# Build the project
make build
```

**If you don't have `make` installed:**

**Windows:**
```cmd
go build -o pingutil.exe ./cmd/pingutil
```

**macOS/Linux:**
```bash
go build -o pingutil ./cmd/pingutil
```

### Step 4: Verify Installation

Test that everything works:
```bash
# On Windows
./pingutil.exe --help

# On macOS/Linux
./pingutil --help
```

You should see a help message with available options.

## 🌟 Getting Started - Command Line

### Your First Ping

Let's start with the simplest command:

```bash
# Windows
./pingutil.exe --target google.com

# macOS/Linux
./pingutil --target google.com
```

**What this does:**
- Sends ping requests to Google's servers
- Shows response times
- Continues until you press Ctrl+C

### Basic Commands

#### 1. **Ping with Limited Count**
```bash
./pingutil --target google.com --count 5
```
- Sends exactly 5 ping requests then stops

#### 2. **Ping with Custom Interval**
```bash
./pingutil --target google.com --interval 2s --count 10
```
- Sends 10 pings, waiting 2 seconds between each

#### 3. **Ping with Timeout**
```bash
./pingutil --target github.com --timeout 3s --count 5
```
- Waits maximum 3 seconds for each response

#### 4. **Ping Multiple Targets** (if supported)
```bash
./pingutil --target google.com,github.com,stackoverflow.com --count 3
```

### Understanding Command Options

| Option | Description | Example |
|--------|-------------|---------|
| `--target` | The website or IP address to ping | `--target google.com` |
| `--count` | Number of pings to send | `--count 10` |
| `--interval` | Time between pings | `--interval 1s` |
| `--timeout` | Maximum wait time for response | `--timeout 5s` |
| `--help` | Show all available options | `--help` |

### Time Units
- `s` = seconds (e.g., `5s` = 5 seconds)
- `ms` = milliseconds (e.g., `500ms` = half a second)
- `µs` = microseconds (very small fractions of a second)

## 🌐 Running the Web API

PingUtil can also run as a web service that other programs can use.

### Step 1: Start the API Server

```bash
# Windows
go run ./cmd/rest-api/main.go

# macOS/Linux
go run ./cmd/rest-api/main.go
```

**Alternative with custom port:**
```bash
go run ./cmd/rest-api/main.go 9000
```

You should see:
```
🚀 PingUtil Enterprise REST API Server
=====================================
Starting server on http://localhost:8080
API Documentation: http://localhost:8080/
Health Check: http://localhost:8080/api/v1/health
Metrics: http://localhost:8080/api/v1/metrics
```

### Step 2: Access the Web Interface

Open your web browser and go to:
```
http://localhost:8080
```

You'll see a simple API documentation page.

### Step 3: Test the API

#### Using a Web Browser:
Visit: `http://localhost:8080/api/v1/health`

You should see JSON data showing the API is working.

#### Using Command Line (curl):
```bash
# Health check
curl http://localhost:8080/api/v1/health

# Ping via API
curl -X POST http://localhost:8080/api/v1/ping \
  -H "Content-Type: application/json" \
  -d '{"target":"google.com","count":3}'
```

#### Using PowerShell (Windows):
```powershell
# Health check
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/health"

# Ping via API
$body = @{
    target = "google.com"
    count = 3
} | ConvertTo-Json

Invoke-WebRequest -Uri "http://localhost:8080/api/v1/ping" -Method POST -Body $body -ContentType "application/json"
```

## 📊 Understanding the Output

### Command Line Output Example:
```
PING google.com (142.250.191.78): 56 data bytes
64 bytes from 142.250.191.78: icmp_seq=1 time=23.456ms
64 bytes from 142.250.191.78: icmp_seq=2 time=22.891ms
64 bytes from 142.250.191.78: icmp_seq=3 time=24.123ms

--- google.com ping statistics ---
3 packets transmitted, 3 received, 0% packet loss
round-trip min/avg/max = 22.891/23.490/24.123 ms
```

### What Each Part Means:

#### Header Line:
- **`PING google.com`**: The domain name you're pinging
- **`(142.250.191.78)`**: The actual IP address of the server
- **`56 data bytes`**: Size of the data being sent

#### Response Lines:
- **`64 bytes from...`**: Size of the response received
- **`icmp_seq=1`**: Sequence number of this ping
- **`time=23.456ms`**: How long this ping took (23.456 milliseconds)

#### Statistics:
- **`3 packets transmitted`**: How many pings were sent
- **`3 received`**: How many responses came back
- **`0% packet loss`**: Percentage of pings that failed
- **`min/avg/max`**: Fastest/average/slowest response times

### API Response Example:
```json
{
  "success": true,
  "results": [
    {
      "sequence": 1,
      "duration": "23.456ms",
      "success": true,
      "protocol": "icmp",
      "time_precise": true
    }
  ],
  "stats": {
    "packets_sent": 3,
    "packets_received": 3,
    "packet_loss_percent": 0,
    "min_duration": "22.891ms",
    "avg_duration": "23.490ms",
    "max_duration": "24.123ms"
  }
}
```

### What Good vs Bad Results Look Like:

#### ✅ Good Results:
- Response times under 100ms (for most websites)
- 0% packet loss
- Consistent response times

#### ⚠️ Warning Signs:
- Response times over 200ms (slow connection)
- 1-10% packet loss (network issues)
- Highly variable response times

#### ❌ Bad Results:
- No responses received (website down or unreachable)
- High packet loss (>10%)
- Extremely high response times (>1000ms)

## 💡 Common Use Cases

### 1. **Check if a Website is Down**
```bash
./pingutil --target facebook.com --count 5
```
If you get 0% packet loss, the website is reachable.

### 2. **Test Your Internet Speed**
```bash
./pingutil --target 8.8.8.8 --count 10
```
Google's DNS server (8.8.8.8) is very reliable for testing.

### 3. **Monitor Your Connection**
```bash
./pingutil --target google.com --interval 5s
```
Continuously monitors your connection every 5 seconds.

### 4. **Test Multiple Services**
```bash
# Test major services
./pingutil --target google.com --count 3
./pingutil --target github.com --count 3
./pingutil --target stackoverflow.com --count 3
```

### 5. **Check Your Router**
```bash
# Most home routers use 192.168.1.1 or 192.168.0.1
./pingutil --target 192.168.1.1 --count 5
```

### 6. **Enterprise Monitoring** (API)
Set up the web API and use monitoring tools to automatically check your servers.

## 🔧 Troubleshooting

### Common Issues and Solutions:

#### 1. **"Command not found" or "pingutil is not recognized"**
- **Solution**: Make sure you're in the correct directory and use `./pingutil` (not just `pingutil`)

#### 2. **Permission denied errors**
- **Windows**: Run Command Prompt as Administrator
- **macOS/Linux**: Use `sudo` before the command
```bash
sudo ./pingutil --target google.com
```

#### 3. **"No route to host" or "Request timeout"**
- Check your internet connection
- Try a different target (like `8.8.8.8`)
- Check if your firewall is blocking the program

#### 4. **Go build errors**
- Make sure you have Go 1.21 or later: `go version`
- Run `go mod download` to install dependencies
- Check that you're in the correct directory

#### 5. **Port 8080 already in use (for API)**
- Use a different port: `go run ./cmd/rest-api/main.go 9000`
- Or find and stop the program using port 8080

#### 6. **Very slow response times**
- Could be normal depending on distance to target
- Try pinging a closer server
- Check your internet connection speed

#### 7. **High packet loss**
- Could indicate network problems
- Try different targets to isolate the issue
- Contact your internet service provider if persistent

### Getting Help:

1. **Check the help documentation:**
   ```bash
   ./pingutil --help
   ```

2. **View project documentation:**
   - Read the main README.md file
   - Check the GitHub issues page

3. **Test with known-good targets:**
   - `8.8.8.8` (Google DNS)
   - `1.1.1.1` (Cloudflare DNS)
   - `google.com`

## 🎯 Next Steps

### For Beginners:
1. **Practice with different websites**: Try pinging your favorite websites
2. **Learn about networking**: Research how the internet works
3. **Experiment with options**: Try different intervals and timeouts
4. **Monitor your home network**: Check your router and devices

### For Developers:
1. **Explore the API**: Build simple applications that use the ping API
2. **Read the source code**: Learn how the program works internally
3. **Contribute**: Report bugs or suggest improvements
4. **Integration**: Use PingUtil in your own projects

### Advanced Features to Explore:
1. **Performance benchmarking**: Use `make benchmark` to test performance
2. **Docker deployment**: Run PingUtil in containers
3. **Kubernetes**: Deploy at enterprise scale
4. **Security features**: Explore authentication and compliance features
5. **Monitoring integration**: Connect with Prometheus and other tools

### Learning Resources:
- **Networking Basics**: Learn about TCP/IP, DNS, and internet protocols
- **Go Programming**: Learn the programming language used to build PingUtil
- **Command Line**: Become more comfortable with terminal/command prompt
- **APIs**: Learn about REST APIs and JSON

## 🔐 Important Notes

### Security Considerations:
- PingUtil may require administrator/root privileges for ICMP pings
- When running the API server, it's accessible to anyone on your network
- Don't expose the API to the internet without proper security measures

### Performance:
- PingUtil is designed for high performance and precision
- It can handle enterprise-scale monitoring
- Response times are measured in microseconds for accuracy

### Compliance:
- Built with enterprise compliance in mind (SOC 2, GDPR)
- Includes audit logging capabilities
- Suitable for regulated industries

## 🎉 Congratulations!

You now have a complete understanding of how to use PingUtil! Start with simple pings to familiar websites, then gradually explore more advanced features as you become comfortable with the tool.

Remember: Ping is a fundamental network diagnostic tool, and PingUtil provides enterprise-grade precision and features while remaining easy to use for beginners.

Happy pinging! 🚀