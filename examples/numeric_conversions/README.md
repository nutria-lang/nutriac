# Exact numeric conversions

Print a fractional average from integer inputs:

```sh
./nutria examples/numeric_conversions/main.nutria
# 2.5
```

Run the failing branch to see why a fractional value cannot become a seat count:

```sh
./nutria examples/numeric_conversions/main.nutria invalid
# error: math.ToInt: 3.7 is not a whole number
```

The failing run exits nonzero without printing a count.
