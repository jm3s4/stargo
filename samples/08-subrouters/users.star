load("@std//app.star", "router")

users = router.new()

def list_users(ctx):
    return 200, [{"id": 1, "name": "Alice"}, {"id": 2, "name": "Bob"}]

def get_user(ctx):
    return 200, {"id": ctx.path["id"], "name": "Alice"}

users.get("/", handler = list_users)
users.get("/{id}", handler = get_user)