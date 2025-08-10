package enterprise

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DataClassification defines sensitivity levels for compliance
type DataClassification int

const (
	DataClassificationPublic DataClassification = iota
	DataClassificationInternal
	DataClassificationConfidential
	DataClassificationRestricted
	DataClassificationPersonal
)

// DataSubjectRights defines GDPR data subject rights
type DataSubjectRights int

const (
	RightToAccess DataSubjectRights = iota
	RightToRectification
	RightToErasure
	RightToPortability
	RightToRestriction
	RightToObject
	RightToNotifyThirdParties
)

// ConsentType defines types of consent under GDPR
type ConsentType int

const (
	ConsentProcessing ConsentType = iota
	ConsentProfiling
	ConsentMarketing
	ConsentSharing
	ConsentStorage
)

// ComplianceManager handles SOC 2 and GDPR compliance
type ComplianceManager struct {
	mu                  sync.RWMutex
	config              *ComplianceConfig
	auditLogger         *AuditLogger
	dataClassifier      *DataClassifier
	consentManager      *ConsentManager
	retentionManager    *RetentionManager
	privacyManager      *PrivacyManager
	complianceReporter  *ComplianceReporter
	dataSubjectRegistry *DataSubjectRegistry
	breachManager       *DataBreachManager
	cookieManager       *CookieManager
}

// ComplianceConfig configures compliance features
type ComplianceConfig struct {
	SOC2Enabled                bool          `json:"soc2_enabled"`
	GDPREnabled                bool          `json:"gdpr_enabled"`
	DefaultDataRetention       time.Duration `json:"default_data_retention"`
	DefaultConsentExpiration   time.Duration `json:"default_consent_expiration"`
	DataLocality               string        `json:"data_locality"`
	EncryptionRequired         bool          `json:"encryption_required"`
	PseudonymizationEnabled    bool          `json:"pseudonymization_enabled"`
	RightToErasureEnabled      bool          `json:"right_to_erasure_enabled"`
	DataPortabilityEnabled     bool          `json:"data_portability_enabled"`
	ConsentManagementEnabled   bool          `json:"consent_management_enabled"`
	DataBreachNotificationDays int           `json:"data_breach_notification_days"`
	DPOEmail                   string        `json:"dpo_email"`
	ComplianceOfficerEmail     string        `json:"compliance_officer_email"`
}

// DataClassifier classifies data based on sensitivity
type DataClassifier struct {
	mu                  sync.RWMutex
	classificationRules map[string]DataClassification
	auditLogger         *AuditLogger
}

// ConsentManager manages user consent under GDPR
type ConsentManager struct {
	mu            sync.RWMutex
	consents      map[string]*ConsentRecord
	auditLogger   *AuditLogger
	consentExpiry time.Duration
}

