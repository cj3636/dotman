package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"DotMan/internal/console"
	"DotMan/internal/storage"
)

const defaultBase = "http://localhost:8787"

// resolveBaseToken chooses (precedence): explicit flag/env > stored creds > defaultBase
func resolveBaseToken(baseFlag, tokenFlag string) (string, string) {
	base := baseFlag
	if base == "" {
		base = defaultBase
	}
	tok := tokenFlag
	if tok == "" {
		if bStored, tStored, err := loadAuth(); err == nil {
			if tokenFlag == "" {
				tok = tStored
			}
			if baseFlag == "" || baseFlag == defaultBase {
				base = bStored
			}
		}
	}
	return base, tok
}

func getJSON(url, token string) any {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func postEmpty(url, token string) any {
	req, _ := http.NewRequest(http.MethodPost, url, nil)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func doCompare(base, token, host, user string, client []storage.FileMeta) any {
	payload := map[string]any{"files": client}
	var buf strings.Builder
	_ = json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?compare=1", base, host, user)
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func pretty(v any) {
	b, _ := json.MarshalIndent(v, "", " ")
	fmt.Println(string(b))
}

func toStringSlice(v any) []string {
	if v == nil {
		return nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
