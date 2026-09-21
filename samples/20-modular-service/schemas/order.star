load("@std//schema.star", "s")

CreateOrder = s.object("CreateOrder", {
    "customer_email": s.string(format = "email"),
    "item_count": s.int(min = 1),
    "total_amount": s.float(min = 0.01),
}, required = ["customer_email", "item_count", "total_amount"])

OrderResponse = s.object("OrderResponse", {
    "id": s.int(),
    "customer_email": s.string(),
    "item_count": s.int(),
    "total_amount": s.float(),
    "status": s.string(),
})