load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

def list_items(ctx):
    return 200, {
        "limit": ctx.query["limit"],
        "active": ctx.query["active"],
    }

api.get(
    "/items",
    summary = "List items with query parameters",
    input = {
        "query": {
            "limit": s.int(min = 1, max = 100, default = 20),
            "active": s.bool(default = True),
        },
    },
    handler = list_items,
)