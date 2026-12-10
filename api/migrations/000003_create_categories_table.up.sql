CREATE TABLE categories (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    slug       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT categories_slug_key UNIQUE (slug)
);

INSERT INTO categories (name, slug) VALUES
    ('Pottery & Ceramics', 'pottery-ceramics'),
    ('Textiles & Weaving', 'textiles-weaving'),
    ('Woodwork', 'woodwork'),
    ('Jewelry', 'jewelry'),
    ('Bags & Accessories', 'bags-accessories'),
    ('Home Decor', 'home-decor'),
    ('Art & Paintings', 'art-paintings'),
    ('Other', 'other');