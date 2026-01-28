// Copyright (c) 2020 Nutanix Inc. All rights reserved.
package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/lib/pq"
	"github.com/nutanix-core/iam-analytics-sensor/services/config"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"

	"github.com/nutanix-core/iam-utils/sqlutil"
	"github.com/nutanix-core/iam-utils/telemetry"
)

const (
	sslVerifyFull = "verify-full"
	// postgres error codes
	pgErrUniqueViolation = "23505" // unique_violation
	Authn                = "authn"
	Themis               = "themis"
)

type PostgresSSL struct {
	Mode   string `json:"mode" yaml:"mode"`
	CAFile string `json:"caFile" yaml:"caFile"`
	// Files for client auth.
	KeyFile  string `json:"keyFile" yaml:"keyFile"`
	CertFile string `json:"certFile" yaml:"certFile"`
}

type PostgresConnections struct {
	MaxOpen              int           `json:"maxOpen" yaml:"maxOpen"`
	MaxIdle              int           `json:"maxIdle" yaml:"maxIdle"`
	MaxLifetimeInMinutes time.Duration `json:"maxLifetimeInMinutes" yaml:"maxLifetimeInMinutes"`
}

type Postgres struct {
	Database              string
	User                  string
	Password              string
	HostRo                string
	HostWrite             string
	SSL                   PostgresSSL         `json:"ssl" yaml:"ssl"`
	ConnectionTimeout     int                 // Seconds
	ConnectionParamsRo    PostgresConnections `json:"connectionRo" yaml:"connectionRo"`
	ConnectionParamsWrite PostgresConnections `json:"connectionWrite" yaml:"connectionWrite"`
	SearchPath            string              `json:"searchPath" yaml:"searchPath"`
}

type utcFormatter struct {
	f logrus.Formatter
}

// InitDb initializes Db objects for Authn & Themis
func InitDb(conf *config.Conf) (psqlThemis *sqlutil.Conn, psqlAuthn *sqlutil.Conn) {
	logger := &logrus.Logger{
		Out:       os.Stderr,
		Formatter: &logrus.JSONFormatter{},
		Level:     logrus.DebugLevel,
	}
	logger.SetNoLock()

	_, prometheusMetrics, _, err := telemetry.InitPrometheus(logger)
	//Create new postgress connections for Authn & Themis

	psqlThemis, err = NewPostgresConnection(conf.Db.Config.SearchPathThemis, conf.Db.Config, prometheusMetrics)
	psqlAuthn, err = NewPostgresConnection(conf.Db.Config.SearchPathAuthn, conf.Db.Config, prometheusMetrics)

	if err != nil {
		log.Fatalf("Unable to connect to postgres %v", err)
	}

	return psqlThemis, psqlAuthn
}

// NewPostgresConnection returns a new db connection object
func NewPostgresConnection(searchPath string, conf config.Config, prometheusMetrics *telemetry.PrometheusMetrics) (*sqlutil.Conn, error) {

	db := Postgres{
		Database:   conf.Database,
		HostRo:     conf.HostRo,
		HostWrite:  conf.HostWrite,
		User:       conf.User,
		SearchPath: searchPath,
		Password:   conf.Password,
		SSL: PostgresSSL{
			Mode:     conf.Ssl.Mode,
			CAFile:   conf.Ssl.CaFile,
			CertFile: conf.Ssl.CertFile,
			KeyFile:  conf.Ssl.KeyFile,
		},
		ConnectionParamsRo: PostgresConnections{
			MaxIdle:              conf.ConnectionParamsRo.MaxIdle,
			MaxLifetimeInMinutes: conf.ConnectionParamsRo.MaxLifetimeInMinutes,
			MaxOpen:              conf.ConnectionParamsRo.MaxOpen,
		},
		ConnectionParamsWrite: PostgresConnections{
			MaxIdle:              conf.ConnectionParamsWrite.MaxIdle,
			MaxLifetimeInMinutes: conf.ConnectionParamsWrite.MaxLifetimeInMinutes,
			MaxOpen:              conf.ConnectionParamsWrite.MaxOpen,
		},
	}
	return db.open(prometheusMetrics)
}

