package opensearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"
)

// Client wraps the OpenSearch client.
type Client struct {
	client *opensearch.Client
	index  string
}

// New creates a new OpenSearch client.
func New(endpoint, username, password, index string) (*Client, error) {
	cfg := opensearch.Config{
		Addresses: []string{endpoint},
	}
	if username != "" {
		cfg.Username = username
		cfg.Password = password
	}
	client, err := opensearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("opensearch new client: %w", err)
	}
	return &Client{client: client, index: index}, nil
}

// Health checks OpenSearch connectivity.
func (c *Client) Health(ctx context.Context) error {
	res, err := c.client.Ping(
		c.client.Ping.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("opensearch ping: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("opensearch ping error: %s", res.Status())
	}
	return nil
}

// IndexDocument indexes or updates a document in OpenSearch.
func (c *Client) IndexDocument(ctx context.Context, docID string, doc interface{}) error {
	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal index doc: %w", err)
	}
	req := opensearchapi.IndexRequest{
		Index:      c.index,
		DocumentID: docID,
		Body:       bytes.NewReader(body),
		Refresh:    "false",
	}
	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("opensearch index: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("opensearch index error [%s]", res.Status())
	}
	return nil
}

// DeleteDocument removes a document from the index.
func (c *Client) DeleteDocument(ctx context.Context, docID string) error {
	req := opensearchapi.DeleteRequest{
		Index:      c.index,
		DocumentID: docID,
	}
	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("opensearch delete: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() && res.StatusCode != http.StatusNotFound {
		return fmt.Errorf("opensearch delete error [%s]", res.Status())
	}
	return nil
}

// SearchResult represents a search hit.
type SearchResult struct {
	DocumentID string
	Score      float64
	Source     map[string]interface{}
}

// Search performs a metadata search with a mandatory tenant filter.
func (c *Client) Search(ctx context.Context, tenantID, query string, folderId *string, tags []string, page, pageSize int) ([]SearchResult, int64, error) {
	must := []interface{}{
		map[string]interface{}{"term": map[string]interface{}{"tenant_id": tenantID}},
	}
	if query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"title^3", "filename^2", "tags"},
			},
		})
	}
	if folderId != nil {
		must = append(must, map[string]interface{}{"term": map[string]interface{}{"folder_id": *folderId}})
	}
	for _, tag := range tags {
		must = append(must, map[string]interface{}{"term": map[string]interface{}{"tags": tag}})
	}

	searchBody := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
				"must_not": []interface{}{
					map[string]interface{}{"exists": map[string]interface{}{"field": "deleted_at"}},
				},
			},
		},
		"from": (page - 1) * pageSize,
		"size": pageSize,
	}

	body, err := json.Marshal(searchBody)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal search: %w", err)
	}

	req := opensearchapi.SearchRequest{
		Index: []string{c.index},
		Body:  strings.NewReader(string(body)),
	}
	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, 0, fmt.Errorf("opensearch search: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, 0, fmt.Errorf("opensearch search error [%s]", res.Status())
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string                 `json:"_id"`
				Score  float64                `json:"_score"`
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("decode search response: %w", err)
	}

	out := make([]SearchResult, 0, len(result.Hits.Hits))
	for _, h := range result.Hits.Hits {
		out = append(out, SearchResult{DocumentID: h.ID, Score: h.Score, Source: h.Source})
	}
	return out, result.Hits.Total.Value, nil
}
