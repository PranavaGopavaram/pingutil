package enterprise

import (
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

// Helper methods for ZeroTrustAuthenticator

func (z *ZeroTrustAuthenticator) initializeDefaultRoles() {
	z.rolePermissions = map[string][]string{
		"admin": {
			"ping:execute", "ping:manage", "config:read", "config:write",
			"audit:read", "users:manage", "system:admin",
		},
		"operator": {
			"ping:execute", "ping:manage", "config:read", "audit:read",
		},
		"user": {
			"ping:execute", "config:read",
		},
		"readonly": {
			"config:read", "audit:read",
		},
	}
}

func (z *ZeroTrustAuthenticator) generateSessionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("Failed to generate session ID: %v", err)
		return fmt.Sprintf("session_%d", time.Now().UnixNano())
	}
	return base64.URLEncoding.EncodeToString(b)
}

func (z *ZeroTrustAuthenticator) generateKeyID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		log.Printf("Failed to generate key ID: %v", err)
		return fmt.Sprintf("key_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("key_%x", b)
}

func (z *ZeroTrustAuthenticator) getPermissionsForRoles(roles []string) []string {
	var permissions []string
	seen := make(map[string]bool)

	for _, role := range roles {
		if rolePerms, exists := z.rolePermissions[role]; exists {
			for _, perm := range rolePerms {
				if !seen[perm] {
					permissions = append(permissions, perm)
					seen[perm] = true
				}
			}
		}
	}

	return permissions
}

func (z *ZeroTrustAuthenticator) getCapabilitiesForRoles(roles []string) []string {
	capabilities := []string{}
	seen := make(map[string]bool)

	for _, role := range roles {
		var roleCaps []string
		switch role {
		case "admin":
			roleCaps = []string{"full_access", "audit_access", "user_management"}
		case "operator":
			roleCaps = []string{"ping_access", "monitor_access"}
		case "user":
			roleCaps = []string{"ping_access"}
		case "readonly":
			roleCaps = []string{"read_access"}
		}

		for _, cap := range roleCaps {
			if !seen[cap] {
				capabilities = append(capabilities, cap)
				seen[cap] = true
			}
		}
	}
	return capabilities
}

func (z *ZeroTrustAuthenticator) getRolesForUser(userID string) []string {
	// In production, this would query from database/LDAP/etc.
	// For now, return default roles based on user ID patterns
	if strings.HasPrefix(userID, "admin_") {
		return []string{"admin"}
	} else if strings.HasPrefix(userID, "op_") {
		return []string{"operator"}
	}
	return []string{"user"}
}

func (z *ZeroTrustAuthenticator) isBruteForceBlocked(clientIP string) bool {
	z.mu.RLock()
	info, exists := z.bruteForceTracker[clientIP]
	z.mu.RUnlock()

	if !exists {
		return false
	}

	// Check if block period has expired
	if info.Blocked && time.Now().After(info.BlockedUntil) {
		z.mu.Lock()
		info.Blocked = false
		info.Attempts = 0
		z.mu.Unlock()
		return false
	}

	return info.Blocked
}

func (z *ZeroTrustAuthenticator) recordBruteForceAttempt(clientIP string) {
	z.mu.Lock()
	defer z.mu.Unlock()

	info, exists := z.bruteForceTracker[clientIP]
	if !exists {
		info = &BruteForceInfo{}
		z.bruteForceTracker[clientIP] = info
	}

	info.Attempts++
	info.LastAttempt = time.Now()

	// Block after 5 failed attempts
	if info.Attempts >= 5 {
		info.Blocked = true
		// Block for exponentially increasing time
		blockDuration := time.Duration(info.Attempts-4) * 5 * time.Minute
		info.BlockedUntil = time.Now().Add(blockDuration)

		z.logSecurityEvent("brute_force_block_activated", "critical", "", clientIP, map[string]interface{}{
			"attempts":       info.Attempts,
			"block_until":    info.BlockedUntil,
			"block_duration": blockDuration.String(),
		})
	}
}

func (z *ZeroTrustAuthenticator) logSecurityEvent(eventType, severity, userID, clientIP string, details map[string]interface{}) {
	event := SecurityEvent{
		Type:        eventType,
		Severity:    severity,
		UserID:      userID,
		IPAddress:   clientIP,
		Timestamp:   time.Now(),
		Details:     details,
		ThreatLevel: z.mapSeverityToThreatLevel(severity),
	}

	// Send to security events channel for processing
	select {
	case z.securityEvents <- event:
	default:
		// Channel full, log to audit logger directly
		z.auditLogger.LogSecurityEvent(eventType, userID, "security_event", "logged", details)
	}
}

func (z *ZeroTrustAuthenticator) mapSeverityToThreatLevel(severity string) ThreatLevel {
	switch severity {
	case "low":
		return ThreatLevelLow
	case "medium":
		return ThreatLevelMedium
	case "high":
		return ThreatLevelHigh
	case "critical":
		return ThreatLevelCritical
	default:
		return ThreatLevelLow
	}
}

