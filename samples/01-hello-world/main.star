load("@std//app.star", "app")
load("@std//uuid.star", "uuid")

api = app.new()

def hello_handler(ctx):
    return 200, {
        "message": "Hello from stargo",
        "request_id": uuid.v7(),
    }

api.get("/", summary = "Root endpoint", handler = hello_handler)