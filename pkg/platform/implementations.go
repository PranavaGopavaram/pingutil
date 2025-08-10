package platform

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

// LinuxPlatform implements Linux-specific ICMP operations
type LinuxPlatform struct {
	capabilities *PlatformCapabilities
	optimized    bool
}

// NewLinuxPlatform creates a new Linux platform implementation
func NewLinuxPlatform() (PlatformInterface, error) {
	lp := &LinuxPlatform{}

	// Initialize with default capabilities
	lp.capabilities = &PlatformCapabilities{
		Platform:            PlatformLinux,
		TimerResolution:     time.Nanosecond,
		MaxPacketSize:       65507, // IP packet limit
		FallbackModes:       []FallbackMode{FallbackUDP, FallbackTCP, FallbackHTTP},
		SecurityConstraints: []string{"requires_cap_net_raw", "user_namespaces"},
		PerformanceProfile: PerformanceProfile{
			ExpectedLatency:    100 * time.Microsecond,
			TimerOverhead:      50 * time.Nanosecond,
			SocketCreateTime:   10 * time.Microsecond,
			MaxConcurrentConns: 65536,
			MemoryOverhead:     4096,
		},
	}

	return lp, nil
}

// GetCapabilities returns Linux platform capabilities
func (lp *LinuxPlatform) GetCapabilities() *PlatformCapabilities {
	return lp.capabilities
}

// DetectCapabilities probes Linux-specific capabilities
func (lp *LinuxPlatform) DetectCapabilities() error {
	// Test raw socket creation (requires CAP_NET_RAW)
	if fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP); err == nil {
		syscall.Close(fd)
		lp.capabilities.SupportsRawSockets = true
		lp.capabilities.RequiresPrivileges = false
		lp.capabilities.CapabilityLevel = CapabilityPrivileged
	} else {
		// Check if we can create ICMP socket with CAP_NET_RAW
		if fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, syscall.IPPROTO_ICMP); err == nil {
			syscall.Close(fd)
			lp.capabilities.SupportsUnprivileged = true
			lp.capabilities.CapabilityLevel = CapabilityFull
		} else {
			lp.capabilities.RequiresPrivileges = true
			lp.capabilities.CapabilityLevel = CapabilityBasic
		}
	}

	// Check for unprivileged ICMP sockets (Linux 3.0+)
	if _, err := os.Stat("/proc/sys/net/ipv4/ping_group_range"); err == nil {
		lp.capabilities.SupportsUnprivileged = true
	}

	return nil
}

// CreateRawSocket creates a raw ICMP socket on Linux
func (lp *LinuxPlatform) CreateRawSocket() (PlatformSocket, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP)
	if err != nil {
		return nil, fmt.Errorf("failed to create raw socket: %w", err)
	}

	return &LinuxSocket{fd: fd, raw: true}, nil
}

// CreateUnprivilegedSocket creates an unprivileged ICMP socket on Linux
func (lp *LinuxPlatform) CreateUnprivilegedSocket() (PlatformSocket, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, syscall.IPPROTO_ICMP)
	if err != nil {
		return nil, fmt.Errorf("failed to create unprivileged socket: %w", err)
	}

	return &LinuxSocket{fd: fd, raw: false}, nil
}

// CheckPrivileges checks if we have necessary privileges on Linux
func (lp *LinuxPlatform) CheckPrivileges() (bool, error) {
	// Check effective user ID
	if os.Geteuid() == 0 {
		return true, nil
	}

	// Check capabilities (would need libcap in real implementation)
	// For now, test socket creation
	if fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP); err == nil {
		syscall.Close(fd)
		return true, nil
	}

	return false, nil
}

// RequestPrivileges requests necessary privileges on Linux
func (lp *LinuxPlatform) RequestPrivileges() error {
	return fmt.Errorf("privilege escalation not implemented - please run with CAP_NET_RAW or as root")
}

// DropPrivileges drops unnecessary privileges on Linux
func (lp *LinuxPlatform) DropPrivileges() error {
	// In a real implementation, would drop capabilities
	return nil
}

// CreateHighPrecisionTimer creates a Linux high-precision timer
func (lp *LinuxPlatform) CreateHighPrecisionTimer() PlatformTimer {
	return &LinuxTimer{}
}

