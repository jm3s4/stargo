load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

def get_user(ctx):
    # Coerced to int64 before the handler executes
    user_id = ctx.path["id"]
    return 200, {
        "id": user_id,
        "type": type(user_id),
    }

api.get(
    "/users/{id}",
    summary = "Retrieve user by path ID",
    input = {
        "path": {"id": s.int(min = 1)},
    },
    handler = get_user,
)