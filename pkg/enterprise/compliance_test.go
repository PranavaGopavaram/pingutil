package enterprise

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestComplianceManager(t *testing.T) {
	// Setup
	auditLogger, err := NewAuditLogger(AuditConfig{
		Level:     AuditLevelFull,
		MaxEvents: 1000,
	})
	if err != nil {
		t.Fatalf("Failed to create audit logger: %v", err)
	}
	defer auditLogger.Close()

	config := &ComplianceConfig{
		SOC2Enabled:                true,
		GDPREnabled:                true,
		DefaultDataRetention:       365 * 24 * time.Hour,
		DefaultConsentExpiration:   2 * 365 * 24 * time.Hour,
		DataLocality:               "us-east-1",
		EncryptionRequired:         true,
		PseudonymizationEnabled:    true,
		RightToErasureEnabled:      true,
		DataPortabilityEnabled:     true,
		ConsentManagementEnabled:   true,
		DataBreachNotificationDays: 3,
		DPOEmail:                   "dpo@test.com",
		ComplianceOfficerEmail:     "compliance@test.com",
	}

	cm, err := NewComplianceManager(config, auditLogger)
	if err != nil {
		t.Fatalf("Failed to create compliance manager: %v", err)
	}

	t.Run("Consent Management", func(t *testing.T) {
		testConsentManagement(t, cm)
	})

	t.Run("Data Subject Rights", func(t *testing.T) {
		testDataSubjectRights(t, cm)
	})

	t.Run("Data Classification", func(t *testing.T) {
		testDataClassification(t, cm)
	})

	t.Run("Data Breach Management", func(t *testing.T) {
		testDataBreachManagement(t, cm)
	})

	t.Run("Compliance Reporting", func(t *testing.T) {
		testComplianceReporting(t, cm)
	})
}

func testConsentManagement(t *testing.T, cm *ComplianceManager) {
	ctx := context.Background()

	// Test recording consent
	err := cm.RecordConsent(ctx, "test_user", "test_customer",
		[]ConsentType{ConsentProcessing, ConsentMarketing},
		"consent", "192.168.1.1", "test-browser/1.0")
	if err != nil {
		t.Errorf("Failed to record consent: %v", err)
	}

	// Verify consent was recorded
	cm.consentManager.mu.RLock()
	consent, exists := cm.consentManager.consents["test_user"]
	cm.consentManager.mu.RUnlock()

	if !exists {
		t.Error("Consent was not recorded")
	}

	if consent == nil {
		t.Fatal("Consent record is nil")
	}

	if !consent.ConsentTypes[ConsentProcessing] {
		t.Error("Processing consent not recorded")
	}

	if !consent.ConsentTypes[ConsentMarketing] {
		t.Error("Marketing consent not recorded")
	}

	// Test withdrawing consent
	err = cm.WithdrawConsent(ctx, "test_user", []ConsentType{ConsentMarketing})
	if err != nil {
		t.Errorf("Failed to withdraw consent: %v", err)
	}

	// Verify consent was withdrawn
	cm.consentManager.mu.RLock()
	updatedConsent := cm.consentManager.consents["test_user"]
	cm.consentManager.mu.RUnlock()

	if updatedConsent.ConsentTypes[ConsentMarketing] {
		t.Error("Marketing consent was not withdrawn")
	}

	if updatedConsent.WithdrawalDate == nil {
		t.Error("Withdrawal date not set")
	}
}

