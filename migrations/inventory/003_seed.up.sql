INSERT INTO items(name, qty, price)
SELECT seed.name, seed.qty, seed.price
FROM (VALUES
    ('Ноутбук', 10, 80000),
    ('Мышь', 50, 1500),
    ('Клавиатура', 30, 3000)
) AS seed(name, qty, price)
WHERE NOT EXISTS (SELECT 1 FROM items WHERE items.name = seed.name);
