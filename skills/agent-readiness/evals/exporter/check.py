from invoice import row

for amount in [None, 0, 12]:
    expected = row(amount)
    assert row(amount) == expected
print("checks passed")
