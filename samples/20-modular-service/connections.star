load("@std//sql.star", "sql")

db = sql.sqlite(url = "file:orders_prod?mode=memory&cache=shared", max_open = 1)

db.exec("""
CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_email TEXT,
    item_count INTEGER,
    total_amount REAL,
    status TEXT
)
""")