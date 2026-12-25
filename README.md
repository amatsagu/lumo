Lumo is a simple logger for Go, designed for hobby projects and small applications. It focuses on keeping logs readable and easy on the eyes without requiring complex configuration.

* **Easy to read:** Clear Rust-like formatting with colors to separate levels, timestamps, and messages.
* **Non-blocking:** Logs are handled asynchronously in a background worker.
* **Simple context support:** Attach variables to errors to see exactly what data caused a crash.
* **Pretty traces:** Stack traces filter out Go runtime internals so you only see your code.

![Lumo Example Log Output](.github/example.png)

### Installation
```bash
go get github.com/amatsagu/lumo
```

### Usage
Check `cmd/demo/main.go`.

### Hook
An optional hook sees every warning and error, for example to count them. It gets the original error and the context attached with `Include`.

```go
lumo.SetHook(lumo.LevelWarn, func(entry lumo.Entry) {
	if _, ok := entry.Value("db_action"); ok {
		databaseErrors.Add(1)
	}
})
```

It runs inside the log call, so keep it fast, and never log from it.

> [!NOTE]  
> Color logs were tested only on Linux. Lumo is expected to be used in smaller, hobby apps that likely only use standard os stdout and something like systemctl or docker to control app logs.
