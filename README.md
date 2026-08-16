# linewin

最近 N 行窗口。按行追加，超出上限丢掉更早的行，读出从旧到新的副本。

```go
w, _ := linewin.New(2)
w.Append("a")
fmt.Println(w.Lines())
```

演示命令：

```bash
go run ./cmd/linewin a b c
```
