load("@std//app.star", "router")
load("@std//uuid.star", "uuid")

health = router.new()

def health_check(ctx):
    return 200, {
        "status": "ready",
        "node_id": uuid.v7(),
    }

health.get("/", handler = health_check)