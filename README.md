# bmi-range-reporter

BMI range reporter for quick command-line checks. It accepts metric or imperial measurements, prints BMI to two decimals, and labels the result using standard adult ranges.

## Quick start

```sh
go run . --kg 70 --cm 175
```

Output:

```text
BMI 22.86 (normal)
```

Imperial input:

```sh
go run . --lb 154 --in 69
```

## Flags

| Flag | Unit | Required with | Description |
| --- | --- | --- | --- |
| `--kg` | kilograms | `--cm` | Metric weight |
| `--cm` | centimeters | `--kg` | Metric height |
| `--lb` | pounds | `--in` | Imperial weight |
| `--in` | inches | `--lb` | Imperial height |

Use one measurement system per invocation. Values must be positive. Imperial values are converted to metric before the BMI calculation.

## Categories

| BMI | Category |
| --- | --- |
| below 18.5 | underweight |
| 18.5 to 24.9 | normal |
| 25 to 29.9 | overweight |
| 30 and above | obese |

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | BMI printed |
| 2 | invalid flags or measurements |

## Tests

```sh
go test ./...
```

The test suite uses table-driven cases for category boundaries, unit conversion, and validation errors.