func (p *Postgres) open(prometheusMetrics *telemetry.PrometheusMetrics) (*sqlutil.Conn, error) {
	v := url.Values{}
	set := func(key, val string) {
		if val != "" {
			v.Set(key, val)
		}
	}
	set("connect_timeout", strconv.Itoa(p.ConnectionTimeout))
	set("sslkey", p.SSL.KeyFile)
	set("sslcert", p.SSL.CertFile)
	set("sslrootcert", p.SSL.CAFile)
	set("search_path", p.SearchPath)
	if p.SSL.Mode == "" {
		// Assume the strictest mode if unspecified.
		p.SSL.Mode = sslVerifyFull
	}
	set("sslmode", p.SSL.Mode)

	dbRo, err := p.openDbConnection(p.HostRo, v)
	if err != nil {
		return nil, err
	}

	dbRo.SetMaxOpenConns(p.ConnectionParamsRo.MaxOpen)
	dbRo.SetMaxIdleConns(p.ConnectionParamsRo.MaxIdle)
	dbRo.SetConnMaxLifetime(p.ConnectionParamsRo.MaxLifetimeInMinutes * time.Minute)

	dbWrite, err := p.openDbConnection(p.HostWrite, v)
	if err != nil {
		return nil, err
	}

	dbWrite.SetMaxOpenConns(p.ConnectionParamsWrite.MaxOpen)
	dbWrite.SetMaxIdleConns(p.ConnectionParamsWrite.MaxIdle)
	dbWrite.SetConnMaxLifetime(p.ConnectionParamsWrite.MaxLifetimeInMinutes * time.Minute)

	errCheck := func(err error) bool {
		sqlErr, ok := err.(*pq.Error)
		if !ok {
			return false
		}
		return sqlErr.Code == pgErrUniqueViolation
	}

	c := &sqlutil.Conn{dbRo, dbWrite, sqlutil.FlavorPostgres, nil, prometheusMetrics, nil, errCheck}
	return c, nil
}

func (p *Postgres) openDbConnection(host string, dbQueryValues url.Values) (*sql.DB, error) {
	u := url.URL{
		Scheme:   "postgres",
		Host:     host,
		Path:     "/" + p.Database,
		RawQuery: dbQueryValues.Encode(),
	}

	if p.User != "" {
		if p.Password != "" {
			u.User = url.UserPassword(p.User, p.Password)
		} else {
			u.User = url.User(p.User)
		}
	}
	db, err := sql.Open("postgres", u.String())
	return db, err
}

// FetchDataThemis queries data on given connection for required service
func FetchDataThemis(conn *sqlutil.Conn) (map[string]int, error) {
	theMap := map[string]int{}

	// Fetch data for all entities
	for entity, query := range EntityQueryMapThemis {
		var count sql.NullInt64
		log.Debugf("Executing query for entity %s", entity)
		log.Debugf("The query is %s", query)
		row := conn.QueryRow(query)
		if err := row.Scan(&count); err != nil {
			log.Errorf("Error while executing query %s", err)
			return nil, err
		}
		theMap[entity] = int(count.Int64)
	}
	return theMap, nil
}

// FetchDataAuthn queries data on given connection for required service
func FetchDataAuthn(conn *sqlutil.Conn) (map[string]map[string]int, error) {

	responseMap := make(map[string]map[string]int)
	//get user count
	userCountMap, err := getUserCount(conn)
	if err != nil {
		log.Errorf("Error while fetching data %v", err)
		return nil, err
	}

	//get connector count
	connectorCountMap, err := getConnectorCount(conn)
	if err != nil {
		log.Errorf("Error while fetching data %v", err)
		return nil, err
	}
	//get key count
	keyCountMap, err := getKeyCount(conn)
	if err != nil {
		log.Errorf("Error while fetching key data %v", err)
		return nil, err
	}

	responseMap[Connectors] = connectorCountMap
	responseMap[Users] = userCountMap
	responseMap[Keys] = keyCountMap

	return responseMap, nil
}

// FetchDataThemisJson queries data on given connection for required service
func FetchDataThemisJson(conn *sqlutil.Conn) (map[string]map[string]int, error) {

	responseMap := make(map[string]map[string]int)

	for entity, query := range grpCntQueriesMap {
		var count int
		var name string
		entityCountMapTemp := map[string]int{}
		rows, err := conn.Query(query)
		if err != nil {
			log.Errorf("Error while executing query %v", err)
			return nil, err
		}
		for rows.Next() {
			if err := rows.Scan(&name, &count); err != nil {
				log.Errorf("Error while reading query result %s", err)
				return nil, err
			}
			entityCountMapTemp[name] = count
		}
		entityCountMap := map[string]int{}

		//the regex check in pulse pipeline doesn't accept special characters, hence replacing non alpha numeric characters with "_"
		for key, value := range entityCountMapTemp {
			key = regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(key, "_")
			entityCountMap[key] = value
		}
		responseMap[entity] = entityCountMap
	}
	return responseMap, nil
}

