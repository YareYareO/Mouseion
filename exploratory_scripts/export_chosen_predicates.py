#!/usr/bin/env python3
"""Write all predicates with decision 2 (yes) or 1 (maybe) to a markdown list."""
import argparse
import csv

LABELS = {"2": "yes", "1": "maybe"}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--in", dest="inp", default="predicate_decisions.csv", help="input CSV (default: %(default)s)")
    ap.add_argument("--out", default="chosen_predicates.md", help="output markdown (default: %(default)s)")
    args = ap.parse_args()

    with open(args.inp, newline="") as f:
        rows = [(r["predicate"], r["decision"].strip()) for r in csv.DictReader(f)]

    # yes (2) first, then maybe (1)
    chosen = [(p, d) for d in ("2", "1") for p, dec in rows if dec == d]

    with open(args.out, "w") as f:
        for p, d in chosen:
            f.write(f"- `{p}` ({LABELS[d]})\n")
    print(f"Wrote {len(chosen)} predicates to {args.out}")


if __name__ == "__main__":
    main()
