package main

// import (
// 	"context"
// 	"log"
// 	"os/signal"
// 	"syscall"
// 	"time"

// 	"github.com/nats-io/nats.go"
// )

// func main() {
// 	nc, err := nats.Connect(nats.DefaultURL,
// 		nats.Name("demo-service"),
// 		nats.MaxReconnects(-1),
// 	)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer nc.Close()

// 	// 演示客户端调用
// 	go demoClient(nc)

// 	// 等待退出信号
// 	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
// 	defer stop()
// 	<-sigCtx.Done()
// }

// func demoClient(nc *nats.Conn) {
// 	time.Sleep(500 * time.Millisecond)

// 	resp, err := nc.Request("user-check", []byte("haolin"), time.Second)
// 	if err != nil {
// 		log.Printf("echo: %v", err)
// 	} else {
// 		log.Printf("echo reply: %s", resp.Data)
// 	}
// }
