# go-portscan

简单的 TCP 端口扫描器，标准库实现，零依赖、零第三方包。

```powershell
go run . -host 127.0.0.1 -from 1 -to 1024
go run . -host example.com -from 80 -to 1000 -timeout 300 -w 100
```

参数：

- `-host` 目标主机名或 IP（默认 `127.0.0.1`）
- `-from` / `-to` 端口范围，含两端，需 `1<=from<=to<=65535`
- `-timeout` 每端口连接超时（毫秒，默认 500）
- `-w` 并发连接数（默认 50）

仅用于你拥有或已授权的目标，勿对他人主机做未授权扫描。

```powershell
go build ./...
```
