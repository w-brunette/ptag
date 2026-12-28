package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

func (r Repository) Activity(ctx context.Context, owner, publicID string) (repository.Activity, error) {
	var a repository.Activity
	db := r.DB.WithContext(ctx)
	scope := `WITH owned AS (
 SELECT t.id,t.public_id,t.current_revision FROM tags t
 JOIN customers c ON c.id=t.customer_id AND c.personal_until>now()
 WHERE t.customer_id=?`
	args := []any{owner}
	if publicID != "" {
		scope += " AND t.public_id::text=?"
		args = append(args, publicID)
	}
	scope += ") "
	// Count each kind before limiting the rows shown on the dashboard.
	var rows []struct {
		repository.ActivityEvent
		Lat, Lon string
	}
	err := db.Raw(scope+`
 , readings AS (
 SELECT r.tag_id,r.id,r.read_at,`+monthlyReadingRank+` AS position
 FROM owned t JOIN tag_readings r ON r.tag_id=t.id
 WHERE NOT r.contact_only AND r.read_at >= now()-interval '30 days'
 ), events AS (
 SELECT tag_id AS id, 'read' AS kind, read_at AS at, '' AS borrower,id AS reading_id
 FROM readings WHERE position<=?
 UNION ALL
 SELECT t.id, e.kind, e.at, l.borrower,NULL
 FROM owned t JOIN tag_loans l ON l.tag_id=t.id
 CROSS JOIN LATERAL (VALUES ('out',l.checked_out_at),('in',l.returned_at)) e(kind,at)
 WHERE e.at >= now()-interval '30 days'
 ), ranked AS (
 SELECT *,count(*) OVER (PARTITION BY kind) AS total,
 row_number() OVER (PARTITION BY kind ORDER BY at DESC,id) AS position FROM events
 )
 SELECT e.kind,e.at,e.borrower,e.total,t.public_id,v.description,
 NULL AS lat,NULL AS lon,e.position
 FROM ranked e JOIN owned t ON t.id=e.id
 LEFT JOIN tag_revisions v ON (v.tag_id,v.number)=(t.id,t.current_revision)
 WHERE e.position<=3
 UNION ALL
 SELECT 'region',NULL,NULL,count(*),NULL,NULL,
 round(m.latitude,1)::text,round(m.longitude,1)::text,NULL
 FROM events e JOIN tag_messages m ON m.reading_id=e.reading_id
 WHERE m.latitude IS NOT NULL
 GROUP BY 7,8
 ORDER BY position,total DESC,lat,lon`, append(args, api.MonthlyReadings)...).Scan(&rows).Error
	if err != nil {
		return a, err
	}
	for _, row := range rows {
		switch row.Kind {
		case "region":
			a.Regions = append(a.Regions, repository.Region{Lat: row.Lat, Lon: row.Lon, Readings: row.Total})
			continue
		case "read":
			a.Reads = row.Total
		case "out":
			a.Checkouts = row.Total
		case "in":
			a.Returns = row.Total
		}
		a.Recent = append(a.Recent, row.ActivityEvent)
	}
	return a, nil
}
