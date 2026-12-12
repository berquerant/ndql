# strtotime(string: String, format: String) -> Time

Parse `string` using Go `format` layout in UTC, equivalent to [time.ParseInLocation](https://pkg.go.dev/time#ParseInLocation) with `time.UTC` (note: argument order is `(string, format)`, reversed from Go's `time.Parse(layout, value)`).
