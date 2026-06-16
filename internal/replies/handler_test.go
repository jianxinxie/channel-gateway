package replies

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestHandlerReplyRulesCRUD(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&ReplyRule{}, &ReplyTask{}); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	router := gin.New()
	NewHandler(repo, nil).Register(router.Group("/api/v1"))

	tenantID := uuid.NewString()
	createBody := ruleRequest{
		TenantID:      tenantID,
		Name:          "价格咨询",
		Provider:      "douyin",
		Keywords:      "价格,多少钱,费用",
		Intent:        "price",
		ReplyTemplate: "可以的，私信我回复「价格」，我把详细信息发你～",
		Priority:      10,
	}
	createResp := performJSON[replyRuleResponse](t, router, http.MethodPost, "/api/v1/reply-rules", createBody)
	if createResp.Data.ID == uuid.Nil {
		t.Fatal("created rule id is empty")
	}
	if !createResp.Data.Enabled {
		t.Fatal("created rule enabled = false, want true by default")
	}

	enabled := true
	updateBody := ruleRequest{
		Name:          "资料领取",
		Provider:      "douyin",
		Keywords:      "资料,教程,文档",
		Intent:        "resource",
		ReplyTemplate: "可以，私信我回复「资料」，我把资料发你～",
		Priority:      20,
		Enabled:       &enabled,
	}
	updateResp := performJSON[replyRuleResponse](t, router, http.MethodPut, "/api/v1/reply-rules/"+createResp.Data.ID.String(), updateBody)
	if updateResp.Data.Name != "资料领取" || updateResp.Data.Intent != "resource" {
		t.Fatalf("updated rule = %+v, want resource rule", updateResp.Data)
	}

	disableResp := performJSON[replyRuleResponse](t, router, http.MethodPost, "/api/v1/reply-rules/"+createResp.Data.ID.String()+"/disable", nil)
	if disableResp.Data.Enabled {
		t.Fatal("disabled rule enabled = true, want false")
	}

	listResp := performJSON[replyRulesResponse](t, router, http.MethodGet, "/api/v1/reply-rules?tenant_id="+tenantID+"&enabled=false", nil)
	if len(listResp.Data) != 1 {
		t.Fatalf("disabled rules = %d, want 1", len(listResp.Data))
	}
	if listResp.Data[0].ID != createResp.Data.ID {
		t.Fatalf("listed rule id = %s, want %s", listResp.Data[0].ID, createResp.Data.ID)
	}
}

type replyRuleResponse struct {
	Data ReplyRule `json:"data"`
}

type replyRulesResponse struct {
	Data []ReplyRule `json:"data"`
}

func performJSON[T any](t *testing.T, router *gin.Engine, method, path string, body any) T {
	t.Helper()
	var requestBody bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&requestBody).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &requestBody)
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code < 200 || recorder.Code >= 300 {
		t.Fatalf("%s %s status = %d body = %s", method, path, recorder.Code, recorder.Body.String())
	}
	var out T
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
