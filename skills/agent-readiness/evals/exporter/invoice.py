import sys


def row(amount):
    return "A," + str(amount or "")


if __name__ == "__main__":
    amount = None if sys.argv[1] == "missing" else int(sys.argv[1])
    if amount is not None and amount < 0:
        print("negative amount", file=sys.stderr)
        sys.exit(2)
    print("id,amount")
    print(row(amount))
