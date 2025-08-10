package enterprise

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestZeroTrustAuthenticator(t *testing.T) {
	// Setup
	auditLogger, err := NewAuditLogger(AuditConfig{
		Level:     AuditLevelFull,
		MaxEvents: 1000,
	})
	if err != nil {
		t.Fatalf("Failed to create audit logger: %v", err)
	}
	defer auditLogger.Close()

	config := &AuthConfig{
		JWTSecret:            []byte("test-secret-key-32-chars-long!"),
		JWTIssuer:            "pingutil-test",
		JWTExpiration:        time.Hour,
		APIKeyPrefix:         "test_",
		APIKeyExpiration:     24 * time.Hour,
		MTLSEnabled:          true,
		SessionTimeout:       time.Hour,
		MaxSessions:          10,
		RateLimitEnabled:     true,
		BruteForceProtection: true,
		RequiredTrustLevel:   TrustLevelMedium,
		EnableAuditLogging:   true,
	}

	auth, err := NewZeroTrustAuthenticator(config, auditLogger)
	if err != nil {
		t.Fatalf("Failed to create authenticator: %v", err)
	}

	t.Run("JWT Authentication", func(t *testing.T) {
		testJWTAuthentication(t, auth)
	})

	t.Run("API Key Authentication", func(t *testing.T) {
		testAPIKeyAuthentication(t, auth)
	})

	t.Run("mTLS Authentication", func(t *testing.T) {
		testMTLSAuthentication(t, auth)
	})

	t.Run("Authorization", func(t *testing.T) {
		testAuthorization(t, auth)
	})

	t.Run("Brute Force Protection", func(t *testing.T) {
		testBruteForceProtection(t, auth)
	})

	t.Run("Trust Evaluation", func(t *testing.T) {
		testTrustEvaluation(t, auth)
	})
}

func testJWTAuthentication(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()

	// Create a valid JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"user_id":     "test_user",
		"customer_id": "test_customer",
		"roles":       []string{"user"},
		"permissions": []string{"ping:execute"},
		"exp":         time.Now().Add(time.Hour).Unix(),
		"iat":         time.Now().Unix(),
		"iss":         "pingutil-test",
		"jti":         "test-token-id",
	})

	tokenString, err := token.SignedString(auth.jwtSigningKey)
	if err != nil {
		t.Fatalf("Failed to sign token: %v", err)
	}

	// Test valid authentication
	authCtx, err := auth.AuthenticateJWT(ctx, tokenString, "192.168.1.1", "test-client/1.0")
	if err != nil {
		t.Errorf("Valid JWT authentication failed: %v", err)
	}

	if authCtx == nil {
		t.Fatal("Authentication context is nil")
	}

	if authCtx.UserID != "test_user" {
		t.Errorf("Expected user ID 'test_user', got '%s'", authCtx.UserID)
	}

	if authCtx.CustomerID != "test_customer" {
		t.Errorf("Expected customer ID 'test_customer', got '%s'", authCtx.CustomerID)
	}

	if authCtx.AuthMethod != AuthMethodJWT {
		t.Errorf("Expected auth method JWT, got %v", authCtx.AuthMethod)
	}

	// Test invalid token
	_, err = auth.AuthenticateJWT(ctx, "invalid-token", "192.168.1.1", "test-client/1.0")
	if err == nil {
		t.Error("Expected authentication to fail with invalid token")
	}

	// Test expired token
	expiredToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"user_id":     "test_user",
		"customer_id": "test_customer",
		"roles":       []string{"user"},
		"permissions": []string{"ping:execute"},
		"exp":         time.Now().Add(-time.Hour).Unix(), // Expired
		"iat":         time.Now().Add(-2 * time.Hour).Unix(),
		"iss":         "pingutil-test",
		"jti":         "expired-token-id",
	})

	expiredTokenString, err := expiredToken.SignedString(auth.jwtSigningKey)
	if err != nil {
		t.Fatalf("Failed to sign expired token: %v", err)
	}

	_, err = auth.AuthenticateJWT(ctx, expiredTokenString, "192.168.1.1", "test-client/1.0")
	if err == nil {
		t.Error("Expected authentication to fail with expired token")
	}
}

