// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - Mock Data Engine for Demo

package analyzer

import (
	"fmt"
	"math/rand"
	"time"
)

// MockEngine provides fake data for demo purposes
type MockEngine struct {
	rng *rand.Rand
}

// NewMockEngine creates a mock analysis engine
func NewMockEngine() *MockEngine {
	return &MockEngine{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// RunFullAnalysis generates mock analysis data
func (m *MockEngine) RunFullAnalysis() (*AnalysisReport, error) {
	// Generate mock users
	users := m.generateMockUsers()

	report := &AnalysisReport{
		GeneratedAt:     time.Now(),
		AllUserProfiles: users,
	}

	// Categorize users
	for _, profile := range users {
		if profile.IsDormant {
			report.DormantAccounts = append(report.DormantAccounts, profile)
		}
		if profile.IsShadowAdmin {
			report.ShadowAdmins = append(report.ShadowAdmins, profile)
		}
		if profile.IsOverPrivileged {
			report.OverPrivileged = append(report.OverPrivileged, profile)
		}
		if profile.RiskLevel == "high" || profile.RiskLevel == "critical" {
			report.HighRiskUsers = append(report.HighRiskUsers, profile)
		}
	}

	// Calculate summary
	report.Summary = m.calculateSummary(report)

	return report, nil
}

func (m *MockEngine) generateMockUsers() []UserRiskProfile {
	mockUsers := []struct {
		username     string
		email        string
		userType     string
		displayName  string
		isDormant    bool
		isAdmin      bool
		roleCount    int
		daysInactive int
	}{
		{"john.smith", "john.smith@company.com", "ldap", "John Smith", false, false, 2, 5},
		{"admin.legacy", "admin@company.com", "local", "Legacy Admin", true, true, 5, 180},
		{"jane.doe", "jane.doe@company.com", "ldap", "Jane Doe", false, true, 3, 2},
		{"service.backup", "backup@company.com", "local", "Backup Service", true, true, 4, 365},
		{"mike.johnson", "mike.j@company.com", "saml", "Mike Johnson", false, false, 1, 10},
		{"contractor.old", "contractor@external.com", "ldap", "Old Contractor", true, false, 2, 120},
		{"alice.williams", "alice.w@company.com", "ldap", "Alice Williams", false, false, 4, 3},
		{"super.admin", "superadmin@company.com", "local", "Super Administrator", false, true, 6, 1},
		{"bob.brown", "bob.b@company.com", "saml", "Bob Brown", false, false, 1, 15},
		{"temp.user1", "temp1@company.com", "local", "Temporary User 1", true, false, 1, 95},
		{"sarah.connor", "sarah.c@company.com", "ldap", "Sarah Connor", false, true, 2, 7},
		{"dev.ops", "devops@company.com", "local", "DevOps Account", false, true, 5, 0},
		{"intern.summer", "intern@company.com", "ldap", "Summer Intern", true, false, 3, 200},
		{"qa.lead", "qa.lead@company.com", "ldap", "QA Lead", false, false, 2, 4},
		{"security.audit", "security@company.com", "local", "Security Audit", true, true, 4, 150},
		{"james.wilson", "james.w@company.com", "saml", "James Wilson", false, false, 1, 20},
		{"emily.davis", "emily.d@company.com", "ldap", "Emily Davis", false, false, 2, 8},
		{"test.account", "test@company.com", "local", "Test Account", true, true, 3, 400},
		{"cloud.admin", "cloud@company.com", "local", "Cloud Administrator", false, true, 4, 2},
		{"network.ops", "network@company.com", "ldap", "Network Operations", false, false, 2, 12},
	}

	var profiles []UserRiskProfile
	now := time.Now()

	for _, mu := range mockUsers {
		lastLogin := now.AddDate(0, 0, -mu.daysInactive)
		createdAt := now.AddDate(-1, 0, 0)

		user := User{
			ID:          m.generateMockID(),
			Username:    mu.username,
			Email:       mu.email,
			Type:        mu.userType,
			DisplayName: mu.displayName,
			CreatedAt:   createdAt,
			LastLoginAt: &lastLogin,
			IsActive:    true,
		}

		// Generate roles
		var roles []Role
		for i := 0; i < mu.roleCount; i++ {
			role := Role{
				ID:              m.generateMockID(),
				Name:            m.getMockRoleName(i, mu.isAdmin),
				IsSystemDefined: i == 0,
				IsAdmin:         mu.isAdmin && i == 0,
			}
			roles = append(roles, role)
		}

		// Calculate risk
		profile := m.calculateMockRiskProfile(user, roles, mu.isDormant, mu.isAdmin, mu.daysInactive)
		profiles = append(profiles, profile)
	}

	return profiles
}

func (m *MockEngine) calculateMockRiskProfile(user User, roles []Role, isDormant, isAdmin bool, daysInactive int) UserRiskProfile {
	profile := UserRiskProfile{
		User:             user,
		Roles:            roles,
		IsDormant:        isDormant,
		IsShadowAdmin:    isAdmin,
		IsOverPrivileged: len(roles) > 3,
		DaysSinceLogin:   daysInactive,
	}

	var riskFactors []RiskFactor
	totalPoints := 0

	if isDormant {
		severity := "medium"
		points := 25
		if daysInactive > 180 {
			severity = "high"
			points = 40
		}
		if daysInactive > 365 {
			severity = "critical"
			points = 50
		}
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "dormant_account",
			Description: fmt.Sprintf("Account inactive for %d days", daysInactive),
			Severity:    severity,
			Points:      points,
		})
		totalPoints += points
	}

	if isAdmin {
		points := 30
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "shadow_admin",
			Description: "User has admin-level role(s)",
			Severity:    "high",
			Points:      points,
		})
		totalPoints += points

		if isDormant {
			riskFactors = append(riskFactors, RiskFactor{
				Type:        "dormant_admin",
				Description: "Dormant account with admin privileges",
				Severity:    "critical",
				Points:      30,
			})
			totalPoints += 30
		}
	}

	if len(roles) > 3 {
		points := (len(roles) - 3) * 10
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "over_privileged",
			Description: "User has excessive roles",
			Severity:    "medium",
			Points:      points,
		})
		totalPoints += points
	}

	profile.RiskScore = totalPoints
	if profile.RiskScore > 100 {
		profile.RiskScore = 100
	}

	profile.RiskLevel = CalculateRiskLevel(profile.RiskScore)
	profile.RiskFactors = riskFactors

	return profile
}

