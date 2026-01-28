// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - SQL Queries for IAM Analysis

package analyzer

// Queries for Themis (RBAC) database
const (
	// Get all roles with their details
	QueryAllRoles = `
		SELECT 
			iun,
			name,
			is_system_defined,
			COALESCE(permissions, '{}') as permissions
		FROM role
	`

	// Get all access policies with user/group bindings
	QueryAllAccessPolicies = `
		SELECT 
			ap.iun,
			ap.name,
			ap.role as role_id,
			r.name as role_name,
			COALESCE(ap.user_list, '{}') as user_list,
			COALESCE(ap.group_list, '{}') as group_list,
			ap.is_system_defined
		FROM access_policy ap
		LEFT JOIN role r ON ap.role = r.iun
	`

	// Get admin roles (roles with admin-like permissions)
	QueryAdminRoles = `
		SELECT iun, name
		FROM role 
		WHERE name ILIKE '%admin%' 
		   OR name ILIKE '%super%'
		   OR is_system_defined = true
	`

	// Count users per role
	QueryUsersPerRole = `
		SELECT 
			r.name as role_name,
			r.iun as role_id,
			COUNT(DISTINCT u) as user_count
		FROM access_policy ap
		JOIN role r ON ap.role = r.iun
		CROSS JOIN LATERAL unnest(ap.user_list) as u
		GROUP BY r.name, r.iun
		ORDER BY user_count DESC
	`
)

// Queries for Authn (Users/Identity) database
const (
	// Get all users with login information
	QueryAllUsers = `
		SELECT 
			iun,
			username,
			COALESCE(email, '') as email,
			type,
			COALESCE(display_name, username) as display_name,
			created_time,
			last_login_time,
			is_active
		FROM iam_user
	`

	// Get dormant users (no login in last N days)
	QueryDormantUsers = `
		SELECT 
			iun,
			username,
			COALESCE(email, '') as email,
			type,
			COALESCE(display_name, username) as display_name,
			created_time,
			last_login_time,
			is_active,
			EXTRACT(DAY FROM (NOW() - COALESCE(last_login_time, created_time))) as days_inactive
		FROM iam_user
		WHERE last_login_time IS NULL 
		   OR last_login_time < NOW() - INTERVAL '%d days'
		ORDER BY days_inactive DESC
	`

	// Get user counts by type
	QueryUserCountByType = `
		SELECT type, COUNT(*) as count
		FROM iam_user
		GROUP BY type
	`

	// Get recently active users
	QueryRecentlyActiveUsers = `
		SELECT 
			iun,
			username,
			last_login_time
		FROM iam_user
		WHERE last_login_time > NOW() - INTERVAL '7 days'
		ORDER BY last_login_time DESC
	`

	// Get connector information
	QueryConnectors = `
		SELECT 
			type,
			name,
			config
		FROM connector
	`
)

// AdminRolePatterns defines patterns that indicate admin-level access
var AdminRolePatterns = []string{
	"Super Admin",
	"Cluster Admin",
	"User Admin",
	"Prism Admin",
	"Security Admin",
}

// HighPrivilegePermissions defines permissions that are considered high-privilege
var HighPrivilegePermissions = []string{
	"ALL",
	"DELETE",
	"CREATE",
	"UPDATE",
	"ADMIN",
}