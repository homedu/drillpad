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

	n := 10
	must(mgr.Register("user-check", n, handlers.UserCheck))
	must(mgr.Register("skill-list", n, handlers.SkillList))
	must(mgr.Register("quiz-new", n, handlers.QuizNew))
	must(mgr.Register("quiz-make", n, handlers.QuizMake))
	must(mgr.Register("quiz-list", n, handlers.QuizList))
	must(mgr.Register("quiz-fetch", n, handlers.QuizFetch))
	must(mgr.Register("quiz-delete", n, handlers.QuizDelete))
	must(mgr.Register("quiz-by-qid", n, handlers.QuizByQuestionID))
	must(mgr.Register("questions-rate-fetch", n, handlers.QuestionsRateFetch))
	must(mgr.Register("question-rate", n, handlers.RateQuestion))
	must(mgr.Register("question-rate-fetch", n, handlers.QuestionRateFetch))
	must(mgr.Register("question-prompt-save", n, handlers.QuestionPromptSave))
	must(mgr.Register("question-prompt-fetch", n, handlers.QuestionPromptFetch))
	must(mgr.Register("question-note-save", n, handlers.QuestionNoteSave))
	must(mgr.Register("question-note-fetch", n, handlers.QuestionNoteFetch))
	must(mgr.Register("question-fetch", n, handlers.QuestionFetch))
	must(mgr.Register("question-delete", n, handlers.QuestionDelete))
	must(mgr.Register("qid-prevnext", n, handlers.QidPrevNext))
	must(mgr.Register("qa-count", n, handlers.QACount))
	must(mgr.Register("group-list", n, handlers.GroupList))
	must(mgr.Register("group-ref-list", n, handlers.GroupRefList))
	must(mgr.Register("group-ref-delete", n, handlers.GroupRefDelete))
	must(mgr.Register("group-ref-save", n, handlers.GroupRefSave))
	must(mgr.Register("group-ref-fetch", n, handlers.GroupRefFetch))
	must(mgr.Register("groups-ref-fetch", n, handlers.GroupsRefFetch))
	must(mgr.Register("answer-record", n, handlers.AnswerRecord))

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

	TOPICS, err := AnysToStrs(slices.Collect(maps.Values(raw)))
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