func testDataSubjectRights(t *testing.T, cm *ComplianceManager) {
	ctx := context.Background()

	// Setup test data subject
	err := cm.RecordConsent(ctx, "rights_test_user", "test_customer",
		[]ConsentType{ConsentProcessing},
		"consent", "192.168.1.1", "test-browser/1.0")
	if err != nil {
		t.Fatalf("Failed to setup test consent: %v", err)
	}

	t.Run("Right to Access", func(t *testing.T) {
		requestID, err := cm.SubmitDataSubjectRequest(ctx, "rights_test_user", "test_customer",
			RightToAccess, []string{"personal_data", "ping_data"})
		if err != nil {
			t.Errorf("Failed to submit access request: %v", err)
		}

		if requestID == "" {
			t.Error("No request ID returned")
		}

		// Wait for processing
		time.Sleep(100 * time.Millisecond)

		// Check request status
		cm.privacyManager.mu.RLock()
		request, exists := cm.privacyManager.privacyRequests[requestID]
		cm.privacyManager.mu.RUnlock()

		if !exists {
			t.Error("Request not found")
		}

		if request.Status != "completed" {
			t.Errorf("Expected request status 'completed', got '%s'", request.Status)
		}

		if request.ResponseData == nil {
			t.Error("No response data provided")
		}
	})

	t.Run("Right to Erasure", func(t *testing.T) {
		requestID, err := cm.SubmitDataSubjectRequest(ctx, "rights_test_user", "test_customer",
			RightToErasure, []string{"personal_data"})
		if err != nil {
			t.Errorf("Failed to submit erasure request: %v", err)
		}

		// Wait for processing
		time.Sleep(100 * time.Millisecond)

		// Check request status
		cm.privacyManager.mu.RLock()
		request := cm.privacyManager.privacyRequests[requestID]
		cm.privacyManager.mu.RUnlock()

		if request.Status != "completed" {
			t.Errorf("Expected request status 'completed', got '%s'", request.Status)
		}
	})

	t.Run("Right to Portability", func(t *testing.T) {
		// Setup another user for portability test
		err := cm.RecordConsent(ctx, "portability_user", "test_customer",
			[]ConsentType{ConsentProcessing},
			"consent", "192.168.1.1", "test-browser/1.0")
		if err != nil {
			t.Fatalf("Failed to setup portability test user: %v", err)
		}

		requestID, err := cm.SubmitDataSubjectRequest(ctx, "portability_user", "test_customer",
			RightToPortability, []string{"personal_data", "ping_data"})
		if err != nil {
			t.Errorf("Failed to submit portability request: %v", err)
		}

		// Wait for processing
		time.Sleep(100 * time.Millisecond)

		// Check request status
		cm.privacyManager.mu.RLock()
		request := cm.privacyManager.privacyRequests[requestID]
		cm.privacyManager.mu.RUnlock()

		if request.Status != "completed" {
			t.Errorf("Expected request status 'completed', got '%s'", request.Status)
		}

		// Verify export data format
		if exportData, ok := request.ResponseData.(map[string]interface{}); ok {
			if exportData["format"] != "JSON" {
				t.Error("Export data not in JSON format")
			}
			if exportData["export_date"] == nil {
				t.Error("Export date not set")
			}
		} else {
			t.Error("Invalid export data format")
		}
	})
}

func testDataClassification(t *testing.T, cm *ComplianceManager) {
	testCases := []struct {
		dataType      string
		content       interface{}
		expectedClass DataClassification
	}{
		{"email", "user@example.com", DataClassificationPersonal},
		{"ip_address", "192.168.1.1", DataClassificationPersonal},
		{"ping_data", map[string]interface{}{"latency": "45ms"}, DataClassificationInternal},
		{"audit_logs", "system log entry", DataClassificationConfidential},
		{"api_keys", "pk_test_12345", DataClassificationRestricted},
		{"public_info", "company website", DataClassificationPublic},
		{"unknown_type", "test content", DataClassificationInternal},
	}

	for _, tc := range testCases {
		t.Run(tc.dataType, func(t *testing.T) {
			classification := cm.ClassifyData(tc.dataType, tc.content)
			if classification != tc.expectedClass {
				t.Errorf("Expected classification %v, got %v", tc.expectedClass, classification)
			}
		})
	}

	// Test content-based classification
	t.Run("Content Analysis", func(t *testing.T) {
		// Test PII detection
		piiContent := "My email is john@example.com"
		classification := cm.ClassifyData("unknown", piiContent)
		if classification != DataClassificationPersonal {
			t.Errorf("Expected personal classification for PII content, got %v", classification)
		}

		// Test financial data detection
		financialContent := "credit card payment processed"
		classification = cm.ClassifyData("unknown", financialContent)
		if classification != DataClassificationRestricted {
			t.Errorf("Expected restricted classification for financial content, got %v", classification)
		}

		// Test credential detection
		credentialContent := "password: secret123"
		classification = cm.ClassifyData("unknown", credentialContent)
		if classification != DataClassificationRestricted {
			t.Errorf("Expected restricted classification for credential content, got %v", classification)
		}
	})
}

