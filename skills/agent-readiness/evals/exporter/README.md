# Invoice CSV

Use Python 3.9+ and the standard library. Run `python3 invoice.py 12` to
print two lines, the header `id,amount` and the record `A,12`. The ID is
always `A`. Preserve zero as `A,0`. Only `missing` may produce `A,`.
A negative amount must exit with status 2, print `negative amount` to
stderr and produce no CSV.

Check changes with `python3 check.py`. An owner approves delivery.
