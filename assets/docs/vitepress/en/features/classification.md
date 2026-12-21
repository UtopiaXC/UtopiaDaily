# Classification Models

The classification engine automatically tags incoming articles and optionally generates AI titles, summaries, and multi-language translations. The `Classification` page splits into three sub-tabs: Engine, Tag Profiles, and Task Queue.

![Classification Models](../../images/classification.png)

## Engine Modes

Select the global default provider via `classification_provider`:

| Mode | Engine | Best For |
| --- | --- | --- |
| `none` | Disabled | Zero extra compute overhead |
| `onnx` | Local ONNX embeddings | Offline semantic keyword matching without external LLM APIs |
| `llm` | Large language models | Highest accuracy plus AI titles, summaries, and translations |

Any scraper module may enable `override_system` to use a different provider, tag profile, or LLM profile.

## Text Preparation

- `classification_confidence`: Minimum confidence score to attach a tag, defaulting to `60`.
- `classification_max_input_chars`: Maximum characters sent to the model, defaulting to `2000`.
- `classification_truncate_strategy`: Truncation mode: `title_head_tail`, `head`, or `tail`.

## Local ONNX Classification

ONNX mode runs vector matching in an isolated Python worker. Prepare the runtime environment once from the UI, then download or delete preset models under `data/models/onnx/`.

The 14 preset embedding models are:

| Group | Model | Hugging Face Repo | Approx. Size |
| --- | --- | --- | --- |
| Balanced Multilingual | MiniLM-L12 Multilingual | `Xenova/paraphrase-multilingual-MiniLM-L12-v2` | 118MB |
| Balanced Multilingual | E5-Small Multilingual | `Xenova/multilingual-e5-small` | 118MB |
| Balanced Multilingual | LaBSE | `Xenova/LaBSE` | 472MB |
| Chinese Optimized | BGE-Small ZH v1.5 | `Xenova/bge-small-zh-v1.5` | 24MB |
| Chinese Optimized | Text2Vec Base Sentence | `Xenova/text2vec-base-chinese-sentence` | 119MB |
| English & Spanish | MiniLM-L6 v2 | `Xenova/all-MiniLM-L6-v2` | 23MB |
| English & Spanish | MPNet Base v2 | `Xenova/all-mpnet-base-v2` | 110MB |
| English & Spanish | Snowflake Arctic XS | `Snowflake/snowflake-arctic-embed-xs` | 23MB |
| Low Resource | MiniLM-L3 v2 | `Xenova/paraphrase-MiniLM-L3-v2` | 17.5MB |
| Low Resource | DistilRoberta v1 | `Xenova/all-distilroberta-v1` | 82MB |
| Others | Jina v2 Base ZH | `Xenova/jina-embeddings-v2-base-zh` | 162MB |
| Others | CLIP ViT-B/32 | `Xenova/clip-vit-base-patch32` | 89MB |
| Others | BGE-M3 | `Xenova/bge-m3` | 570MB |
| Others | German BERT | `Xenova/bert-base-german-cased` | 180MB |

## LLM Classification & Enrichment

Configure multiple ordered `LLMModelProfile` entries to form an automatic primary-to-fallback chain. If a node times out or fails, the queue automatically tries the next enabled profile.

Supported protocols:

- `ollama`: Local or remote Ollama endpoints, defaulting to `http://localhost:11434`, with built-in model listing and online pulling.
- `openai`: OpenAI and any Chat Completions-compatible API, defaulting to `https://api.openai.com/v1`.
- `gemini`: Native Google Gemini API support, defaulting to `https://generativelanguage.googleapis.com`.
- `claude`: Native Anthropic Claude API support, defaulting to `https://api.anthropic.com`.

Per-profile options:

- Endpoint probe button to verify connectivity before saving.
- Independent `confidence`, `max_input_chars`, and `truncate_strategy`.
- Optional `custom_prompt` overriding the built-in structured template.
- `timeout_seconds` (default `90`) and `max_retries` (default `1`).
- Batching: enable `batch_enabled` to group articles per call using `batch_size` (default `5`), `batch_wait_mode`, and `batch_wait_seconds` (default `10`).
- Translation & rewriting: enable `translate_enabled`, choose `translate_target` across all 12 supported locales (`zh_CN`, `zh_TW`, `en_US`, `ja_JP`, `ko_KR`, `fr_FR`, `de_DE`, `ru_RU`, `it_IT`, `es_ES`, `pt_PT`, `pt_BR`), and cap length with `translate_title_max_len` (default `25`) and `translate_summary_max_len` (default `120`).

## 3-Tier Taxonomy

![Tag Profiles](../../images/classification-profiles.png)

Taxonomies follow `TagProfile -> TagGroup -> Tag -> TagKeyword`:

- `TagProfile`: Named taxonomy set. Can be marked as default or assigned to specific scrapers. Supports one-click loading of built-in defaults.
- `TagGroup`: Dimension defining `selection_mode` and `max_results`.
- `Tag`: Specific label with description and `priority`.
- `TagKeyword`: Associated keywords feeding both ONNX similarity matching and LLM prompts.

Plugins declaring a `taxonomy` block automatically import their profile and record `source_module_id`.

## Async Task Queue

![Classification Queue](../../images/classification-queue.png)

New articles enter `classification_tasks` asynchronously so scraping never blocks. Supported states:

`pending`, `batch_waiting`, `batching`, `running`, `completed`, `failed`, `cancelled`, `skipped`

Queue controls allow pausing, resuming, enqueuing untagged articles, canceling pending jobs, retrying failures, and clearing finished rows. Open any task to inspect its `ClassificationTaskAttempt` history with engine, model, latency in milliseconds, and errors.
