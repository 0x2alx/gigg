package store

import (
	"context"
	"database/sql"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// pgSchemaDrift: known, intended differences between the migrated SQLite and PostgreSQL schemas, as
// the drift lines the test prints, each with its reason. Keep it short; a forgotten twin is a fix in
// migrations_pg/, not an entry here.
var pgSchemaDrift = map[string]string{}

// TestPGSchemaParity: the PostgreSQL schema (baseline plus twins) matches SQLite's after all
// migrations: tables, columns (type class, NOT NULL, default), primary keys, unique constraints and
// named indexes (columns, uniqueness, partial or not). Runs with the PostgreSQL suite (dev/check-pg.sh).
// Not compared: CHECKs, foreign keys, triggers, collations (COLLATE NOCASE vs citext), the text of
// index expressions and WHERE clauses.
func TestPGSchemaParity(t *testing.T) {
	if os.Getenv("GIGG_TEST_DATABASE_URL") == "" {
		t.Skip("PostgreSQL only (GIGG_TEST_DATABASE_URL)")
	}
	ctx := context.Background()
	lite, err := OpenDB(ctx, t.TempDir(), "", quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer lite.Close()
	pg, err := Open(ctx, t.TempDir(), quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	a, err := sqliteSchema(ctx, lite.R)
	if err != nil {
		t.Fatal(err)
	}
	b, err := pgSchema(ctx, pg.R)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) < 100 || len(b) < 100 {
		t.Fatalf("schema read looks empty: %d SQLite, %d PostgreSQL entries", len(a), len(b))
	}
	used := map[string]bool{}
	for _, d := range schemaDiff(a, b) {
		if _, ok := pgSchemaDrift[d]; ok {
			used[d] = true
			continue
		}
		t.Errorf("schema drift: %s", d)
	}
	for d := range pgSchemaDrift {
		if !used[d] {
			t.Errorf("pgSchemaDrift entry no longer seen, remove it: %s", d)
		}
	}
	if t.Failed() {
		t.Log("fix: add the missing part as a new migration in the tree that lacks it (migrations/ or migrations_pg/)")
	}
}

// schemaDiff: one line per key missing on a side or described differently.
func schemaDiff(lite, pg map[string]string) []string {
	var out []string
	for k, v := range lite {
		w, ok := pg[k]
		switch {
		case !ok:
			out = append(out, k+": only in SQLite ("+v+")")
		case v != w:
			out = append(out, k+": SQLite "+v+", PostgreSQL "+w)
		}
	}
	for k, w := range pg {
		if _, ok := lite[k]; !ok {
			out = append(out, k+": only in PostgreSQL ("+w+")")
		}
	}
	sort.Strings(out)
	return out
}

// typeClass maps a declared type (SQLite) or udt name (PostgreSQL) to the class both sides share.
func typeClass(t string) string {
	switch t = strings.ToLower(t); {
	case strings.Contains(t, "int"): // INTEGER, BIGINT; int2/int4/int8
		return "int"
	case t == "text" || t == "citext" || t == "varchar" || t == "bpchar":
		return "text"
	case t == "real" || t == "float4" || t == "float8" || t == "numeric":
		return "real"
	case t == "blob" || t == "bytea":
		return "blob"
	}
	return "?" + t
}

var pgCast = regexp.MustCompile(`::[a-z ]+(\[\])?$`)

// normDefault: a default as both sides spell it: PostgreSQL's ::casts dropped, a quoted number unquoted.
func normDefault(d sql.NullString) string {
	if !d.Valid {
		return "none"
	}
	s := strings.TrimSpace(d.String)
	for {
		t := strings.TrimSuffix(strings.TrimPrefix(pgCast.ReplaceAllString(s, ""), "("), ")")
		if t == s {
			break
		}
		s = t
	}
	if len(s) > 2 && s[0] == '\'' && strings.Trim(s[1:len(s)-1], "-0123456789.") == "" {
		s = s[1 : len(s)-1]
	}
	return "default " + s
}

func column(class string, notNull bool, def sql.NullString) string {
	n := "null"
	if notNull {
		n = "not null"
	}
	return class + " " + n + " " + normDefault(def)
}

func sqliteSchema(ctx context.Context, db *sql.DB) (map[string]string, error) {
	out := map[string]string{}
	var tables []string
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT GLOB 'sqlite_*' ORDER BY name")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, err
		}
		tables = append(tables, n)
	}
	rows.Close()
	for _, tb := range tables {
		out["table "+tb] = "present"
		pk := map[int]string{}
		rows, err := db.QueryContext(ctx, "SELECT name, type, \"notnull\", dflt_value, pk FROM pragma_table_info('"+tb+"')")
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var name, typ string
			var notNull bool
			var def sql.NullString
			var pkPos int
			if err := rows.Scan(&name, &typ, &notNull, &def, &pkPos); err != nil {
				rows.Close()
				return nil, err
			}
			if pkPos > 0 { // SQLite lets a non-INTEGER PRIMARY KEY hold NULL unless declared NOT NULL; PostgreSQL never
				pk[pkPos] = name
				notNull = true
			}
			out["column "+tb+"."+name] = column(typeClass(typ), notNull, def)
		}
		rows.Close()
		if len(pk) > 0 {
			cols := make([]string, len(pk))
			for i := range cols {
				cols[i] = pk[i+1]
			}
			out["primary key "+tb] = strings.Join(cols, ",")
		}
		type idx struct {
			name, origin    string
			unique, partial bool
		}
		var idxs []idx
		rows, err = db.QueryContext(ctx, "SELECT name, \"unique\", origin, partial FROM pragma_index_list('"+tb+"')")
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var i idx
			if err := rows.Scan(&i.name, &i.unique, &i.origin, &i.partial); err != nil {
				rows.Close()
				return nil, err
			}
			idxs = append(idxs, i)
		}
		rows.Close()
		for _, i := range idxs {
			if i.origin == "pk" { // compared as "primary key" above
				continue
			}
			var cols []string
			rows, err := db.QueryContext(ctx, "SELECT COALESCE(name, '<expr>') FROM pragma_index_info('"+i.name+"') ORDER BY seqno")
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var c string
				if err := rows.Scan(&c); err != nil {
					rows.Close()
					return nil, err
				}
				cols = append(cols, c)
			}
			rows.Close()
			addIndex(out, tb, i.name, strings.Join(cols, ","), i.origin == "u", i.unique, i.partial)
		}
	}
	return out, nil
}

