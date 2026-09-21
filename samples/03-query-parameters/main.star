load("@std//route.star", "route")
load("@std//schema.star", "s")

def list_items(ctx):
    limit = ctx.query["limit"]
    active_only = ctx.query["active"]

    return 200, {
        "limit": limit,
        "active_only": active_only,
    }

route.get(
    "/items",
    summary = "List items with query filters",
    input = {
        "query": {
            "limit": s.int(min = 1, max = 100, default = 20),
            "active": s.bool(default = True),
        },
    },
    handler = list_items,
)