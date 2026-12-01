package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"parser/internal/parser"
)

type searchServiceStub struct {
	products []parser.Product
}

func (s searchServiceStub) Chat(string) ([]parser.Product, error) {
	return s.products, nil
}

// Verify the limit on the actual HTTP response, not only in the search service.
func TestChatLimitsHTTPResponseToTenProducts(t *testing.T) {
	products := make([]parser.Product, 15)
	for i := range products {
		products[i].Title = "product"
	}

	h := NewHandler(nil, searchServiceStub{products: products})
	req := httptest.NewRequest(http.MethodPost, "/chat", bytes.NewBufferString(`{"message":"show products"}`))
	rec := httptest.NewRecorder()

	h.Chat(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Chat() status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got []parser.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != maxChatResponseProducts {
		t.Fatalf("Chat() returned %d products, want %d", len(got), maxChatResponseProducts)
	}
}
