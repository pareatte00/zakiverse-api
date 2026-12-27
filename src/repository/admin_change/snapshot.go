package adminchange

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// snapshots maps an admin route's resource to the query that reads one of them,
// with the rows its own routes also change.
var snapshots = map[string]string{
	"anime": `SELECT to_jsonb(t) FROM anime t WHERE id = $1`,
	"card": `SELECT to_jsonb(t) || jsonb_build_object('tag', g.name, 'anime', a.title)
		FROM card t JOIN card_tag g ON g.id = t.tag_id JOIN anime a ON a.id = t.anime_id WHERE t.id = $1`,
	"card-tag":      `SELECT to_jsonb(t) FROM card_tag t WHERE id = $1`,
	"check-in-plan": `SELECT to_jsonb(t) FROM check_in_plan t WHERE id = $1`,
	"pack": `SELECT to_jsonb(t) || jsonb_build_object('cards', COALESCE((
		SELECT jsonb_object_agg(c.id, jsonb_build_object('name', c.name, 'weight', pc.weight, 'is_featured', pc.is_featured, 'featured_rate', pc.featured_rate))
		FROM pack_card pc JOIN card c ON c.id = pc.card_id WHERE pc.pack_id = t.id), '{}'))
		FROM pack t WHERE id = $1`,
	"pack-pool": `SELECT to_jsonb(t) || jsonb_build_object('packs', COALESCE((
		SELECT jsonb_object_agg(p.id, jsonb_build_object('name', p.name, 'sort_order', p.sort_order, 'rotation_order', p.rotation_order))
		FROM pack p WHERE p.pool_id = t.id), '{}'))
		FROM pack_pool t WHERE id = $1`,
}

// Snapshot reads a resource as JSON. found is false when it does not exist or
// the resource has no snapshot.
func (r *Repository) Snapshot(ctx context.Context, resource string, id uuid.UUID) (data []byte, found bool, err error) {
	query, ok := snapshots[resource]
	if !ok {
		return nil, false, nil
	}
	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, false, trace.Wrap(err)
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&data); err != nil {
			return nil, false, trace.Wrap(err)
		}
		found = true
	}
	return data, found, trace.Wrap(rows.Err())
}