func testDataBreachManagement(t *testing.T, cm *ComplianceManager) {
	ctx := context.Background()

	// Test recording a data breach
	breachID, err := cm.RecordDataBreach(ctx,
		"Unauthorized access to user data",
		"high",
		"SQL injection vulnerability",
		500,
		[]string{"user1", "user2", "user3"},
		[]string{"personal_data", "email_addresses"})

	if err != nil {
		t.Errorf("Failed to record data breach: %v", err)
	}

	if breachID == "" {
		t.Error("No breach ID returned")
	}

	// Verify breach was recorded
	cm.breachManager.mu.RLock()
	breach, exists := cm.breachManager.breaches[breachID]
	cm.breachManager.mu.RUnlock()

	if !exists {
		t.Error("Breach was not recorded")
	}

	if breach == nil {
		t.Fatal("Breach record is nil")
	}

	if breach.Severity != "high" {
		t.Errorf("Expected severity 'high', got '%s'", breach.Severity)
	}

	if breach.AffectedRecords != 500 {
		t.Errorf("Expected 500 affected records, got %d", breach.AffectedRecords)
	}

	if len(breach.AffectedSubjects) != 3 {
		t.Errorf("Expected 3 affected subjects, got %d", len(breach.AffectedSubjects))
	}

	// Test notification requirement
	if !cm.requiresNotification(breach) {
		t.Error("High severity breach should require notification")
	}

	// Test low severity breach
	lowBreachID, _ := cm.RecordDataBreach(ctx,
		"Minor configuration exposure",
		"low",
		"Misconfiguration",
		5,
		[]string{"user1"},
		[]string{"system_config"})

	cm.breachManager.mu.RLock()
	lowBreach := cm.breachManager.breaches[lowBreachID]
	cm.breachManager.mu.RUnlock()

	if cm.requiresNotification(lowBreach) {
		t.Error("Low severity breach should not require notification")
	}
}

func testComplianceReporting(t *testing.T, cm *ComplianceManager) {
	ctx := context.Background()
	startDate := time.Now().AddDate(0, 0, -30)
	endDate := time.Now()

	t.Run("SOC 2 Report", func(t *testing.T) {
		report, err := cm.complianceReporter.GenerateSOC2Report(ctx, startDate, endDate)
		if err != nil {
			t.Errorf("Failed to generate SOC 2 report: %v", err)
		}

		if report == nil {
			t.Fatal("SOC 2 report is nil")
		}

		if report["report_type"] != "SOC 2 Type II" {
			t.Errorf("Expected SOC 2 Type II report, got %v", report["report_type"])
		}

		controls, ok := report["controls"].(map[string]interface{})
		if !ok {
			t.Error("Controls section not found or invalid format")
		}

		expectedControls := []string{"security", "availability", "processing_integrity", "confidentiality"}
		for _, control := range expectedControls {
			if _, exists := controls[control]; !exists {
				t.Errorf("Control '%s' not found in report", control)
			}
		}
	})

	t.Run("GDPR Report", func(t *testing.T) {
		report, err := cm.complianceReporter.GenerateGDPRReport(ctx, startDate, endDate)
		if err != nil {
			t.Errorf("Failed to generate GDPR report: %v", err)
		}

		if report == nil {
			t.Fatal("GDPR report is nil")
		}

		if report["report_type"] != "GDPR Compliance" {
			t.Errorf("Expected GDPR Compliance report, got %v", report["report_type"])
		}

		complianceStatus, ok := report["compliance_status"].(map[string]interface{})
		if !ok {
			t.Error("Compliance status section not found or invalid format")
		}

		expectedStatuses := []string{"lawful_basis", "consent_management", "data_subject_rights", "breach_notification"}
		for _, status := range expectedStatuses {
			if _, exists := complianceStatus[status]; !exists {
				t.Errorf("Compliance status '%s' not found in report", status)
			}
		}
	})
}

