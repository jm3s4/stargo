load("@std//app.star", "app")
load("@std//schema.star", "s")
load("@std//openapi.star", "openapi")

api = app.new(title = "Catalog API", version = "1.0.0")

Item = s.object("Item", {
    "id": s.int(),
    "title": s.string(min_len = 1),
    "in_stock": s.bool(default = True),
}, required = ["id", "title"])

def get_item(ctx):
    return 200, {"id": ctx.path["id"], "title": "Sample Item", "in_stock": True}

api.get(
    "/items/{id}",
    summary = "Retrieve catalog item by ID",
    tag = "catalog",
    input = {"path": {"id": s.int(min = 1)}},
    output = {200: Item},
    handler = get_item,
)

# Live specification endpoints
api.get("/openapi.json", handler = openapi.json())
api.get("/openapi.yaml", handler = openapi.yaml())

# Embedded interactive documentation portals
api.get("/docs", handler = openapi.scalar(spec_url = "/openapi.json"))
api.get("/elements", handler = openapi.elements(spec_url = "/openapi.json"))
api.get("/swagger", handler = openapi.swagger(spec_url = "/openapi.json"))
api.get("/redoc", handler = openapi.redoc(spec_url = "/openapi.json"))
