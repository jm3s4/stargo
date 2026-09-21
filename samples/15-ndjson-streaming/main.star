load("@std//app.star", "app")
load("@std//sql.star", "sql")
load("@std//stream.star", "stream")

api = app.new()
db = sql.sqlite(url = "file:sample15?mode=memory&cache=shared", max_open = 1)
db.exec("CREATE TABLE IF NOT EXISTS audit_logs (id INTEGER PRIMARY KEY, action TEXT)")
db.exec("INSERT OR IGNORE INTO audit_logs (id, action) VALUES (1, 'login'), (2, 'update'), (3, 'logout')")

def export_logs(ctx):
    # Stream rows directly from database cursor without memory buffering
    cursor = db.stream("SELECT id, action FROM audit_logs ORDER BY id ASC")
    return stream.ndjson(source = cursor, flush_every = 2)

api.get("/export/logs", handler = export_logs)