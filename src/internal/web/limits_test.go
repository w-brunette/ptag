package web

import (
	"github.com/w-brunette/ptag/src/tags"
	"github.com/w-brunette/ptag/src/tags/api"
	"testing"
)

func TestAccountLimitsPostgres(t *testing.T) {
	db := testDB(t)
	svc := tags.New(db)
	ctx := t.Context()
	var owner string
	if err := db.Raw("INSERT INTO customers(email) VALUES ('limits@example.org') RETURNING id").Scan(&owner).Error; err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if err := db.Exec(q, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO tags(customer_id,model,paused) SELECT ?,'pet',true FROM generate_series(1,2)", owner)
	id, err := svc.IssueQR(ctx, owner, "pet", "third")
	if err != nil {
		t.Fatal(err)
	}
	if retry, err := svc.IssueQR(ctx, owner, "pet", "third"); err != nil || retry != id {
		t.Fatal(retry, err)
	}
	if _, err := svc.IssueQR(ctx, owner, "pet", "next"); err != api.ErrTagLimit {
		t.Fatal(err)
	}
	exec("UPDATE customers SET personal_until=now()+interval '1 day'")
	exec("INSERT INTO tags(customer_id,model) SELECT ?,'pet' FROM generate_series(1,16)", owner)
	if _, err := svc.IssueQR(ctx, owner, "pet", "next"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.IssueQR(ctx, owner, "pet", "extra"); err != api.ErrTagLimit {
		t.Fatal(err)
	}
	exec("INSERT INTO tag_revisions(tag_id,number,description) SELECT id,1,'Pet' FROM tags WHERE public_id=?", id)
	exec("UPDATE tags SET current_revision=1,lost=true,access_until=now()+interval '1 day' WHERE public_id=?", id)
	exec(`INSERT INTO tag_readings(tag_id,reason,read_at)
 SELECT (SELECT id FROM tags WHERE paused LIMIT 1),'paused',now() FROM generate_series(1,999)`)
	for i := 0; i < 2; i++ {
		p, err := svc.Read(ctx, id)
		if err != nil || !p.Lost || p.ReadingID == "" {
			t.Fatal(p, err)
		}
		if i == 1 {
			if err := svc.Contact(ctx, id, p.ReadingID, "Encontrei", nil, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	var n int
	if err := db.Raw("SELECT count(*) FROM tag_readings WHERE NOT contact_only").Scan(&n).Error; err != nil || n != 1000 {
		t.Fatal(n, err)
	}

	exec("UPDATE customers SET plus=true WHERE id=?", owner)
	exec("INSERT INTO tags(customer_id,model,paused) SELECT ?,'pet',true FROM generate_series(1,79)", owner)
	if _, err := svc.IssueQR(ctx, owner, "pet", "hundred"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.IssueQR(ctx, owner, "pet", "overflow"); err != api.ErrTagLimit {
		t.Fatal(err)
	}
	exec(`INSERT INTO tag_readings(tag_id,reason,read_at)
 SELECT (SELECT id FROM tags WHERE paused LIMIT 1),'paused',now() FROM generate_series(1,3999)`)
	for i := 0; i < 2; i++ {
		if _, err := svc.Read(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Raw("SELECT count(*) FROM tag_readings WHERE NOT contact_only").Scan(&n).Error; err != nil || n != 5000 {
		t.Fatal(n, err)
	}
	exec("UPDATE customers SET personal_until=now()-interval '1 day' WHERE id=?", owner)
	if _, err := svc.IssueQR(ctx, owner, "pet", "expired"); err != api.ErrTagLimit {
		t.Fatal(err)
	}
}

func TestDynamicFieldsPostgres(t *testing.T) {
	db := testDB(t)
	svc := tags.New(db)
	ctx := t.Context()
	var owner string
	if err := db.Raw("INSERT INTO customers(email,personal_until) VALUES ('fields@example.org',now()+interval '1 year') RETURNING id").Scan(&owner).Error; err != nil {
		t.Fatal(err)
	}
	id, err := svc.IssueQR(ctx, owner, "pet", "fields")
	if err != nil {
		t.Fatal(err)
	}
	edit := api.Edit{Profile: api.Revision{Description: "Ficha"}}
	field := api.Field{Label: "Nome", Kind: "text", Value: "Lua", Public: true}
	for range 10 {
		edit.Profile.Fields = append(edit.Profile.Fields, field)
	}
	if err := svc.Publish(ctx, owner, id, edit); err != nil {
		t.Fatal(err)
	}
	edit.Base = 1
	edit.Profile.Fields = append(edit.Profile.Fields, field)
	if err := svc.Publish(ctx, owner, id, edit); err != api.ErrFieldLimit {
		t.Fatal(err)
	}
}
