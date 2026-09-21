load("@std//app.star", "router")
load("@std//schema.star", "s")
load("@std//problem.star", "problem")
load("//connections.star", "db")
load("//schemas/order.star", "CreateOrder", "OrderResponse")

orders = router.new()

def list_orders(ctx):
    rows = db.query("SELECT id, customer_email, item_count, total_amount, status FROM orders")
    return 200, rows

def place_order(ctx):
    body = ctx.body
    affected = db.exec(
        "INSERT INTO orders (customer_email, item_count, total_amount, status) VALUES (:e, :c, :a, 'pending')",
        e = body["customer_email"],
        c = body["item_count"],
        a = body["total_amount"],
    )
    return 201, {"created": affected > 0}

def get_order(ctx):
    order = db.query_one(
        "SELECT id, customer_email, item_count, total_amount, status FROM orders WHERE id = :id",
        id = ctx.path["id"],
    )
    if not order:
        return problem.new(404, "Order not found")
    return 200, order

orders.get("/", handler = list_orders)
orders.post("/", input = {"body": CreateOrder}, handler = place_order)
orders.get("/{id}", input = {"path": {"id": s.int(min = 1)}}, output = {200: OrderResponse}, handler = get_order)