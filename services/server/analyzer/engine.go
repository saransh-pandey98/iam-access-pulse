// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - Analysis Engine

package analyzer

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/nutanix-core/iam-utils/sqlutil"
	log "github.com/sirupsen/logrus"
)

const (
	DormantThresholdDays    = 90
	OverPrivilegedThreshold = 3 // More than 3 roles is considered over-privileged
)

// Engine performs IAM access analysis
type Engine struct {
	themisDB *sqlutil.Conn
	authnDB  *sqlutil.Conn
}

// NewEngine creates a new analysis engine
func NewEngine(themisDB, authnDB *sqlutil.Conn) *Engine {
	return &Engine{
		themisDB: themisDB,
		authnDB:  authnDB,
	}
}

// RunFullAnalysis performs complete IAM analysis and returns a report
func (e *Engine) RunFullAnalysis() (*AnalysisReport, error) {
	log.Info("Starting full IAM analysis...")
	startTime := time.Now()

	report := &AnalysisReport{
		GeneratedAt: time.Now(),
	}

	// Fetch all data
	users, err := e.fetchAllUsers()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}
	log.Infof("Fetched %d users", len(users))

	roles, err := e.fetchAllRoles()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch roles: %w", err)
	}
	log.Infof("Fetched %d roles", len(roles))

	policies, err := e.fetchAllAccessPolicies()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch access policies: %w", err)
	}
	log.Infof("Fetched %d access policies", len(policies))

	// Build user-to-roles mapping
	userRolesMap := buildUserRolesMap(policies, roles)

	// Analyze each user
	for _, user := range users {
		profile := e.analyzeUser(user, userRolesMap[user.ID])
		report.AllUserProfiles = append(report.AllUserProfiles, profile)

		// Categorize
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
	report.Summary = e.calculateSummary(report, len(roles), len(policies))

	log.Infof("Analysis completed in %v", time.Since(startTime))
	return report, nil
}

// fetchAllUsers retrieves all users from the Authn database
func (e *Engine) fetchAllUsers() ([]User, error) {
	rows, err := e.authnDB.Query(QueryAllUsers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		var createdAt time.Time
		var lastLoginAt sql.NullTime
		var isActive sql.NullBool

		err := rows.Scan(
			&u.ID,
			&u.Username,
			&u.Email,
			&u.Type,
			&u.DisplayName,
			&createdAt,
			&lastLoginAt,
			&isActive,
		)
		if err != nil {
			log.Warnf("Error scanning user row: %v", err)
			continue
		}

		u.CreatedAt = createdAt
		if lastLoginAt.Valid {
			u.LastLoginAt = &lastLoginAt.Time
		}
		u.IsActive = !isActive.Valid || isActive.Bool

		users = append(users, u)
	}

	return users, nil
}

// fetchAllRoles retrieves all roles from Themis database
func (e *Engine) fetchAllRoles() ([]Role, error) {
	rows, err := e.themisDB.Query(QueryAllRoles)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var r Role
		var permissions pq.StringArray

		err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.IsSystemDefined,
			&permissions,
		)
		if err != nil {
			log.Warnf("Error scanning role row: %v", err)
			continue
		}

		r.Permissions = []string(permissions)
		r.IsAdmin = isAdminRole(r.Name)
		roles = append(roles, r)
	}

	return roles, nil
}

// fetchAllAccessPolicies retrieves all access policies
func (e *Engine) fetchAllAccessPolicies() ([]AccessPolicy, error) {
	rows, err := e.themisDB.Query(QueryAllAccessPolicies)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []AccessPolicy
	for rows.Next() {
		var ap AccessPolicy
		var userList, groupList pq.StringArray
		var roleName sql.NullString

		err := rows.Scan(
			&ap.ID,
			&ap.Name,
			&ap.RoleID,
			&roleName,
			&userList,
			&groupList,
			&ap.IsSystemDefined,
		)
		if err != nil {
			log.Warnf("Error scanning access policy row: %v", err)
			continue
		}

		ap.UserList = []string(userList)
		ap.GroupList = []string(groupList)
		if roleName.Valid {
			ap.RoleName = roleName.String
		}

		policies = append(policies, ap)
	}

	return policies, nil
}

// buildUserRolesMap creates a mapping of user ID to their roles
func buildUserRolesMap(policies []AccessPolicy, roles []Role) map[string][]Role {
	// Create role lookup
	roleMap := make(map[string]Role)
	for _, r := range roles {
		roleMap[r.ID] = r
	}

	userRoles := make(map[string][]Role)
	for _, policy := range policies {
		role, exists := roleMap[policy.RoleID]
		if !exists {
			continue
		}

		for _, userID := range policy.UserList {
			userRoles[userID] = append(userRoles[userID], role)
		}
	}

	return userRoles
}

