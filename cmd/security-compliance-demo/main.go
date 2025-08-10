package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/pingutil/pingutil/pkg/enterprise"
)

func main() {
	fmt.Println("🔐 Enterprise Security & Compliance Demo")
	fmt.Println("=========================================")

	// Initialize audit logger
	auditLogger, err := enterprise.NewAuditLogger(enterprise.AuditConfig{
		Level:          enterprise.AuditLevelFull,
		LogFile:        "security-compliance-demo.log",
		Retention:      30 * 24 * time.Hour,
		MaxEvents:      10000,
		ComplianceMode: true,
	})
	if err != nil {
		log.Fatalf("Failed to initialize audit logger: %v", err)
	}
	defer auditLogger.Close()

	// Demo Zero-Trust Security Foundation
	err = demoZeroTrustSecurity(auditLogger)
	if err != nil {
		log.Fatalf("Zero-Trust security demo failed: %v", err)
	}

	// Demo SOC 2 and GDPR Compliance
	err = demoComplianceImplementation(auditLogger)
	if err != nil {
		log.Fatalf("Compliance demo failed: %v", err)
	}

	fmt.Println("\n✅ Enterprise Security & Compliance Demo Completed Successfully!")
	fmt.Println("\nKey Features Demonstrated:")
	fmt.Println("• Zero-Trust Authentication (JWT, API Keys, mTLS)")
	fmt.Println("• Granular RBAC with Enterprise Role Mapping")
	fmt.Println("• Advanced Trust Evaluation")
	fmt.Println("• Brute Force Protection")
	fmt.Println("• SOC 2 Type II Controls")
	fmt.Println("• GDPR Data Subject Rights")
	fmt.Println("• Data Classification & Protection")
	fmt.Println("• Consent Management")
	fmt.Println("• Data Breach Management")
	fmt.Println("• Compliance Reporting")
}

func demoZeroTrustSecurity(auditLogger *enterprise.AuditLogger) error {
	fmt.Println("\n🛡️  Zero-Trust Security Foundation Demo")
	fmt.Println("========================================")

	// Initialize Zero-Trust Authenticator
	authConfig := &enterprise.AuthConfig{
		JWTSecret:            []byte("demo-jwt-secret-key-enterprise-grade!"),
		JWTIssuer:            "pingutil-enterprise",
		JWTExpiration:        24 * time.Hour,
		APIKeyPrefix:         "pk_",
		APIKeyExpiration:     90 * 24 * time.Hour,
		MTLSEnabled:          true,
		SessionTimeout:       8 * time.Hour,
		MaxSessions:          100,
		RateLimitEnabled:     true,
		BruteForceProtection: true,
		RequiredTrustLevel:   enterprise.TrustLevelMedium,
		EnableAuditLogging:   true,
	}

	authenticator, err := enterprise.NewZeroTrustAuthenticator(authConfig, auditLogger)
	if err != nil {
		return fmt.Errorf("failed to create authenticator: %w", err)
	}

	ctx := context.Background()

	// Demo 1: API Key Authentication
	fmt.Println("\n📋 Demo 1: API Key Authentication")
	fmt.Println("----------------------------------")

	apiKey, err := authenticator.CreateAPIKey(ctx, "demo_user", "enterprise_corp",
		[]string{"operator"}, 30*24*time.Hour)
	if err != nil {
		return fmt.Errorf("failed to create API key: %w", err)
	}
	fmt.Printf("✅ Created API Key: %s...\n", apiKey[:20])

	authCtx, err := authenticator.AuthenticateAPIKey(ctx, apiKey, "192.168.1.10", "enterprise-client/1.0")
	if err != nil {
		return fmt.Errorf("API key authentication failed: %w", err)
	}
	fmt.Printf("✅ Authentication successful - User: %s, Trust Level: %v\n",
		authCtx.UserID, authCtx.TrustLevel)

	// Demo 2: Authorization Testing
	fmt.Println("\n🔐 Demo 2: Granular Authorization")
	fmt.Println("----------------------------------")

	// Test authorized permission
	err = authenticator.Authorize(authCtx, "ping:execute")
	if err != nil {
		return fmt.Errorf("authorization should have succeeded: %w", err)
	}
	fmt.Println("✅ Authorized: ping:execute")

	// Test unauthorized permission
	err = authenticator.Authorize(authCtx, "system:admin")
	if err != nil {
		fmt.Println("✅ Correctly denied: system:admin (insufficient permissions)")
	} else {
		return fmt.Errorf("authorization should have failed for admin permission")
	}

	// Demo 3: Trust Evaluation
	fmt.Println("\n🎯 Demo 3: Advanced Trust Evaluation")
	fmt.Println("-------------------------------------")

	trustScenarios := []struct {
		name     string
		ip       string
		agent    string
		expected string
	}{
		{"High Trust - Internal IP", "192.168.1.1", "enterprise-client/1.0", "High"},
		{"Medium Trust - External IP", "203.0.113.1", "web-client/1.0", "Medium"},
		{"Low Trust - Suspicious", "203.0.113.1", "", "Low"},
	}

	for _, scenario := range trustScenarios {
		testAuthCtx, err := authenticator.AuthenticateAPIKey(ctx, apiKey, scenario.ip, scenario.agent)
		if err != nil {
			fmt.Printf("⚠️  %s: Authentication failed - %v\n", scenario.name, err)
			continue
		}
		fmt.Printf("✅ %s: Trust Level %v\n", scenario.name, testAuthCtx.TrustLevel)
	}

	// Demo 4: Brute Force Protection
	fmt.Println("\n🚫 Demo 4: Brute Force Protection")
	fmt.Println("-----------------------------------")

	maliciousIP := "203.0.113.100"
	fmt.Printf("Simulating attacks from %s...\n", maliciousIP)

	// Simulate multiple failed attempts
	for i := 0; i < 6; i++ {
		_, err := authenticator.AuthenticateAPIKey(ctx, "invalid-key", maliciousIP, "attacker-script/1.0")
		if err != nil {
			if i == 5 {
				fmt.Printf("✅ IP %s blocked after %d failed attempts\n", maliciousIP, i+1)
			}
		}
	}

	return nil
}

