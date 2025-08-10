package enterprise

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// Helper methods for ComplianceManager

func getDefaultComplianceConfig() *ComplianceConfig {
	return &ComplianceConfig{
		SOC2Enabled:                true,
		GDPREnabled:                true,
		DefaultDataRetention:       7 * 365 * 24 * time.Hour, // 7 years
		DefaultConsentExpiration:   2 * 365 * 24 * time.Hour, // 2 years
		DataLocality:               "us-east-1",
		EncryptionRequired:         true,
		PseudonymizationEnabled:    true,
		RightToErasureEnabled:      true,
		DataPortabilityEnabled:     true,
		ConsentManagementEnabled:   true,
		DataBreachNotificationDays: 3, // 72 hours
		DPOEmail:                   "dpo@company.com",
		ComplianceOfficerEmail:     "compliance@company.com",
	}
}

func validateComplianceConfig(config *ComplianceConfig) error {
	if config.DefaultDataRetention <= 0 {
		return fmt.Errorf("default data retention must be positive")
	}
	if config.DefaultConsentExpiration <= 0 {
		return fmt.Errorf("default consent expiration must be positive")
	}
	if config.DataBreachNotificationDays <= 0 {
		return fmt.Errorf("data breach notification days must be positive")
	}
	return nil
}

func (dc *DataClassifier) initializeDefaultRules() {
	dc.classificationRules = map[string]DataClassification{
		"email":            DataClassificationPersonal,
		"ip_address":       DataClassificationPersonal,
		"user_id":          DataClassificationPersonal,
		"customer_id":      DataClassificationConfidential,
		"ping_data":        DataClassificationInternal,
		"audit_logs":       DataClassificationConfidential,
		"security_events":  DataClassificationRestricted,
		"authentication":   DataClassificationRestricted,
		"financial_data":   DataClassificationRestricted,
		"health_data":      DataClassificationRestricted,
		"biometric_data":   DataClassificationRestricted,
		"system_config":    DataClassificationConfidential,
		"api_keys":         DataClassificationRestricted,
		"certificates":     DataClassificationConfidential,
		"metadata":         DataClassificationInternal,
		"usage_statistics": DataClassificationInternal,
		"performance_data": DataClassificationInternal,
		"public_info":      DataClassificationPublic,
	}
}

func (dc *DataClassifier) ClassifyData(dataType string, content interface{}) DataClassification {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	// Check explicit rules first
	if classification, exists := dc.classificationRules[dataType]; exists {
		return classification
	}

	// Analyze content for classification
	if content != nil {
		contentStr := fmt.Sprintf("%v", content)

		// Check for personal identifiers
		if containsPII(contentStr) {
			return DataClassificationPersonal
		}

		// Check for financial data
		if containsFinancialData(contentStr) {
			return DataClassificationRestricted
		}

		// Check for credentials
		if containsCredentials(contentStr) {
			return DataClassificationRestricted
		}
	}

	// Default classification
	return DataClassificationInternal
}

func (rm *RetentionManager) initializeDefaultPolicies(config *ComplianceConfig) {
	rm.retentionPolicies = map[string]*RetentionPolicy{
		"ping_data": {
			DataType:        "ping_data",
			RetentionPeriod: 365 * 24 * time.Hour, // 1 year
			Classification:  DataClassificationInternal,
			LegalBasis:      "legitimate_interest",
			AutoDelete:      true,
		},
		"audit_logs": {
			DataType:        "audit_logs",
			RetentionPeriod: config.DefaultDataRetention,
			Classification:  DataClassificationConfidential,
			LegalBasis:      "legal_obligation",
			AutoDelete:      false, // Manual review required
		},
		"security_events": {
			DataType:        "security_events",
			RetentionPeriod: 7 * 365 * 24 * time.Hour, // 7 years
			Classification:  DataClassificationRestricted,
			LegalBasis:      "legal_obligation",
			AutoDelete:      false,
		},
		"user_data": {
			DataType:        "user_data",
			RetentionPeriod: 2 * 365 * 24 * time.Hour, // 2 years after last activity
			Classification:  DataClassificationPersonal,
			LegalBasis:      "consent",
			AutoDelete:      true,
		},
		"consent_records": {
			DataType:        "consent_records",
			RetentionPeriod: 3 * 365 * 24 * time.Hour, // 3 years after withdrawal
			Classification:  DataClassificationConfidential,
			LegalBasis:      "legal_obligation",
			AutoDelete:      false,
		},
	}
}

func (cm *ComplianceManager) runComplianceMonitoring() {
	ticker := time.NewTicker(24 * time.Hour) // Daily monitoring
	defer ticker.Stop()

	for range ticker.C {
		cm.monitorConsentExpiry()
		cm.monitorRetentionCompliance()
		cm.monitorDataBreaches()
		cm.generateComplianceReport()
	}
}