// addIndex: a unique constraint is keyed by its columns (each dialect names its backing index its
// own way); a named index by its name.
func addIndex(out map[string]string, table, name, cols string, constraint, unique, partial bool) {
	if constraint {
		out["unique "+table+"("+cols+")"] = "constraint"
		return
	}
	d := "index on " + table + "(" + cols + ")"
	if unique {
		d = "unique " + d
	}
	if partial {
		d += " partial"
	}
	out["index "+name] = d
}

func pgSchema(ctx context.Context, db *sql.DB) (map[string]string, error) {
	out := map[string]string{}
	rows, err := db.QueryContext(ctx, `SELECT table_name FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, err
		}
		out["table "+n] = "present"
	}
	rows.Close()
	rows, err = db.QueryContext(ctx, `SELECT table_name, column_name, udt_name, is_nullable = 'NO', column_default
		FROM information_schema.columns WHERE table_schema = current_schema()`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var tb, name, udt string
		var notNull bool
		var def sql.NullString
		if err := rows.Scan(&tb, &name, &udt, &notNull, &def); err != nil {
			rows.Close()
			return nil, err
		}
		out["column "+tb+"."+name] = column(typeClass(udt), notNull, def) // an identity column has no default, as INTEGER PRIMARY KEY
	}
	rows.Close()
	rows, err = db.QueryContext(ctx, `SELECT t.relname, i.relname, ix.indisprimary, ix.indisunique, ix.indpred IS NOT NULL,
			EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = ix.indexrelid AND c.contype = 'u'),
			(SELECT string_agg(COALESCE(a.attname::text, '<expr>'), ',' ORDER BY k)
			 FROM generate_series(0, ix.indnkeyatts - 1) k
			 LEFT JOIN pg_attribute a ON a.attrelid = ix.indrelid AND a.attnum = ix.indkey[k] AND ix.indkey[k] <> 0)
		FROM pg_index ix JOIN pg_class i ON i.oid = ix.indexrelid JOIN pg_class t ON t.oid = ix.indrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace WHERE n.nspname = current_schema()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tb, name, cols string
		var primary, unique, partial, constraint bool
		if err := rows.Scan(&tb, &name, &primary, &unique, &partial, &constraint, &cols); err != nil {
			return nil, err
		}
		if primary {
			out["primary key "+tb] = cols
			continue
		}
		addIndex(out, tb, name, cols, constraint, unique, partial)
	}
	return out, rows.Err()
}
