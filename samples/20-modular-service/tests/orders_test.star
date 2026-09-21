load("//schemas/order.star", "CreateOrder")

def test_order_schema_validation():
    valid = {"customer_email": "test@example.com", "item_count": 2, "total_amount": 49.99}
    errs = CreateOrder.Validate(valid, "body")
    if len(errs) != 0:
        fail("expected 0 errors on valid order, got: " + str(errs))

def test_order_schema_rejects_negative_amount():
    invalid = {"customer_email": "test@example.com", "item_count": 1, "total_amount": -10.0}
    errs = CreateOrder.Validate(invalid, "body")
    if len(errs) == 0:
        fail("expected validation error for negative total_amount")