# YAPS Classifier Package

This package provides text classification functionality using the PhishNet API to categorize YouTube videos.

## Features

- Single text classification
- Batch text classification
- Video categorization based on title and description
- Configurable API endpoints and authentication
- Integration with YAPS sorting system

## Usage

```go
import "yaps-cli/pkg/classifier"

// Create classifier
config := classifier.DefaultConfig()
config.Enabled = true
config.APIToken = "your-service-token"

classifier, err := classifier.NewClassifierFromConfig(config)
if err != nil {
    panic(err)
}

// Classify a single video
result, err := classifier.ClassifyForCategorization("How to Go Programming: Tutorial for Beginners")
if err != nil {
    panic(err)
}

fmt.Printf("Category: %s, Confidence: %.2f\n", result.Category, result.Confidence)

// Classify multiple videos
videos := []map[string]string{
    {"title": "Learn Go in 30 Minutes", "description": "A quick tutorial"},
    {"title": "Latest News Today", "description": "Breaking news updates"},
}

results, err := classifier.ClassifyVideosBatch(videos)
if err != nil {
    panic(err)
}
```

## Configuration

Set environment variables:

```bash
export PHISHNET_API_URL="http://localhost:8080"
export PHISHNET_API_TOKEN="sk-partner-abc123xyz"
export PHISHNET_ENABLED="true"
export PHISHNET_TIMEOUT="30"
```

## Categories

The classifier uses these predefined categories:
- educational
- entertainment
- news
- music
- sports
- gaming
- technology
- lifestyle
- other