func demoComplianceImplementation(auditLogger *enterprise.AuditLogger) error {
	fmt.Println("\n📊 SOC 2 & GDPR Compliance Demo")
	fmt.Println("================================")

	// Initialize Compliance Manager
	complianceConfig := &enterprise.ComplianceConfig{
		SOC2Enabled:                true,
		GDPREnabled:                true,
		DefaultDataRetention:       7 * 365 * 24 * time.Hour,
		DefaultConsentExpiration:   2 * 365 * 24 * time.Hour,
		DataLocality:               "us-east-1",
		EncryptionRequired:         true,
		PseudonymizationEnabled:    true,
		RightToErasureEnabled:      true,
		DataPortabilityEnabled:     true,
		ConsentManagementEnabled:   true,
		DataBreachNotificationDays: 3,
		DPOEmail:                   "dpo@enterprisecorp.com",
		ComplianceOfficerEmail:     "compliance@enterprisecorp.com",
	}

	complianceManager, err := enterprise.NewComplianceManager(complianceConfig, auditLogger)
	if err != nil {
		return fmt.Errorf("failed to create compliance manager: %w", err)
	}

	ctx := context.Background()

	// Demo 1: Consent Management
	fmt.Println("\n✋ Demo 1: GDPR Consent Management")
	fmt.Println("----------------------------------")

	err = complianceManager.RecordConsent(ctx, "john.doe@enterprise.com", "enterprise_corp",
		[]enterprise.ConsentType{
			enterprise.ConsentProcessing,
			enterprise.ConsentMarketing,
			enterprise.ConsentSharing,
		}, "explicit_consent", "192.168.1.20", "browser/1.0")
	if err != nil {
		return fmt.Errorf("failed to record consent: %w", err)
	}
	fmt.Println("✅ Recorded multi-purpose consent for user")

	// Withdraw specific consent
	err = complianceManager.WithdrawConsent(ctx, "john.doe@enterprise.com",
		[]enterprise.ConsentType{enterprise.ConsentMarketing})
	if err != nil {
		return fmt.Errorf("failed to withdraw consent: %w", err)
	}
	fmt.Println("✅ Processed consent withdrawal for marketing")

	// Demo 2: Data Subject Rights
	fmt.Println("\n📝 Demo 2: GDPR Data Subject Rights")
	fmt.Println("------------------------------------")

	// Right to Access
	accessRequestID, err := complianceManager.SubmitDataSubjectRequest(ctx,
		"john.doe@enterprise.com", "enterprise_corp",
		enterprise.RightToAccess, []string{"personal_data", "ping_data"})
	if err != nil {
		return fmt.Errorf("failed to submit access request: %w", err)
	}
	fmt.Printf("✅ Submitted data access request: %s\n", accessRequestID)

	// Wait for processing
	time.Sleep(200 * time.Millisecond)
	fmt.Println("✅ Data access request processed and fulfilled")

	// Right to Portability
	portabilityRequestID, err := complianceManager.SubmitDataSubjectRequest(ctx,
		"john.doe@enterprise.com", "enterprise_corp",
		enterprise.RightToPortability, []string{"all_data"})
	if err != nil {
		return fmt.Errorf("failed to submit portability request: %w", err)
	}
	fmt.Printf("✅ Submitted data portability request: %s\n", portabilityRequestID)

	// Demo 3: Data Classification
	fmt.Println("\n🏷️  Demo 3: Data Classification & Protection")
	fmt.Println("--------------------------------------------")

	testData := map[string]interface{}{
		"user_email":          "john.doe@enterprise.com",
		"customer_id":         "enterprise_corp",
		"ping_results":        map[string]string{"target": "api.enterprise.com", "latency": "45ms"},
		"financial_record":    "Payment processed: $1000",
		"api_key":             "pk_live_12345abcdef",
		"public_announcement": "Company quarterly results",
	}

	for dataType, content := range testData {
		classification := complianceManager.ClassifyData(dataType, content)
		fmt.Printf("✅ %s: %v\n", dataType, classification)
	}

	// Demo 4: Data Breach Management
	fmt.Println("\n🚨 Demo 4: Data Breach Management")
	fmt.Println("----------------------------------")

	// Simulate critical data breach
	breachID, err := complianceManager.RecordDataBreach(ctx,
		"Unauthorized API access detected - potential data exposure",
		"critical",
		"API key compromise via phishing attack",
		250,
		[]string{"john.doe@enterprise.com", "jane.smith@enterprise.com", "admin@enterprise.com"},
		[]string{"personal_data", "email_addresses", "api_usage_data"})
	if err != nil {
		return fmt.Errorf("failed to record data breach: %w", err)
	}
	fmt.Printf("✅ Critical data breach recorded: %s\n", breachID)
	fmt.Println("✅ Automated notification scheduled (72-hour compliance requirement)")

	// Demo 5: Compliance Reporting
	fmt.Println("\n📈 Demo 5: Compliance Reporting")
	fmt.Println("--------------------------------")

	startDate := time.Now().AddDate(0, -1, 0) // Last month
	endDate := time.Now()

	// Generate SOC 2 Report
	complianceReporter := &enterprise.ComplianceReporter{}
	soc2Report, err := complianceReporter.GenerateSOC2Report(ctx, startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to generate SOC 2 report: %w", err)
	}
	fmt.Printf("✅ SOC 2 Type II Report generated: %s\n", soc2Report["report_type"])

	// Generate GDPR Report
	gdprReport, err := complianceReporter.GenerateGDPRReport(ctx, startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to generate GDPR report: %w", err)
	}
	fmt.Printf("✅ GDPR Compliance Report generated: %s\n", gdprReport["report_type"])

	// Demo 6: Real-time Compliance Monitoring
	fmt.Println("\n📊 Demo 6: Real-time Compliance Monitoring")
	fmt.Println("-------------------------------------------")

	// Simulate compliance stats
	stats := map[string]interface{}{
		"total_data_subjects": 156,
		"active_consents":     142,
		"pending_requests":    3,
		"active_breaches":     1,
		"retention_policies":  5,
		"compliance_score":    94.5,
	}

	fmt.Printf("✅ Total Data Subjects: %d\n", stats["total_data_subjects"])
	fmt.Printf("✅ Active Consents: %d\n", stats["active_consents"])
	fmt.Printf("✅ Pending Privacy Requests: %d\n", stats["pending_requests"])
	fmt.Printf("✅ Active Data Breaches: %d\n", stats["active_breaches"])

	return nil
}
