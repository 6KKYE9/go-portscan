# go-portscan

想看看自己机器或内网服务器开了哪些端口，`telnet` 一个个试太慢。

TCP 端口扫描器，指定主机和端口范围，用多个并发连接去探测哪些端口开着。

```powershell
go run . -host 127.0.0.1 -from 1 -to 1024
go run . -host example.com -from 80 -to 1000 -timeout 300 -w 100
```

参数：

- `-host` 目标主机名或 IP（默认 `127.0.0.1`）
- `-from` / `-to` 端口范围，含两端，需满足 `1<=from<=to<=65535`
- `-timeout` 每个端口的连接超时，单位毫秒（默认 500）
- `-w` 并发连接数（默认 50）

只扫你拥有或已授权的目标，别拿去扫别人的机器。
