load("@std//route.star", "route")
load("@std//schema.star", "s")
load("@std//ui.star", "docs")
load("@std//openapi.star", "spec")

# Named object schema compiles into #/components/schemas/Item
Item = s.object("Item", {
    "id": s.int(),
    "title": s.string(min_len = 1),
    "in_stock": s.bool(default = True),
}, required = ["id", "title"])

def get_item(ctx):
    return 200, {"id": ctx.path["id"], "title": "Sample Item", "in_stock": True}

route.get(
    "/items/{id}",
    summary = "Retrieve catalog item by ID",
    tag = "catalog",
    input = {"path": {"id": s.int(min = 1)}},
    output = {200: Item},
    handler = get_item,
)

# Raw OpenAPI 3.2 specification endpoints (with automatic ETag caching)
route.get("/openapi.json", handler = spec.json())
route.get("/openapi.yaml", handler = spec.yaml())

# Interactive documentation portals

# Open http://localhost:8080/docs in your browser for Scalar
route.get("/docs", handler = docs.scalar(spec_url = "/openapi.json"))

# Open http://localhost:8080/docs in your browser for Stoplight Elements
route.get("/elements", handler = docs.elements(spec_url = "/openapi.json"))

# Open http://localhost:8080/swagger for Swagger UI
route.get("/swagger", handler = docs.swagger(spec_url = "/openapi.json"))

# Open http://localhost:8080/swagger for Redoc
route.get("/redoc", handler = docs.redoc(spec_url = "/openapi.json"))