package repository

import "testing"

func TestBuildOrderBy_Default(t *testing.T) {
	order, err := buildOrderBy("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order != "ORDER BY created_at DESC" {
		t.Fatalf("unexpected order: %s", order)
	}
}

func TestBuildOrderBy_Invalid(t *testing.T) {
	_, err := buildOrderBy("invalid")
	if err == nil {
		t.Fatal("expected error for invalid field")
	}
}