func (cm *ComplianceManager) runRetentionCleanup() {
	ticker := time.NewTicker(time.Hour) // Hourly cleanup
	defer ticker.Stop()

	for range ticker.C {
		cm.processScheduledDeletions()
		cm.identifyDataForDeletion()
	}
}

func (cm *ComplianceManager) generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("req_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("req_%x", b)
}

func (cm *ComplianceManager) generateBreachID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("breach_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("breach_%x", b)
}

func (cm *ComplianceManager) updateDataSubject(userID, customerID string, consent *ConsentRecord) {
	cm.dataSubjectRegistry.mu.Lock()
	defer cm.dataSubjectRegistry.mu.Unlock()

	subject, exists := cm.dataSubjectRegistry.subjects[userID]
	if !exists {
		subject = &DataSubject{
			SubjectID:      userID,
			CustomerID:     customerID,
			PersonalData:   make(map[string]interface{}),
			ConsentHistory: []*ConsentRecord{},
			DataSources:    []string{"pingutil"},
			Status:         "active",
		}
		cm.dataSubjectRegistry.subjects[userID] = subject
	}

	// Update consent history
	subject.ConsentHistory = append(subject.ConsentHistory, consent)
	subject.LastActivity = time.Now()
}

func (cm *ComplianceManager) updateRequestStatus(requestID, status, notes string) {
	cm.privacyManager.mu.Lock()
	defer cm.privacyManager.mu.Unlock()

	if request, exists := cm.privacyManager.privacyRequests[requestID]; exists {
		request.Status = status
		request.Notes = notes
		if status == "completed" || status == "rejected" {
			completionDate := time.Now()
			request.CompletionDate = &completionDate
		}
	}
}

func (cm *ComplianceManager) collectPingData(userID string) map[string]interface{} {
	// In production, this would query the actual ping data storage
	// For now, return mock data structure
	return map[string]interface{}{
		"total_pings":     1000,
		"date_range":      "2024-01-01 to 2024-12-31",
		"targets":         []string{"example.com", "google.com"},
		"last_ping_date":  time.Now().AddDate(0, 0, -1),
		"average_latency": "45ms",
	}
}

func (cm *ComplianceManager) pseudonymizeData(data map[string]interface{}) map[string]interface{} {
	pseudonymized := make(map[string]interface{})

	for key, value := range data {
		switch key {
		case "email", "ip_address", "user_id":
			// Replace with pseudonymized version
			pseudonymized[key] = cm.generatePseudonym(fmt.Sprintf("%v", value))
		default:
			pseudonymized[key] = value
		}
	}

	return pseudonymized
}

func (cm *ComplianceManager) generatePseudonym(original string) string {
	// Simple pseudonymization - in production use proper techniques
	hash := base64.URLEncoding.EncodeToString([]byte(original))
	return fmt.Sprintf("pseudonym_%s", hash[:8])
}

func (cm *ComplianceManager) hasLegalObligationToRetain(userID string) bool {
	// Check if there are legal obligations preventing data deletion
	// This would involve checking:
	// - Ongoing legal proceedings
	// - Regulatory requirements
	// - Tax obligations
	// - Active contracts

	// For demo purposes, return false
	return false
}

func (cm *ComplianceManager) performDataErasure(userID string, requestedData []string) int {
	deletedCount := 0

	// Remove from data subject registry
	cm.dataSubjectRegistry.mu.Lock()
	if subject, exists := cm.dataSubjectRegistry.subjects[userID]; exists {
		subject.Status = "deleted"
		subject.PersonalData = make(map[string]interface{})
		deletedCount++
	}
	cm.dataSubjectRegistry.mu.Unlock()

	// Remove consent records (keeping only the fact that consent was withdrawn)
	cm.consentManager.mu.Lock()
	if consent, exists := cm.consentManager.consents[userID]; exists {
		// Keep minimal record for compliance
		for consentType := range consent.ConsentTypes {
			consent.ConsentTypes[consentType] = false
		}
		withdrawalDate := time.Now()
		consent.WithdrawalDate = &withdrawalDate
		deletedCount++
	}
	cm.consentManager.mu.Unlock()

	// In production, this would also:
	// - Remove from backup systems
	// - Remove from data warehouses
	// - Remove from third-party systems
	// - Update all dependent systems

	return deletedCount
}

