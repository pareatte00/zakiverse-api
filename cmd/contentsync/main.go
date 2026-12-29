// Command contentsync sends the game content of the local database to the live
// one: anime, cards, tags, packs, pools, daily rewards and combine sets. Players
// are never touched, and nothing but a card's place in a pack or set is ever
// removed.
//
//	go run ./cmd/contentsync             shows what would change, and its code
//	go run ./cmd/contentsync -send CODE  sends exactly that
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

const maxRowsAtOnce = 200

func main() {
	log.SetFlags(0)
	from := flag.String("from", "postgres://postgres@localhost:55433/zakiverse-db?sslmode=disable", "database to read")
	to := flag.String("to", "deploy/settings/database-url.txt", "database to change, or a file with its address")
	send := flag.String("send", "", "code of the preview to send")
	flag.Parse()

	target := *to
	if !strings.Contains(target, "://") {
		content, err := os.ReadFile(target)
		if err != nil {
			log.Fatal(err)
		}
		target = strings.TrimSpace(string(content))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := run(ctx, *from, target, *send); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, from, to, send string) error {
	source, err := begin(ctx, from, true)
	if err != nil {
		return fmt.Errorf("local database: %w", err)
	}
	defer func() { _ = source.Rollback() }()
	target, err := begin(ctx, to, send == "")
	if err != nil {
		return fmt.Errorf("live database: %w", err)
	}
	defer func() { _ = target.Rollback() }()

	if send != "" {
		// Nobody changes the content between the comparison and the commit.
		for _, t := range tables {
			if _, err := target.ExecContext(ctx, "LOCK TABLE "+t.name+" IN SHARE ROW EXCLUSIVE MODE"); err != nil {
				return err
			}
		}
	}

	var changes []change
	for _, t := range tables {
		local, err := load(ctx, source, t)
		if err != nil {
			return fmt.Errorf("local %s: %w", t.name, err)
		}
		live, err := load(ctx, target, t)
		if err != nil {
			return fmt.Errorf("live %s: %w", t.name, err)
		}
		found, err := compare(t, local, live)
		if err != nil {
			return err
		}
		changes = append(changes, found...)
	}

	code := codeOf(changes)
	fmt.Print(describe(changes))
	if code == "" {
		fmt.Println("Nothing to send.")
		return nil
	}
	if send == "" {
		fmt.Printf("\nTo send this: go run ./cmd/contentsync -send %s\n", code)
		return nil
	}
	if send != code {
		return fmt.Errorf("the content changed since that preview; nothing was sent, look at the new one (%s)", code)
	}

	// Removals first: a card can come back to a pack as a new row.
	slices.SortStableFunc(changes, func(a, b change) int { return order(a) - order(b) })
	for len(changes) > 0 {
		c := changes[0]
		// New rows go together: one by one takes minutes to a faraway database.
		size := 1
		for c.kind == added && size < min(len(changes), maxRowsAtOnce) && changes[size].kind == added && changes[size].table.name == c.table.name {
			size++
		}
		if err := apply(ctx, target, changes[:size]); err != nil {
			return fmt.Errorf("%s %s: %w; nothing was sent", c.table.name, c.label, err)
		}
		changes = changes[size:]
	}
	if err := target.Commit(); err != nil {
		return err
	}
	fmt.Println("\nSent.")
	return nil
}

func begin(ctx context.Context, url string, readOnly bool) (*sql.Tx, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: readOnly})
	if err != nil {
		return nil, err
	}
	// Times are compared as text.
	_, err = tx.ExecContext(ctx, "SET LOCAL TimeZone = 'UTC'")
	return tx, err
}

func load(ctx context.Context, tx *sql.Tx, t table) (content, error) {
	out := content{rows: map[string]row{}}
	columns, err := tx.QueryContext(ctx, "SELECT column_name FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 ORDER BY 1", t.name)
	if err != nil {
		return out, err
	}
	defer func() { _ = columns.Close() }()
	for columns.Next() {
		var name string
		if err := columns.Scan(&name); err != nil {
			return out, err
		}
		out.columns = append(out.columns, name)
	}
	if err := columns.Err(); err != nil {
		return out, err
	}

	rows, err := tx.QueryContext(ctx, "SELECT to_jsonb(t) FROM "+t.name+" t")
	if err != nil {
		return out, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return out, err
		}
		var r row
		if err := json.Unmarshal(data, &r); err != nil {
			return out, err
		}
		out.rows[r.text("id")] = r
	}
	return out, rows.Err()
}

func order(c change) int {
	if c.kind == removed {
		return 0
	}
	return 1
}

// apply makes one change, or adds several new rows of one table.
func apply(ctx context.Context, tx *sql.Tx, changes []change) error {
	c := changes[0]
	switch c.kind {
	case kept:
		return nil
	case removed:
		_, err := tx.ExecContext(ctx, "DELETE FROM "+c.table.name+" WHERE id = $1", c.id)
		return err
	}

	columns := slices.Sorted(maps.Keys(c.values))
	list := `"` + strings.Join(columns, `", "`) + `"`
	if c.kind == added {
		rows := make([]row, len(changes))
		for i, c := range changes {
			rows[i] = c.values
		}
		data, err := json.Marshal(rows)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, fmt.Sprintf("INSERT INTO %[1]s (%[2]s) SELECT %[2]s FROM jsonb_populate_recordset(NULL::%[1]s, $1)", c.table.name, list), data)
		return err
	}
	data, err := json.Marshal(c.values)
	if err != nil {
		return err
	}
	now := ""
	if c.table.hasTimes() {
		now = ", updated_at = NOW()"
	}
	_, err = tx.ExecContext(ctx, fmt.Sprintf("UPDATE %[1]s SET (%[2]s) = (SELECT %[2]s FROM jsonb_populate_record(NULL::%[1]s, $2))%[3]s WHERE id = $1", c.table.name, list, now), c.id, data)
	return err
}
