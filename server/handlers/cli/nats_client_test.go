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
		demo_quiz_make,
		demo_quiz_list,
		demo_quiz_fetch,
		demo_quiz_delete,
		demo_quiz_by_qid,
		demo_questions_rate_fetch,
		demo_question_rate,
		demo_question_rate_fetch,
		demo_question_prompt_save,
		demo_question_prompt_fetch,
		demo_question_note_save,
		demo_question_note_fetch,
		demo_question_fetch,
		demo_question_delete,
		demo_qid_prevnext,
		demo_qa_count,
		demo_group_list,
		demo_group_ref_list,
		demo_group_ref_delete,
		demo_group_ref_save,
		demo_group_ref_fetch,
		demo_groups_ref_fetch,
		demo_answer_record,
	}

	for i, demo := range demoList {
		t.Logf("\n%d: %v:\n", i, FuncName(demo))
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
		var data M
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
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_quiz_make(nc *nats.Conn) {
	resp, err := nc.Request("quiz-make", ToJSON(M{
		"user":          "qmiao",
		"quiz":          "AZ-900",
		"question_id":   "",
		"question_type": "SS",
		"group":         "GROUP",
		"group_idx":     "1",
		"question":      "What are the cities in \"Europe\"? \\n This is a new line",
		"options": []string{
			"PARIS",
			"LONDON",
			"BERLIN",
			"MADRID",
		},
		"answers": []string{
			"Paris",
		},
		"skills": []string{
			"Synonyms & Word Meaning",
			"Perimeter & Area",
		},
		"ref_id":    "",
		"prev_id":   "",
		"next_id":   "",
		"prompt_id": "",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["id"])
	}
}

func demo_quiz_list(nc *nats.Conn) {
	resp, err := nc.Request("quiz-list", []byte("qmiao"), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		log.Printf("echo reply: %v", string(resp.Data))
	}
}

func demo_quiz_fetch(nc *nats.Conn) {
	resp, err := nc.Request("quiz-fetch", ToJSON(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"count": 10,
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["path"])
	}
}

func demo_quiz_delete(nc *nats.Conn) {
	resp, err := nc.Request("quiz-delete", ToJSON(M{
		"user": "qmiao",
		"quiz": "English/Writing/write-3",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_quiz_by_qid(nc *nats.Conn) {
	resp, err := nc.Request("quiz-by-qid", ToJSON(M{
		"user": "qmiao",
		"qid":  "c29cd93e-d4b0-433f-8de5-7b587c17b9b2",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_questions_rate_fetch(nc *nats.Conn) {
	resp, err := nc.Request("questions-rate-fetch", ToJSON(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data)
	}
}

func demo_question_rate(nc *nats.Conn) {
	resp, err := nc.Request("question-rate", ToJSON(M{
		"user":     "qmiao",
		"quiz":     "AZ-900",
		"qid":      "c29cd93e-d4b0-433f-8de5-7b587c17b9bd",
		"rating":   1,
		"evalMode": "SUB",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_question_rate_fetch(nc *nats.Conn) {
	resp, err := nc.Request("question-rate-fetch", ToJSON(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["found"])
		log.Printf("echo reply: %v", data["rating"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_question_prompt_save(nc *nats.Conn) {
	resp, err := nc.Request("question-prompt-save", ToJSON(M{
		"user":   "qmiao",
		"quiz":   "AZ-900",
		"qid":    "c29cd93e-d4b0-433f-8de5-7b587c17b9bd",
		"prompt": "PROMPT-TEST",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["path"])
	}
}

func demo_question_prompt_fetch(nc *nats.Conn) {
	resp, err := nc.Request("question-prompt-fetch", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "c29cd93e-d4b0-433f-8de5-7b587c17b9bd",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["prompt"])
	}
}

func demo_question_note_save(nc *nats.Conn) {
	resp, err := nc.Request("question-note-save", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "c29cd93e-d4b0-433f-8de5-7b587c17b9bd",
		"note": "NOTE-TEST",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["path"])
	}
}

func demo_question_note_fetch(nc *nats.Conn) {
	resp, err := nc.Request("question-note-fetch", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "c29cd93e-d4b0-433f-8de5-7b587c17b9bd",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["note"])
	}
}

func demo_question_fetch(nc *nats.Conn) {
	resp, err := nc.Request("question-fetch", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "ad3c1296-c503-4417-8012-19d229a18dcb",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
		log.Printf("echo reply: %v", data["question_line"])
		log.Printf("echo reply: %v", data["found"])
	}
}

func demo_question_delete(nc *nats.Conn) {
	resp, err := nc.Request("question-delete", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "ad3c1296-c503-4417-8012-19d229a18dcb",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["info"])
	}
}

func demo_qid_prevnext(nc *nats.Conn) {
	resp, err := nc.Request("qid-prevnext", ToJSON(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "#1", // "d7e65b0c-a045-4c65-a777-48a410323bd7",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Printf("echo reply: %v", data["status"])
		log.Printf("echo reply: %v", data["time"])
		log.Printf("echo reply: %v", data["target"])
		log.Printf("echo reply: %v", data["prev"])
		log.Printf("echo reply: %v", data["next"])
	}
}

func demo_qa_count(nc *nats.Conn) {
	resp, err := nc.Request("qa-count", ToJSON(M{
		"user": "haolin",
		"quiz": "*ALL*",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_group_list(nc *nats.Conn) {
	resp, err := nc.Request("group-list", ToJSON(M{
		"user":         "qmiao",
		"quiz":         "wordly-wise-5",
		"group_col_no": 3,
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_group_ref_list(nc *nats.Conn) {
	resp, err := nc.Request("group-ref-list", ToJSON(M{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data = []string{}
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_group_ref_delete(nc *nats.Conn) {
	resp, err := nc.Request("group-ref-delete", ToJSON(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"group": "GROUP-A",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_group_ref_save(nc *nats.Conn) {
	resp, err := nc.Request("group-ref-save", ToJSON(M{
		"user":    "qmiao",
		"quiz":    "AZ-900",
		"group":   "GROUP-A",
		"content": "<p>HELLO GROUP-A CONTENT 123</p>",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_group_ref_fetch(nc *nats.Conn) {
	resp, err := nc.Request("group-ref-fetch", ToJSON(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"group": "GROUP-A",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Println(data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_groups_ref_fetch(nc *nats.Conn) {
	resp, err := nc.Request("groups-ref-fetch", ToJSON(M{
		"user":   "qmiao",
		"quiz":   "AZ-900",
		"groups": "GROUP-A GTEST",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		log.Println(data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}

func demo_answer_record(nc *nats.Conn) {
	resp, err := nc.Request("answer-record", ToJSON(M{
		"user":      "qmiao",
		"quiz":      "AZ-900",
		"correct":   []string{"a887abc6-d8d6-40c5-b998-8186f3c7e4ff"},
		"incorrect": "81494d4f-fb59-4307-a740-262b9f3b1cf8 ba5de957-aeef-4f8d-821f-6cf5f7ce16ea",
		"blank":     "92b45545-5d43-4b90-ae98-5ee2105554d9",
	}), time.Second)
	if err != nil {
		log.Printf("echo: %v", err)
	} else {
		var data M
		json.Unmarshal(resp.Data, &data)
		prettyJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			log.Fatalf("JSON 序列化失败: %v", err)
		}
		log.Printf("echo reply: %v", string(prettyJSON))
	}
}
