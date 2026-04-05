package search

import (
	"context"
	"fmt"
)

const GistIndex = "gists"

var GistIndexMapping = map[string]interface{}{
	"mappings": map[string]interface{}{
		"properties": map[string]interface{}{
			"gist_id":     map[string]string{"type": "keyword"},
			"title":       map[string]interface{}{"type": "text", "analyzer": "standard"},
			"description": map[string]interface{}{"type": "text"},
			"username":    map[string]string{"type": "keyword"},
			"files": map[string]interface{}{
				"type": "nested",
				"properties": map[string]interface{}{
					"filename": map[string]string{"type": "keyword"},
					"language": map[string]string{"type": "keyword"},
					"content":  map[string]interface{}{"type": "text", "analyzer": "code_analyzer"},
				},
			},
			"is_public":   map[string]string{"type": "boolean"},
			"tags":        map[string]string{"type": "keyword"},
			"stars_count": map[string]string{"type": "integer"},
			"view_count":  map[string]string{"type": "integer"},
			"created_at":  map[string]string{"type": "date"},
			"updated_at":  map[string]string{"type": "date"},
		},
	},
	"settings": map[string]interface{}{
		"analysis": map[string]interface{}{
			"analyzer": map[string]interface{}{
				"code_analyzer": map[string]interface{}{
					"type":      "custom",
					"tokenizer": "standard",
					"filter":    []string{"lowercase", "word_delimiter_graph"},
				},
			},
		},
	},
}

type GistDocument struct {
	GistID      string        `json:"gist_id"`
	ShortCode   string        `json:"short_code"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Username    string        `json:"username"`
	Files       []GistFileDoc `json:"files"`
	IsPublic    bool          `json:"is_public"`
	Tags        []string      `json:"tags"`
	StarsCount  int           `json:"stars_count"`
	ViewCount   int64         `json:"view_count"`
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
}

type GistFileDoc struct {
	Filename string `json:"filename"`
	Language string `json:"language"`
	Content  string `json:"content"`
}

// SearchGists builds and executes a search query.
func (c *Client) SearchGists(ctx context.Context, query, language string, page, limit int) (*SearchResult, error) {
	from := (page - 1) * limit

	must := []interface{}{}
	if query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"title^3", "description^2", "files.content^1"},
				"type":   "best_fields",
			},
		})
	} else {
		must = append(must, map[string]interface{}{"match_all": map[string]interface{}{}})
	}

	filter := []interface{}{
		map[string]interface{}{"term": map[string]interface{}{"is_public": true}},
	}
	if language != "" {
		filter = append(filter, map[string]interface{}{
			"nested": map[string]interface{}{
				"path":  "files",
				"query": map[string]interface{}{"term": map[string]interface{}{"files.language": language}},
			},
		})
	}

	esQuery := SearchQuery{
		Query: map[string]interface{}{
			"function_score": map[string]interface{}{
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"must":   must,
						"filter": filter,
					},
				},
				"functions": []interface{}{
					map[string]interface{}{
						"field_value_factor": map[string]interface{}{
							"field":    "view_count",
							"factor":   0.1,
							"modifier": "log1p",
							"missing":  1,
						},
					},
				},
				"boost_mode": "sum",
			},
		},
		From: from,
		Size: limit,
		Highlight: map[string]interface{}{
			"fields": map[string]interface{}{
				"title":         map[string]interface{}{},
				"description":   map[string]interface{}{},
				"files.content": map[string]interface{}{},
			},
		},
	}

	result, err := c.Search(ctx, GistIndex, esQuery)
	if err != nil {
		return nil, fmt.Errorf("search gists: %w", err)
	}
	return result, nil
}

// EnsureIndex creates the gists index if it does not exist.
func (c *Client) EnsureIndex(ctx context.Context) error {
	res, err := c.es.Indices.Exists([]string{GistIndex})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 200 {
		return nil
	}
	return c.CreateIndex(ctx, GistIndex, GistIndexMapping)
}
