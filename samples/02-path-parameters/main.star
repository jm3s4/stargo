load("@std//route.star", "route")
load("@std//schema.star", "s")

def get_user_by_id(ctx):
    user_id = ctx.path["id"]
    return 200, {
        "id": user_id,
        "type": type(user_id),
    }

route.get(
    "/users/{id}",
    summary = "Retrieve user by ID",
    input = {
        "path": {
            "id": s.int(min = 1)
        },
    },
    handler = get_user_by_id,
)