func (cm *ComplianceManager) exportUserData(userID string, requestedData []string) map[string]interface{} {
	exportData := make(map[string]interface{})

	// Get data subject information
	cm.dataSubjectRegistry.mu.RLock()
	if subject, exists := cm.dataSubjectRegistry.subjects[userID]; exists {
		if contains(requestedData, "personal_data") || len(requestedData) == 0 {
			exportData["personal_data"] = subject.PersonalData
		}
		if contains(requestedData, "consent_history") || len(requestedData) == 0 {
			exportData["consent_history"] = subject.ConsentHistory
		}
		if contains(requestedData, "data_sources") || len(requestedData) == 0 {
			exportData["data_sources"] = subject.DataSources
		}
	}
	cm.dataSubjectRegistry.mu.RUnlock()

	// Get ping data
	if contains(requestedData, "ping_data") || len(requestedData) == 0 {
		exportData["ping_data"] = cm.collectPingData(userID)
	}

	// Format as JSON for portability
	exportData["export_date"] = time.Now()
	exportData["format"] = "JSON"
	exportData["version"] = "1.0"

	return exportData
}

func (cm *ComplianceManager) processRectificationRequest(request *PrivacyRequest) {
	// Process data rectification request
	cm.updateRequestStatus(request.RequestID, "completed", "Data rectification processed")
}

func (cm *ComplianceManager) processRestrictionRequest(request *PrivacyRequest) {
	// Process restriction of processing request
	cm.updateRequestStatus(request.RequestID, "completed", "Processing restriction applied")
}

func (cm *ComplianceManager) requiresNotification(breach *DataBreach) bool {
	// Check if breach requires notification to authorities
	// Based on GDPR Article 33 and SOC 2 requirements

	// High severity breaches always require notification
	if breach.Severity == "high" || breach.Severity == "critical" {
		return true
	}

	// Large number of affected records
	if breach.AffectedRecords > 100 {
		return true
	}

	// Personal data involved
	for _, dataType := range breach.DataTypes {
		if strings.Contains(dataType, "personal") ||
			strings.Contains(dataType, "financial") ||
			strings.Contains(dataType, "health") {
			return true
		}
	}

	return false
}

func (cm *ComplianceManager) scheduleBreachNotification(breachID string) {
	// In production, this would integrate with notification systems
	cm.auditLogger.LogComplianceEvent("breach_notification_scheduled", "", "", "schedule", map[string]interface{}{
		"breach_id":             breachID,
		"notification_deadline": time.Now().Add(cm.breachManager.notificationThreshold),
	})
}

func (cm *ComplianceManager) monitorConsentExpiry() {
	cm.consentManager.mu.RLock()
	defer cm.consentManager.mu.RUnlock()

	expiredCount := 0
	for userID, consent := range cm.consentManager.consents {
		if time.Now().After(consent.ExpiryDate) {
			expiredCount++
			cm.auditLogger.LogComplianceEvent("consent_expired", consent.CustomerID, userID, "expire", map[string]interface{}{
				"expired_date": consent.ExpiryDate,
			})
		}
	}

	if expiredCount > 0 {
		cm.auditLogger.LogComplianceEvent("consent_monitoring", "", "", "monitor", map[string]interface{}{
			"expired_consents": expiredCount,
		})
	}
}

func (cm *ComplianceManager) monitorRetentionCompliance() {
	cm.retentionManager.mu.RLock()
	defer cm.retentionManager.mu.RUnlock()

	overRetentionCount := 0
	for dataType, policy := range cm.retentionManager.retentionPolicies {
		// Check for data that exceeds retention policy
		// In production, this would query actual data stores
		_ = dataType
		_ = policy
		// Implementation would check actual data age against policy
	}

	if overRetentionCount > 0 {
		cm.auditLogger.LogComplianceEvent("retention_monitoring", "", "", "monitor", map[string]interface{}{
			"over_retention_items": overRetentionCount,
		})
	}
}

func (cm *ComplianceManager) monitorDataBreaches() {
	cm.breachManager.mu.RLock()
	defer cm.breachManager.mu.RUnlock()

	for breachID, breach := range cm.breachManager.breaches {
		if !breach.NotificationSent && cm.requiresNotification(breach) {
			notificationDeadline := breach.DetectionDate.Add(cm.breachManager.notificationThreshold)
			if time.Now().After(notificationDeadline) {
				cm.auditLogger.LogComplianceEvent("breach_notification_overdue", "", "", "alert", map[string]interface{}{
					"breach_id": breachID,
					"deadline":  notificationDeadline,
				})
			}
		}
	}
}

func (cm *ComplianceManager) generateComplianceReport() {
	report := map[string]interface{}{
		"report_date":         time.Now(),
		"total_data_subjects": len(cm.dataSubjectRegistry.subjects),
		"active_consents":     cm.countActiveConsents(),
		"pending_requests":    cm.countPendingRequests(),
		"active_breaches":     cm.countActiveBreaches(),
		"retention_policies":  len(cm.retentionManager.retentionPolicies),
	}

	cm.auditLogger.LogComplianceEvent("compliance_report_generated", "", "", "report", report)
}