// getUserCount queries data on given connection for user count
func getUserCount(conn *sqlutil.Conn) (map[string]int, error) {

	var count int
	var name string
	userCountMap := map[string]int{}
	log.Debugf("Executing query for entity %s", Users)
	log.Debugf("The query is %s", EntityQueryMapAuthn[Users])
	rows, err := conn.Query(EntityQueryMapAuthn[Users])
	if err != nil {
		log.Errorf("Error while executing query %v", err)
		return nil, err
	}
	for rows.Next() {
		if err := rows.Scan(&name, &count); err != nil {
			log.Errorf("Error while executing query %s", err)
			return nil, err
		}
		userCountMap[name] = count
	}
	return userCountMap, nil
}

// getKeyCount queries data on given connection for key count
func getKeyCount(conn *sqlutil.Conn) (map[string]int, error) {

	var count int
	var name string
	keyCountMap := map[string]int{}
	log.Debugf("Executing query for entity %s", Keys)
	log.Debugf("The query is %s", EntityQueryMapAuthn[Keys])
	rows, err := conn.Query(EntityQueryMapAuthn[Keys])
	if err != nil {
		log.Errorf("Error while executing key query %v", err)
		return nil, err
	}
	for rows.Next() {
		if err := rows.Scan(&name, &count); err != nil {
			log.Errorf("Error while executing key query %s", err)
			return nil, err
		}
		keyCountMap[name] = count
	}
	return keyCountMap, nil
}

// getConnectorCount queries data on given connection for connector count
func getConnectorCount(conn *sqlutil.Conn) (map[string]int, error) {

	connectorCountMap := map[string]int{}
	//initializing connector map with default values 0
	for _, connectorType := range ConnectorsTypes {
		connectorCountMap[connectorType] = 0
	}
	var err error
	var rows *sql.Rows

	log.Debugf("Executing query for entity %s", EntityQueryMapAuthn["connectors_ldap"])
	log.Debugf("The query is %s", EntityQueryMapAuthn["connectors_ldap"])
	rows, err = conn.Query(EntityQueryMapAuthn["connectors_ldap"])
	if err != nil {
		log.Errorf("Error while executing query %v", err)
		return nil, err
	}
	err = getLdapConnectorCount(&connectorCountMap, rows)
	if err != nil {
		log.Errorf("Error while fetching ldap connector data %v", err)
		return nil, err
	}

	//saml connector count
	var count int
	log.Debugf("Executing query for entity %s", EntityQueryMapAuthn["connectors_saml"])
	log.Debugf("The query is %s", EntityQueryMapAuthn["connectors_saml"])
	err = conn.QueryRow(EntityQueryMapAuthn["connectors_saml"]).Scan(&count)
	switch {
	case err == sql.ErrNoRows:
		log.Debug("No saml connector")
	case err != nil:
		log.Errorf("Error while getting saml count %s", err)
		return nil, err
	default:
		connectorCountMap[Saml] = count
	}

	//cert connector count
	log.Debugf("Executing query for entity %s", EntityQueryMapAuthn["connectors_cert"])
	log.Debugf("The query is %s", EntityQueryMapAuthn["connectors_cert"])
	rows, err = conn.Query(EntityQueryMapAuthn["connectors_cert"])
	if err != nil {
		log.Errorf("Error while executing query %v", err)
		return nil, err
	}
	err = getCertConnectorCount(&connectorCountMap, rows)
	if err != nil {
		log.Errorf("Error while fetching cert connector data %v", err)
		return nil, err
	}

	//default local connector 1
	connectorCountMap[Local] = 1

	return connectorCountMap, nil
}

// getLdapConnectorCount retrieves config from sql rows and updates the connectorCountMap
// based on type of directory
func getLdapConnectorCount(connectorCountMap *map[string]int, rows *sql.Rows) error {

	var jsonRaw json.RawMessage
	for rows.Next() {
		jsonMap := map[string]string{}
		if err := rows.Scan(&jsonRaw); err != nil {
			log.Errorf("Error while executing query %s", err)
			return err
		}
		json.Unmarshal(jsonRaw, &jsonMap)
		if _, found := (*connectorCountMap)[jsonMap["directoryType"]]; found {
			(*connectorCountMap)[jsonMap["directoryType"]]++
		} else {
			return fmt.Errorf("Error while parsing Directory Type %s", jsonMap["directoryType"])
		}
	}
	return nil
}

// getCertConnectorCount retrieves config from sql rows and updates the connectorCountMap
func getCertConnectorCount(connectorCountMap *map[string]int, rows *sql.Rows) error {

	var jsonRaw json.RawMessage
	for rows.Next() {
		var jsonMap map[string]interface{}
		if err := rows.Scan(&jsonRaw); err != nil {
			log.Errorf("Error while executing query %s", err)
			return err
		}
		json.Unmarshal(jsonRaw, &jsonMap)
		if jsonMap["cacEnabled"].(bool) {
			(*connectorCountMap)[CacCert]++
		}
		(*connectorCountMap)[Cert]++
	}
	return nil
}
