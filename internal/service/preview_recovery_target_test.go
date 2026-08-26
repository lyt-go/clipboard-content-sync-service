package service_test

import (
	"testing"

	"clipboard/internal/model"
	"clipboard/internal/service"
	"clipboard/internal/store"
)

func TestRecoveredPreviewIsNeverPublished(t *testing.T) {
	cache := store.NewPreviewCache()
	svc := service.NewPreviewService(cache)
	preview, err := svc.Build("broken", "visible title", "body", true)
	if err == nil {
		t.Fatal("decoder panic must be returned as an ordinary build error")
	}
	if preview != nil {
		t.Fatalf("failed preview build returned a partial object: %+v", preview)
	}
	if cached, ok := svc.Get("broken"); ok {
		t.Fatalf("recovered build must not publish a partial preview: %+v", cached)
	}
	if err := cache.Put("incomplete", &model.Preview{Title: "half"}); err == nil {
		t.Fatal("preview cache must reject incomplete objects from every caller")
	}
	valid, err := svc.Build("healthy", "title", "body", false)
	if err != nil {
		t.Fatalf("later healthy preview should remain usable: %v", err)
	}
	if rendered := valid.Render(); rendered != "title: body" {
		t.Fatalf("healthy preview rendered unexpected content: %q", rendered)
	}
}
