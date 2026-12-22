package livedb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/schema"
)

// Apply runs the statements of a script, in order, on one connection. Disabled statements are left out. When a
// statement fails, or a verification query returns a row, Apply rolls back the transaction of the script (where
// the engine has one: not MySQL) and returns an *Error that names the statement.
//
// conn must be a single connection (*sql.Conn or a *sql.Tx-free handle of one connection), because the script
// sets its own transaction and, for SQLite, switches foreign keys off for the time of a table rebuild. Apply
// restores the foreign key setting the connection had. With a pool use ApplyDB.
func Apply(ctx context.Context, conn Execer, sc *ddl.Script) error {
	inTx := false
	keysOff := false  // skrypt wyłączył klucze obce, które były włączone
	legacyOn := false // skrypt włączył tryb legacy_alter_table
	restore := func() {
		if inTx {
			conn.ExecContext(ctx, "ROLLBACK")
			inTx = false
		}
		if legacyOn {
			conn.ExecContext(ctx, "PRAGMA legacy_alter_table=OFF")
			legacyOn = false
		}
		if keysOff {
			conn.ExecContext(ctx, "PRAGMA foreign_keys=ON")
			keysOff = false
		}
	}
	for i, st := range sc.Statements {
		if st.Disabled || st.SQL == "" {
			continue
		}
		fail := func(code, message string, err error) error {
			restore()
			return &Error{Code: code, Message: message, Statement: i, SQL: st.SQL, Err: err}
		}
		switch st.Kind {
		case ddl.Verify:
			rs, err := conn.QueryContext(ctx, st.SQL)
			if err != nil {
				return fail(ErrExec, fmt.Sprintf("statement %d failed", i+1), err)
			}
			found := rs.Next()
			rs.Close()
			if found {
				return fail(ErrVerify, fmt.Sprintf("the verification query (statement %d) returned rows", i+1), nil)
			}
			continue
		case ddl.Pragma:
			compact := strings.ToLower(strings.ReplaceAll(st.SQL, " ", ""))
			if sc.Engine == schema.SQLite && compact == "pragmaforeign_keys=off" {
				on, err := pragmaOn(ctx, conn)
				if err != nil {
					return fail(ErrExec, fmt.Sprintf("statement %d failed", i+1), err)
				}
				if !on {
					continue // już wyłączone: niczego nie zmieniamy i niczego nie przywracamy
				}
				if _, err := conn.ExecContext(ctx, st.SQL); err != nil {
					return fail(ErrExec, fmt.Sprintf("statement %d failed", i+1), err)
				}
				keysOff = true
				continue
			}
			if sc.Engine == schema.SQLite && compact == "pragmaforeign_keys=on" {
				if keysOff {
					if _, err := conn.ExecContext(ctx, st.SQL); err != nil {
						return fail(ErrExec, fmt.Sprintf("statement %d failed", i+1), err)
					}
					keysOff = false
				}
				continue
			}
		}
		if _, err := conn.ExecContext(ctx, st.SQL); err != nil {
			return fail(ErrExec, fmt.Sprintf("statement %d failed", i+1), err)
		}
		switch st.Kind {
		case ddl.Pragma:
			if sc.Engine == schema.SQLite {
				switch strings.ToLower(strings.ReplaceAll(st.SQL, " ", "")) {
				case "pragmalegacy_alter_table=on":
					legacyOn = true
				case "pragmalegacy_alter_table=off":
					legacyOn = false
				}
			}
		case ddl.Begin:
			inTx = true
		case ddl.Commit:
			inTx = false
		}
	}
	restore()
	return nil
}

func pragmaOn(ctx context.Context, conn Execer) (bool, error) {
	rs, err := conn.QueryContext(ctx, "PRAGMA foreign_keys")
	if err != nil {
		return false, err
	}
	defer rs.Close()
	on := 0
	if rs.Next() {
		if err := rs.Scan(&on); err != nil {
			return false, err
		}
	}
	return on != 0, rs.Err()
}

// ApplyDB takes one connection from the pool, runs the script on it with Apply and gives the connection back.
func ApplyDB(ctx context.Context, db *sql.DB, sc *ddl.Script) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return &Error{Code: ErrExec, Message: "no connection for the script", Statement: -1, Err: err}
	}
	defer conn.Close()
	return Apply(ctx, conn, sc)
}
