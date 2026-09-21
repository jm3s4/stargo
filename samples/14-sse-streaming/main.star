load("@std//app.star", "app")
load("@std//stream.star", "stream")

api = app.new()

def stream_alerts(ctx):
    # Streams SSE items; slow iterators emit periodic : heartbeat\n\n comments
    events = [
        {"level": "info", "message": "Cluster initialized"},
        {"level": "warn", "message": "Elevated latency on node 2"},
        {"level": "info", "message": "Latency normalized"},
    ]
    return stream.sse(
        source = events,
        event = "alert",
        retry = "3000",
        heartbeat = "5s",
    )

api.get("/stream/alerts", handler = stream_alerts)