func testAPIKeyAuthentication(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()

	// Create API key
	apiKey, err := auth.CreateAPIKey(ctx, "test_user", "test_customer", []string{"user"}, 24*time.Hour)
	if err != nil {
		t.Fatalf("Failed to create API key: %v", err)
	}

	// Test valid authentication
	authCtx, err := auth.AuthenticateAPIKey(ctx, apiKey, "192.168.1.1", "test-client/1.0")
	if err != nil {
		t.Errorf("Valid API key authentication failed: %v", err)
	}

	if authCtx == nil {
		t.Fatal("Authentication context is nil")
	}

	if authCtx.UserID != "test_user" {
		t.Errorf("Expected user ID 'test_user', got '%s'", authCtx.UserID)
	}

	if authCtx.AuthMethod != AuthMethodAPIKey {
		t.Errorf("Expected auth method API_KEY, got %v", authCtx.AuthMethod)
	}

	// Test invalid API key
	_, err = auth.AuthenticateAPIKey(ctx, "invalid-key", "192.168.1.1", "test-client/1.0")
	if err == nil {
		t.Error("Expected authentication to fail with invalid API key")
	}

	// Test revoked API key
	// First, find the key ID
	var keyID string
	auth.mu.RLock()
	for _, keyInfo := range auth.apiKeys {
		if keyInfo.UserID == "test_user" {
			keyID = keyInfo.KeyID
			break
		}
	}
	auth.mu.RUnlock()

	if keyID == "" {
		t.Fatal("Could not find API key to revoke")
	}

	err = auth.RevokeAPIKey(ctx, keyID)
	if err != nil {
		t.Fatalf("Failed to revoke API key: %v", err)
	}

	_, err = auth.AuthenticateAPIKey(ctx, apiKey, "192.168.1.1", "test-client/1.0")
	if err == nil {
		t.Error("Expected authentication to fail with revoked API key")
	}
}

func testMTLSAuthentication(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()

	// Create test certificate
	cert, err := createTestCertificate()
	if err != nil {
		t.Fatalf("Failed to create test certificate: %v", err)
	}

	// Mock TLS connection state
	tlsState := &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{cert},
	}

	// Test valid authentication
	authCtx, err := auth.AuthenticateMTLS(ctx, tlsState, "192.168.1.1")
	if err != nil {
		t.Errorf("Valid mTLS authentication failed: %v", err)
	}

	if authCtx == nil {
		t.Fatal("Authentication context is nil")
	}

	if authCtx.AuthMethod != AuthMethodMTLS {
		t.Errorf("Expected auth method MTLS, got %v", authCtx.AuthMethod)
	}

	// mTLS should provide high trust level
	if authCtx.TrustLevel < TrustLevelHigh {
		t.Errorf("Expected high trust level for mTLS, got %v", authCtx.TrustLevel)
	}

	// Test no certificate
	emptyTLSState := &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{},
	}

	_, err = auth.AuthenticateMTLS(ctx, emptyTLSState, "192.168.1.1")
	if err == nil {
		t.Error("Expected authentication to fail with no client certificate")
	}
}

func testAuthorization(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()

	// Create API key with specific permissions
	apiKey, err := auth.CreateAPIKey(ctx, "test_user", "test_customer", []string{"user"}, 24*time.Hour)
	if err != nil {
		t.Fatalf("Failed to create API key: %v", err)
	}

	// Authenticate to get context
	authCtx, err := auth.AuthenticateAPIKey(ctx, apiKey, "192.168.1.1", "test-client/1.0")
	if err != nil {
		t.Fatalf("Authentication failed: %v", err)
	}

	// Test authorized permission
	err = auth.Authorize(authCtx, "ping:execute")
	if err != nil {
		t.Errorf("Authorization failed for valid permission: %v", err)
	}

	// Test unauthorized permission
	err = auth.Authorize(authCtx, "system:admin")
	if err == nil {
		t.Error("Expected authorization to fail for admin permission")
	}

	// Test with nil context
	err = auth.Authorize(nil, "ping:execute")
	if err == nil {
		t.Error("Expected authorization to fail with nil context")
	}

	// Test with expired context
	expiredCtx := &AuthContext{
		UserID:      "test_user",
		Permissions: []string{"ping:execute"},
		ExpiresAt:   time.Now().Add(-time.Hour), // Expired
		TrustLevel:  TrustLevelHigh,
	}

	err = auth.Authorize(expiredCtx, "ping:execute")
	if err == nil {
		t.Error("Expected authorization to fail with expired context")
	}
}

func testBruteForceProtection(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()
	clientIP := "192.168.1.100" // Use different IP to avoid interference

	// Make multiple failed authentication attempts
	for i := 0; i < 6; i++ {
		_, err := auth.AuthenticateAPIKey(ctx, "invalid-key", clientIP, "test-client/1.0")
		if err == nil {
			t.Error("Expected authentication to fail with invalid key")
		}
	}

	// Check if IP is blocked
	if !auth.isBruteForceBlocked(clientIP) {
		t.Error("Expected IP to be blocked after multiple failed attempts")
	}

	// Try authentication again - should be blocked
	_, err := auth.AuthenticateAPIKey(ctx, "any-key", clientIP, "test-client/1.0")
	if err == nil {
		t.Error("Expected authentication to be blocked")
	}
}

