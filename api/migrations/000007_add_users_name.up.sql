ALTER TABLE users ADD COLUMN name VARCHAR(100) NOT NULL DEFAULT '';

-- existing test users get the part of their email before the @
UPDATE users SET name = split_part(email, '@', 1) WHERE name = '';

-- from now on the app must always provide a name
ALTER TABLE users ALTER COLUMN name DROP DEFAULT;