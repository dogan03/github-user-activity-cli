package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fatih/color"
)

type Parser struct{}

func (P *Parser) GetInfo(resp *http.Response) {
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var body any
	json.Unmarshal(respBody, &body)
	items, ok := body.([]any)

	if !ok {
		panic("body is not a slice")
	}

	for _, item := range items {
		m, ok := item.(map[string]any)
		if ok {
			str_time , _ := m["created_at"].(string)
			l := strings.Split(str_time, "T")
			parsed_time, _ := time.Parse(time.DateOnly, l[0])

			if time.Since(parsed_time).Hours() < 7*24 {
				str_type, _ := m["type"].(string)

				map_repo, _ := m["repo"].(map[string]any)

				str_url := map_repo["url"]

				color.Red("%s on %s %f hours ago", str_type, str_url, time.Since(parsed_time).Hours())

			}

			
		}
	}
}