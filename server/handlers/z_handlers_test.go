package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"testing"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

// TestUserCheck 函数名必须以 Test 开头，首字母大写
func TestUserCheck(t *testing.T) {
	t.Chdir("..")
	r, err := UserCheck(t.Context(), &nats.Msg{Data: []byte("*USER-LIST*")})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Logf("==> %s", string(r))
}

func TestQuizList(t *testing.T) {
	t.Chdir("..")
	r, err := QuizList(t.Context(), &nats.Msg{Data: []byte("haolin")})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Logf("==> %s", string(r))
}

func TestSkillList(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	})
	if err != nil {
		panic(err)
	}

	resp, err := SkillList(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Log(r["status"], "--", r["info"])
	t.Log(r["skills"])
	if skills, ok := r["skills"].([]any); ok {
		for i, s := range skills {
			t.Logf("%d ==> %v", i, s)
		}
	}
}

func TestQuizNew(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "AZ-900",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizNew(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Log(r["status"], "--", r["info"], "--", r["time"])
}

func TestQuizMake(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":          "qmiao",
		"quiz":          "AZ-900",
		"question_id":   "",
		"question_type": "SS",
		"group":         "GROUP-A",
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
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizMake(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %s -- %s -- %s -- %s", r["status"], r["action"], r["question_id"], r["time"], r["info"])
}

func TestQuizFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"count": 1,
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %s -- %s -- %s", r["status"], r["path"], r["time"], r["info"])
}

func TestQuizDelete(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "English/Writing/write-1",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizDelete(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %s -- %s -- %s", r["status"], r["path"], r["time"], r["info"])
}

func TestQuizByQuestionID(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"qid":  "c29cd93e-d4b0-433f-8de5-7b587c17b9b2",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizByQuestionID(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s -- %s", r["status"], r["found"], r["quiz"], r["time"], r["info"])
}

func TestQuestionsRateFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionsRateFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Log(r)
}

func TestQuestionRate(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":     "qmiao",
		"quiz":     "AZ-900",
		"qid":      "c29cd93e-d4b0-433f-8de5-7b587c17b9b2",
		"rating":   4,
		"evalMode": "SUB",
	})
	if err != nil {
		panic(err)
	}

	resp, err := RateQuestion(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Log(r)
}

func TestQuestionRateFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionRateFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s -- %s -- %s", r["status"], r["found"], r["rating"], r["question_id"], r["time"], r["info"])
}

func TestQuestionPromptSave(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":   "haolin",
		"quiz":   "wordly-wise-4",
		"qid":    "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
		"prompt": "ABCDEF",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionPromptSave(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s", r["status"], r["time"], r["info"], r["path"])
}

func TestQuestionPromptFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionPromptFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s", r["status"], r["time"], r["info"], r["prompt"])
}

func TestQuestionNoteSave(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
		"note": "NOTE-ABCDEF",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionNoteSave(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s", r["status"], r["time"], r["info"], r["path"])
}

func TestQuestionNoteFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionNoteFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %s", r["status"], r["time"], r["info"], r["note"])
}

func TestQuestionFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "wordly-wise-4",
		"qid":  "f95b0373-4ccf-404a-81c4-ff24c1b39b3d",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s -- %v -- %s", r["status"], r["time"], r["info"], r["found"], r["question_line"])
}

func TestQuestionDelete(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		"qid":  "ad3c1296-c503-4417-8012-19d229a18dcb",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuestionDelete(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %s", r["status"], r["time"], r["info"])
}

func TestQidPrevNext(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "AZ-900",
		// "qid":  "d7e65b0c-a045-4c65-a777-48a410323bd7",
		"qid": "#1",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QidPrevNext(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	t.Logf("\n%s -- %v -- %v -- %v -- %v -- %v ", r["status"], r["success"], r["time"], r["target"], r["prev"], r["next"])
}

func TestQACount(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "haolin",
		"quiz": "*ALL*",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QACount(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	r := M{}
	json.Unmarshal(resp, &r)
	prettyJSON, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Fatalf("JSON 序列化失败: %v", err)
	}
	t.Log(string(prettyJSON))
}

func TestGroupList(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":         "qmiao",
		"quiz":         "wordly-wise-5",
		"group_col_no": 3,
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupList(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	var r M
	json.Unmarshal(resp, &r)
	prettyJSON, err := json.MarshalIndent(r, "", "  ")
	t.Log(string(prettyJSON))
}

func TestGroupRefList(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupRefList(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}

func TestGroupRefDelete(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"group": "GTEST",
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupRefDelete(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}

func TestGroupRefSave(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":    "qmiao",
		"quiz":    "AZ-900",
		"group":   "GTEST",
		"content": "<p>abcABC</p>",
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupRefSave(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}

func TestGroupRefFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":  "qmiao",
		"quiz":  "AZ-900",
		"group": "GTEST",
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupRefFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}

func TestGroupsRefFetch(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":   "qmiao",
		"quiz":   "AZ-900",
		"groups": "GTEST, GROUP-A",
	})
	if err != nil {
		panic(err)
	}

	resp, err := GroupsRefFetch(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}

func TestRecCorrect(t *testing.T) {
	RecCorrect("./correct.tsv", "./incorrect.tsv", "ABE", "CDF", "foo", "BAR")
}

func TestFetchCorrect(t *testing.T) {
	r := FetchCorrect("./correct.tsv")
	fmt.Println(r)
}

func TestRecIncorrect(t *testing.T) {
	RecIncorrect("./incorrect.tsv", "./correct.tsv", "ABE", "CDF")
}

func TestRecBlank(t *testing.T) {
	RecBlank("./blank.tsv", "./correct.tsv", "./incorrect.tsv", "BAZ", "CDF", "BLANK-1")
}

func TestAnswerRecord(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(M{
		"user":      "qmiao",
		"quiz":      "AZ-900",
		"correct":   "d7e65b0c-a045-4c65-a777-48a410323bd7",
		"incorrect": "81494d4f-fb59-4307-a740-262b9f3b1cf8 ba5de957-aeef-4f8d-821f-6cf5f7ce16ea",
		"blank":     "92b45545-5d43-4b90-ae98-5ee2105554d9",
	})
	if err != nil {
		panic(err)
	}

	resp, err := AnswerRecord(t.Context(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Log(string(resp))
}