// analyzeUser performs risk analysis on a single user
func (e *Engine) analyzeUser(user User, roles []Role) UserRiskProfile {
	profile := UserRiskProfile{
		User:  user,
		Roles: roles,
	}

	var riskFactors []RiskFactor
	totalRiskPoints := 0

	// Check dormant status
	daysSinceLogin := calculateDaysSinceLogin(user)
	profile.DaysSinceLogin = daysSinceLogin

	if daysSinceLogin >= DormantThresholdDays {
		profile.IsDormant = true
		severity := "medium"
		points := 25
		if daysSinceLogin > 180 {
			severity = "high"
			points = 40
		}
		if daysSinceLogin > 365 {
			severity = "critical"
			points = 50
		}
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "dormant_account",
			Description: fmt.Sprintf("Account inactive for %d days", daysSinceLogin),
			Severity:    severity,
			Points:      points,
		})
		totalRiskPoints += points
	}

	// Check for admin roles
	adminRoleCount := 0
	for _, role := range roles {
		if role.IsAdmin {
			adminRoleCount++
		}
	}

	// Shadow admin detection (non-system user with admin privileges)
	if adminRoleCount > 0 && user.Type != "service_account" {
		profile.IsShadowAdmin = true
		points := 30 * adminRoleCount
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "shadow_admin",
			Description: fmt.Sprintf("User has %d admin-level role(s)", adminRoleCount),
			Severity:    "high",
			Points:      points,
		})
		totalRiskPoints += points

		// Extra risk if dormant admin
		if profile.IsDormant {
			riskFactors = append(riskFactors, RiskFactor{
				Type:        "dormant_admin",
				Description: "Dormant account with admin privileges",
				Severity:    "critical",
				Points:      30,
			})
			totalRiskPoints += 30
		}
	}

	// Over-privileged check
	if len(roles) > OverPrivilegedThreshold {
		profile.IsOverPrivileged = true
		points := (len(roles) - OverPrivilegedThreshold) * 10
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "over_privileged",
			Description: fmt.Sprintf("User has %d roles (threshold: %d)", len(roles), OverPrivilegedThreshold),
			Severity:    "medium",
			Points:      points,
		})
		totalRiskPoints += points
	}

	// Never logged in check
	if user.LastLoginAt == nil {
		riskFactors = append(riskFactors, RiskFactor{
			Type:        "never_logged_in",
			Description: "User has never logged in",
			Severity:    "low",
			Points:      10,
		})
		totalRiskPoints += 10
	}

	// Calculate final risk score (cap at 100)
	profile.RiskScore = totalRiskPoints
	if profile.RiskScore > 100 {
		profile.RiskScore = 100
	}

	// Determine risk level
	profile.RiskLevel = CalculateRiskLevel(profile.RiskScore)
	profile.RiskFactors = riskFactors

	return profile
}

// calculateSummary generates the analysis summary
func (e *Engine) calculateSummary(report *AnalysisReport, roleCount, policyCount int) AnalysisSummary {
	summary := AnalysisSummary{
		TotalUsers:          len(report.AllUserProfiles),
		TotalRoles:          roleCount,
		TotalAccessPolicies: policyCount,
		DormantAccountCount: len(report.DormantAccounts),
		ShadowAdminCount:    len(report.ShadowAdmins),
		OverPrivilegedCount: len(report.OverPrivileged),
		HighRiskCount:       0,
		MediumRiskCount:     0,
		LowRiskCount:        0,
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

	// Calculate compliance score (inverse of risk)
	summary.ComplianceScore = 100
	summary.ComplianceScore -= summary.DormantAccountCount * 2
	summary.ComplianceScore -= summary.ShadowAdminCount * 5
	summary.ComplianceScore -= summary.OverPrivilegedCount * 3
	if summary.ComplianceScore < 0 {
		summary.ComplianceScore = 0
	}

	return summary
}

// Helper functions

func calculateDaysSinceLogin(user User) int {
	var refTime time.Time
	if user.LastLoginAt != nil {
		refTime = *user.LastLoginAt
	} else {
		refTime = user.CreatedAt
	}

	days := int(time.Since(refTime).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return days
}

// CalculateRiskLevel determines risk level from score
func CalculateRiskLevel(score int) string {
	switch {
	case score >= 70:
		return "critical"
	case score >= 50:
		return "high"
	case score >= 25:
		return "medium"
	default:
		return "low"
	}
}

func isAdminRole(roleName string) bool {
	lowerName := strings.ToLower(roleName)
	for _, pattern := range AdminRolePatterns {
		if strings.Contains(lowerName, strings.ToLower(pattern)) {
			return true
		}
	}
	return strings.Contains(lowerName, "admin") ||
		strings.Contains(lowerName, "super") ||
		strings.Contains(lowerName, "root")
}