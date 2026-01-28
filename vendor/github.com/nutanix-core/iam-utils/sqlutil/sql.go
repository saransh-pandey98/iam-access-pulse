// Package sqlutil provides SQL implementations of the storage interface for both authn and authz services
package sqlutil

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/nutanix-core/iam-utils/cache"
	"github.com/nutanix-core/iam-utils/telemetry"

	"github.com/cockroachdb/cockroach-go/crdb"
	"github.com/opentracing/opentracing-go"
	"github.com/sirupsen/logrus"

	// import third party drivers
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

// Flavor represents a specific SQL implementation, and is used to Translate query strings
// between different drivers. Flavors shouldn't aim to Translate all possible SQL statements,
// only the specific queries used by the SQL storages.
type Flavor struct {
	queryReplacers []replacer

	// Optional function to create and finish a Transaction. This is mainly for
	// cockroachdb support which requires special retry logic provided by their
	// client package.
	//
	// This will be nil for most Flavors.
	//
	// See: https://github.com/cockroachdb/docs/blob/63761c2e/_includes/app/txn-sample.go#L41-L44
	executeTx func(db *sql.DB, fn func(*sql.Tx) error) error

	// Does the Flavor support timezones?
	supportsTimezones bool
}

// A regexp with a replacement string.
type replacer struct {
	re   *regexp.Regexp
	with string
}

// Match a postgres query binds. E.g. "$1", "$12", etc.
var bindRegexp = regexp.MustCompile(`\$\d+`)

func matchLiteral(s string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(s) + `\b`)
}

var (
	// The "github.com/lib/pq" driver is the default Flavor. All others are
	// Translations of this.
	FlavorPostgres = Flavor{
		// The default behavior for Postgres Transactions is consistent reads, not consistent writes.
		// For each Transaction opened, ensure it has the correct isolation level.
		//
		// See: https://www.postgresql.org/docs/9.3/static/sql-set-Transaction.html
		//
		// NOTE(ericchiang): For some reason using `SET SESSION CHARACTERISTICS AS TransACTION` at a
		// session level didn't work for some edge cases. Might be something worth exploring.
		// Vinod: Removing this as this causes pq errors like
		// pq: could not serialize access due to read/write dependencies among Transactions
		//executeTx: func(db *sql.DB, fn func(sqlTx *sql.Tx) error) error {
		//	tx, err := db.Begin()
		//	if err != nil {
		//		return err
		//	}
		//	defer tx.Rollback()
		//
		//	if _, err := tx.Exec(`SET TransACTION ISOLATION LEVEL SERIALIZABLE;`); err != nil {
		//		return err
		//	}
		//	if err := fn(tx); err != nil {
		//		return err
		//	}
		//	return tx.Commit()
		//},

		supportsTimezones: true,
	}

	FlavorSQLite3 = Flavor{
		queryReplacers: []replacer{
			{bindRegexp, "?"},
			// Translate for booleans to integers.
			{matchLiteral("true"), "1"},
			{matchLiteral("false"), "0"},
			{matchLiteral("boolean"), "integer"},
			// Translate other types.
			{matchLiteral("bytea"), "blob"},
			{matchLiteral("timestamptz"), "timestamp"},
			// SQLite doesn't have a "now()" method, replace with "date('now')"
			{regexp.MustCompile(`\bnow\(\)`), "date('now')"},
		},
	}

	// Incomplete.
	FlavorMySQL = Flavor{
		queryReplacers: []replacer{
			{bindRegexp, "?"},
		},
	}

	// Not tested.
	FlavorCockroach = Flavor{
		executeTx: func(db *sql.DB, fn func(sqlTx *sql.Tx) error) error {
			return crdb.ExecuteTx(nil, db, &sql.TxOptions{}, fn)
		},
	}
)

// Encoder wraps the underlying value in a JSON marshaler which is automatically
// called by the database/sql package.
//
//		s := []string{"planes", "bears"}
//		err := db.Exec(`insert into t1 (id, things) values (1, $1)`, encoder(s))
//		if err != nil {
//			// handle error
//		}
//
//		var r []byte
//		err = db.QueryRow(`select things from t1 where id = 1;`).Scan(&r)
//		if err != nil {
//			// handle error
//		}
//		fmt.Printf("%s\n", r) // ["planes","bears"]
//
func Encoder(i interface{}) driver.Valuer {
	return jsonEncoder{i}
}

// Decoder wraps the underlying value in a JSON unmarshaler which can then be passed
// to a database Scan() method.
func Decoder(i interface{}) sql.Scanner {
	return jsonDecoder{i}
}

type jsonEncoder struct {
	i interface{}
}

func (j jsonEncoder) Value() (driver.Value, error) {
	b, err := json.Marshal(j.i)
	if err != nil {
		return nil, fmt.Errorf("marshal: %v", err)
	}
	return b, nil
}

type jsonDecoder struct {
	i interface{}
}

