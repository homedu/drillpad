package main

import (
	"encoding/json"
	"log"
	"testing"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func TestAsNatsClient(t *testing.T) {
	nc, err := nats.Connect("localhost:4222",
		nats.Name("qdp-service"),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		t.Errorf("--> %v", err)
	}
	defer nc.Close()

	// 演示客户端调用
	demoList := []func(*nats.Conn){
		demo_user_list,
		demo_skill_list,
		demo_quiz_new,
	}

	for i, demo := range demoList {
		t.Logf("%d--->\n", i)
		demo(nc)
	}

	// 等待退出信号
	// sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	// defer stop()
	// <-sigCtx.Done()
}

func demo_user_list(nc *nats.Conn) {
	resp, err := nc.Request("user-check", []byte("*USER-LIST*"), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		log.Printf("echo reply: %s", resp.Data)
	}
	resp, err = nc.Request("user-check", []byte("USER"), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		log.Printf("echo reply: %s", resp.Data)
	}
	resp, err = nc.Request("user-check", []byte("haojue"), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		log.Printf("echo reply: %s", resp.Data)
	}
}

func demo_skill_list(nc *nats.Conn) {
	resp, err := nc.Request("skill-list", ToJSON(M{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data map[string]any
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["skills"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_quiz_new(nc *nats.Conn) {
	resp, err := nc.Request("quiz-new", ToJSON(M{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data map[string]any
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}
