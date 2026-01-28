// Copyright (c) 2020 Nutanix Inc. All rights reserved.

package postgres

const (
	Connectors      = "connectors"
	Users           = "users"
	Local           = "local"
	Saml            = "saml"
	Cert            = "cert"
	CacCert         = "cert_cac_enabled"
	ActiveDirectory = "ACTIVE_DIRECTORY"
	OpenLDAP        = "OPEN_LDAP"
	Keys            = "keys"
)

// A Map of the entity to the query to be executed to get the data
var EntityQueryMapThemis = map[string]string{
	"number_of_custom_access_policies":  "select count(*) from access_policy where is_system_defined=False",
	"number_of_custom_roles":            "select count(*) from role where is_system_defined=False",
	"number_of_users_with_custom_roles": "select count(*) from (select distinct(unnest(user_list)) from access_policy where role in (select iun from role where is_system_defined=false)) as users_with_custom_roles;",
	"max_acp_to_users_count":            "select max(acp_to_users_count) from (select cardinality(user_list) as acp_to_users_count from access_policy) as max_acp_to_users_count;",
	"max_acp_to_user_group_count":       "select max(acp_to_user_group_count) from (select cardinality(user_group_list) as acp_to_user_group_count from access_policy) as max_acp_to_user_group_count;",
	"max_custom_role_operations_count":  "select coalesce(max(custom_role_operations_count), 0) from (select cardinality(operation_list) as custom_role_operations_count from role where is_system_defined=False) as max_custom_role_operations_count;",
	"max_acps_per_role_count":           "select max(acps_per_role_count) from (select count(role) as acps_per_role_count from access_policy group by role) as max_acps_per_role_count ;",
	"max_user_to_acps_count":            "SELECT COUNT(1) AS max_user_to_acps_count FROM ( SELECT unnest(user_list) AS uuid FROM access_policy ) AS user_to_acps_count GROUP BY uuid ORDER BY max_user_to_acps_count DESC LIMIT 1;",
	"max_object_filters_in_acp":         "SELECT MAX(jsonb_array_length(objects)) AS max_object_filters_count FROM access_policy;",
}

// EntityQueryMapAuthn A Map of the entities to query for Authn metrics
var EntityQueryMapAuthn = map[string]string{
	"connectors_saml": "select count(*) from connector where type = 'saml';",
	"connectors_cert": "select config from connector where type = 'cert';",
	"connectors_ldap": "select config from connector where type = 'ldap';",
	"users":           "select type , count(type) AS type_count from iam_user group by type;",
	"keys":            "select key_type , count(key_type) AS key_type_count from user_key group by key_type;",
}

// ConnectorsTypes supported connectors types
var ConnectorsTypes = []string{
	Local,
	Saml,
	Cert,
	CacCert,
	ActiveDirectory,
	OpenLDAP,
}

// Map of queries to get json objects from themis
var grpCntQueriesMap = map[string]string{
	"system_defined_role_usage": "select role.iun, count(access_policy.role) as acp_count from role left join access_policy on role.iun = access_policy.role where role.is_system_defined=True group by role.iun;",
	"ap_types_count":            "select coalesce(nullif(access_policy_type,''),'NULL'), count(access_policy_type) from access_policy group by access_policy_type;",
}
