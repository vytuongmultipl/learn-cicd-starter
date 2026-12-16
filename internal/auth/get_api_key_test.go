package auth

import (
	"testing"
	"reflect"
)

func test_withoutHeader(t *testing.T) {
	got, err := GetAPIKey("")
	want := ""
	wantErr := ErrNoAuthHeaderIncluded
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want) }
	if !reflect.DeepEqual(err, wantErr) {
		t.Errorf("got %v, want %v", err, wantErr) }
	}

