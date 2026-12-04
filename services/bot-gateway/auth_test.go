package main

import (
	"reflect"
	"testing"
)

func TestIsAuthorized(t *testing.T) {
	tests := []struct {
		name    string
		allowed map[int64]struct{}
		user    *User
		want    bool
	}{
		{
			name:    "authorized user",
			allowed: map[int64]struct{}{123: {}, 456: {}},
			user:    &User{ID: 123},
			want:    true,
		},
		{
			name:    "unauthorized user",
			allowed: map[int64]struct{}{123: {}, 456: {}},
			user:    &User{ID: 789},
			want:    false,
		},
		{
			name:    "nil user",
			allowed: map[int64]struct{}{123: {}, 456: {}},
			user:    nil,
			want:    false,
		},
		{
			name:    "empty allowed user",
			allowed: map[int64]struct{}{},
			user:    &User{ID: 123},
			want:    false,
		},
		{
			name:    "nil allowed map",
			allowed: nil,
			user:    &User{ID: 123},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAuthorized(tt.allowed, tt.user)

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseAllowedUserIDs(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    map[int64]struct{}
		wantErr bool
	}{
		{
			name: "valid IDs",
			raw:  "123,456",
			want: map[int64]struct{}{123: {}, 456: {}},
		},
		{
			name: "empty input",
			raw:  "",
			want: map[int64]struct{}{},
		},
		{
			name:    "invalid ID",
			raw:     "123,abc",
			wantErr: true,
		},
		{
			name: "whitespace only",
			raw:  "   ",
			want: map[int64]struct{}{},
		},
		{
			name: "IDs with surrounding whitespace",
			raw:  " 123 , 456 ",
			want: map[int64]struct{}{123: {}, 456: {}},
		},
		{
			name: "duplicate IDs",
			raw:  "123,123",
			want: map[int64]struct{}{123: {}},
		},
		{
			name:    "negative ID",
			raw:     "123,-5",
			wantErr: true,
		},
		{
			name:    "zero ID",
			raw:     "0",
			wantErr: true,
		},
		{
			name:    "trailing comma",
			raw:     "123,",
			wantErr: true,
		},
		{
			name:    "consecutive commas",
			raw:     "123,,456",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAllowedUserIDs(tt.raw)

			if (err != nil) != tt.wantErr {
				t.Fatalf("got error %v, wantErr %v",
					err, tt.wantErr)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
