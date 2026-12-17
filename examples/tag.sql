-- Apenas para uma base local de desenvolvimento.
BEGIN;
INSERT INTO tags(public_id, access_until)
VALUES ('11111111-1111-4111-8111-111111111111', now() + interval '1 month');

INSERT INTO tag_revisions(tag_id, number, description, fields)
SELECT id, 1, 'Megui', '[
    {"label":"Cidade","kind":"text","value":"Campinas, SP","public":true},
    {"label":"Endereço","kind":"text","value":"Dado privado","public":false}
]'
FROM tags WHERE public_id = '11111111-1111-4111-8111-111111111111';

UPDATE tags SET current_revision = 1
WHERE public_id = '11111111-1111-4111-8111-111111111111';
COMMIT;