// GetSystemInfo returns Linux system information
func (lp *LinuxPlatform) GetSystemInfo() map[string]interface{} {
	info := map[string]interface{}{
		"kernel": "linux",
		"arch":   "unknown",
	}

	// Read kernel version
	if data, err := os.ReadFile("/proc/version"); err == nil {
		info["kernel_version"] = string(data)
	}

	// Read system limits
	if data, err := os.ReadFile("/proc/sys/net/core/rmem_max"); err == nil {
		info["max_receive_buffer"] = string(data)
	}

	return info
}

// OptimizeForPerformance applies Linux-specific optimizations
func (lp *LinuxPlatform) OptimizeForPerformance() error {
	if lp.optimized {
		return nil
	}

	// In a real implementation, would:
	// - Set socket buffer sizes
	// - Configure network queues
	// - Set CPU affinity
	// - Tune network stack parameters

	lp.optimized = true
	return nil
}

// RestoreDefaults restores Linux system defaults
func (lp *LinuxPlatform) RestoreDefaults() error {
	lp.optimized = false
	return nil
}

// LinuxSocket implements PlatformSocket for Linux
type LinuxSocket struct {
	fd  int
	raw bool
}

// Send sends data through the Linux socket
func (ls *LinuxSocket) Send(data []byte, addr net.Addr) error {
	ipAddr := addr.(*net.IPAddr)

	sockaddr := &syscall.SockaddrInet4{}
	copy(sockaddr.Addr[:], ipAddr.IP.To4())

	return syscall.Sendto(ls.fd, data, 0, sockaddr)
}

// Receive receives data from the Linux socket
func (ls *LinuxSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	// Set timeout
	if err := ls.SetTimeout(timeout); err != nil {
		return 0, nil, err
	}

	n, from, err := syscall.Recvfrom(ls.fd, buffer, 0)
	if err != nil {
		return 0, nil, err
	}

	var addr net.Addr
	if sockaddr, ok := from.(*syscall.SockaddrInet4); ok {
		addr = &net.IPAddr{IP: net.IPv4(sockaddr.Addr[0], sockaddr.Addr[1], sockaddr.Addr[2], sockaddr.Addr[3])}
	}

	return n, addr, nil
}

// SetTimeout sets the socket timeout
func (ls *LinuxSocket) SetTimeout(timeout time.Duration) error {
	tv := syscall.Timeval{
		Sec:  int64(timeout / time.Second),
		Usec: int32((timeout % time.Second) / time.Microsecond),
	}

	return syscall.SetsockoptTimeval(ls.fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
}

// Close closes the Linux socket
func (ls *LinuxSocket) Close() error {
	return syscall.Close(ls.fd)
}

// GetFD returns the socket file descriptor
func (ls *LinuxSocket) GetFD() int {
	return ls.fd
}

// LinuxTimer implements PlatformTimer for Linux
type LinuxTimer struct {
	startTime time.Time
}

// Start starts the Linux timer
func (lt *LinuxTimer) Start() {
	lt.startTime = time.Now()
}

// Elapsed returns the elapsed time
func (lt *LinuxTimer) Elapsed() time.Duration {
	return time.Since(lt.startTime)
}

// Reset resets the Linux timer
func (lt *LinuxTimer) Reset() {
	lt.startTime = time.Time{}
}

// GetResolution returns the timer resolution
func (lt *LinuxTimer) GetResolution() time.Duration {
	return time.Nanosecond
}

// MacOSPlatform implements macOS-specific ICMP operations
type MacOSPlatform struct {
	capabilities *PlatformCapabilities
	optimized    bool
}

// NewMacOSPlatform creates a new macOS platform implementation
func NewMacOSPlatform() (PlatformInterface, error) {
	mp := &MacOSPlatform{}

	mp.capabilities = &PlatformCapabilities{
		Platform:            PlatformMacOS,
		TimerResolution:     time.Microsecond,
		MaxPacketSize:       9216, // Jumbo frame support
		FallbackModes:       []FallbackMode{FallbackUDP, FallbackTCP, FallbackHTTP},
		SecurityConstraints: []string{"system_integrity_protection", "network_extensions"},
		PerformanceProfile: PerformanceProfile{
			ExpectedLatency:    200 * time.Microsecond,
			TimerOverhead:      100 * time.Nanosecond,
			SocketCreateTime:   20 * time.Microsecond,
			MaxConcurrentConns: 32768,
			MemoryOverhead:     8192,
		},
	}

	return mp, nil
}

// GetCapabilities returns macOS platform capabilities
func (mp *MacOSPlatform) GetCapabilities() *PlatformCapabilities {
	return mp.capabilities
}

// DetectCapabilities probes macOS-specific capabilities
func (mp *MacOSPlatform) DetectCapabilities() error {
	// Test raw socket creation (requires root)
	if fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP); err == nil {
		syscall.Close(fd)
		mp.capabilities.SupportsRawSockets = true
		mp.capabilities.CapabilityLevel = CapabilityPrivileged
	} else {
		mp.capabilities.RequiresPrivileges = true
		mp.capabilities.CapabilityLevel = CapabilityBasic
	}

	// macOS doesn't support unprivileged ICMP sockets like Linux
	mp.capabilities.SupportsUnprivileged = false

	return nil
}