func (m *MockEngine) calculateSummary(report *AnalysisReport) AnalysisSummary {
	summary := AnalysisSummary{
		TotalUsers:          len(report.AllUserProfiles),
		TotalRoles:          15,
		TotalAccessPolicies: 25,
		DormantAccountCount: len(report.DormantAccounts),
		ShadowAdminCount:    len(report.ShadowAdmins),
		OverPrivilegedCount: len(report.OverPrivileged),
	}

	var totalRiskScore int
	for _, profile := range report.AllUserProfiles {
		totalRiskScore += profile.RiskScore
		switch profile.RiskLevel {
		case "critical", "high":
			summary.HighRiskCount++
		case "medium":
			summary.MediumRiskCount++
		case "low":
			summary.LowRiskCount++
		}
	}

	if summary.TotalUsers > 0 {
		summary.AverageRiskScore = float64(totalRiskScore) / float64(summary.TotalUsers)
	}

	summary.ComplianceScore = 100
	summary.ComplianceScore -= summary.DormantAccountCount * 2
	summary.ComplianceScore -= summary.ShadowAdminCount * 5
	summary.ComplianceScore -= summary.OverPrivilegedCount * 3
	if summary.ComplianceScore < 0 {
		summary.ComplianceScore = 0
	}

	return summary
}

func (m *MockEngine) generateMockID() string {
	const chars = "abcdef0123456789"
	id := make([]byte, 32)
	for i := range id {
		id[i] = chars[m.rng.Intn(len(chars))]
	}
	return string(id)
}

func (m *MockEngine) getMockRoleName(index int, isAdmin bool) string {
	adminRoles := []string{"Super Admin", "Cluster Admin", "Security Admin", "User Admin", "Prism Admin", "Network Admin"}
	regularRoles := []string{"Viewer", "Developer", "Operator", "Analyst", "Auditor", "Read Only"}

	if isAdmin && index == 0 {
		return adminRoles[m.rng.Intn(len(adminRoles))]
	}
	return regularRoles[m.rng.Intn(len(regularRoles))]
}