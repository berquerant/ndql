# envor(name: String, default: Any) -> String | Any

[os.Getenv](https://pkg.go.dev/os#Getenv), returning `default` (any type, as-is) if unset or empty (requires `--allow env`, `--allow func:envor`, or `--unsafe`).
