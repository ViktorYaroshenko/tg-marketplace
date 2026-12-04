package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parseAllowedUserIDs(raw string) (map[int64]struct{}, error) {
	allowed := make(map[int64]struct{})

	if strings.TrimSpace(raw) == "" {
		return allowed, nil
	}

	parts := strings.Split(raw, ",")

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)

		id, err := strconv.ParseInt(trimmed, 10, 64)

		if err != nil {
			return nil, fmt.Errorf("invalid user ID: %q", trimmed)
		}

		if id <= 0 {
			return nil, fmt.Errorf("user ID must be positive")
		}

		allowed[id] = struct{}{}
	}

	return allowed, nil
}

func isAuthorized(allowed map[int64]struct{}, user *User) bool {
	if user == nil {
		return false
	}

	_, ok := allowed[user.ID]
	return ok
}