func (z *ZeroTrustAuthenticator) processSecurityEvents() {
	for event := range z.securityEvents {
		// Log to audit system
		z.auditLogger.LogSecurityEvent(event.Type, event.UserID, "security_event", "processed", event.Details)

		// Trigger alerts for high-severity events
		if event.ThreatLevel >= ThreatLevelHigh {
			z.triggerSecurityAlert(event)
		}

		// Update threat intelligence
		z.updateThreatIntelligence(event)
	}
}

func (z *ZeroTrustAuthenticator) sessionCleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		z.cleanupExpiredSessions()
		z.cleanupBruteForceTracking()
	}
}

func (z *ZeroTrustAuthenticator) cleanupExpiredSessions() {
	z.mu.Lock()
	defer z.mu.Unlock()

	now := time.Now()
	for sessionID, authCtx := range z.activeSessions {
		if now.After(authCtx.ExpiresAt) {
			delete(z.activeSessions, sessionID)
			z.auditLogger.LogSecurityEvent("session_expired_cleanup", authCtx.UserID, "cleanup", "success", map[string]interface{}{
				"session_id": sessionID,
				"expired_at": authCtx.ExpiresAt,
			})
		}
	}
}

func (z *ZeroTrustAuthenticator) cleanupBruteForceTracking() {
	z.mu.Lock()
	defer z.mu.Unlock()

	now := time.Now()
	for ip, info := range z.bruteForceTracker {
		// Clean up old tracking data
		if !info.Blocked && now.Sub(info.LastAttempt) > 24*time.Hour {
			delete(z.bruteForceTracker, ip)
		}
		// Reset expired blocks
		if info.Blocked && now.After(info.BlockedUntil) {
			info.Blocked = false
			info.Attempts = 0
		}
	}
}

func (z *ZeroTrustAuthenticator) triggerSecurityAlert(event SecurityEvent) {
	// In production, this would integrate with alerting systems
	// For now, log high-priority security events
	z.auditLogger.LogSecurityEvent("security_alert_triggered", event.UserID, "alert", "triggered", map[string]interface{}{
		"event_type":   event.Type,
		"threat_level": event.ThreatLevel,
		"ip_address":   event.IPAddress,
		"details":      event.Details,
	})

	// Could integrate with:
	// - PagerDuty, OpsGenie for incident management
	// - Slack, Teams for notifications
	// - SIEM systems for threat analysis
	// - Automated response systems
}

func (z *ZeroTrustAuthenticator) updateThreatIntelligence(event SecurityEvent) {
	// Update internal threat intelligence based on security events
	// This could include:
	// - IP reputation scoring
	// - Attack pattern recognition
	// - Behavioral analysis
	// - Integration with external threat feeds
}

func (z *ZeroTrustAuthenticator) extractUserIDFromCert(cert *x509.Certificate) string {
	// Extract user ID from certificate subject
	// This is implementation-specific based on your PKI structure
	subject := cert.Subject

	// Check common name first
	if subject.CommonName != "" {
		return subject.CommonName
	}

	// Check organization units
	if len(subject.OrganizationalUnit) > 0 {
		return subject.OrganizationalUnit[0]
	}

	// Fallback to serial number
	return cert.SerialNumber.String()
}

func (z *ZeroTrustAuthenticator) extractCustomerIDFromCert(cert *x509.Certificate) string {
	// Extract customer ID from certificate
	// Could be from organization, OU, or custom extensions
	subject := cert.Subject

	if len(subject.Organization) > 0 {
		return subject.Organization[0]
	}

	// Default fallback
	return "default"
}

// TrustEvaluator methods

func (te *TrustEvaluator) initializeTrustFactors() {
	te.trustFactors = map[string]TrustFactor{
		"authentication_method": {
			Name:        "Authentication Method",
			Weight:      0.3,
			Description: "Trust score based on authentication method used",
		},
		"ip_reputation": {
			Name:        "IP Reputation",
			Weight:      0.2,
			Description: "Trust score based on source IP reputation",
		},
		"time_of_access": {
			Name:        "Time of Access",
			Weight:      0.1,
			Description: "Trust score based on time of access patterns",
		},
		"geographic_location": {
			Name:        "Geographic Location",
			Weight:      0.15,
			Description: "Trust score based on geographic access patterns",
		},
		"device_fingerprint": {
			Name:        "Device Fingerprint",
			Weight:      0.15,
			Description: "Trust score based on device characteristics",
		},
		"behavioral_analysis": {
			Name:        "Behavioral Analysis",
			Weight:      0.1,
			Description: "Trust score based on user behavior patterns",
		},
	}
}

