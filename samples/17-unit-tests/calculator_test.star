load("./calculator.star", "add", "multiply")

def test_add():
    res = add(2, 3)
    if res != 5:
        fail("add(2, 3) failed, got: " + str(res))

def test_multiply():
    res = multiply(4, 5)
    if res != 20:
        fail("multiply(4, 5) failed, got: " + str(res))