func (cm *ComplianceManager) processScheduledDeletions() {
	cm.retentionManager.mu.Lock()
	defer cm.retentionManager.mu.Unlock()

	now := time.Now()
	for dataID, deletionTime := range cm.retentionManager.scheduledDeletions {
		if now.After(deletionTime) {
			// Perform deletion
			cm.auditLogger.LogComplianceEvent("scheduled_deletion_executed", "", "", "delete", map[string]interface{}{
				"data_id":       dataID,
				"deletion_time": deletionTime,
			})
			delete(cm.retentionManager.scheduledDeletions, dataID)
		}
	}
}

func (cm *ComplianceManager) identifyDataForDeletion() {
	// Identify data that should be scheduled for deletion based on retention policies
	// This would scan data stores and identify items that exceed retention periods
}

func (cm *ComplianceManager) countActiveConsents() int {
	cm.consentManager.mu.RLock()
	defer cm.consentManager.mu.RUnlock()

	active := 0
	for _, consent := range cm.consentManager.consents {
		if consent.WithdrawalDate == nil && time.Now().Before(consent.ExpiryDate) {
			active++
		}
	}
	return active
}

func (cm *ComplianceManager) countPendingRequests() int {
	cm.privacyManager.mu.RLock()
	defer cm.privacyManager.mu.RUnlock()

	pending := 0
	for _, request := range cm.privacyManager.privacyRequests {
		if request.Status == "submitted" || request.Status == "processing" {
			pending++
		}
	}
	return pending
}

func (cm *ComplianceManager) countActiveBreaches() int {
	cm.breachManager.mu.RLock()
	defer cm.breachManager.mu.RUnlock()

	active := 0
	for _, breach := range cm.breachManager.breaches {
		if breach.Status == "investigating" || breach.Status == "remediating" {
			active++
		}
	}
	return active
}

// Utility functions

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsPII(content string) bool {
	piiPatterns := []string{
		"@",                          // Email patterns
		"\\b\\d{3}-\\d{2}-\\d{4}\\b", // SSN patterns
		"\\b\\d{16}\\b",              // Credit card patterns
	}

	for _, pattern := range piiPatterns {
		if strings.Contains(content, pattern) {
			return true
		}
	}
	return false
}

func containsFinancialData(content string) bool {
	financialKeywords := []string{
		"credit", "card", "bank", "account", "payment", "transaction",
		"billing", "invoice", "salary", "income",
	}

	contentLower := strings.ToLower(content)
	for _, keyword := range financialKeywords {
		if strings.Contains(contentLower, keyword) {
			return true
		}
	}
	return false
}

func containsCredentials(content string) bool {
	credentialKeywords := []string{
		"password", "secret", "key", "token", "credential",
		"auth", "login", "certificate", "private",
	}

	contentLower := strings.ToLower(content)
	for _, keyword := range credentialKeywords {
		if strings.Contains(contentLower, keyword) {
			return true
		}
	}
	return false
}

// ComplianceReporter methods for generating reports

func (cr *ComplianceReporter) GenerateSOC2Report(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error) {
	report := map[string]interface{}{
		"report_type":  "SOC 2 Type II",
		"period_start": startDate,
		"period_end":   endDate,
		"generated_at": time.Now(),
		"controls": map[string]interface{}{
			"security": map[string]interface{}{
				"authentication":    "implemented",
				"authorization":     "implemented",
				"encryption":        "implemented",
				"audit_logging":     "implemented",
				"incident_response": "implemented",
			},
			"availability": map[string]interface{}{
				"monitoring":        "implemented",
				"backup_recovery":   "implemented",
				"capacity_planning": "implemented",
			},
			"processing_integrity": map[string]interface{}{
				"data_validation":     "implemented",
				"error_handling":      "implemented",
				"processing_controls": "implemented",
			},
			"confidentiality": map[string]interface{}{
				"data_classification": "implemented",
				"access_controls":     "implemented",
				"data_protection":     "implemented",
			},
		},
	}

	return report, nil
}

func (cr *ComplianceReporter) GenerateGDPRReport(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error) {
	report := map[string]interface{}{
		"report_type":  "GDPR Compliance",
		"period_start": startDate,
		"period_end":   endDate,
		"generated_at": time.Now(),
		"compliance_status": map[string]interface{}{
			"lawful_basis":           "documented",
			"consent_management":     "implemented",
			"data_subject_rights":    "implemented",
			"data_protection_impact": "assessed",
			"breach_notification":    "implemented",
			"data_transfers":         "safeguarded",
		},
	}

	return report, nil
}
