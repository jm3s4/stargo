load("@std//app.star", "app")
load("@std//http.star", "http")

api = app.new()

client = http.client(
    base_url = "https://httpbin.org",
    headers = {"User-Agent": "stargo-sample"},
    timeout = "5s",
)

def proxy_call(ctx):
    res = client.get("/get", query = {"sample": "16"})
    if not res.ok:
        return 502, {"error": "Upstream request failed"}

    data = res.json()
    return 200, {
        "status": res.status,
        "upstream_origin": data.get("origin", "unknown"),
    }

api.get("/proxy", handler = proxy_call)