package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Outline API endpoints used:
// POST /api/documents.create - Creates a new document
// GET  /api/documents.list   - Lists recent documents
// POST /api/documents.info   - Gets a single document by ID
// POST /api/documents.update - Updates a document's content

type apiError struct {
	Error string `json:"error"`
}

func main() {
	if len(os.Args) < 2 {
		writeError("usage: outline-cli <command> [subcommand] [flags]")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "doc":
		if len(os.Args) < 3 {
			writeError("usage: outline-cli <doc|setting> [create|list|get|update] [flags]")
			os.Exit(1)
		}
		sub := os.Args[2]
		args := os.Args[3:]

		switch sub {
		case "create":
			cmdDocCreate(args)
		case "list":
			cmdDocList(args)
		case "get":
			cmdDocGet(args)
		case "update":
			cmdDocUpdate(args)
		default:
			writeError(fmt.Sprintf("unknown doc subcommand: %s", sub))
			os.Exit(1)
		}
	default:
		writeError(fmt.Sprintf("unknown command: %s", command))
		os.Exit(1)
	}
}

// writeError outputs a JSON error object to stderr.
func writeError(msg string) {
	b, _ := json.Marshal(apiError{Error: msg})
	fmt.Fprintln(os.Stderr, string(b))
}

// requireEnv reads an environment variable or exits with an error.
func requireEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		writeError(fmt.Sprintf("missing required environment variable: %s", name))
		os.Exit(1)
	}
	return v
}

// apiPost performs a POST request to the Outline API and returns the parsed JSON response.
func apiPost(baseURL, path string, payload interface{}) (map[string]interface{}, error) {
	url := baseURL + path

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	apiKey := requireEnv("OUTLINE_API_KEY")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// apiGet performs a GET request to the Outline API and returns the parsed JSON response.
func apiGet(baseURL, path string) (map[string]interface{}, error) {
	url := baseURL + path

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	apiKey := requireEnv("OUTLINE_API_KEY")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// cmdDocCreate creates a new document.
// Uses: POST /api/documents.create
func cmdDocCreate(args []string) {
	fs := flag.NewFlagSet("doc create", flag.ExitOnError)
	title := fs.String("title", "", "Document title (required)")
	body := fs.String("body", "", "Document body in Markdown (required)")
	collectionID := fs.String("collection-id", "", "Collection ID to add the document to (optional)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: outline-cli doc create --title \"Title\" --body \"# Content\" [--collection-id \"...\"]")
	}
	fs.Parse(args)

	if *title == "" {
		writeError("--title is required")
		os.Exit(1)
	}

	payload := map[string]interface{}{
		"title":   *title,
		"text":    *body,
	}
	if *collectionID != "" {
		payload["collectionId"] = *collectionID
	}

	baseURL := requireEnv("OUTLINE_URL")
	result, err := apiPost(baseURL, "/api/documents.create", payload)
	if err != nil {
		writeError(err.Error())
		os.Exit(1)
	}

	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(b))
}

// cmdDocList lists recent documents.
// Uses: POST /api/documents.list
func cmdDocList(args []string) {
	fs := flag.NewFlagSet("doc list", flag.ExitOnError)
	limit := fs.Int("limit", 25, "Maximum number of documents to return")
	collectionID := fs.String("collection-id", "", "Filter by collection ID (optional)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: outline-cli doc list [--limit 25] [--collection-id \"...\"]")
	}
	fs.Parse(args)

	baseURL := requireEnv("OUTLINE_URL")

	payload := map[string]interface{}{}
	if *limit > 0 {
		payload["limit"] = *limit
	}
	if *collectionID != "" {
		payload["collectionId"] = *collectionID
	}

	result, err := apiPost(baseURL, "/api/documents.list", payload)
	if err != nil {
		writeError(err.Error())
		os.Exit(1)
	}

	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(b))
}

// cmdDocGet retrieves a single document by ID.
// Uses: POST /api/documents.info
func cmdDocGet(args []string) {
	fs := flag.NewFlagSet("doc get", flag.ExitOnError)
	id := fs.String("id", "", "Document ID (required)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: outline-cli doc get --id \"<document-id>\"")
	}
	fs.Parse(args)

	if *id == "" {
		writeError("--id is required")
		os.Exit(1)
	}

	payload := map[string]interface{}{
		"id": *id,
	}

	baseURL := requireEnv("OUTLINE_URL")
	result, err := apiPost(baseURL, "/api/documents.info", payload)
	if err != nil {
		writeError(err.Error())
		os.Exit(1)
	}

	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(b))
}

// cmdDocUpdate updates an existing document's content.
// Uses: POST /api/documents.update
func cmdDocUpdate(args []string) {
	fs := flag.NewFlagSet("doc update", flag.ExitOnError)
	id := fs.String("id", "", "Document ID (required)")
	body := fs.String("body", "", "New document body in Markdown (required)")
	title := fs.String("title", "", "New title (optional, omit to keep existing)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: outline-cli doc update --id \"<document-id>\" --body \"# Updated\" [--title \"New Title\"]")
	}
	fs.Parse(args)

	if *id == "" {
		writeError("--id is required")
		os.Exit(1)
	}
	if *body == "" {
		writeError("--body is required")
		os.Exit(1)
	}

	payload := map[string]interface{}{
		"id":   *id,
		"text": *body,
	}
	if *title != "" {
		payload["title"] = *title
	}

	baseURL := requireEnv("OUTLINE_URL")
	result, err := apiPost(baseURL, "/api/documents.update", payload)
	if err != nil {
		writeError(err.Error())
		os.Exit(1)
	}

	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(b))
}
