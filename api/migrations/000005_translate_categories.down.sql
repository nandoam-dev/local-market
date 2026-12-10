UPDATE categories c
SET name = v.old_name,
    slug = v.old_slug
FROM (VALUES
    ('seni-lukisan',    'Art & Paintings',    'art-paintings'),
    ('tas-aksesori',    'Bags & Accessories', 'bags-accessories'),
    ('dekorasi-rumah',  'Home Decor',         'home-decor'),
    ('perhiasan',       'Jewelry',            'jewelry'),
    ('lainnya',         'Other',              'other'),
    ('gerabah-keramik', 'Pottery & Ceramics', 'pottery-ceramics'),
    ('tekstil-tenun',   'Textiles & Weaving', 'textiles-weaving'),
    ('kerajinan-kayu',  'Woodwork',           'woodwork')
) AS v(new_slug, old_name, old_slug)
WHERE c.slug = v.new_slug;