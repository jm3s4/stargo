load("@std//app.star", "app")
load("@std//sql.star", "sql")
load("@std//schema.star", "s")

api = app.new()
db = sql.sqlite(url = "file:sample12?mode=memory&cache=shared", max_open = 1)

db.exec("CREATE TABLE IF NOT EXISTS notes (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT, content TEXT)")

def create_note(ctx):
    affected = db.exec(
        "INSERT INTO notes (title, content) VALUES (:t, :c)",
        t = ctx.body["title"],
        c = ctx.body["content"],
    )
    return 201, {"rows_affected": affected}

def list_notes(ctx):
    notes = db.query("SELECT id, title, content FROM notes ORDER BY id DESC")
    return 200, notes

def get_note(ctx):
    note = db.query_one("SELECT id, title, content FROM notes WHERE id = :id", id = ctx.path["id"])
    if not note:
        return 404, {"error": "Note not found"}
    return 200, note

api.post("/notes", input = {"body": s.object({"title": s.string(), "content": s.string()})}, handler = create_note)
api.get("/notes", handler = list_notes)
api.get("/notes/{id}", input = {"path": {"id": s.int(min = 1)}}, handler = get_note)