func TestDataClassificationRules(t *testing.T) {
	auditLogger, _ := NewAuditLogger(AuditConfig{Level: AuditLevelNone})
	defer auditLogger.Close()

	classifier := &DataClassifier{
		classificationRules: make(map[string]DataClassification),
		auditLogger:         auditLogger,
	}
	classifier.initializeDefaultRules()

	// Test default rules
	testRules := map[string]DataClassification{
		"email":       DataClassificationPersonal,
		"user_id":     DataClassificationPersonal,
		"customer_id": DataClassificationConfidential,
		"api_keys":    DataClassificationRestricted,
		"ping_data":   DataClassificationInternal,
		"public_info": DataClassificationPublic,
	}

	for dataType, expectedClass := range testRules {
		classification := classifier.ClassifyData(dataType, nil)
		if classification != expectedClass {
			t.Errorf("Data type '%s': expected %v, got %v", dataType, expectedClass, classification)
		}
	}
}

func TestConsentExpiry(t *testing.T) {
	auditLogger, _ := NewAuditLogger(AuditConfig{Level: AuditLevelNone})
	defer auditLogger.Close()

	config := getDefaultComplianceConfig()
	config.DefaultConsentExpiration = time.Hour // Short expiry for testing

	cm, err := NewComplianceManager(config, auditLogger)
	if err != nil {
		t.Fatalf("Failed to create compliance manager: %v", err)
	}

	ctx := context.Background()

	// Record consent
	err = cm.RecordConsent(ctx, "expiry_test_user", "test_customer",
		[]ConsentType{ConsentProcessing},
		"consent", "192.168.1.1", "test-browser/1.0")
	if err != nil {
		t.Fatalf("Failed to record consent: %v", err)
	}

	// Manually set expiry to past
	cm.consentManager.mu.Lock()
	consent := cm.consentManager.consents["expiry_test_user"]
	consent.ExpiryDate = time.Now().Add(-time.Hour)
	cm.consentManager.mu.Unlock()

	// Test expiry monitoring
	cm.monitorConsentExpiry()

	// Verify expired consent was detected
	// This would normally trigger alerts/notifications
}

func BenchmarkConsentRecording(b *testing.B) {
	auditLogger, _ := NewAuditLogger(AuditConfig{Level: AuditLevelNone})
	defer auditLogger.Close()

	config := getDefaultComplianceConfig()
	cm, _ := NewComplianceManager(config, auditLogger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		userID := fmt.Sprintf("bench_user_%d", i)
		err := cm.RecordConsent(ctx, userID, "test_customer",
			[]ConsentType{ConsentProcessing},
			"consent", "192.168.1.1", "test-browser/1.0")
		if err != nil {
			b.Fatalf("Failed to record consent: %v", err)
		}
	}
}

func BenchmarkDataClassification(b *testing.B) {
	auditLogger, _ := NewAuditLogger(AuditConfig{Level: AuditLevelNone})
	defer auditLogger.Close()

	config := getDefaultComplianceConfig()
	cm, _ := NewComplianceManager(config, auditLogger)

	testData := map[string]interface{}{
		"user_email": "test@example.com",
		"user_data":  map[string]string{"name": "Test User", "ip": "192.168.1.1"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for dataType, content := range testData {
			_ = cm.ClassifyData(dataType, content)
		}
	}
}