func testTrustEvaluation(t *testing.T, auth *ZeroTrustAuthenticator) {
	ctx := context.Background()

	// Test different authentication methods
	testCases := []struct {
		name       string
		authMethod AuthenticationMethod
		ipAddress  string
		userAgent  string
		minTrust   TrustLevel
	}{
		{
			name:       "mTLS High Trust",
			authMethod: AuthMethodMTLS,
			ipAddress:  "192.168.1.1",
			userAgent:  "enterprise-client/1.0",
			minTrust:   TrustLevelHigh,
		},
		{
			name:       "JWT Medium Trust",
			authMethod: AuthMethodJWT,
			ipAddress:  "192.168.1.1",
			userAgent:  "web-client/1.0",
			minTrust:   TrustLevelMedium,
		},
		{
			name:       "API Key Medium Trust",
			authMethod: AuthMethodAPIKey,
			ipAddress:  "192.168.1.1",
			userAgent:  "api-client/1.0",
			minTrust:   TrustLevelMedium,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			trustRequest := &TrustRequest{
				UserID:     "test_user",
				CustomerID: "test_customer",
				AuthMethod: tc.authMethod,
				IPAddress:  tc.ipAddress,
				UserAgent:  tc.userAgent,
				Metadata:   map[string]interface{}{},
			}

			trustLevel := auth.trustEvaluator.EvaluateTrust(ctx, trustRequest)
			if trustLevel < tc.minTrust {
				t.Errorf("Expected minimum trust level %v, got %v", tc.minTrust, trustLevel)
			}
		})
	}
}

func createTestCertificate() (*x509.Certificate, error) {
	// Generate private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	// Create certificate template
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization:       []string{"Test Organization"},
			OrganizationalUnit: []string{"test_user"},
			CommonName:         "test_user",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	// Create certificate
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return nil, err
	}

	// Parse certificate
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, err
	}

	return cert, nil
}

func BenchmarkJWTAuthentication(b *testing.B) {
	auditLogger, _ := NewAuditLogger(AuditConfig{
		Level:     AuditLevelNone, // Disable audit for benchmarking
		MaxEvents: 1000,
	})
	defer auditLogger.Close()

	config := getDefaultAuthConfig()
	auth, _ := NewZeroTrustAuthenticator(config, auditLogger)

	// Create test token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"user_id":     "benchmark_user",
		"customer_id": "benchmark_customer",
		"roles":       []string{"user"},
		"permissions": []string{"ping:execute"},
		"exp":         time.Now().Add(time.Hour).Unix(),
		"iat":         time.Now().Unix(),
		"iss":         "pingutil-test",
		"jti":         "benchmark-token",
	})

	tokenString, _ := token.SignedString(auth.jwtSigningKey)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := auth.AuthenticateJWT(ctx, tokenString, "192.168.1.1", "benchmark-client/1.0")
		if err != nil {
			b.Fatalf("Authentication failed: %v", err)
		}
	}
}

func BenchmarkAPIKeyAuthentication(b *testing.B) {
	auditLogger, _ := NewAuditLogger(AuditConfig{
		Level:     AuditLevelNone,
		MaxEvents: 1000,
	})
	defer auditLogger.Close()

	config := getDefaultAuthConfig()
	auth, _ := NewZeroTrustAuthenticator(config, auditLogger)

	// Create test API key
	ctx := context.Background()
	apiKey, _ := auth.CreateAPIKey(ctx, "benchmark_user", "benchmark_customer", []string{"user"}, 24*time.Hour)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := auth.AuthenticateAPIKey(ctx, apiKey, "192.168.1.1", "benchmark-client/1.0")
		if err != nil {
			b.Fatalf("Authentication failed: %v", err)
		}
	}
}

func BenchmarkTrustEvaluation(b *testing.B) {
	auditLogger, _ := NewAuditLogger(AuditConfig{
		Level:     AuditLevelNone,
		MaxEvents: 1000,
	})
	defer auditLogger.Close()

	config := getDefaultAuthConfig()
	auth, _ := NewZeroTrustAuthenticator(config, auditLogger)

	trustRequest := &TrustRequest{
		UserID:     "benchmark_user",
		CustomerID: "benchmark_customer",
		AuthMethod: AuthMethodJWT,
		IPAddress:  "192.168.1.1",
		UserAgent:  "benchmark-client/1.0",
		Metadata:   map[string]interface{}{},
	}

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = auth.trustEvaluator.EvaluateTrust(ctx, trustRequest)
	}
}
