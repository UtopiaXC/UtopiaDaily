# 分类模型

智能分类引擎用于对新入库文章自动打标，并在启用大模型时同步生成优化标题、内容摘要及多语言译文。管理后台的 `分类模型` 页面分为引擎配置、标签方案及任务队列三个子标签。

![分类模型管理](../images/classification.png)

## 三种引擎模式

系统通过 `classification_provider` 控制全局默认分类引擎：

| 模式 | 引擎类型 | 适用场景 |
| --- | --- | --- |
| `none` | 关闭分类 | 无需自动打标，零额外算力开销 |
| `onnx` | 本地语义向量模型 | 无需调用外部大模型 API，低成本离线完成关键词向量匹配 |
| `llm` | 大语言模型 | 需要更高准确度、自动生成 AI 标题、摘要及多语言翻译 |

此外，在 `模块策略` 中可为任意抓取模块开启 `override_system`，单独指定不同的分类提供方、标签方案或大模型配置。

## 通用文本预处理

在送入分类模型前，系统会按以下参数裁剪文章文本：

- `classification_confidence`：标签采纳置信度阈值，默认 `60`。
- `classification_max_input_chars`：输入模型前的最大字符数，默认 `2000`。
- `classification_truncate_strategy`：超长截断策略，可选 `title_head_tail` 保留标题及首尾、`head` 保留开头、`tail` 保留结尾。

## 本地 ONNX 语义分类

ONNX 模式使用独立 Python 子进程运行向量相似度匹配。首次使用前，在页面中点击准备运行环境，系统会自动安装依赖至隔离环境，并可在模型管理弹窗内一键下载或删除模型至 `data/models/onnx/`。

系统预置 14 个推荐向量模型：

| 分组 | 模型名称 | Hugging Face 仓库 | 约占体积 |
| --- | --- | --- | --- |
| 均衡多语言 | MiniLM-L12 Multilingual | `Xenova/paraphrase-multilingual-MiniLM-L12-v2` | 118MB |
| 均衡多语言 | E5-Small Multilingual | `Xenova/multilingual-e5-small` | 118MB |
| 均衡多语言 | LaBSE | `Xenova/LaBSE` | 472MB |
| 中文优化 | BGE-Small ZH v1.5 | `Xenova/bge-small-zh-v1.5` | 24MB |
| 中文优化 | Text2Vec Base Sentence | `Xenova/text2vec-base-chinese-sentence` | 119MB |
| 英文及西语优化 | MiniLM-L6 v2 | `Xenova/all-MiniLM-L6-v2` | 23MB |
| 英文及西语优化 | MPNet Base v2 | `Xenova/all-mpnet-base-v2` | 110MB |
| 英文及西语优化 | Snowflake Arctic XS | `Snowflake/snowflake-arctic-embed-xs` | 23MB |
| 低负载轻量 | MiniLM-L3 v2 | `Xenova/paraphrase-MiniLM-L3-v2` | 17.5MB |
| 低负载轻量 | DistilRoberta v1 | `Xenova/all-distilroberta-v1` | 82MB |
| 其他推荐 | Jina v2 Base ZH | `Xenova/jina-embeddings-v2-base-zh` | 162MB |
| 其他推荐 | CLIP ViT-B/32 | `Xenova/clip-vit-base-patch32` | 89MB |
| 其他推荐 | BGE-M3 | `Xenova/bge-m3` | 570MB |
| 其他推荐 | German BERT | `Xenova/bert-base-german-cased` | 180MB |

## LLM 分类及增强

LLM 模式支持同时配置多个模型节点 `LLMModelProfile`，并按优先级顺序自动组成主备回退链。当前节点超时、报错或限流时，队列会自动切换至下一个启用节点继续处理。

支持的接口协议：

- `ollama`：对接本地或远程 Ollama 服务，默认地址 `http://localhost:11434`。后台支持列出已安装模型及在线拉取新模型。
- `openai`：对接 OpenAI 官方及兼容 Chat Completions 协议的服务端，默认地址 `https://api.openai.com/v1`。
- `gemini`：原生对接 Google Gemini API，默认地址 `https://generativelanguage.googleapis.com`。
- `claude`：原生对接 Anthropic Claude API，默认地址 `https://api.anthropic.com`。

每个模型配置项支持独立设置以下参数：

- 端点探测：添加时可一键探测接口连通性。
- 置信度及截断：`confidence`、`max_input_chars`、`truncate_strategy`。
- 自定义提示词：`custom_prompt`，留空时使用内置结构化提示模板。
- 超时及重试：`timeout_seconds` 默认 `90` 秒，`max_retries` 默认 `1` 次。
- 批处理模式：`batch_enabled` 开启后可将多篇文章合并为单次请求，支持配置 `batch_size` 默认 `5` 条、`batch_wait_mode` 及 `batch_wait_seconds` 默认 `10` 秒，显著降低 Token 开销。
- AI 翻译及改写：开启 `translate_enabled` 后，可指定目标语言 `translate_target`，并控制标题最大长度 `translate_title_max_len` 默认 `25` 字及摘要最大长度 `translate_summary_max_len` 默认 `120` 字。支持全部 12 种语言：`zh_CN`、`zh_TW`、`en_US`、`ja_JP`、`ko_KR`、`fr_FR`、`de_DE`、`ru_RU`、`it_IT`、`es_ES`、`pt_PT`、`pt_BR`。

## 三级标签方案

![标签方案管理](../images/classification-profiles.png)

平台采用 `TagProfile -> TagGroup -> Tag -> TagKeyword` 三级结构管理分类体系：

- 标签方案 `TagProfile`：一套完整分类规则，可设为系统默认方案，也可被特定抓取模块单独引用。支持一键加载系统默认预置方案。
- 标签组 `TagGroup`：定义分类维度，支持配置选择模式 `selection_mode` 如单选或限量多选，以及最大返回标签数 `max_results`。
- 标签 `Tag`：具体分类名，包含描述及优先级 `priority`。
- 关键词 `TagKeyword`：用于增强 ONNX 向量匹配及 LLM 上下文提示的关联词表。

部分垂直抓取插件在安装时会自动导入内置 `taxonomy` 方案，并在 `source_module_id` 字段记录来源插件。

## 异步任务队列

![分类任务队列](../images/classification-queue.png)

新文章入库后会自动进入异步分类队列 `classification_tasks`，避免阻塞抓取流程。队列支持以下状态：

`pending`、`batch_waiting`、`batching`、`running`、`completed`、`failed`、`cancelled`、`skipped`

管理员可在队列面板执行：

- 暂停队列及恢复队列。
- 一键将未打标文章全部入队 `enqueue-untagged`。
- 取消全部等待中任务。
- 批量重试全部失败任务。
- 清理已完成及已终止任务记录。
- 点击单条任务查看详情，审计每次尝试 `ClassificationTaskAttempt` 所使用的引擎、模型、耗时毫秒数、执行状态及错误日志。
