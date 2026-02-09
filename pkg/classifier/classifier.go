package classifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Label defines a classification label with its confidence
type Label struct {
	Name        string  `json:"name"`
	Confidence  float64 `json:"confidence"`
	Probability float64 `json:"probability"`
}

// ClassificationResult represents the result of a text classification
type ClassificationResult struct {
	Text          string             `json:"text"`
	Prediction    string             `json:"prediction"`
	Confidence    float64            `json:"confidence"`
	Probabilities map[string]float64 `json:"probabilities"`
	ProcessingMs  int                `json:"processing_ms"`
	Category      string             `json:"category,omitempty"` // Added for categorization
}

// GenericClassifier handles text classification using the PhishNet API
type GenericClassifier struct {
	apiURL   string
	apiToken string
	client   *http.Client
	timeout  time.Duration
}

// NewGenericClassifier creates a new classifier instance
func NewGenericClassifier(apiURL, apiToken string) *GenericClassifier {
	return &GenericClassifier{
		apiURL:   apiURL,
		apiToken: apiToken,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		timeout: 30 * time.Second,
	}
}

// ClassifyText performs single text classification
func (c *GenericClassifier) ClassifyText(text string, labels []string) (*ClassificationResult, error) {
	// Prepare the request payload
	requestPayload := map[string]interface{}{
		"text":   text,
		"labels": labels,
	}

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.apiURL+"/classify/generic", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Token", c.apiToken)

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result struct {
		Text          string             `json:"text"`
		Prediction    string             `json:"prediction"`
		Confidence    float64            `json:"confidence"`
		Probabilities map[string]float64 `json:"probabilities"`
		ProcessingMs  int                `json:"processing_ms"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &ClassificationResult{
		Text:          result.Text,
		Prediction:    result.Prediction,
		Confidence:    result.Confidence,
		Probabilities: result.Probabilities,
		ProcessingMs:  result.ProcessingMs,
	}, nil
}

// ClassifyTextBatch performs batch text classification
func (c *GenericClassifier) ClassifyTextBatch(texts []string, labels []string) ([]*ClassificationResult, error) {
	// Prepare the request payload
	requestPayload := map[string]interface{}{
		"texts":  texts,
		"labels": labels,
	}

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.apiURL+"/classify/generic/batch", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Token", c.apiToken)

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var results []*ClassificationResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return results, nil
}

// ClassifyForCategorization classifies video titles/descriptions for categorization
func (c *GenericClassifier) ClassifyForCategorization(text string) (*ClassificationResult, error) {
	// Default labels for video categorization
	labels := []string{"educational", "entertainment", "news", "music", "sports", "gaming", "technology", "lifestyle", "other"}

	result, err := c.ClassifyText(text, labels)
	if err != nil {
		return nil, err
	}

	// Add the category to the result
	result.Category = result.Prediction

	return result, nil
}

// ClassifyVideosBatch classifies multiple videos for categorization
func (c *GenericClassifier) ClassifyVideosBatch(videos []map[string]string) ([]*ClassificationResult, error) {
	var texts []string
	for _, video := range videos {
		// Combine title and description for better classification
		text := video["title"]
		if desc, ok := video["description"]; ok && desc != "" {
			text += " " + desc
		}
		texts = append(texts, text)
	}

	// Use categorization labels
	labels := []string{"educational", "entertainment", "news", "music", "sports", "gaming", "technology", "lifestyle", "other"}

	return c.ClassifyTextBatch(texts, labels)
}
