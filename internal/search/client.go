package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/snipshare/snipshare/internal/config"
)

type Client struct {
	es *elasticsearch.Client
}

type SearchQuery struct {
	Query    interface{} `json:"query"`
	From     int         `json:"from"`
	Size     int         `json:"size"`
	Highlight interface{} `json:"highlight,omitempty"`
}

type SearchResult struct {
	Total int               `json:"total"`
	Hits  []GistSearchHit   `json:"hits"`
}

type GistSearchHit struct {
	ID          string            `json:"id"`
	ShortCode   string            `json:"short_code"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	IsPublic    bool              `json:"is_public"`
	ViewCount   int64             `json:"view_count"`
	ForkCount   int               `json:"fork_count"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
	Author      *SearchHitAuthor  `json:"author"`
	Files       []GistFileDoc     `json:"files,omitempty"`
}

type SearchHitAuthor struct {
	Username string `json:"username"`
}

func NewClient(cfg config.ElasticConfig) (*Client, error) {
	esCfg := elasticsearch.Config{
		Addresses: []string{cfg.URL},
	}
	if cfg.Username != "" {
		esCfg.Username = cfg.Username
		esCfg.Password = cfg.Password
	}
	es, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("create elasticsearch client: %w", err)
	}
	return &Client{es: es}, nil
}

func (c *Client) CreateIndex(ctx context.Context, indexName string, mapping interface{}) error {
	data, err := json.Marshal(mapping)
	if err != nil {
		return err
	}
	res, err := c.es.Indices.Create(indexName, c.es.Indices.Create.WithBody(bytes.NewReader(data)))
	if err != nil {
		return fmt.Errorf("create index: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("create index error: %s", string(body))
	}
	return nil
}

func (c *Client) IndexDocument(ctx context.Context, indexName, docID string, doc interface{}) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	res, err := c.es.Index(indexName, bytes.NewReader(data),
		c.es.Index.WithDocumentID(docID),
		c.es.Index.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("index document: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("index document error: %s", string(body))
	}
	return nil
}

func (c *Client) DeleteDocument(ctx context.Context, indexName, docID string) error {
	res, err := c.es.Delete(indexName, docID)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	defer res.Body.Close()
	return nil
}

func strVal(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func boolVal(m map[string]interface{}, key string) bool {
	v, _ := m[key].(bool)
	return v
}

func int64Val(m map[string]interface{}, key string) int64 {
	v, _ := m[key].(float64)
	return int64(v)
}

func (c *Client) Search(ctx context.Context, indexName string, query SearchQuery) (*SearchResult, error) {
	data, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}
	res, err := c.es.Search(
		c.es.Search.WithIndex(indexName),
		c.es.Search.WithBody(bytes.NewReader(data)),
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("search error: %s", string(body))
	}

	var raw map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, err
	}

	result := &SearchResult{}
	if hits, ok := raw["hits"].(map[string]interface{}); ok {
		if total, ok := hits["total"].(map[string]interface{}); ok {
			if v, ok := total["value"].(float64); ok {
				result.Total = int(v)
			}
		}
		if hitsArr, ok := hits["hits"].([]interface{}); ok {
			for _, h := range hitsArr {
				hit, ok := h.(map[string]interface{})
				if !ok {
					continue
				}
				src, ok := hit["_source"].(map[string]interface{})
				if !ok {
					continue
				}
				id, _ := hit["_id"].(string)
				g := GistSearchHit{
					ID:        id,
					ShortCode: strVal(src, "short_code"),
					Title:     strVal(src, "title"),
					Description: strVal(src, "description"),
					IsPublic:  boolVal(src, "is_public"),
					ViewCount: int64Val(src, "view_count"),
					CreatedAt: strVal(src, "created_at"),
					UpdatedAt: strVal(src, "updated_at"),
				}
				if u := strVal(src, "username"); u != "" {
					g.Author = &SearchHitAuthor{Username: u}
				}
				result.Hits = append(result.Hits, g)
			}
		}
	}
	return result, nil
}
