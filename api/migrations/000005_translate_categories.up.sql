UPDATE categories c
SET name = v.new_name,
    slug = v.new_slug
FROM (VALUES
    ('art-paintings',    'Seni & Lukisan',    'seni-lukisan'),
    ('bags-accessories', 'Tas & Aksesori',    'tas-aksesori'),
    ('home-decor',       'Dekorasi Rumah',    'dekorasi-rumah'),
    ('jewelry',          'Perhiasan',         'perhiasan'),
    ('other',            'Lainnya',           'lainnya'),
    ('pottery-ceramics', 'Gerabah & Keramik', 'gerabah-keramik'),
    ('textiles-weaving', 'Tekstil & Tenun',   'tekstil-tenun'),
    ('woodwork',         'Kerajinan Kayu',    'kerajinan-kayu')
) AS v(old_slug, new_name, new_slug)
WHERE c.slug = v.old_slug;