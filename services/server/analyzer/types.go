// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - IAM Analysis Types

package analyzer

import "time"

// User represents an IAM user with their access details
type User struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Type        string     `json:"type"` // local, ldap, saml
	DisplayName string     `json:"display_name"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
	IsActive    bool       `json:"is_active"`
}

// Role represents an IAM role
type Role struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	IsSystemDefined bool     `json:"is_system_defined"`
	Permissions     []string `json:"permissions"`
	IsAdmin         bool     `json:"is_admin"`
}

// AccessPolicy represents an access policy binding users to roles
type AccessPolicy struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	RoleID          string   `json:"role_id"`
	RoleName        string   `json:"role_name"`
	UserList        []string `json:"user_list"`
	GroupList       []string `json:"group_list"`
	IsSystemDefined bool     `json:"is_system_defined"`
}

// UserRiskProfile represents the risk assessment for a user
type UserRiskProfile struct {
	User             User         `json:"user"`
	RiskScore        int          `json:"risk_score"`  // 0-100
	RiskLevel        string       `json:"risk_level"`  // low, medium, high, critical
	Roles            []Role       `json:"roles"`
	RiskFactors      []RiskFactor `json:"risk_factors"`
	IsDormant        bool         `json:"is_dormant"`
	IsShadowAdmin    bool         `json:"is_shadow_admin"`
	IsOverPrivileged bool         `json:"is_over_privileged"`
	DaysSinceLogin   int          `json:"days_since_login"`
}

// RiskFactor describes a specific risk identified for a user
type RiskFactor struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Severity    string `json:"severity"` // low, medium, high, critical
	Points      int    `json:"points"`
}

// AnalysisReport is the complete analysis output
type AnalysisReport struct {
	GeneratedAt     time.Time         `json:"generated_at"`
	Summary         AnalysisSummary   `json:"summary"`
	DormantAccounts []UserRiskProfile `json:"dormant_accounts"`
	ShadowAdmins    []UserRiskProfile `json:"shadow_admins"`
	OverPrivileged  []UserRiskProfile `json:"over_privileged_users"`
	HighRiskUsers   []UserRiskProfile `json:"high_risk_users"`
	AllUserProfiles []UserRiskProfile `json:"all_user_profiles"`
}

// AnalysisSummary provides overview statistics
type AnalysisSummary struct {
	TotalUsers          int     `json:"total_users"`
	TotalRoles          int     `json:"total_roles"`
	TotalAccessPolicies int     `json:"total_access_policies"`
	DormantAccountCount int     `json:"dormant_account_count"`
	ShadowAdminCount    int     `json:"shadow_admin_count"`
	OverPrivilegedCount int     `json:"over_privileged_count"`
	HighRiskCount       int     `json:"high_risk_count"`
	MediumRiskCount     int     `json:"medium_risk_count"`
	LowRiskCount        int     `json:"low_risk_count"`
	AverageRiskScore    float64 `json:"average_risk_score"`
	ComplianceScore     int     `json:"compliance_score"` // 0-100
}

// ConnectorInfo represents identity provider information
type ConnectorInfo struct {
	Type      string `json:"type"` // ldap, saml, local, cert
	Name      string `json:"name"`
	UserCount int    `json:"user_count"`
}

// DashboardData contains all data needed for the web dashboard
type DashboardData struct {
	Report           AnalysisReport   `json:"report"`
	Connectors       []ConnectorInfo  `json:"connectors"`
	RiskDistribution RiskDistribution `json:"risk_distribution"`
}

// RiskDistribution shows the breakdown of risk levels
type RiskDistribution struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
}