func (j jsonDecoder) Scan(dest interface{}) error {
	if dest == nil {
		return errors.New("nil value")
	}
	b, ok := dest.([]byte)
	if !ok {
		str, ok := dest.(string)
		if !ok {
			return fmt.Errorf("expected []byte or string got %T", dest)
		}
		b = []byte(str)
	}
	if err := json.Unmarshal(b, &j.i); err != nil {
		return fmt.Errorf("unmarshal: %v", err)
	}
	return nil
}

// Querier provides an Abstraction between Conn vs Trans.
type Querier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// Scanner provides an Abstraction between row vs rows.
type Scanner interface {
	Scan(dest ...interface{}) error
}

func (f Flavor) Translate(query string) string {
	// TODO(ericchiang): Heavy cashing.
	for _, r := range f.queryReplacers {
		query = r.re.ReplaceAllString(query, r.with)
	}
	return query
}

// TranslateArgs Translates query parameters that may be unique to
// a specific SQL Flavor. For example, standardizing "time.Time"
// types to UTC for clients that don't provide timezone support.
func (c *Conn) TranslateArgs(args []interface{}) []interface{} {
	if c.Flavor.supportsTimezones {
		return args
	}

	for i, arg := range args {
		if t, ok := arg.(time.Time); ok {
			args[i] = t.UTC()
		}
	}
	return args
}

// conn is the main database connection.
type Conn struct {
	DbRo               *sql.DB
	DbWrite            *sql.DB
	Flavor             Flavor
	Logger             logrus.FieldLogger
	PrometheusMetrics  *telemetry.PrometheusMetrics
	CacheClient        cache.Cache
	AlreadyExistsCheck func(err error) bool
}

func (c *Conn) Close() error {
	_ = c.DbRo.Close()
	return c.DbWrite.Close()
}

// conn implements the same method signatures as encoding/sql.DB.

func (c *Conn) Exec(query string, args ...interface{}) (sql.Result, error) {
	//  A todo context until context is passed to this function
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_exec",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer c.recordElapsedTime(time.Now())
	defer c.recordExecTime(time.Now())
	query = c.Flavor.Translate(query)
	return c.DbWrite.Exec(query, c.TranslateArgs(args)...)
}

func (c *Conn) Query(query string, args ...interface{}) (*sql.Rows, error) {
	//  A todo context until context is passed to this function
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_query",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer c.recordElapsedTime(time.Now())
	defer c.recordQueryTime(time.Now())
	query = c.Flavor.Translate(query)
	return c.DbRo.Query(query, c.TranslateArgs(args)...)
}

func (c *Conn) QueryRow(query string, args ...interface{}) *sql.Row {
	//  A todo context until context is passed to this function
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_query_row",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer c.recordElapsedTime(time.Now())
	defer c.recordQueryTime(time.Now())
	query = c.Flavor.Translate(query)
	return c.DbRo.QueryRow(query, c.TranslateArgs(args)...)
}

// ExecTx runs a method which operates on a Transaction.
func (c *Conn) ExecTx(fn func(tx *Trans) error) error {
	defer c.recordElapsedTime(time.Now())
	defer c.recordExecTime(time.Now())
	if c.Flavor.executeTx != nil {
		return c.Flavor.executeTx(c.DbWrite, func(sqlTx *sql.Tx) error {
			return fn(&Trans{sqlTx, c})
		})
	}

	sqlTx, err := c.DbWrite.Begin()
	if err != nil {
		return err
	}
	if err := fn(&Trans{sqlTx, c}); err != nil {
		sqlTx.Rollback()
		return err
	}
	return sqlTx.Commit()
}

type Trans struct {
	tx *sql.Tx
	c  *Conn
}

// Trans implements the same method signatures as encoding/sql.Tx.

func (t *Trans) Exec(query string, args ...interface{}) (sql.Result, error) {
	//  A todo context until context is passed to this function
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_tx_exec",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer t.c.recordElapsedTime(time.Now())
	defer t.c.recordExecTime(time.Now())
	query = t.c.Flavor.Translate(query)
	return t.tx.Exec(query, t.c.TranslateArgs(args)...)
}

func (t *Trans) Query(query string, args ...interface{}) (*sql.Rows, error) {
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_tx_query",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer t.c.recordElapsedTime(time.Now())
	defer t.c.recordQueryTime(time.Now())
	query = t.c.Flavor.Translate(query)
	return t.tx.Query(query, t.c.TranslateArgs(args)...)
}

func (t *Trans) QueryRow(query string, args ...interface{}) *sql.Row {
	ctx := context.TODO()
	span, ctx := opentracing.StartSpanFromContext(
		ctx,
		"db_tx_queryrow",
	)
	defer span.Finish()
	span = span.SetTag("db.query", query)
	defer t.c.recordElapsedTime(time.Now())
	defer t.c.recordQueryTime(time.Now())
	query = t.c.Flavor.Translate(query)
	return t.tx.QueryRow(query, t.c.TranslateArgs(args)...)
}
