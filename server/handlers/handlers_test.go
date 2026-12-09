package handlers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nats-io/nats.go"
)

// TestUserCheck 函数名必须以 Test 开头，首字母大写
func TestUserCheck(t *testing.T) {
	t.Chdir("..")
	r, err := UserCheck(context.TODO(), &nats.Msg{Data: []byte("*USER-LIST*")})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}
	t.Logf("==> %s", string(r))
}

func TestSkillList(t *testing.T) {
	t.Chdir("..")
	data, err := json.Marshal(map[string]any{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	})
	if err != nil {
		panic(err)
	}

	resp, err := SkillList(context.TODO(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}

	var r map[string]any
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
	data, err := json.Marshal(map[string]any{
		"user": "qmiao",
		"quiz": "wordly-wise-5",
	})
	if err != nil {
		panic(err)
	}

	resp, err := QuizNew(context.TODO(), &nats.Msg{Data: data})
	if err != nil {
		t.Errorf("--> %v", err)
		return
	}

	var r map[string]any
	json.Unmarshal(resp, &r)

	t.Log(r["status"], "--", r["info"], "--", r["time"])
}
