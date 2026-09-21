load("@std//app.star", "app")
load("@std//env.star", "env")

api = app.new()

def inspect_env(ctx):
    # Optional with fallback
    node_env = env.get("NODE_ENV", default = "development")

    # Typed parsers
    port = env.int("PORT", default = 8080)
    debug = env.bool("DEBUG", default = False)

    # Delimited list
    allowed_hosts = env.list("ALLOWED_HOSTS", default = ["127.0.0.1", "localhost"])

    return 200, {
        "node_env": node_env,
        "port": port,
        "debug": debug,
        "allowed_hosts": allowed_hosts,
        "has_secret": "API_SECRET" in env,
    }

api.get("/config", handler = inspect_env)