// ConsentRecord stores user consent information
type ConsentRecord struct {
	UserID         string                 `json:"user_id"`
	CustomerID     string                 `json:"customer_id"`
	ConsentTypes   map[ConsentType]bool   `json:"consent_types"`
	ConsentDate    time.Time              `json:"consent_date"`
	ExpiryDate     time.Time              `json:"expiry_date"`
	IPAddress      string                 `json:"ip_address"`
	UserAgent      string                 `json:"user_agent"`
	ConsentMethod  string                 `json:"consent_method"` // web, api, phone, etc.
	LegalBasis     string                 `json:"legal_basis"`
	Purpose        []string               `json:"purpose"`
	WithdrawalDate *time.Time             `json:"withdrawal_date,omitempty"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// RetentionManager handles data retention policies
type RetentionManager struct {
	mu                 sync.RWMutex
	retentionPolicies  map[string]*RetentionPolicy
	scheduledDeletions map[string]time.Time
	auditLogger        *AuditLogger
}

// RetentionPolicy defines data retention rules
type RetentionPolicy struct {
	DataType        string                 `json:"data_type"`
	RetentionPeriod time.Duration          `json:"retention_period"`
	Classification  DataClassification     `json:"classification"`
	LegalBasis      string                 `json:"legal_basis"`
	AutoDelete      bool                   `json:"auto_delete"`
	Metadata        map[string]interface{} `json:"metadata"`
}

// PrivacyManager handles privacy operations
type PrivacyManager struct {
	mu              sync.RWMutex
	privacyRequests map[string]*PrivacyRequest
	auditLogger     *AuditLogger
}

// PrivacyRequest represents a data subject request
type PrivacyRequest struct {
	RequestID      string            `json:"request_id"`
	UserID         string            `json:"user_id"`
	CustomerID     string            `json:"customer_id"`
	RequestType    DataSubjectRights `json:"request_type"`
	Status         string            `json:"status"`
	RequestDate    time.Time         `json:"request_date"`
	CompletionDate *time.Time        `json:"completion_date,omitempty"`
	RequestedData  []string          `json:"requested_data"`
	ResponseData   interface{}       `json:"response_data,omitempty"`
	Justification  string            `json:"justification,omitempty"`
	ProcessedBy    string            `json:"processed_by"`
	Notes          string            `json:"notes"`
}

// ComplianceReporter generates compliance reports
type ComplianceReporter struct {
	mu          sync.RWMutex
	auditLogger *AuditLogger
}

// DataSubjectRegistry maintains registry of data subjects
type DataSubjectRegistry struct {
	mu          sync.RWMutex
	subjects    map[string]*DataSubject
	auditLogger *AuditLogger
}

// DataSubject represents an individual data subject
type DataSubject struct {
	SubjectID      string                 `json:"subject_id"`
	CustomerID     string                 `json:"customer_id"`
	PersonalData   map[string]interface{} `json:"personal_data"`
	ConsentHistory []*ConsentRecord       `json:"consent_history"`
	DataSources    []string               `json:"data_sources"`
	LastActivity   time.Time              `json:"last_activity"`
	Status         string                 `json:"status"` // active, inactive, deleted
}

// DataBreachManager handles data breach incidents
type DataBreachManager struct {
	mu                    sync.RWMutex
	breaches              map[string]*DataBreach
	auditLogger           *AuditLogger
	notificationThreshold time.Duration
}

// DataBreach represents a data breach incident
type DataBreach struct {
	BreachID         string                 `json:"breach_id"`
	DetectionDate    time.Time              `json:"detection_date"`
	IncidentDate     time.Time              `json:"incident_date"`
	Severity         string                 `json:"severity"`
	Description      string                 `json:"description"`
	AffectedRecords  int                    `json:"affected_records"`
	AffectedSubjects []string               `json:"affected_subjects"`
	DataTypes        []string               `json:"data_types"`
	RootCause        string                 `json:"root_cause"`
	RemediationSteps []string               `json:"remediation_steps"`
	NotificationSent bool                   `json:"notification_sent"`
	Status           string                 `json:"status"`
	AssignedTo       string                 `json:"assigned_to"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// CookieManager handles cookie consent and management
type CookieManager struct {
	mu             sync.RWMutex
	cookieConsents map[string]*CookieConsent
	auditLogger    *AuditLogger
}

// CookieConsent stores cookie consent information
type CookieConsent struct {
	UserID        string          `json:"user_id"`
	ConsentID     string          `json:"consent_id"`
	CookieTypes   map[string]bool `json:"cookie_types"` // essential, analytics, marketing, etc.
	ConsentDate   time.Time       `json:"consent_date"`
	ExpiryDate    time.Time       `json:"expiry_date"`
	IPAddress     string          `json:"ip_address"`
	UserAgent     string          `json:"user_agent"`
	ConsentString string          `json:"consent_string"` // IAB TCF format
}

// NewComplianceManager creates a new compliance manager
func NewComplianceManager(config *ComplianceConfig, auditLogger *AuditLogger) (*ComplianceManager, error) {
	if config == nil {
		config = getDefaultComplianceConfig()
	}

	if err := validateComplianceConfig(config); err != nil {
		return nil, fmt.Errorf("invalid compliance configuration: %w", err)
	}

	// Initialize data classifier
	dataClassifier := &DataClassifier{
		classificationRules: make(map[string]DataClassification),
		auditLogger:         auditLogger,
	}
	dataClassifier.initializeDefaultRules()

	// Initialize consent manager
	consentManager := &ConsentManager{
		consents:      make(map[string]*ConsentRecord),
		auditLogger:   auditLogger,
		consentExpiry: config.DefaultConsentExpiration,
	}

	// Initialize retention manager
	retentionManager := &RetentionManager{
		retentionPolicies:  make(map[string]*RetentionPolicy),
		scheduledDeletions: make(map[string]time.Time),
		auditLogger:        auditLogger,
	}
	retentionManager.initializeDefaultPolicies(config)

	// Initialize privacy manager
	privacyManager := &PrivacyManager{
		privacyRequests: make(map[string]*PrivacyRequest),
		auditLogger:     auditLogger,
	}

	// Initialize compliance reporter
	complianceReporter := &ComplianceReporter{
		auditLogger: auditLogger,
	}

	// Initialize data subject registry
	dataSubjectRegistry := &DataSubjectRegistry{
		subjects:    make(map[string]*DataSubject),
		auditLogger: auditLogger,
	}

	// Initialize breach manager
	breachManager := &DataBreachManager{
		breaches:              make(map[string]*DataBreach),
		auditLogger:           auditLogger,
		notificationThreshold: time.Duration(config.DataBreachNotificationDays) * 24 * time.Hour,
	}

	// Initialize cookie manager
	cookieManager := &CookieManager{
		cookieConsents: make(map[string]*CookieConsent),
		auditLogger:    auditLogger,
	}

	cm := &ComplianceManager{
		config:              config,
		auditLogger:         auditLogger,
		dataClassifier:      dataClassifier,
		consentManager:      consentManager,
		retentionManager:    retentionManager,
		privacyManager:      privacyManager,
		complianceReporter:  complianceReporter,
		dataSubjectRegistry: dataSubjectRegistry,
		breachManager:       breachManager,
		cookieManager:       cookieManager,
	}

	// Start automated processes
	go cm.runComplianceMonitoring()
	go cm.runRetentionCleanup()

	auditLogger.LogComplianceEvent("compliance_manager_initialized", "", "", "initialize", map[string]interface{}{
		"soc2_enabled":  config.SOC2Enabled,
		"gdpr_enabled":  config.GDPREnabled,
		"data_locality": config.DataLocality,
	})

	return cm, nil
}

// RecordConsent records user consent
func (cm *ComplianceManager) RecordConsent(ctx context.Context, userID, customerID string, consentTypes []ConsentType, legalBasis string, clientIP, userAgent string) error {
	cm.consentManager.mu.Lock()
	defer cm.consentManager.mu.Unlock()

	// Create consent map
	consentMap := make(map[ConsentType]bool)
	for _, ct := range consentTypes {
		consentMap[ct] = true
	}

	consent := &ConsentRecord{
		UserID:        userID,
		CustomerID:    customerID,
		ConsentTypes:  consentMap,
		ConsentDate:   time.Now(),
		ExpiryDate:    time.Now().Add(cm.consentManager.consentExpiry),
		IPAddress:     clientIP,
		UserAgent:     userAgent,
		ConsentMethod: "api",
		LegalBasis:    legalBasis,
		Purpose:       []string{"service_provision", "data_processing"},
		Metadata:      make(map[string]interface{}),
	}

	cm.consentManager.consents[userID] = consent

	// Update data subject registry
	cm.updateDataSubject(userID, customerID, consent)

	cm.auditLogger.LogComplianceEvent("consent_recorded", customerID, userID, "record", map[string]interface{}{
		"consent_types": consentTypes,
		"legal_basis":   legalBasis,
		"ip_address":    clientIP,
		"expiry_date":   consent.ExpiryDate,
	})

	return nil
}

// WithdrawConsent withdraws user consent
func (cm *ComplianceManager) WithdrawConsent(ctx context.Context, userID string, consentTypes []ConsentType) error {
	cm.consentManager.mu.Lock()
	defer cm.consentManager.mu.Unlock()

	consent, exists := cm.consentManager.consents[userID]
	if !exists {
		return fmt.Errorf("no consent record found for user %s", userID)
	}

	withdrawalDate := time.Now()
	consent.WithdrawalDate = &withdrawalDate

	// Remove specific consent types
	for _, ct := range consentTypes {
		consent.ConsentTypes[ct] = false
	}

	cm.auditLogger.LogComplianceEvent("consent_withdrawn", consent.CustomerID, userID, "withdraw", map[string]interface{}{
		"consent_types":   consentTypes,
		"withdrawal_date": withdrawalDate,
	})

	return nil
}

// SubmitDataSubjectRequest submits a data subject rights request
func (cm *ComplianceManager) SubmitDataSubjectRequest(ctx context.Context, userID, customerID string, requestType DataSubjectRights, requestedData []string) (string, error) {
	cm.privacyManager.mu.Lock()
	defer cm.privacyManager.mu.Unlock()

	requestID := cm.generateRequestID()

	request := &PrivacyRequest{
		RequestID:     requestID,
		UserID:        userID,
		CustomerID:    customerID,
		RequestType:   requestType,
		Status:        "submitted",
		RequestDate:   time.Now(),
		RequestedData: requestedData,
	}

	cm.privacyManager.privacyRequests[requestID] = request

	cm.auditLogger.LogComplianceEvent("data_subject_request_submitted", customerID, userID, "submit", map[string]interface{}{
		"request_id":     requestID,
		"request_type":   requestType,
		"requested_data": requestedData,
	})

	// Auto-process certain requests
	go cm.processDataSubjectRequest(requestID)

	return requestID, nil
}

// ProcessDataSubjectRequest processes a data subject rights request
func (cm *ComplianceManager) processDataSubjectRequest(requestID string) {
	cm.privacyManager.mu.Lock()
	request, exists := cm.privacyManager.privacyRequests[requestID]
	if !exists {
		cm.privacyManager.mu.Unlock()
		return
	}
	cm.privacyManager.mu.Unlock()

	switch request.RequestType {
	case RightToAccess:
		cm.processAccessRequest(request)
	case RightToErasure:
		cm.processErasureRequest(request)
	case RightToPortability:
		cm.processPortabilityRequest(request)
	case RightToRectification:
		cm.processRectificationRequest(request)
	case RightToRestriction:
		cm.processRestrictionRequest(request)
	}
}

// ProcessAccessRequest processes a data access request
func (cm *ComplianceManager) processAccessRequest(request *PrivacyRequest) {
	cm.dataSubjectRegistry.mu.RLock()
	subject, exists := cm.dataSubjectRegistry.subjects[request.UserID]
	cm.dataSubjectRegistry.mu.RUnlock()

	if !exists {
		cm.updateRequestStatus(request.RequestID, "completed", "No personal data found")
		return
	}

	// Collect all personal data
	personalData := map[string]interface{}{
		"basic_info":      subject.PersonalData,
		"consent_history": subject.ConsentHistory,
		"data_sources":    subject.DataSources,
		"last_activity":   subject.LastActivity,
	}

	// Add ping data if requested
	if contains(request.RequestedData, "ping_data") {
		personalData["ping_data"] = cm.collectPingData(request.UserID)
	}

	// Pseudonymize sensitive data
	if cm.config.PseudonymizationEnabled {
		personalData = cm.pseudonymizeData(personalData)
	}

	cm.privacyManager.mu.Lock()
	request.ResponseData = personalData
	request.Status = "completed"
	completionDate := time.Now()
	request.CompletionDate = &completionDate
	cm.privacyManager.mu.Unlock()

	cm.auditLogger.LogComplianceEvent("access_request_processed", request.CustomerID, request.UserID, "process", map[string]interface{}{
		"request_id":      request.RequestID,
		"completion_date": completionDate,
		"data_provided":   len(personalData),
	})
}

// ProcessErasureRequest processes a right to erasure request
func (cm *ComplianceManager) processErasureRequest(request *PrivacyRequest) {
	if !cm.config.RightToErasureEnabled {
		cm.updateRequestStatus(request.RequestID, "rejected", "Right to erasure not enabled")
		return
	}

	// Check for legal obligations that prevent erasure
	if cm.hasLegalObligationToRetain(request.UserID) {
		cm.updateRequestStatus(request.RequestID, "rejected", "Legal obligation to retain data")
		return
	}

	// Perform data erasure
	deleted := cm.performDataErasure(request.UserID, request.RequestedData)

	cm.privacyManager.mu.Lock()
	request.Status = "completed"
	completionDate := time.Now()
	request.CompletionDate = &completionDate
	request.ResponseData = map[string]interface{}{
		"deleted_records": deleted,
		"erasure_date":    completionDate,
	}
	cm.privacyManager.mu.Unlock()

	cm.auditLogger.LogComplianceEvent("erasure_request_processed", request.CustomerID, request.UserID, "process", map[string]interface{}{
		"request_id":      request.RequestID,
		"deleted_records": deleted,
		"completion_date": completionDate,
	})
}

// ProcessPortabilityRequest processes a data portability request
func (cm *ComplianceManager) processPortabilityRequest(request *PrivacyRequest) {
	if !cm.config.DataPortabilityEnabled {
		cm.updateRequestStatus(request.RequestID, "rejected", "Data portability not enabled")
		return
	}

	// Export data in machine-readable format
	exportData := cm.exportUserData(request.UserID, request.RequestedData)

	cm.privacyManager.mu.Lock()
	request.Status = "completed"
	completionDate := time.Now()
	request.CompletionDate = &completionDate
	request.ResponseData = exportData
	cm.privacyManager.mu.Unlock()

	cm.auditLogger.LogComplianceEvent("portability_request_processed", request.CustomerID, request.UserID, "process", map[string]interface{}{
		"request_id":      request.RequestID,
		"completion_date": completionDate,
	})
}

// ClassifyData classifies data based on sensitivity
func (cm *ComplianceManager) ClassifyData(dataType string, content interface{}) DataClassification {
	return cm.dataClassifier.ClassifyData(dataType, content)
}

// RecordDataBreach records a data breach incident
func (cm *ComplianceManager) RecordDataBreach(ctx context.Context, description, severity, rootCause string, affectedRecords int, affectedSubjects []string, dataTypes []string) (string, error) {
	cm.breachManager.mu.Lock()
	defer cm.breachManager.mu.Unlock()

	breachID := cm.generateBreachID()

	breach := &DataBreach{
		BreachID:         breachID,
		DetectionDate:    time.Now(),
		IncidentDate:     time.Now(), // Would be set to actual incident time
		Severity:         severity,
		Description:      description,
		AffectedRecords:  affectedRecords,
		AffectedSubjects: affectedSubjects,
		DataTypes:        dataTypes,
		RootCause:        rootCause,
		Status:           "investigating",
		NotificationSent: false,
	}

	cm.breachManager.breaches[breachID] = breach

	// Check if notification is required
	if cm.requiresNotification(breach) {
		go cm.scheduleBreachNotification(breachID)
	}

	cm.auditLogger.LogComplianceEvent("data_breach_recorded", "", "", "record", map[string]interface{}{
		"breach_id":         breachID,
		"severity":          severity,
		"affected_records":  affectedRecords,
		"affected_subjects": len(affectedSubjects),
	})

	return breachID, nil
}

// Helper methods follow...