// CreateRawSocket creates a raw ICMP socket on macOS
func (mp *MacOSPlatform) CreateRawSocket() (PlatformSocket, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP)
	if err != nil {
		return nil, fmt.Errorf("failed to create raw socket on macOS: %w", err)
	}

	return &MacOSSocket{fd: fd}, nil
}

// CreateUnprivilegedSocket creates an unprivileged socket on macOS (fallback to UDP)
func (mp *MacOSPlatform) CreateUnprivilegedSocket() (PlatformSocket, error) {
	// macOS doesn't support unprivileged ICMP, fall back to UDP
	conn, err := net.Dial("udp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("failed to create fallback UDP socket: %w", err)
	}

	return &UDPSocket{conn: conn.(*net.UDPConn)}, nil
}

// CheckPrivileges checks if we have necessary privileges on macOS
func (mp *MacOSPlatform) CheckPrivileges() (bool, error) {
	return os.Geteuid() == 0, nil
}

// RequestPrivileges requests necessary privileges on macOS
func (mp *MacOSPlatform) RequestPrivileges() error {
	return fmt.Errorf("privilege escalation not implemented - please run as root or use sudo")
}

// DropPrivileges drops unnecessary privileges on macOS
func (mp *MacOSPlatform) DropPrivileges() error {
	return nil
}

// CreateHighPrecisionTimer creates a macOS high-precision timer
func (mp *MacOSPlatform) CreateHighPrecisionTimer() PlatformTimer {
	return &MacOSTimer{}
}

// GetSystemInfo returns macOS system information
func (mp *MacOSPlatform) GetSystemInfo() map[string]interface{} {
	return map[string]interface{}{
		"kernel":      "darwin",
		"sip_enabled": true, // Would check actual SIP status
	}
}

// OptimizeForPerformance applies macOS-specific optimizations
func (mp *MacOSPlatform) OptimizeForPerformance() error {
	mp.optimized = true
	return nil
}

// RestoreDefaults restores macOS system defaults
func (mp *MacOSPlatform) RestoreDefaults() error {
	mp.optimized = false
	return nil
}

// MacOSSocket implements PlatformSocket for macOS
type MacOSSocket struct {
	fd int
}

// Send sends data through the macOS socket
func (ms *MacOSSocket) Send(data []byte, addr net.Addr) error {
	ipAddr := addr.(*net.IPAddr)

	sockaddr := &syscall.SockaddrInet4{}
	copy(sockaddr.Addr[:], ipAddr.IP.To4())

	return syscall.Sendto(ms.fd, data, 0, sockaddr)
}

// Receive receives data from the macOS socket
func (ms *MacOSSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	if err := ms.SetTimeout(timeout); err != nil {
		return 0, nil, err
	}

	n, from, err := syscall.Recvfrom(ms.fd, buffer, 0)
	if err != nil {
		return 0, nil, err
	}

	var addr net.Addr
	if sockaddr, ok := from.(*syscall.SockaddrInet4); ok {
		addr = &net.IPAddr{IP: net.IPv4(sockaddr.Addr[0], sockaddr.Addr[1], sockaddr.Addr[2], sockaddr.Addr[3])}
	}

	return n, addr, nil
}

