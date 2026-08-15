# bmi-range-reporter

Small Go CLI that computes BMI from metric or imperial measurements and prints a category. Use `--json` for a JSON result.

```sh
go run . --kg 70 --cm 175
```

```
BMI 22.9: normal weight
```

Imperial example:

```sh
go run . --lb 154 --in 69
```

Run tests with `go test ./...`.
