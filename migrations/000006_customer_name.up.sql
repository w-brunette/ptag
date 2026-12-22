ALTER TABLE customers ADD COLUMN display_name text
    CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 80);