// SetTimeout sets the socket timeout
func (ms *MacOSSocket) SetTimeout(timeout time.Duration) error {
	tv := syscall.Timeval{
		Sec:  int64(timeout / time.Second),
		Usec: int32((timeout % time.Second) / time.Microsecond),
	}

	return syscall.SetsockoptTimeval(ms.fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
}

// Close closes the macOS socket
func (ms *MacOSSocket) Close() error {
	return syscall.Close(ms.fd)
}

// GetFD returns the socket file descriptor
func (ms *MacOSSocket) GetFD() int {
	return ms.fd
}

// MacOSTimer implements PlatformTimer for macOS
type MacOSTimer struct {
	startTime time.Time
}

// Start starts the macOS timer
func (mt *MacOSTimer) Start() {
	mt.startTime = time.Now()
}

// Elapsed returns the elapsed time
func (mt *MacOSTimer) Elapsed() time.Duration {
	return time.Since(mt.startTime)
}

// Reset resets the macOS timer
func (mt *MacOSTimer) Reset() {
	mt.startTime = time.Time{}
}

// GetResolution returns the timer resolution
func (mt *MacOSTimer) GetResolution() time.Duration {
	return time.Microsecond
}

// WindowsPlatform implements Windows-specific ICMP operations
type WindowsPlatform struct {
	capabilities *PlatformCapabilities
	optimized    bool
}

// NewWindowsPlatform creates a new Windows platform implementation
func NewWindowsPlatform() (PlatformInterface, error) {
	wp := &WindowsPlatform{}

	wp.capabilities = &PlatformCapabilities{
		Platform:            PlatformWindows,
		TimerResolution:     time.Microsecond,
		MaxPacketSize:       65507,
		FallbackModes:       []FallbackMode{FallbackTCP, FallbackHTTP, FallbackDNS},
		SecurityConstraints: []string{"uac", "windows_firewall", "antivirus"},
		PerformanceProfile: PerformanceProfile{
			ExpectedLatency:    500 * time.Microsecond,
			TimerOverhead:      200 * time.Nanosecond,
			SocketCreateTime:   50 * time.Microsecond,
			MaxConcurrentConns: 16384,
			MemoryOverhead:     16384,
		},
	}

	return wp, nil
}

// GetCapabilities returns Windows platform capabilities
func (wp *WindowsPlatform) GetCapabilities() *PlatformCapabilities {
	return wp.capabilities
}

// DetectCapabilities probes Windows-specific capabilities
func (wp *WindowsPlatform) DetectCapabilities() error {
	// Windows raw sockets require administrator privileges
	wp.capabilities.RequiresPrivileges = true
	wp.capabilities.SupportsRawSockets = false // Disabled by default for security
	wp.capabilities.SupportsUnprivileged = false
	wp.capabilities.CapabilityLevel = CapabilityBasic

	return nil
}

// CreateRawSocket creates a raw ICMP socket on Windows
func (wp *WindowsPlatform) CreateRawSocket() (PlatformSocket, error) {
	return nil, fmt.Errorf("raw sockets disabled on Windows for security")
}

// CreateUnprivilegedSocket creates an unprivileged socket on Windows
func (wp *WindowsPlatform) CreateUnprivilegedSocket() (PlatformSocket, error) {
	// Use TCP fallback for Windows
	conn, err := net.Dial("tcp", "127.0.0.1:80")
	if err != nil {
		return nil, fmt.Errorf("failed to create fallback TCP socket: %w", err)
	}

	return &TCPSocket{conn: conn.(*net.TCPConn)}, nil
}

// CheckPrivileges checks if we have administrator privileges on Windows
func (wp *WindowsPlatform) CheckPrivileges() (bool, error) {
	// Would check for administrator privileges in real implementation
	return false, nil
}

// RequestPrivileges requests administrator privileges on Windows
func (wp *WindowsPlatform) RequestPrivileges() error {
	return fmt.Errorf("UAC privilege escalation not implemented - please run as administrator")
}

// DropPrivileges drops unnecessary privileges on Windows
func (wp *WindowsPlatform) DropPrivileges() error {
	return nil
}

// CreateHighPrecisionTimer creates a Windows high-precision timer
func (wp *WindowsPlatform) CreateHighPrecisionTimer() PlatformTimer {
	return &WindowsTimer{}
}

// GetSystemInfo returns Windows system information
func (wp *WindowsPlatform) GetSystemInfo() map[string]interface{} {
	return map[string]interface{}{
		"kernel":      "windows",
		"uac_enabled": true,
	}
}

// OptimizeForPerformance applies Windows-specific optimizations
func (wp *WindowsPlatform) OptimizeForPerformance() error {
	wp.optimized = true
	return nil
}

// RestoreDefaults restores Windows system defaults
func (wp *WindowsPlatform) RestoreDefaults() error {
	wp.optimized = false
	return nil
}

// WindowsTimer implements PlatformTimer for Windows
type WindowsTimer struct {
	startTime time.Time
}

// Start starts the Windows timer
func (wt *WindowsTimer) Start() {
	wt.startTime = time.Now()
}

// Elapsed returns the elapsed time
func (wt *WindowsTimer) Elapsed() time.Duration {
	return time.Since(wt.startTime)
}

// Reset resets the Windows timer
func (wt *WindowsTimer) Reset() {
	wt.startTime = time.Time{}
}

// GetResolution returns the timer resolution
func (wt *WindowsTimer) GetResolution() time.Duration {
	return time.Microsecond
}

// UDPSocket implements fallback socket using UDP
type UDPSocket struct {
	conn *net.UDPConn
}

// NewUDPFallbackSocket creates a new UDP fallback socket
func NewUDPFallbackSocket() (PlatformSocket, error) {
	conn, err := net.Dial("udp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return &UDPSocket{conn: conn.(*net.UDPConn)}, nil
}

func (us *UDPSocket) Send(data []byte, addr net.Addr) error {
	_, err := us.conn.WriteToUDP(data, addr.(*net.UDPAddr))
	return err
}

func (us *UDPSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	us.conn.SetReadDeadline(time.Now().Add(timeout))
	n, addr, err := us.conn.ReadFromUDP(buffer)
	return n, addr, err
}

func (us *UDPSocket) SetTimeout(timeout time.Duration) error {
	return us.conn.SetDeadline(time.Now().Add(timeout))
}

func (us *UDPSocket) Close() error {
	return us.conn.Close()
}

func (us *UDPSocket) GetFD() int {
	// Extract file descriptor using unsafe
	if file, err := us.conn.File(); err == nil {
		defer file.Close()
		return int(file.Fd())
	}
	return -1
}

// TCPSocket implements fallback socket using TCP
type TCPSocket struct {
	conn *net.TCPConn
}

// NewTCPFallbackSocket creates a new TCP fallback socket
func NewTCPFallbackSocket() (PlatformSocket, error) {
	conn, err := net.Dial("tcp", "127.0.0.1:80")
	if err != nil {
		return nil, err
	}
	return &TCPSocket{conn: conn.(*net.TCPConn)}, nil
}

func (ts *TCPSocket) Send(data []byte, addr net.Addr) error {
	_, err := ts.conn.Write(data)
	return err
}

func (ts *TCPSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	ts.conn.SetReadDeadline(time.Now().Add(timeout))
	n, err := ts.conn.Read(buffer)
	return n, ts.conn.RemoteAddr(), err
}

func (ts *TCPSocket) SetTimeout(timeout time.Duration) error {
	return ts.conn.SetDeadline(time.Now().Add(timeout))
}

func (ts *TCPSocket) Close() error {
	return ts.conn.Close()
}

func (ts *TCPSocket) GetFD() int {
	if file, err := ts.conn.File(); err == nil {
		defer file.Close()
		return int(file.Fd())
	}
	return -1
}

// HTTPSocket implements fallback socket using HTTP
type HTTPSocket struct {
	target string
}

// NewHTTPFallbackSocket creates a new HTTP fallback socket
func NewHTTPFallbackSocket() (PlatformSocket, error) {
	return &HTTPSocket{target: "127.0.0.1"}, nil
}

func (hs *HTTPSocket) Send(data []byte, addr net.Addr) error {
	// HTTP fallback would make HTTP requests instead of ICMP
	return nil
}

func (hs *HTTPSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	// Simulate response
	return 0, nil, fmt.Errorf("no response in HTTP fallback mode")
}

func (hs *HTTPSocket) SetTimeout(timeout time.Duration) error {
	return nil
}

func (hs *HTTPSocket) Close() error {
	return nil
}

func (hs *HTTPSocket) GetFD() int {
	return -1
}

// DNSSocket implements fallback socket using DNS queries
type DNSSocket struct {
	target string
}

// NewDNSFallbackSocket creates a new DNS fallback socket
func NewDNSFallbackSocket() (PlatformSocket, error) {
	return &DNSSocket{target: "127.0.0.1"}, nil
}

func (ds *DNSSocket) Send(data []byte, addr net.Addr) error {
	// DNS fallback would make DNS queries for connectivity testing
	return nil
}

func (ds *DNSSocket) Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error) {
	// Simulate DNS response
	return 0, nil, fmt.Errorf("no response in DNS fallback mode")
}

func (ds *DNSSocket) SetTimeout(timeout time.Duration) error {
	return nil
}

func (ds *DNSSocket) Close() error {
	return nil
}

func (ds *DNSSocket) GetFD() int {
	return -1
}
