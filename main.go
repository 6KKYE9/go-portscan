// go-portscan：简单的 TCP 端口扫描器（仅用标准库）。
// 用法：go run . -host 127.0.0.1 -from 1 -to 1024 -timeout 500
package main

import (
	"flag"
	"fmt"
	"net"
	"sync"
	"time"
)

func main() {
	host := flag.String("host", "127.0.0.1", "目标主机名或 IP")
	from := flag.Int("from", 1, "起始端口")
	to := flag.Int("to", 1024, "结束端口（含）")
	timeout := flag.Int("timeout", 500, "每端口连接超时（毫秒）")
	workers := flag.Int("w", 50, "并发连接数")
	flag.Parse()

	if *from < 1 || *to > 65535 || *from > *to {
		fmt.Fprintln(flag.CommandLine.Output(), "端口范围无效：需 1<=from<=to<=65535")
		return
	}

	open := scanRange(*host, *from, *to, *timeout, *workers)
	if len(open) == 0 {
		fmt.Printf("在 %s 的 %d-%d 端口范围内未检测到开放端口。\n", *host, *from, *to)
		return
	}
	fmt.Printf("开放端口（%s）：\n", *host)
	for _, p := range open {
		fmt.Printf("  %d\n", p)
	}
}

// scanRange 并发扫描 [from,to] 端口，返回开放端口列表（无序）。
func scanRange(host string, from, to, timeout, workers int) []int {
	ports := make(chan int, to-from+1)
	results := make(chan int, to-from+1)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range ports {
				addr := net.JoinHostPort(host, fmt.Sprintf("%d", p))
				conn, err := net.DialTimeout("tcp", addr, time.Duration(timeout)*time.Millisecond)
				if err == nil {
					conn.Close()
					results <- p
				}
			}
		}()
	}

	go func() {
		for p := from; p <= to; p++ {
			ports <- p
		}
		close(ports)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	open := make([]int, 0)
	for p := range results {
		open = append(open, p)
	}
	return open
}