func (te *TrustEvaluator) EvaluateTrust(ctx context.Context, req *TrustRequest) TrustLevel {
	te.mu.Lock()
	defer te.mu.Unlock()

	var totalScore float64
	var totalWeight float64

	// Evaluate each trust factor
	for name, factor := range te.trustFactors {
		score := te.evaluateTrustFactor(name, req)
		totalScore += score * factor.Weight
		totalWeight += factor.Weight
	}

	// Normalize score
	if totalWeight == 0 {
		return TrustLevelNone
	}

	finalScore := totalScore / totalWeight

	// Map score to trust level
	for level := TrustLevelCritical; level >= TrustLevelNone; level-- {
		if finalScore >= te.riskThresholds[level] {
			te.auditLogger.LogSecurityEvent("trust_evaluation", req.UserID, "evaluate", "completed", map[string]interface{}{
				"trust_score": finalScore,
				"trust_level": level,
				"ip_address":  req.IPAddress,
				"auth_method": req.AuthMethod,
			})
			return level
		}
	}

	return TrustLevelNone
}

func (te *TrustEvaluator) evaluateTrustFactor(factorName string, req *TrustRequest) float64 {
	switch factorName {
	case "authentication_method":
		return te.evaluateAuthMethod(req.AuthMethod)
	case "ip_reputation":
		return te.evaluateIPReputation(req.IPAddress)
	case "time_of_access":
		return te.evaluateTimeOfAccess()
	case "geographic_location":
		return te.evaluateGeographicLocation(req.IPAddress)
	case "device_fingerprint":
		return te.evaluateDeviceFingerprint(req.UserAgent)
	case "behavioral_analysis":
		return te.evaluateBehavioralPattern(req.UserID, req.IPAddress)
	default:
		return 0.5 // Neutral score for unknown factors
	}
}

func (te *TrustEvaluator) evaluateAuthMethod(method AuthenticationMethod) float64 {
	switch method {
	case AuthMethodMTLS:
		return 1.0 // Highest trust for mutual TLS
	case AuthMethodJWT:
		return 0.8 // High trust for JWT with proper validation
	case AuthMethodAPIKey:
		return 0.6 // Medium trust for API keys
	case AuthMethodOAuth2:
		return 0.7 // Good trust for OAuth2
	case AuthMethodSAML:
		return 0.7 // Good trust for SAML
	default:
		return 0.2 // Low trust for unknown methods
	}
}

func (te *TrustEvaluator) evaluateIPReputation(ipAddress string) float64 {
	// In production, this would check against threat intelligence feeds
	// For now, implement basic checks

	ip := net.ParseIP(ipAddress)
	if ip == nil {
		return 0.1 // Invalid IP gets low score
	}

	// Check for private/internal IPs (higher trust)
	if ip.IsPrivate() || ip.IsLoopback() {
		return 0.9
	}

	// Check for known cloud provider ranges (medium-high trust)
	// This would be expanded with actual cloud IP ranges
	return 0.6 // Default for external IPs
}

func (te *TrustEvaluator) evaluateTimeOfAccess() float64 {
	now := time.Now()
	hour := now.Hour()

	// Business hours get higher trust
	if hour >= 9 && hour <= 17 {
		return 0.8
	}

	// Evening hours
	if hour >= 18 && hour <= 22 {
		return 0.6
	}

	// Night/early morning hours get lower trust
	return 0.4
}

func (te *TrustEvaluator) evaluateGeographicLocation(ipAddress string) float64 {
	// In production, this would use GeoIP databases
	// For now, return neutral score
	return 0.7
}

func (te *TrustEvaluator) evaluateDeviceFingerprint(userAgent string) float64 {
	// Basic user agent analysis
	if userAgent == "" {
		return 0.3 // Missing user agent is suspicious
	}

	// Check for common legitimate clients
	if strings.Contains(userAgent, "curl") ||
		strings.Contains(userAgent, "wget") ||
		strings.Contains(userAgent, "Go-http-client") {
		return 0.7 // Programmatic clients
	}

	return 0.6 // Default score
}

func (te *TrustEvaluator) evaluateBehavioralPattern(userID, ipAddress string) float64 {
	// In production, this would analyze historical behavior patterns
	// For now, return neutral score
	return 0.6
}

// CertificateStore methods

func (cs *CertificateStore) isRevoked(cert *x509.Certificate) bool {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	serial := cert.SerialNumber.String()
	_, revoked := cs.revoked[serial]
	return revoked
}

func (cs *CertificateStore) RevokeCertificate(cert *x509.Certificate, reason string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	serial := cert.SerialNumber.String()
	cs.revoked[serial] = time.Now()

	cs.auditLogger.LogSecurityEvent("certificate_revoked", "", "revoke", "success", map[string]interface{}{
		"cert_serial":  serial,
		"cert_subject": cert.Subject.String(),
		"reason":       reason,
	})
}

func (cs *CertificateStore) AddCertificate(cert *x509.Certificate) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	serial := cert.SerialNumber.String()
	cs.certificates[serial] = cert

	cs.auditLogger.LogSecurityEvent("certificate_added", "", "add", "success", map[string]interface{}{
		"cert_serial":  serial,
		"cert_subject": cert.Subject.String(),
		"cert_issuer":  cert.Issuer.String(),
		"valid_until":  cert.NotAfter,
	})
}
