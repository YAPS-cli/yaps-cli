This is a summary with all changes
### 1. The Core Problem
YouTube's native classification is **too broad** and often **inaccurate** for specific niches (e.g., a Finance video being labeled as "Entertainment"). To fix this, you will use the **YouTube Data API** to fetch metadata and pass it through an **XLM-RoBERTa** model to assign a precise category from a custom taxonomy.

---

### 2. YouTube API Changes
You need to update your API request to ensure you are capturing all available semantic data to feed into the model.

**Current Request:**
`part=snippet,contentDetails,statistics`

**Required Change:**
You must append **`topicDetails`** to the `part` parameter.

**Updated Endpoint:**
```http
GET https://www.googleapis.com/youtube/v3/videos?part=snippet,contentDetails,statistics,topicDetails&id=[VIDEO_ID]&key=[YOUR_KEY]
```

**Data to Extract:**
From the JSON response, extract and clean the following fields:
1.  **`snippet.title`** (High Value)
2.  **`snippet.description`** (High Value - Context)
3.  **`snippet.tags`** (High Value - Keywords)
4.  **`topicDetails.topicCategories`** (Medium Value - Wikipedia links like "Society")
5.  **`snippet.categoryId`** (Low Value - Broad genre like "24")

---

### 3. XLM-RoBERTa Configuration
You are moving from a single-label classification (API) to a semantic Zero-Shot classification.

**Model Selection:**
*   **Model:** `xlm-roberta-large-xnli` (Recommended for Zero-Shot)
*   **Language:** It supports 100+ languages, so it handles Portuguese (`pt-PT`) natively without translation.

**Input Strategy (Prompt Construction):**
Do not blindly concatenate everything. Stick to the **512 token limit**.
*   **Recommended Pattern:** `[Title] + [Topic Categories] + [Top 10 Tags] + [Description (Truncated)]`
*   **Transcription:** **Do not include** initially. Only fetch/use transcription if the Description is empty or shorter than 50 characters.

**Candidate Labels (The Taxonomy):**
Replace generic labels with the **X.Y Indexed Taxonomy** we generated.
*   *Example Labels:* "1.2 Investing & Stock Market", "1.1 Personal Finance", "10.1 Daily News".

**Python Implementation Logic (Pseudo-code):**

```python
from transformers import pipeline

# 1. Load Model
classifier = pipeline("zero-shot-classification", model="joeddav/xlm-roberta-large-xnli")

# 2. Construct Input (From API Data)
# Note: Truncate description to ensure we stay within token limits
text_input = f"{video_title}. Topics: {', '.join(topic_cats)}. Tags: {', '.join(tags[:10])}. Description: {video_desc[:500]}"

# 3. Define Custom Labels (The 50 categories list)
candidate_labels = [
    "1.1 Personal Finance & Budgeting",
    "1.2 Investing & Stock Market",
    "2.1 Gaming Walkthroughs",
    # ... add the full list of 50
]

# 4. Predict
result = classifier(text_input, candidate_labels, multi_label=False)

print(f"Predicted Category: {result['labels'][0]} with score {result['scores'][0]}")
```