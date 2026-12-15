package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	natsmgr "github.com/homedu/nats-service-manager"
	"github.com/homedu/quiz-drill-pad/server/handlers"
	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	nc, err := nats.Connect("localhost:4222",
		nats.Name("qdp-service"),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	mgr := natsmgr.NewManager(nc)

	//////////////////////////////////////////////////////////////

	must(mgr.Register("user-check", 8, handlers.UserCheck))
	must(mgr.Register("skill-list", 8, handlers.SkillList))
	must(mgr.Register("quiz-new", 8, handlers.QuizNew))
	must(mgr.Register("quiz-make", 8, handlers.QuizMake))
	must(mgr.Register("quiz-list", 8, handlers.QuizList))
	must(mgr.Register("quiz-fetch", 8, handlers.QuizFetch))
	must(mgr.Register("quiz-delete", 8, handlers.QuizDelete))
	must(mgr.Register("quiz-by-qid", 8, handlers.QuizByQuestionID))
	must(mgr.Register("questions-rate-fetch", 8, handlers.QuestionsRateFetch))
	must(mgr.Register("question-rate", 8, handlers.QuestionRate))
	must(mgr.Register("question-rate-fetch", 8, handlers.QuestionRateFetch))
	must(mgr.Register("question-prompt-save", 8, handlers.QuestionPromptSave))
	must(mgr.Register("question-prompt-fetch", 8, handlers.QuestionPromptFetch))
	must(mgr.Register("question-note-save", 8, handlers.QuestionNoteSave))
	must(mgr.Register("question-note-fetch", 8, handlers.QuestionNoteFetch))
	must(mgr.Register("question-fetch", 8, handlers.QuestionFetch))
	must(mgr.Register("question-delete", 8, handlers.QuestionDelete))
	must(mgr.Register("qid-prevnext", 8, handlers.QidPrevNext))
	must(mgr.Register("qa-count", 8, handlers.QACount))
	must(mgr.Register("group-list", 8, handlers.GroupList))

	//////////////////////////////////////////////////////////////

	topic, err := os.ReadFile("../config/topic.json")
	if err != nil {
		fmt.Println("读取config/topic.json文件失败:", err)
		return
	}

	var raw M
	if err := json.Unmarshal(topic, &raw); err != nil {
		fmt.Println("解析文件失败:", err)
		return
	}

	TOPICS, err := AnysToStrings(slices.Collect(maps.Values(raw)))
	if !EqualIgnoreOrder(TOPICS, mgr.Subjects()) {
		d1 := Difference(TOPICS, mgr.Subjects())
		b1, _ := json.MarshalIndent(d1, "", "  ")
		fmt.Printf("没有注册的TOPIC: %v\n", string(b1))

		d2 := Difference(mgr.Subjects(), TOPICS)
		b2, _ := json.MarshalIndent(d2, "", "  ")
		fmt.Printf("无效(不会被使用的)TOPIC: %v\n", string(b2))
	}

	// fmt.Println("All Subjects:", mgr.Subjects())
	// log.Println("registered subjects:", mgr.Subjects())

	//////////////////////////////////////////////////////////////

	if err := mgr.Start(); err != nil {
		log.Fatal(err)
	}
	log.Println("service started")

	// 等待退出信号
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-sigCtx.Done()

	// 优雅关闭：最多等 15 秒
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := mgr.Close(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Printf("stats: %+v", mgr.Stats())
}
