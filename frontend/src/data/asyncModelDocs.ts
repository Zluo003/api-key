/**
 * 用户侧 15 份多模态模型独立接口文档数据源与 Markdown 生成 / 下载引擎。
 *
 * 覆盖模型（统一标准公开名）：
 * - 异步视频（10）：seedance-2.6-flash, seedance-2.6, seedance-2.5, seedance-2.5-flash,
 *                   seedance-2.0, seedance-2.0-fast, seedance-2.0-mini, happywan, happywan-prime,
 *                   muse-video-2.0
 * - 火山官方协议（1）：seedance-volcengine-official（仅限 Seedance-官转系列分组，覆盖 7 款 Seedance 标准模型 ID，兼容火山官方 ID）
 * - 异步音频（1）：seed-audio-1.5（关联全部 143 个官方音色）
 * - 异步图片（2）：seedream-5.5（含像素分档与原生图层拆解）、muse-image-2.0（原生 2K · 20 参考图 · 按张计费）
 * - 同步图片（1）：gpt-image（OpenAI gpt-image-* 同步文生图 / 图生图编辑系列）
 */

import { SEED_AUDIO_VOICES, SEED_AUDIO_VOICE_COUNT } from './seedAudioVoices'
import { formatScaled } from '@/utils/pricing'

export type AsyncDocLocale = 'zh' | 'en'
export type AsyncMediaType = 'video' | 'volcengine_official' | 'audio' | 'image' | 'sync_image'
export type AsyncPlatform = 'async_video' | 'async_audio' | 'async_image' | 'openai'
export type AsyncBillingRule =
  | 'output_only'
  | 'output_plus_input'
  | 'per_token'
  | 'audio_ceil_sec'
  | 'image_tier'
  | 'image_per_image'
  | 'sync_openai_image'

export interface LocalizedText {
  zh: string
  en: string
}

export interface ApiEndpointSpec {
  method: 'POST' | 'GET' | 'DELETE'
  path: string
  compatPaths?: string[]
  purpose: LocalizedText
  description: LocalizedText
}

export interface ModelSpecRow {
  label: LocalizedText
  value: LocalizedText
}

export interface RequestParamSpec {
  name: string
  type: string
  required: LocalizedText
  defaultValue?: string
  description: LocalizedText
  aliases?: string[]
}

export interface CodeScenarioSpec {
  id: string
  title: LocalizedText
  description: LocalizedText
  notes?: LocalizedText[]
  buildCurl: (baseUrl: string) => string
  buildPython: (baseUrl: string) => string
  buildTypeScript?: (baseUrl: string) => string
}

export interface StatusMachineRow {
  status: string
  meaning: LocalizedText
  action: LocalizedText
}

export interface TroubleshootingRow {
  condition: LocalizedText
  cause: LocalizedText
  solution: LocalizedText
}

export interface ExtraResponseExample {
  title: LocalizedText
  description?: LocalizedText
  json: string
  lang?: 'json' | 'text'
}

export interface LayerFieldDocRow {
  field: string
  type: string
  description: LocalizedText
}

export interface GatewayNoticeItem {
  title: LocalizedText
  detail: LocalizedText
}

export interface OssMimeWhitelistRow {
  mediaType: 'image' | 'video' | 'audio'
  mimes: string
  extensions: LocalizedText
}

export interface OssCorsRuleRow {
  item: string
  value: LocalizedText
}

export interface UnifiedTaskEnvelopeRow {
  mediaType: LocalizedText
  nativeEndpoint: string
  envelope: LocalizedText
  statusValues: string
  usageNote: LocalizedText
}

export interface AsyncModelAssetLimits {
  maxImages?: number
  maxVideos?: number
  maxAudios?: number
  maxTotal?: number
  withVideoLimits?: {
    maxImages: number
    maxVideos: number
    maxAudios: number
  }
  audioCannotBeAlone?: boolean
  notes: LocalizedText
}

export interface ProtocolHighlightBanner {
  badge: LocalizedText
  title: LocalizedText
  points: LocalizedText[]
}

export interface ModelMappingRow {
  officialModelId: string
  canonicalModelId: string
  resolutions: string
  duration: string
  capabilities: LocalizedText
}

export interface AsyncModelDocSpec {
  id: string
  displayName: string
  displayNameLocalized?: LocalizedText
  exportFilename?: string
  mediaType: AsyncMediaType
  platform: AsyncPlatform
  isSync?: boolean
  supportsIdempotency?: boolean
  modelFamily?: string[]
  aliases?: string[]
  routeAliases?: string[]
  badge: LocalizedText
  summary: LocalizedText
  protocolNote: LocalizedText
  highlightBanner?: ProtocolHighlightBanner
  modelMappingTable?: ModelMappingRow[]
  modelMappingNote?: LocalizedText
  resolutions: string[]
  defaultResolution?: string
  durationRange?: string
  supportsAutoDuration?: boolean
  ratios?: string[]
  supportsAdaptiveRatio?: boolean
  adaptiveRatioRequiresVideo?: boolean
  supportsAutoRatio?: boolean
  omitRatioWithFirstLastFrame?: boolean
  supportedModes: string[]
  allowedTaskTypes?: string[]
  forbidTaskType?: boolean
  mapReferenceToAuto?: boolean
  supportsDraft?: boolean
  supportsLayerDecomposition?: boolean
  assetLimits: AsyncModelAssetLimits
  billingRule: AsyncBillingRule
  billingTitle: LocalizedText
  billingFormula: LocalizedText
  billingDetails: LocalizedText[]
  endpoints: ApiEndpointSpec[]
  specs: ModelSpecRow[]
  requestParams: RequestParamSpec[]
  aliasNotes?: LocalizedText[]
  scenarios: CodeScenarioSpec[]
  submitResponseTitle?: LocalizedText
  queryResponseTitle?: LocalizedText
  submitResponseExample: string
  queryResponseExample: string
  responseNotes?: LocalizedText[]
  extraResponseExamples?: ExtraResponseExample[]
  layerMetadataFields?: LayerFieldDocRow[]
  statusMachine: StatusMachineRow[]
  gatewayNotices?: GatewayNoticeItem[]
  troubleshooting: TroubleshootingRow[]
  hasVoicesTable?: boolean
}

// ── Live Model Plaza Pricing Types (local safe mirrors for independent compilation) ──

export interface LiveAsyncVideoResolutionPrice {
  without_video_input_price_per_sec?: number
  with_video_input_price_per_sec?: number
  without_video_input_price_per_million_tokens?: number
  with_video_input_price_per_million_tokens?: number
}

export interface LiveAsyncVideoPricing {
  billing_mode?: 'per_second' | 'per_token'
  video_input_duration_rule?: 'output_only' | 'output_plus_input'
  without_video_input_price_per_sec?: number
  with_video_input_price_per_sec?: number
  without_video_input_price_per_million_tokens?: number
  with_video_input_price_per_million_tokens?: number
  resolution_prices?: Partial<Record<'480p' | '720p' | '1080p' | '4k', LiveAsyncVideoResolutionPrice>>
}

export function isLiveVideoPricingPerToken(vp?: LiveAsyncVideoPricing | null): boolean {
  if (!vp) return false
  if (vp.billing_mode === 'per_token') return true
  if (vp.billing_mode === 'per_second') return false
  const hasSec =
    typeof vp.without_video_input_price_per_sec === 'number' ||
    typeof vp.with_video_input_price_per_sec === 'number' ||
    Object.values(vp.resolution_prices ?? {}).some(
      (tier) =>
        typeof tier?.without_video_input_price_per_sec === 'number' ||
        typeof tier?.with_video_input_price_per_sec === 'number'
    )
  const hasToken =
    typeof vp.without_video_input_price_per_million_tokens === 'number' ||
    typeof vp.with_video_input_price_per_million_tokens === 'number' ||
    Object.values(vp.resolution_prices ?? {}).some(
      (tier) =>
        typeof tier?.without_video_input_price_per_million_tokens === 'number' ||
        typeof tier?.with_video_input_price_per_million_tokens === 'number'
    )
  return !hasSec && hasToken
}

export interface LiveAsyncAudioPricing {
  without_video_input_price_per_sec?: number
  with_video_input_price_per_sec?: number
}

export interface LiveAsyncImagePricing {
  reference_image_price?: number
  price_1k?: number
  price_2k?: number
  layer_price?: number
  default_price?: number
}

export interface LiveAsyncPricing {
  video?: LiveAsyncVideoPricing
  audio?: LiveAsyncAudioPricing
  image?: LiveAsyncImagePricing
}

export interface LiveSyncImageTierPrice {
  label: string
  price: number
}

export interface LiveSyncImageModelPrice {
  modelName: string
  billingMode: 'image' | 'per_request' | 'token' | string
  effectiveRate: number
  usesIndependentImageRate: boolean
  perRequestPrice?: number
  tiers?: LiveSyncImageTierPrice[]
  inputPrice?: number
  outputPrice?: number
  imageInputPrice?: number
  imageOutputPrice?: number
  cacheReadPrice?: number
}

export interface LiveVolcengineSeedanceModelPrice {
  canonicalModelId: string
  officialModelId: string
  resolutions: string[]
  pricingConfigured: boolean
  videoPricing?: LiveAsyncVideoPricing
}

export interface LiveModelGroupPrice {
  groupId: number
  groupName: string
  groupDescription?: string
  isExclusive?: boolean
  platform: string
  rateMultiplier: number
  userRateMultiplier?: number
  effectiveRate: number
  imageRateIndependent?: boolean
  imageRateMultiplier?: number
  pricingConfigured: boolean
  mediaType: AsyncMediaType
  asyncPricing?: LiveAsyncPricing
  syncImageModels?: LiveSyncImageModelPrice[]
  volcengineModels?: LiveVolcengineSeedanceModelPrice[]
  isVolcengineFallbackGroup?: boolean
  resolutions?: string[]
  durationRange?: string
}

export interface GenerateModelDocMarkdownOptions {
  baseUrl?: string
  liveGroupPrices?: LiveModelGroupPrice[]
  locale?: AsyncDocLocale
}

export const DEFAULT_DOC_BASE_URL = 'https://your-gateway-domain.example.com'
export const VIDEO_RESOLUTION_ORDER = ['480p', '720p', '1080p', '4k'] as const
export const OSS_MAX_FILE_SIZE_BYTES = 52428800
const STANDARD_VIDEO_RATIOS = ['21:9', '16:9', '4:3', '1:1', '3:4', '9:16']
const MUSE_VIDEO_RATIOS = ['16:9', '9:16', '1:1', '4:3', '3:4']

export function pickText(text: LocalizedText, locale: AsyncDocLocale = 'zh'): string {
  return locale === 'en' ? text.en : text.zh
}

export function normalizeBaseUrl(raw?: string): string {
  const trimmed = (raw ?? '').trim().replace(/\/+$/, '')
  return trimmed || DEFAULT_DOC_BASE_URL
}

export function formatAsyncPrice(
  basePrice: number | null | undefined,
  multiplier = 1
): string {
  if (typeof basePrice !== 'number' || !Number.isFinite(basePrice)) return '-'
  const rate = typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier >= 0 ? multiplier : 1
  return formatScaled(basePrice * rate, 1, 2)
}

export function formatTokenMillionPrice(
  basePricePerToken: number | null | undefined,
  multiplier = 1
): string {
  if (typeof basePricePerToken !== 'number' || !Number.isFinite(basePricePerToken)) return '-'
  const rate = typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier >= 0 ? multiplier : 1
  return formatScaled(basePricePerToken * rate, 1_000_000, 2)
}

function escapeMdCell(value: string): string {
  return value.replace(/\|/g, '\\|').replace(/\r?\n/g, '<br>')
}

// ── Shared OSS Reference Media Direct Upload Contract (≤ 50 MB / 52,428,800 bytes) ──

export const OSS_PRESIGN_REQUEST_PARAMS: readonly RequestParamSpec[] = [
  {
    name: 'media_type',
    type: 'string',
    required: { zh: '必填', en: 'Required' },
    description: {
      zh: '素材类型，仅允许 "image" | "video" | "audio"（忽略大小写与首尾空白）',
      en: 'Asset media type: "image" | "video" | "audio" (case-insensitive, trimmed).',
    },
  },
  {
    name: 'content_type',
    type: 'string',
    required: { zh: '必填', en: 'Required' },
    description: {
      zh: '文件 MIME 类型，经标准 MIME 解析并转小写后必须命中对应 media_type 的白名单（详见下表）',
      en: 'Standard MIME type (lowercased); must match the allowlist for the specified media_type (see table below).',
    },
  },
  {
    name: 'file_size',
    type: 'int64',
    required: { zh: '必填', en: 'Required' },
    description: {
      zh: '文件精确字节数，须满足 1 <= file_size <= min(站点配置上限, 52428800)（50 MB 硬上限为 52428800 字节；仅支持 file_size，不兼容 size_bytes；超限返回 HTTP 400 ASYNC_MEDIA_UPLOAD_TOO_LARGE）',
      en: 'Exact file size in bytes: 1 <= file_size <= min(configured_limit, 52428800) (50 MB hard cap = 52,428,800 bytes). Only file_size is accepted (size_bytes is NOT supported); oversized requests return HTTP 400 ASYNC_MEDIA_UPLOAD_TOO_LARGE.',
    },
  },
  {
    name: 'filename',
    type: 'string',
    required: { zh: '可选', en: 'Optional' },
    defaultValue: '按 MIME 自动补后缀',
    description: {
      zh: '原始文件名；留空或无后缀时自动使用该 MIME 默认扩展名；若传入则禁止包含 ..、/、\\、\\x00（防路径穿越），且小写后缀必须匹配 content_type 允许集，否则返回 400',
      en: 'Original filename (optional; defaults to MIME extension). Must not contain .., /, \\, or \\x00, and its extension must match the content_type allowlist (400 otherwise).',
    },
  },
  {
    name: 'upload_mode',
    type: 'string',
    required: { zh: '可选', en: 'Optional' },
    defaultValue: 'put',
    description: {
      zh: '直传模式："put"（默认，返回签名 PUT 地址与 headers）或 "post"（表单直传，返回 form_fields，推荐用于规避浏览器 PUT header 限制）',
      en: 'Direct upload mode: "put" (default, returns signed PUT upload_url + headers) or "post" (multipart form upload returning form_fields, ideal for browsers).',
    },
  },
] as const

export const OSS_MIME_WHITELIST: readonly OssMimeWhitelistRow[] = [
  {
    mediaType: 'image',
    mimes: 'image/jpeg · image/png · image/webp · image/gif',
    extensions: {
      zh: '.jpg / .jpeg（默认 .jpg）、.png、.webp、.gif',
      en: '.jpg / .jpeg (default .jpg), .png, .webp, .gif',
    },
  },
  {
    mediaType: 'video',
    mimes: 'video/mp4 · video/quicktime · video/webm',
    extensions: {
      zh: '.mp4、.mov、.webm',
      en: '.mp4, .mov, .webm',
    },
  },
  {
    mediaType: 'audio',
    mimes: 'audio/mpeg · audio/mp3 · audio/wav · audio/x-wav · audio/ogg · audio/mp4 · audio/aac · audio/flac',
    extensions: {
      zh: '.mp3、.wav、.ogg、.m4a、.aac、.flac',
      en: '.mp3, .wav, .ogg, .m4a, .aac, .flac',
    },
  },
] as const

export const OSS_BROWSER_NOTES: readonly LocalizedText[] = [
  {
    zh: '顶层 JSON 直出：POST /v1/media/upload-presign（兼容 POST /v1/uploads/presign，无不带 /v1 前缀路径）返回 HTTP 200 顶层对象，不包 {code, data}；不返回 expires_in，仅返回 RFC3339 UTC 时间字符串 expires_at（默认有效 600 秒，范围 60~1800 秒）。',
    en: 'Top-level JSON response: POST /v1/media/upload-presign (alias POST /v1/uploads/presign; no root path without /v1) returns HTTP 200 directly without {code, data}. No expires_in field is returned—only RFC3339 UTC expires_at (default 600s, configurable 60-1800s).',
  },
  {
    zh: '严禁携带平台 Authorization 头：向 upload_url 执行 PUT 或 POST 直传 OSS 时，绝不可附带网关的 Authorization: Bearer <api_key> 请求头，否则会与对象存储签名鉴权冲突并被拒签。',
    en: 'NEVER send platform Authorization header to OSS: do not include Authorization: Bearer <api_key> when uploading via PUT or POST to upload_url, or object storage will reject the signature.',
  },
  {
    zh: '浏览器 PUT 模式注意：Content-Length 属于浏览器 Forbidden Header，JS 无法手动设置，浏览器会按 file.size 自动发送；因此预签名请求中的 file_size 必须严格等于 file.size（精确到字节），且 fetch 仅设置 Content-Type: presign.headers["Content-Type"]，切勿附加未签名的额外自定义头。',
    en: 'Browser PUT caveat: Content-Length is a browser-forbidden header sent automatically from file.size. Always pass exact file_size = file.size when presigning, and only set Content-Type from presign.headers["Content-Type"] in fetch (never add unsigned custom headers).',
  },
  {
    zh: 'POST 表单直传（upload_mode: "post"）：响应字段名为 form_fields（不是 fields）；构造 multipart/form-data 时必须先原样写入全部 form_fields 键值对，最后再追加文件字段 file（file 必须是最后一个字段）。若需彻底避开浏览器 PUT header 差异，推荐浏览器端优先选用 post 模式。',
    en: 'POST form upload (upload_mode: "post"): response key is form_fields (NOT fields). Append every key-value pair from form_fields to FormData first, and append the file field ("file") LAST. Recommended for browsers to avoid PUT header quirks.',
  },
  {
    zh: '服务端脚本（cURL / Python / Go / Node）使用 PUT 模式时，请直接原样透传响应返回的 headers（包含 Content-Type 与 Content-Length）至 upload_url。',
    en: 'Server-side scripts (cURL / Python / Go / Node) using PUT should forward presign.headers (Content-Type and Content-Length) verbatim to upload_url.',
  },
] as const

export const OSS_CORS_RULES: readonly OssCorsRuleRow[] = [
  {
    item: 'Allowed Origins',
    value: {
      zh: '前端站点源域名（如 https://app.example.com，开发环境可按需放行 http://localhost:3000）',
      en: 'Your frontend origin (e.g. https://app.example.com; add local dev origin if needed)',
    },
  },
  {
    item: 'Allowed Methods',
    value: {
      zh: 'PUT（PUT 模式必选）、POST（POST 模式必选）；按需勾选 GET / HEAD',
      en: 'PUT (required for PUT mode), POST (required for POST mode); optionally GET / HEAD',
    },
  },
  {
    item: 'Allowed Headers',
    value: {
      zh: '建议 *（至少放行 Content-Type）',
      en: 'Recommended * (at minimum allow Content-Type)',
    },
  },
  {
    item: 'Expose Headers',
    value: {
      zh: '建议 ETag、x-oss-request-id',
      en: 'Recommended ETag, x-oss-request-id',
    },
  },
] as const

export const OSS_PRESIGN_RESPONSE_EXAMPLE = `{
  "upload_id": "up_0123456789abcdef0123456789abcdef",
  "method": "PUT",
  "upload_url": "https://upload.example.com/async-inputs/video/2026/12/20/u10/up_0123456789abcdef.mp4?signature=<signed-query>",
  "headers": {
    "Content-Type": "video/mp4",
    "Content-Length": "1048576"
  },
  "public_url": "https://cdn.example.com/async-inputs/video/2026/12/20/u10/up_0123456789abcdef.mp4",
  "media_type": "video",
  "max_size_bytes": 52428800,
  "expires_at": "2026-12-20T11:18:27Z"
}`

export const OSS_PRESIGN_POST_RESPONSE_EXAMPLE = `{
  "upload_id": "up_0123456789abcdef0123456789abcdef",
  "method": "POST",
  "upload_url": "https://upload.example.com",
  "form_fields": {
    "key": "async-inputs/audio/2026/12/20/u10/up_0123456789abcdef.wav",
    "Content-Type": "audio/wav",
    "policy": "<base64-policy-json>",
    "x-oss-signature-version": "OSS4-HMAC-SHA256",
    "x-oss-credential": "<credential-scope>",
    "x-oss-date": "20261220T110827Z",
    "x-oss-signature": "<64-hex-signature>",
    "success_action_status": "200"
  },
  "public_url": "https://cdn.example.com/async-inputs/audio/2026/12/20/u10/up_0123456789abcdef.wav",
  "media_type": "audio",
  "max_size_bytes": 52428800,
  "expires_at": "2026-12-20T11:18:27Z"
}`

export const UNIFIED_TASK_ENVELOPE_ROWS: readonly UnifiedTaskEnvelopeRow[] = [
  {
    mediaType: { zh: '异步视频（10 款模型）', en: 'Async Video (10 models)' },
    nativeEndpoint: 'GET /v1/videos/{task_id}',
    envelope: { zh: '顶层 JSON 对象直出（无 {code, data}）', en: 'Top-level JSON object (no {code, data})' },
    statusValues: 'queued | in_progress | completed | failed',
    usageNote: {
      zh: '返回 usage（output_video_duration / billing_seconds / seconds / video_count / billing_rule / input_video_duration? / total_tokens? / completion_tokens?）',
      en: 'Includes usage (output_video_duration, billing_seconds, seconds, video_count, billing_rule, input_video_duration?, total_tokens?, completion_tokens?)',
    },
  },
  {
    mediaType: { zh: '异步图片（2 款模型：seedream-5.5 / muse-image-2.0）', en: 'Async Image (2 models: seedream-5.5 / muse-image-2.0)' },
    nativeEndpoint: 'GET /v1/images/tasks/{task_id}',
    envelope: { zh: '顶层 JSON 对象直出（无 {code, data}）', en: 'Top-level JSON object (no {code, data})' },
    statusValues: 'queued | in_progress | completed | failed',
    usageNote: {
      zh: '不返回 usage 对象；按模型对应规则（像素分档 / 图层数或按张计费）在账单使用记录中结算',
      en: 'Does NOT return a usage object; billing is settled per model rule (pixel tier / layers or per-image) in usage logs',
    },
  },
  {
    mediaType: { zh: '异步音频（seed-audio-1.5）', en: 'Async Audio (seed-audio-1.5)' },
    nativeEndpoint: 'GET /v1/audio/tasks/{task_id}',
    envelope: {
      zh: '保留 {"code": 200, "data": {...}} 包络（创建时间字段为 data.created）',
      en: 'Keeps {"code": 200, "data": {...}} envelope (timestamp field is data.created)',
    },
    statusValues: 'pending | processing | completed | failed',
    usageNote: {
      zh: '返回 data.usage（output_audio_duration / billing_seconds / seconds / audio_count）',
      en: 'Includes data.usage (output_audio_duration, billing_seconds, seconds, audio_count)',
    },
  },
] as const

export const VIDEO_TIMEOUT_POLLING_NOTICE: GatewayNoticeItem = {
  title: {
    zh: '异步视频任务不提前超时与长视频轮询建议',
    en: 'No Premature Gateway Timeout & Long-Video Polling Guidance',
  },
  detail: {
    zh: '网关不主动中断正在生成的视频任务（上游未报超时或失败前，网关将持续轮询同步，不会提前判定超时）；仅当上游明确返回失败或超时终态时，网关才同步标记为 failed 并 100% 全额退还预扣额度。高峰排队或生成 30~45 秒长视频时耗时可能拉长，建议下游客户端放宽业务侧轮询等待时间（例如 2 小时或持续轮询直至终态），并保持每 5~10 秒间隔轮询。',
    en: 'The gateway never proactively aborts or prematurely times out in-flight video tasks while upstream has not reported failure or timeout—it keeps polling until a terminal status, and marks failed with a 100% automatic refund only when upstream returns a failed or timed-out terminal state. During peak queues or 30-45s long-video generation, extend client-side polling waits (e.g. 2 hours or poll continuously until terminal status) at 5-10s intervals.',
  },
}

export const ASYNC_COMMON_BOUNDARIES: readonly GatewayNoticeItem[] = [
  {
    title: {
      zh: '统一任务查询 GET /v1/tasks/{task_id} 响应包络差异',
      en: 'GET /v1/tasks/{task_id} Reuses Per-Media Native Envelopes',
    },
    detail: {
      zh: 'GET /v1/tasks/{task_id} 并非统一顶层结构，而是按任务实际类型复用各自原生响应：视频与异步图片返回顶层对象（queued/in_progress/completed/failed），异步音频仍保留 {"code":200,"data":{...}} 包络（pending/processing/completed/failed，时间戳为 data.created）。',
      en: 'GET /v1/tasks/{task_id} returns each media type’s native format: top-level JSON for video/image (queued/in_progress/completed/failed) and {"code":200,"data":{...}} envelope for audio (pending/processing/completed/failed, timestamp data.created).',
    },
  },
  {
    title: {
      zh: '幂等（Idempotency-Key）、回调（callback_url）与取消边界',
      en: 'Idempotency-Key, callback_url & Non-Cancellable Policy',
    },
    detail: {
      zh: '三类异步模型均支持 Idempotency-Key 请求头（按用户 + Key 幂等返回已有 task_id，绝不重复预扣或建单）；callback_url 仅校验/转发至上游，网关自身不主动发送 Webhook 回调，请保留轮询兜底；三类任务均不支持取消（无取消端点，Ark 兼容 DELETE /api/v3/contents/generations/tasks/{task_id} 固定返回 405 task_cancel_not_supported）。',
      en: 'All 3 async families support Idempotency-Key (idempotent per user + key without double hold/submission). callback_url is forwarded to upstream only (the gateway never sends webhooks directly—keep polling). Tasks cannot be cancelled (no cancel route; Ark DELETE returns 405 task_cancel_not_supported).',
    },
  },
  {
    title: {
      zh: '公共状态码与轮询/下载免余额校验',
      en: 'Common Status Codes & Zero-Balance Polling/Download',
    },
    detail: {
      zh: '常见错误码：402 余额不足（insufficient_balance）、400 未配置定价（pricing_not_configured）、403 非本人任务或无权限、404 任务不存在或 ?index 越界、409 产物未就绪查 /content（ASYNC_MEDIA_ARTIFACT_NOT_READY）。所有 GET 状态查询与 /content 下载均免余额校验，提交后余额归零仍可正常轮询与下载。',
      en: 'Key errors: 402 insufficient_balance, 400 pricing_not_configured, 403 forbidden/not owner, 404 not found or invalid ?index, 409 ASYNC_MEDIA_ARTIFACT_NOT_READY when downloading before completion. All GET polling & /content endpoints bypass balance checks even if balance hits zero after submission.',
    },
  },
  {
    title: {
      zh: '/content 下载路径与 302 跨源跳转注意',
      en: '/content Download (?index=N) & 302 Redirect Rule',
    },
    detail: {
      zh: '/content 端点均支持 ?index=N（默认 0，越界 404）。当站点配置为直链跳转或对象存储镜像交付时返回 302 Found（客户端跟随跨源 Location 跳转时严禁携带本站 Authorization 请求头）；代理交付时返回 200 OK 直接输出二进制流。',
      en: '/content supports ?index=N (default 0, 404 if out of bounds). Returns 302 Found for direct/mirrored delivery (NEVER forward platform Authorization header across redirects) or 200 OK binary stream when proxied.',
    },
  },
] as const

function sampleFileForMediaType(mediaType: AsyncMediaType): {
  presignMediaType: 'image' | 'video' | 'audio'
  filename: string
  contentType: string
  sizeBytes: number
} {
  switch (mediaType) {
    case 'audio':
      return {
        presignMediaType: 'video',
        filename: 'scene.mp4',
        contentType: 'video/mp4',
        sizeBytes: 8388608,
      }
    case 'image':
    case 'sync_image':
      return {
        presignMediaType: 'image',
        filename: 'reference.png',
        contentType: 'image/png',
        sizeBytes: 2097152,
      }
    default:
      return {
        presignMediaType: 'image',
        filename: 'character.png',
        contentType: 'image/png',
        sizeBytes: 2097152,
      }
  }
}

export function buildOssPresignCurl(baseUrl: string, mediaType: AsyncMediaType): string {
  const base = normalizeBaseUrl(baseUrl)
  const sample = sampleFileForMediaType(mediaType)
  return `# Step 1: 申请单次 OSS 安全直传预签名（仅支持 file_size，硬上限 52428800 字节 / 50 MB）
FILE_PATH="./${sample.filename}"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
PRESIGN_JSON=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{
    \\"media_type\\": \\"${sample.presignMediaType}\\",
    \\"filename\\": \\"${sample.filename}\\",
    \\"content_type\\": \\"${sample.contentType}\\",
    \\"file_size\\": \${FILE_SIZE},
    \\"upload_mode\\": \\"put\\"
  }")

UPLOAD_URL=$(echo "$PRESIGN_JSON" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN_JSON" | jq -r '.public_url')

# Step 2: 直传至 OSS（仅传签名要求头，严禁附加平台 Authorization 头）
curl --fail-with-body -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: ${sample.contentType}" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 将返回的 PUBLIC_URL 自动填入异步生成任务参数
echo "Public asset URL: $PUBLIC_URL"`
}

export function buildOssPresignPython(baseUrl: string, mediaType: AsyncMediaType): string {
  const base = normalizeBaseUrl(baseUrl)
  const sample = sampleFileForMediaType(mediaType)
  return `import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
FILE_PATH = "./${sample.filename}"
FILE_SIZE = os.path.getsize(FILE_PATH)
assert 1 <= FILE_SIZE <= 52_428_800, "Single file must be <= 50 MB (52,428,800 bytes)"

# 1) 申请单次 OSS 安全直传地址（顶层 JSON 直出，无 {code, data}，无 expires_in）
presign = requests.post(
    f"{BASE_URL}/v1/media/upload-presign",
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
    json={
        "media_type": "${sample.presignMediaType}",
        "filename": os.path.basename(FILE_PATH),
        "content_type": "${sample.contentType}",
        "file_size": FILE_SIZE,
        "upload_mode": "put",
    },
    timeout=30,
)
presign.raise_for_status()
info = presign.json()

# 2) 客户端直传 OSS（原样透传 info["headers"]，严禁附带平台 Authorization 头）
with open(FILE_PATH, "rb") as fp:
    put_resp = requests.put(
        info["upload_url"],
        headers=info["headers"],
        data=fp,
        timeout=120,
    )
    put_resp.raise_for_status()

public_url = info["public_url"]
print("Uploaded asset URL:", public_url)`
}

/**
 * 一体化推荐接入流程代码生成器：自动直传本地参考素材至 OSS 拿 public_url → 提交生成任务 → 轮询状态 → 获取产物。
 */
export function buildIntegratedUploadCurl(doc: AsyncModelDocSpec, baseUrl: string): string {
  const base = normalizeBaseUrl(baseUrl)
  if (doc.mediaType === 'audio') {
    return `# 一体化流程：1) 本地参考视频自动直传 OSS -> 2) 自动提交 omni-dubbing 音频任务 -> 3) 轮询获取成品音频
FILE_PATH="./scene.mp4"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
[ "$FILE_SIZE" -le 52428800 ] || { echo "File exceeds 50 MB (52428800 bytes)"; exit 1; }

# Step 1: 申请 OSS 直传预签名（仅支持 file_size，顶层 JSON 直出）
PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"video\\",\\"filename\\":\\"scene.mp4\\",\\"content_type\\":\\"video/mp4\\",\\"file_size\\":\${FILE_SIZE},\\"upload_mode\\":\\"put\\"}")

UPLOAD_URL=$(echo "$PRESIGN" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN" | jq -r '.public_url')

# Step 2: 客户端直传 OSS（严禁附带平台 Authorization 头）
curl --fail-with-body -sS -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: video/mp4" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 自动将 PUBLIC_URL 带入任务参数提交生成（附带 Idempotency-Key）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-audio-upload-001" \\
  -d "{
    \\"model\\": \\"seed-audio-1.5\\",
    \\"scenario\\": \\"omni-dubbing\\",
    \\"prompt\\": \\"请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。\\",
    \\"video_urls\\": [\\"\${PUBLIC_URL}\\"]
  }")
TASK_ID=$(echo "$SUBMIT" | jq -r '.data[0].task_id')
echo "Submitted audio task: $TASK_ID"

# Step 4: 轮询状态（音频使用 {code, data} 包络，状态为 pending/processing/completed/failed）
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/v1/audio/tasks/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.data.status')
  echo "status=$STATUS"
  if [ "$STATUS" = "completed" ]; then
    echo "Audio URL: $(echo "$POLL" | jq -r '.data.result.audios[0].url')"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 4
done`
  }

  if (doc.mediaType === 'image') {
    if (doc.id === 'muse-image-2.0') {
      return `# 一体化流程：1) 本地参考图自动直传 OSS -> 2) 自动提交 muse-image-2.0 生图任务(HTTP 202) -> 3) 轮询并下载
FILE_PATH="./reference.png"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
[ "$FILE_SIZE" -le 52428800 ] || { echo "File exceeds 50 MB (52428800 bytes)"; exit 1; }

# Step 1: 申请 OSS 直传预签名（仅支持 file_size，上限 52428800 字节）
PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"image\\",\\"filename\\":\\"reference.png\\",\\"content_type\\":\\"image/png\\",\\"file_size\\":\${FILE_SIZE},\\"upload_mode\\":\\"put\\"}")

UPLOAD_URL=$(echo "$PRESIGN" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN" | jq -r '.public_url')

# Step 2: 客户端直传 OSS（严禁附带平台 Authorization 头）
curl --fail-with-body -sS -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: image/png" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 自动带入 PUBLIC_URL 提交 muse-image-2.0 异步生图任务（最多 20 张参考图，返回 HTTP 202 Accepted）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-muse-image-upload-001" \\
  -d "{
    \\"model\\": \\"muse-image-2.0\\",
    \\"prompt\\": \\"保持参考图主体细节与质感，将背景替换为自然柔光木质工作室台面，电影级光影\\",
    \\"aspect_ratio\\": \\"16:9\\",
    \\"n\\": 1,
    \\"output_format\\": \\"png\\",
    \\"reference_images\\": [\\"\${PUBLIC_URL}\\"]
  }")
TASK_ID=$(echo "$SUBMIT" | jq -r '.task_id')
echo "Submitted muse-image-2.0 task: $TASK_ID"

# Step 4: 轮询状态，完成后通过 GET /v1/images/{task_id}/content?index=0 获取成图
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/v1/images/tasks/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.status')
  echo "status=$STATUS"
  if [ "$STATUS" = "completed" ]; then
    echo "Image URL: $(echo "$POLL" | jq -r '.images[0].url')"
    # 注意：下载路径是 /v1/images/{task_id}/content（跨源 302 跳转切勿附带平台 Authorization 头）
    curl --fail-with-body -sS -L "${base}/v1/images/$TASK_ID/content?index=0" \\
      -H "Authorization: Bearer $API_KEY" -o "./output.png"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 2
done`
    }
    return `# 一体化流程：1) 本地参考图自动直传 OSS -> 2) 自动提交 seedream-5.5 生图任务(HTTP 202) -> 3) 轮询并下载
FILE_PATH="./reference.png"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
[ "$FILE_SIZE" -le 52428800 ] || { echo "File exceeds 50 MB (52428800 bytes)"; exit 1; }

# Step 1: 申请 OSS 直传预签名（仅支持 file_size，上限 52428800 字节）
PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"image\\",\\"filename\\":\\"reference.png\\",\\"content_type\\":\\"image/png\\",\\"file_size\\":\${FILE_SIZE},\\"upload_mode\\":\\"put\\"}")

UPLOAD_URL=$(echo "$PRESIGN" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN" | jq -r '.public_url')

# Step 2: 客户端直传 OSS（严禁附带平台 Authorization 头）
curl --fail-with-body -sS -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: image/png" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 自动带入 PUBLIC_URL 提交异步生图任务（返回 HTTP 202 Accepted，附带 Idempotency-Key）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-seedream-upload-001" \\
  -d "{
    \\"model\\": \\"seedream-5.5\\",
    \\"prompt\\": \\"保持参考图主体造型，将背景替换为清晨柔光大理石台面，商业产品摄影质感\\",
    \\"resolution\\": \\"2K\\",
    \\"reference_images\\": [\\"\${PUBLIC_URL}\\"]
  }")
TASK_ID=$(echo "$SUBMIT" | jq -r '.task_id')
echo "Submitted image task: $TASK_ID"

# Step 4: 轮询状态，完成后通过 GET /v1/images/{task_id}/content?index=0 获取成图
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/v1/images/tasks/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.status')
  echo "status=$STATUS"
  if [ "$STATUS" = "completed" ]; then
    echo "Image URL: $(echo "$POLL" | jq -r '.images[0].url')"
    # 注意：下载路径是 /v1/images/{task_id}/content（跨源 302 跳转切勿附带平台 Authorization 头）
    curl --fail-with-body -sS -L "${base}/v1/images/$TASK_ID/content?index=0" \\
      -H "Authorization: Bearer $API_KEY" -o "./output.png"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 2
done`
  }

  if (doc.mediaType === 'volcengine_official') {
    return `# 一体化流程（仅限 Seedance-官转分组）：1) 本地参考图直传 OSS -> 2) 提交火山官方协议任务 -> 3) 轮询获取成片
FILE_PATH="./character.png"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
[ "$FILE_SIZE" -le 52428800 ] || { echo "File exceeds 50 MB (52428800 bytes)"; exit 1; }

# Step 1: 申请 OSS 直传预签名（仅支持 file_size，上限 52428800 字节）
PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"image\\",\\"filename\\":\\"character.png\\",\\"content_type\\":\\"image/png\\",\\"file_size\\":\${FILE_SIZE},\\"upload_mode\\":\\"put\\"}")

UPLOAD_URL=$(echo "$PRESIGN" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN" | jq -r '.public_url')

# Step 2: 客户端直传 OSS（严禁附带平台 Authorization 头）
curl --fail-with-body -sS -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: image/png" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 将 PUBLIC_URL（或已托管的 asset:// 素材引用）填入火山官方 content[] 提交生成（推荐传标准模型 ID，亦兼容 doubao-seedance-2-6-261215）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-volc-upload-001" \\
  -d "{
    \\"model\\": \\"seedance-2.6\\",
    \\"content\\": [
      { \\"type\\": \\"text\\", \\"text\\": \\"保持参考图人物造型与服装，在金色夕阳海边微笑转身，镜头缓慢推进\\" },
      { \\"type\\": \\"image_url\\", \\"image_url\\": { \\"url\\": \\"\${PUBLIC_URL}\\" }, \\"role\\": \\"reference_image\\" }
    ],
    \\"resolution\\": \\"1080p\\",
    \\"ratio\\": \\"16:9\\",
    \\"duration\\": 5,
    \\"generate_audio\\": true,
    \\"watermark\\": false,
    \\"return_last_frame\\": true
  }")
TASK_ID=$(echo "$SUBMIT" | jq -r '.id')
echo "Submitted volcengine task: $TASK_ID"

# Step 4: 轮询状态（queued / running / succeeded / failed，查询免余额校验）
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/api/v3/contents/generations/tasks/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.status')
  echo "status=$STATUS progress=$(echo "$POLL" | jq -r '.progress')%"
  if [ "$STATUS" = "succeeded" ]; then
    echo "Video URL: $(echo "$POLL" | jq -r '.content.video_url')"
    echo "Last Frame: $(echo "$POLL" | jq -r '.content.last_frame_url // empty')"
    echo "Total Tokens: $(echo "$POLL" | jq -r '.usage.total_tokens')"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 5
done`
  }

  // Video model integrated workflow
  const res = doc.defaultResolution ?? '720p'
  const taskTypeLine = doc.forbidTaskType ? '' : `\n    \\"task_type\\": \\"reference\\",`
  return `# 一体化流程：1) 本地参考图自动直传 OSS -> 2) 自动提交 ${doc.id} 视频任务 -> 3) 轮询获取成片
FILE_PATH="./character.png"
FILE_SIZE=$(wc -c < "$FILE_PATH" | tr -d ' ')
[ "$FILE_SIZE" -le 52428800 ] || { echo "File exceeds 50 MB (52428800 bytes)"; exit 1; }

# Step 1: 申请 OSS 直传预签名（仅支持 file_size，上限 52428800 字节）
PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"image\\",\\"filename\\":\\"character.png\\",\\"content_type\\":\\"image/png\\",\\"file_size\\":\${FILE_SIZE},\\"upload_mode\\":\\"put\\"}")

UPLOAD_URL=$(echo "$PRESIGN" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN" | jq -r '.public_url')

# Step 2: 客户端直传 OSS（严禁附带平台 Authorization 头）
curl --fail-with-body -sS -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: image/png" \\
  -H "Content-Length: $FILE_SIZE" \\
  --data-binary "@$FILE_PATH"

# Step 3: 自动将 PUBLIC_URL 带入任务参数提交生成（附带 Idempotency-Key）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${doc.id}-upload-001" \\
  -d "{
    \\"model\\": \\"${doc.id}\\",${taskTypeLine}
    \\"prompt\\": \\"保持@图1中的人物造型与服装，在夕阳海风中微笑转身，镜头缓慢推进\\",
    \\"reference_images\\": [\\"\${PUBLIC_URL}\\"],
    \\"resolution\\": \\"${res}\\",
    \\"ratio\\": \\"16:9\\",
    \\"duration\\": 5,
    \\"generate_audio\\": true
  }")
TASK_ID=$(echo "$SUBMIT" | jq -r '.task_id')
echo "Submitted video task: $TASK_ID"

# Step 4: 轮询状态（queued / in_progress / completed / failed）直至终态；网关不提前判定超时，高峰或长视频场景建议客户端放宽等待窗口（如 2 小时或持续轮询直至终态）
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/v1/videos/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.status')
  echo "status=$STATUS progress=$(echo "$POLL" | jq -r '.progress')%"
  if [ "$STATUS" = "completed" ]; then
    echo "Video URL: $(echo "$POLL" | jq -r '.video_url')"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 5
done`
}

export function buildIntegratedUploadPython(doc: AsyncModelDocSpec, baseUrl: string): string {
  const base = normalizeBaseUrl(baseUrl)
  const uploadHelper = `import os
import time
import uuid
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
MAX_UPLOAD_BYTES = 52_428_800  # 50 MB 硬上限

def upload_reference_to_oss(file_path: str, media_type: str, content_type: str, mode: str = "put") -> str:
    """自动申请预签名并直传本地参考素材至 OSS，返回可直接传入任务的 public_url。"""
    file_size = os.path.getsize(file_path)
    if not (1 <= file_size <= MAX_UPLOAD_BYTES):
        raise ValueError(f"file_size must be 1..{MAX_UPLOAD_BYTES} bytes, got {file_size}")

    presign_resp = requests.post(
        f"{BASE_URL}/v1/media/upload-presign",
        headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
        json={
            "media_type": media_type,
            "filename": os.path.basename(file_path),
            "content_type": content_type,
            "file_size": file_size,  # 仅支持 file_size，不兼容 size_bytes
            "upload_mode": mode,
        },
        timeout=30,
    )
    presign_resp.raise_for_status()
    info = presign_resp.json()  # 顶层直出，无 {code, data}

    # 直传 OSS 严禁附带平台 Authorization 头
    with open(file_path, "rb") as fp:
        if info["method"] == "POST":
            # POST 模式：先写全部 form_fields，最后放 file 字段
            up = requests.post(
                info["upload_url"],
                data=info["form_fields"],
                files={"file": (os.path.basename(file_path), fp, content_type)},
                timeout=120,
            )
        else:
            # PUT 模式：原样透传响应返回的 headers（Content-Type + Content-Length）
            up = requests.put(info["upload_url"], headers=info["headers"], data=fp, timeout=120)
        up.raise_for_status()

    return info["public_url"]`

  if (doc.mediaType === 'audio') {
    return `${uploadHelper}

# 1) 客户端自动直传本地参考视频至 OSS，拿到 public_url
video_public_url = upload_reference_to_oss("./scene.mp4", "video", "video/mp4")

# 2) 自动将 public_url 带入任务参数提交生成（支持 Idempotency-Key）
submit = requests.post(
    f"{BASE_URL}/v1/audio/generations",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seed-audio-1.5",
        "scenario": "omni-dubbing",
        "prompt": "请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。",
        "video_urls": [video_public_url],
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["data"][0]["task_id"]

# 3) 轮询音频任务状态（返回 {code, data} 包络；时间戳字段为 data.created）
while True:
    poll = requests.get(
        f"{BASE_URL}/v1/audio/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    data = poll.json()["data"]
    if data["status"] == "completed":
        print("Audio URL:", data["result"]["audios"][0]["url"])
        print("Usage:", data["usage"])
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(4)`
  }

  if (doc.mediaType === 'image') {
    if (doc.id === 'muse-image-2.0') {
      return `${uploadHelper}

# 1) 客户端自动直传本地参考图至 OSS，拿到 public_url（muse-image-2.0 最多支持 20 张参考图）
ref_public_url = upload_reference_to_oss("./reference.png", "image", "image/png")

# 2) 自动带入 reference_images 提交任务（HTTP 202 Accepted，支持 Idempotency-Key）
submit = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "muse-image-2.0",
        "prompt": "保持参考图主体细节与质感，将背景替换为自然柔光木质工作室台面，电影级光影",
        "aspect_ratio": "16:9",
        "n": 1,
        "output_format": "png",
        "reference_images": [ref_public_url],
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["task_id"]

# 3) 轮询任务状态（顶层对象，当前不返回 usage 字段）
while True:
    poll = requests.get(
        f"{BASE_URL}/v1/images/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    result = poll.json()
    if result["status"] == "completed":
        print("Image URL:", result["images"][0]["url"])
        # 或通过 GET /v1/images/{task_id}/content?index=0 下载（非 /v1/images/tasks/{task_id}/content）
        break
    if result["status"] == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(2)`
    }
    return `${uploadHelper}

# 1) 客户端自动直传本地参考图至 OSS，拿到 public_url
ref_public_url = upload_reference_to_oss("./reference.png", "image", "image/png")

# 2) 自动带入 reference_images 提交任务（HTTP 202 Accepted，支持 Idempotency-Key）
submit = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedream-5.5",
        "prompt": "保持参考图主体造型，将背景替换为清晨柔光大理石台面，商业产品摄影质感",
        "resolution": "2K",
        "reference_images": [ref_public_url],
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["task_id"]

# 3) 轮询任务状态（顶层对象，当前不返回 usage 字段）
while True:
    poll = requests.get(
        f"{BASE_URL}/v1/images/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    result = poll.json()
    if result["status"] == "completed":
        print("Image URL:", result["images"][0]["url"], result["images"][0].get("size"))
        # 或通过 GET /v1/images/{task_id}/content?index=0 下载（非 /v1/images/tasks/{task_id}/content）
        break
    if result["status"] == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(2)`
  }

  if (doc.mediaType === 'volcengine_official') {
    return `${uploadHelper}

# 1) 客户端自动直传本地参考图至 OSS，拿到稳定公网 public_url（也支持直接使用 asset://... 素材引用）
ref_image_url = upload_reference_to_oss("./character.png", "image", "image/png")

# 2) 使用火山官方协议提交任务（仅限 Seedance-官转分组；推荐传标准模型 ID，亦兼容 doubao-seedance-2-6-261215）
submit = requests.post(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedance-2.6",
        "content": [
            {"type": "text", "text": "保持参考图人物造型与服装，在金色夕阳海边微笑转身，镜头缓慢推进"},
            {"type": "image_url", "image_url": {"url": ref_image_url}, "role": "reference_image"},
        ],
        "resolution": "1080p",
        "ratio": "16:9",
        "duration": 5,
        "generate_audio": True,
        "watermark": False,
        "return_last_frame": True,
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["id"]

# 3) 轮询任务状态（queued / running / succeeded / failed；查询免余额校验）
while True:
    poll = requests.get(
        f"{BASE_URL}/api/v3/contents/generations/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    result = poll.json()
    if result["status"] == "succeeded":
        print("Video URL:", result["content"]["video_url"])
        print("Last Frame URL:", result["content"].get("last_frame_url"))
        print("Total Tokens:", (result.get("usage") or {}).get("total_tokens"))
        break
    if result["status"] == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(5)`
  }

  const res = doc.defaultResolution ?? '720p'
  const taskTypeLine = doc.forbidTaskType ? '' : `\n        "task_type": "reference",`
  return `${uploadHelper}

# 1) 客户端自动直传本地参考图至 OSS，拿到 public_url
ref_image_url = upload_reference_to_oss("./character.png", "image", "image/png")

# 2) 自动将 public_url 带入任务参数提交生成（支持 Idempotency-Key）
submit = requests.post(
    f"{BASE_URL}/v1/videos",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "${doc.id}",${taskTypeLine}
        "prompt": "保持@图1中的人物造型与服装，在夕阳海风中微笑转身，镜头缓慢推进",
        "reference_images": [ref_image_url],
        "resolution": "${res}",
        "ratio": "16:9",
        "duration": 5,
        "generate_audio": True,
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["task_id"]

# 3) 轮询视频任务状态直至终态（网关不提前判定超时，高峰或长视频建议放宽客户端等待窗口如 2 小时或持续轮询直至终态）
while True:
    poll = requests.get(
        f"{BASE_URL}/v1/videos/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    result = poll.json()
    if result["status"] == "completed":
        print("Video URL:", result["video_url"])
        print("Usage:", result.get("usage"))
        break
    if result["status"] == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(5)`
}

export function buildIntegratedUploadTypeScript(doc: AsyncModelDocSpec, baseUrl: string): string {
  const base = normalizeBaseUrl(baseUrl)
  const helper = `const BASE_URL = '${base}'
const MAX_UPLOAD_BYTES = 52_428_800 // 50 MB 硬上限

interface PresignResponse {
  upload_id: string
  method: 'PUT' | 'POST'
  upload_url: string
  headers?: Record<string, string>
  form_fields?: Record<string, string>
  public_url: string
  media_type: 'image' | 'video' | 'audio'
  max_size_bytes: number
  expires_at: string
}

/**
 * 浏览器端安全直传参考素材至 OSS，自动返回可用于异步任务的 public_url。
 * - PUT 模式：file_size 必须严格等于 file.size；浏览器禁止手设 Content-Length，仅传 Content-Type。
 * - POST 模式：先写入全部 form_fields，最后 append('file', file)，推荐用于彻底规避浏览器 PUT header 差异。
 * - 严禁向 upload_url 附带平台 Authorization 请求头。
 */
async function uploadReferenceFile(
  apiKey: string,
  file: File,
  mediaType: 'image' | 'video' | 'audio',
  uploadMode: 'put' | 'post' = 'post'
): Promise<string> {
  if (file.size < 1 || file.size > MAX_UPLOAD_BYTES) {
    throw new Error(\`File size must be 1..\${MAX_UPLOAD_BYTES} bytes (<= 50 MB)\`)
  }

  const presignRes = await fetch(\`\${BASE_URL}/v1/media/upload-presign\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      media_type: mediaType,
      filename: file.name,
      content_type: file.type,
      file_size: file.size, // 仅支持 file_size，不兼容 size_bytes
      upload_mode: uploadMode,
    }),
  })
  if (!presignRes.ok) throw new Error(await presignRes.text())
  const presign: PresignResponse = await presignRes.json()

  if (presign.method === 'POST' && presign.form_fields) {
    const form = new FormData()
    for (const [k, v] of Object.entries(presign.form_fields)) {
      form.append(k, v)
    }
    form.append('file', file) // file 必须是最后一个字段
    const up = await fetch(presign.upload_url, { method: 'POST', body: form })
    if (!up.ok) throw new Error(\`OSS POST upload failed: \${up.status}\`)
  } else {
    // 浏览器不可手动设置 Content-Length（Forbidden Header），仅传 Content-Type
    const contentType = presign.headers?.['Content-Type'] ?? file.type
    const up = await fetch(presign.upload_url, {
      method: 'PUT',
      headers: { 'Content-Type': contentType },
      body: file,
    })
    if (!up.ok) throw new Error(\`OSS PUT upload failed: \${up.status}\`)
  }

  return presign.public_url
}`

  if (doc.mediaType === 'audio') {
    return `${helper}

export async function generateAudioWithLocalVideo(apiKey: string, videoFile: File) {
  // 1) 自动直传本地参考视频获取 public_url
  const videoUrl = await uploadReferenceFile(apiKey, videoFile, 'video', 'post')

  // 2) 自动提交异步音频配音任务（支持 Idempotency-Key）
  const submitRes = await fetch(\`\${BASE_URL}/v1/audio/generations\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seed-audio-1.5',
      scenario: 'omni-dubbing',
      prompt: '请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。',
      video_urls: [videoUrl],
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const submitJson = await submitRes.json()
  const taskId: string = submitJson.data[0].task_id

  // 3) 轮询音频任务状态（返回 {code, data} 包络）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/audio/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${apiKey}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const { data } = await pollRes.json()
    if (data.status === 'completed') return data.result.audios[0].url as string
    if (data.status === 'failed') throw new Error(data.error?.message || 'Audio task failed')
    await new Promise((r) => setTimeout(r, 4000))
  }
}`
  }

  if (doc.mediaType === 'image') {
    if (doc.id === 'muse-image-2.0') {
      return `${helper}

export async function editMuseImageWithLocalImage(apiKey: string, imageFile: File) {
  // 1) 自动直传本地参考图获取 public_url（muse-image-2.0 最多支持 20 张参考图）
  const refUrl = await uploadReferenceFile(apiKey, imageFile, 'image', 'post')

  // 2) 自动提交异步图片任务（HTTP 202 Accepted，支持 Idempotency-Key）
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'muse-image-2.0',
      prompt: '保持参考图主体细节与质感，将背景替换为自然柔光木质工作室台面，电影级光影',
      aspect_ratio: '16:9',
      n: 1,
      output_format: 'png',
      reference_images: [refUrl],
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  // 3) 轮询状态（顶层 JSON，不返回 usage；产物直链位于 images[0].url）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${apiKey}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    if (result.status === 'completed') return result.images[0].url as string
    if (result.status === 'failed') throw new Error(result.error?.message || 'Image task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}`
    }
    return `${helper}

export async function editSeedreamWithLocalImage(apiKey: string, imageFile: File) {
  // 1) 自动直传本地参考图获取 public_url
  const refUrl = await uploadReferenceFile(apiKey, imageFile, 'image', 'post')

  // 2) 自动提交异步图片任务（HTTP 202 Accepted，支持 Idempotency-Key）
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedream-5.5',
      prompt: '保持参考图主体造型，将背景替换为清晨柔光大理石台面，商业产品摄影质感',
      resolution: '2K',
      reference_images: [refUrl],
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  // 3) 轮询状态（顶层 JSON，不返回 usage；产物直链位于 images[0].url）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${apiKey}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    if (result.status === 'completed') return result.images[0].url as string
    if (result.status === 'failed') throw new Error(result.error?.message || 'Image task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}`
  }

  if (doc.mediaType === 'volcengine_official') {
    return `${helper}

export async function generateVolcengineVideoWithLocalReference(apiKey: string, imageFile: File) {
  // 1) 自动直传本地参考图获取 public_url（也支持直接传 asset://... 素材引用）
  const refImageUrl = await uploadReferenceFile(apiKey, imageFile, 'image', 'post')

  // 2) 调用火山官方协议创建视频任务（仅限 Seedance-官转分组；推荐传标准模型 ID，亦兼容 doubao-seedance-2-6-261215）
  const submitRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedance-2.6',
      content: [
        { type: 'text', text: '保持参考图人物造型与服装，在金色夕阳海边微笑转身，镜头缓慢推进' },
        { type: 'image_url', image_url: { url: refImageUrl }, role: 'reference_image' },
      ],
      resolution: '1080p',
      ratio: '16:9',
      duration: 5,
      generate_audio: true,
      watermark: false,
      return_last_frame: true,
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { id: taskId } = await submitRes.json()

  // 3) 轮询任务状态（queued / running / succeeded / failed；查询免余额校验）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${apiKey}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    if (result.status === 'succeeded') {
      return {
        videoUrl: result.content?.video_url as string,
        lastFrameUrl: result.content?.last_frame_url as string | undefined,
        totalTokens: result.usage?.total_tokens as number | undefined,
      }
    }
    if (result.status === 'failed') {
      throw new Error(result.error?.message || 'Volcengine video task failed')
    }
    await new Promise((r) => setTimeout(r, 5000))
  }
}`
  }

  const res = doc.defaultResolution ?? '720p'
  const taskTypeProp = doc.forbidTaskType ? '' : `\n      task_type: 'reference',`
  return `${helper}

export async function generateVideoWithLocalReference(apiKey: string, imageFile: File) {
  // 1) 自动直传本地参考图获取 public_url
  const refImageUrl = await uploadReferenceFile(apiKey, imageFile, 'image', 'post')

  // 2) 自动提交异步视频任务（支持 Idempotency-Key）
  const submitRes = await fetch(\`\${BASE_URL}/v1/videos\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: '${doc.id}',${taskTypeProp}
      prompt: '保持@图1中的人物造型与服装，在夕阳海风中微笑转身，镜头缓慢推进',
      reference_images: [refImageUrl],
      resolution: '${res}',
      ratio: '16:9',
      duration: 5,
      generate_audio: true,
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  // 3) 轮询视频任务状态直至终态（网关不提前判定超时，高峰或长视频建议放宽等待窗口如 2 小时或持续轮询直至终态）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/videos/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${apiKey}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    if (result.status === 'completed') return result.video_url as string
    if (result.status === 'failed') throw new Error(result.error?.message || 'Video task failed')
    await new Promise((r) => setTimeout(r, 5000))
  }
}`
}

// ── Video Model Factory (Unified Downstream Video Protocol) ──

interface VideoModelConfig {
  id: string
  displayName: string
  upstreamAlias: string
  extraAliases?: string[]
  badge: LocalizedText
  summary: LocalizedText
  resolutions: string[]
  defaultResolution: string
  minDuration: number
  minDurationWithVideo: number
  maxDuration: number
  defaultDuration: number
  durationExtraZh?: string
  durationExtraEn?: string
  allowAutoDuration: boolean
  ratios?: string[]
  allowAdaptiveRatio: boolean
  adaptiveRatioRequiresVideo?: boolean
  allowAutoRatio: boolean
  omitRatioWithFirstLastFrame?: boolean
  allowedTaskTypes?: string[]
  forbidTaskType?: boolean
  mapReferenceToAuto?: boolean
  allowDraft?: boolean
  maxImages: number
  maxVideos: number
  maxAudios: number
  maxTotalRefs?: number
  withVideoLimits?: {
    maxImages: number
    maxVideos: number
    maxAudios: number
  }
  audioCannotBeAlone?: boolean
  promptRequired?: boolean
  maxPromptRunes?: number
  billingRule: 'output_only' | 'output_plus_input'
  isHappyWan?: boolean
  sampleT2VResolution?: string
  sampleT2VDuration?: number
}

function buildVideoPythonHelper(baseUrl: string, payloadExpr: string, idempotencyKey: string): string {
  const base = normalizeBaseUrl(baseUrl)
  return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
    "Idempotency-Key": "${idempotencyKey}",
}

payload = ${payloadExpr}

# 1) 提交视频生成任务
submit_resp = requests.post(f"{BASE_URL}/v1/videos", headers=HEADERS, json=payload, timeout=60)
submit_resp.raise_for_status()
task_id = submit_resp.json()["task_id"]
print("Submitted task:", task_id)

# 2) 轮询任务状态（建议每 5~10 秒；网关不提前判定超时，高峰排队或长视频建议放宽等待时间如 2 小时或持续轮询直至终态）
while True:
    poll_resp = requests.get(
        f"{BASE_URL}/v1/videos/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll_resp.raise_for_status()
    result = poll_resp.json()
    status = result["status"]
    print(f"status={status} progress={result.get('progress', 0)}%")
    if status == "completed":
        print("Video URL:", result["video_url"])
        print("Usage:", result.get("usage"))
        break
    if status == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(5)`
}

function buildVideoTypeScriptHelper(baseUrl: string, payloadExpr: string, idempotencyKey: string): string {
  const base = normalizeBaseUrl(baseUrl)
  return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runVideoTask() {
  // 1) 提交视频生成任务（附带 Idempotency-Key 防重复建单）
  const submitRes = await fetch(\`\${BASE_URL}/v1/videos\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': '${idempotencyKey}',
    },
    body: JSON.stringify(${payloadExpr}),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()
  console.log('Submitted task:', taskId)

  // 2) 轮询任务状态（每 5~10 秒；查询免余额校验；网关不提前判定超时，高峰或长视频建议放宽等待窗口如 2 小时或持续轮询直至终态）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/videos/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    console.log(\`status=\${result.status} progress=\${result.progress ?? 0}%\`)
    if (result.status === 'completed') {
      console.log('Video URL:', result.video_url)
      console.log('Usage:', result.usage)
      return result
    }
    if (result.status === 'failed') {
      throw new Error(result.error?.message || 'Video generation failed')
    }
    await new Promise((r) => setTimeout(r, 5000))
  }
}

void runVideoTask()`
}

function buildVideoModelDoc(cfg: VideoModelConfig): AsyncModelDocSpec {
  const supportedModes: string[] = ['t2v', 'first_frame', 'first_last_frame', 'reference']
  if (cfg.allowedTaskTypes?.includes('edit')) supportedModes.push('edit')
  if (cfg.allowedTaskTypes?.includes('extend')) supportedModes.push('extend')
  if (cfg.allowDraft) supportedModes.push('draft')

  const baseRatios = cfg.ratios ?? STANDARD_VIDEO_RATIOS
  const ratioList = [...baseRatios]
  if (cfg.allowAdaptiveRatio) ratioList.push('adaptive')
  if (cfg.allowAutoRatio) ratioList.push('auto')

  const durationExtraSuffixZh = cfg.durationExtraZh ? `（${cfg.durationExtraZh}）` : ''
  const durationExtraSuffixEn = cfg.durationExtraEn ? ` (${cfg.durationExtraEn})` : ''

  const durationTextZh =
    cfg.minDurationWithVideo > cfg.minDuration
      ? `${cfg.minDuration}～${cfg.maxDuration} 秒整数（携带参考视频时需 ${cfg.minDurationWithVideo}～${cfg.maxDuration} 秒），默认 ${cfg.defaultDuration} 秒${durationExtraSuffixZh}${cfg.allowAutoDuration ? '；携带参考视频时支持 -1 自动匹配时长' : '；不支持 -1'}`
      : `${cfg.minDuration}～${cfg.maxDuration} 秒整数，步长 1 秒，默认 ${cfg.defaultDuration} 秒${durationExtraSuffixZh}${cfg.allowAutoDuration ? '；携带参考视频时支持 -1 自动匹配时长' : '；不支持 -1'}`

  const durationTextEn =
    cfg.minDurationWithVideo > cfg.minDuration
      ? `${cfg.minDuration}-${cfg.maxDuration}s integer (${cfg.minDurationWithVideo}-${cfg.maxDuration}s with reference video), default ${cfg.defaultDuration}s${durationExtraSuffixEn}${cfg.allowAutoDuration ? '; supports -1 to auto-match first reference video duration' : '; does not support -1'}`
      : `${cfg.minDuration}-${cfg.maxDuration}s integer (1s step), default ${cfg.defaultDuration}s${durationExtraSuffixEn}${cfg.allowAutoDuration ? '; supports -1 to auto-match first reference video duration' : '; does not support -1'}`

  const ratioTextZh = (() => {
    let base: string
    if (cfg.allowAdaptiveRatio && cfg.allowAutoRatio) {
      base = `${baseRatios.join('、')}，以及 adaptive / auto（自动匹配参考素材画幅）`
    } else if (cfg.allowAdaptiveRatio) {
      base = cfg.adaptiveRatioRequiresVideo
        ? `${baseRatios.join('、')}，以及 adaptive（仅携带参考视频时可用，不支持 auto）`
        : `${baseRatios.join('、')}，以及 adaptive（自适应参考素材画幅，不支持 auto）`
    } else {
      base = `${baseRatios.join('、')}（默认 16:9；不支持 adaptive / auto）`
    }
    if (cfg.omitRatioWithFirstLastFrame) {
      base += '；传入首尾帧时不传 ratio（由首帧画面自动决定画幅）'
    }
    return base
  })()

  const ratioTextEn = (() => {
    let base: string
    if (cfg.allowAdaptiveRatio && cfg.allowAutoRatio) {
      base = `${baseRatios.join(', ')}, plus adaptive / auto (auto-match input media aspect ratio)`
    } else if (cfg.allowAdaptiveRatio) {
      base = cfg.adaptiveRatioRequiresVideo
        ? `${baseRatios.join(', ')}, plus adaptive (only when reference_video is provided; auto not supported)`
        : `${baseRatios.join(', ')}, plus adaptive (adaptive aspect ratio; auto not supported)`
    } else {
      base = `${baseRatios.join(', ')} (default 16:9; adaptive / auto not supported)`
    }
    if (cfg.omitRatioWithFirstLastFrame) {
      base += '; omit ratio when passing first/last frames (aspect ratio follows the input frame)'
    }
    return base
  })()

  const modeSummaryZhParts = ['文生视频', '首帧生视频', '首尾帧过渡', '多素材参考']
  if (cfg.allowedTaskTypes?.includes('edit')) modeSummaryZhParts.push('视频编辑（edit）')
  if (cfg.allowedTaskTypes?.includes('extend')) modeSummaryZhParts.push('视频延长（extend）')
  if (cfg.allowDraft) modeSummaryZhParts.push('480p 样片生成与 1080p/4K 升级（draft）')

  const modeSummaryEnParts = ['Text-to-Video', 'First Frame', 'First & Last Frame', 'Multi-modal Reference']
  if (cfg.allowedTaskTypes?.includes('edit')) modeSummaryEnParts.push('Video Edit (edit)')
  if (cfg.allowedTaskTypes?.includes('extend')) modeSummaryEnParts.push('Video Extend (extend)')
  if (cfg.allowDraft) modeSummaryEnParts.push('480p Draft & 1080p/4K Upgrade (draft)')

  const unsupportedZhParts: string[] = []
  const unsupportedEnParts: string[] = []
  if (cfg.forbidTaskType) {
    unsupportedZhParts.push('禁止传 task_type / omni_reference_task_type（不支持 edit / extend）')
    unsupportedEnParts.push('forbids task_type / omni_reference_task_type (no edit / extend)')
  } else if (!cfg.allowedTaskTypes?.includes('extend')) {
    unsupportedZhParts.push('不支持 extend 视频延长')
    unsupportedEnParts.push('no extend')
  }
  if (!cfg.allowDraft) {
    unsupportedZhParts.push('不支持 draft 样片模式')
    unsupportedEnParts.push('no draft mode')
  }

  let assetLimitZh = `参考图最多 ${cfg.maxImages} 张、参考视频最多 ${cfg.maxVideos} 条、参考音频最多 ${cfg.maxAudios} 条`
  let assetLimitEn = `Up to ${cfg.maxImages} images, ${cfg.maxVideos} videos, ${cfg.maxAudios} audios`
  if (cfg.maxTotalRefs) {
    assetLimitZh += `，参考素材总数最多 ${cfg.maxTotalRefs} 个`
    assetLimitEn += ` (max ${cfg.maxTotalRefs} total reference assets)`
  }
  if (cfg.withVideoLimits) {
    assetLimitZh = `不含参考视频时：图 ≤ ${cfg.maxImages}、音频 ≤ ${cfg.maxAudios}；携带参考视频时：图 ≤ ${cfg.withVideoLimits.maxImages}、视频 ≤ ${cfg.withVideoLimits.maxVideos}、音频 ≤ ${cfg.withVideoLimits.maxAudios}`
    assetLimitEn = `Without ref video: <= ${cfg.maxImages} images, <= ${cfg.maxAudios} audios; with ref video: <= ${cfg.withVideoLimits.maxImages} images, <= ${cfg.withVideoLimits.maxVideos} videos, <= ${cfg.withVideoLimits.maxAudios} audios`
  }
  if (cfg.audioCannotBeAlone) {
    assetLimitZh += '；参考音频不可单独传入，须搭配参考图或参考视频'
    assetLimitEn += '; reference_audio cannot be used alone (must pair with image or video)'
  }
  assetLimitZh += '；首尾帧各最多 1 张，传尾帧必传首帧且不可与参考素材混传'
  assetLimitEn += '; max 1 first_frame and 1 last_frame (last requires first; cannot mix with reference assets)'

  const billingTitle: LocalizedText =
    cfg.billingRule === 'output_plus_input'
      ? { zh: '按输出秒数 + 参考视频输入总时长（四舍五入）结算', en: 'Billed by output seconds + rounded total reference video duration' }
      : { zh: '仅按实际输出视频秒数结算（不叠加参考视频时长）', en: 'Billed by actual output video seconds only (reference video duration excluded)' }

  const billingFormula: LocalizedText =
    cfg.billingRule === 'output_plus_input'
      ? {
          zh: '计费秒数 = 实际输出视频时长（秒） + 四舍五入(全部参考视频总时长)',
          en: 'billing_seconds = actual_output_seconds + round(sum(reference_video_durations))',
        }
      : {
          zh: '计费秒数 = 实际输出视频时长（秒） × 对应分辨率（无/含参考视频）每秒单价 × 分组生效倍率',
          en: 'cost = actual_output_seconds * resolution_tier_price_per_sec * effective_group_rate',
        }

  const isSeedanceModel = cfg.id.startsWith('seedance-')

  const billingDetails: LocalizedText[] =
    cfg.billingRule === 'output_plus_input'
      ? [
          {
            zh: '参考图片与参考音频不计入计费秒数；多段参考视频先求和再四舍五入（例如输出 5s + 参考视频 2.25s + 2.42s = 4.67s → 四舍五入 5s，合计 10s）。',
            en: 'Reference images and audios do not add billable seconds. Multiple reference videos are summed first and then rounded to the nearest integer second.',
          },
          {
            zh: '提交时自动探测公网参考视频时长并按（请求时长 + 四舍五入参考视频时长）预扣，完成后按实际结果多退少补。',
            en: 'Reference video durations are probed before submission for pre-hold calculation; settled strictly on actual output upon completion.',
          },
          {
            zh: '网关不主动中断正在生成的视频任务（上游未报超时/失败前持续轮询同步，不会提前判定超时）；仅当上游返回失败、超时终态或审核拦截时同步为 failed 并自动 100% 全额退还预扣额度；轮询查询与下载成片不产生额外费用。',
            en: 'The gateway never proactively aborts or prematurely times out in-flight video tasks; only when upstream returns a failed, timed-out, or moderated terminal status does it mark failed and automatically 100% refund pre-held balance. Polling status and downloading outputs incur no extra charges.',
          },
        ]
      : [
          ...(isSeedanceModel
            ? [
                {
                  zh: '分组支持「按秒计费（¥/秒）」或「按百万 Token 计费（¥/百万 Tokens，按完成响应中的 usage.total_tokens 结算）」两种模式；实际计费方式与实时单价以「模型广场」及上方「当前可用分组与实时价格」卡片为准。按 Token 计费时提交按估算 Token 预扣，完成后按实际 usage.total_tokens 多退少补，失败 100% 全额退费。',
                  en: 'Groups offering this model support either per-second billing (¥/sec) or per-token billing (¥/1M Tokens, settled on usage.total_tokens). Check Model Plaza and the Active Groups & Live Pricing cards above for the active billing mode and real-time rates. Under per-token billing, balance is pre-held by estimated tokens at submission, reconciled on actual usage.total_tokens upon completion, and 100% refunded on failure.',
                },
              ]
            : []),
          {
            zh: '是否携带参考视频决定命中的单价档位（无参考视频 / 含参考视频），但参考视频本身时长绝不叠加进计费秒数。',
            en: 'Including reference videos selects the with-video-input tier rate, while reference video duration is never added to billable seconds.',
          },
          {
            zh: '按秒计费分组在提交时按请求 duration（默认 5 秒）预扣额度，完成后严格按实际成片秒数多退少补。',
            en: 'Per-second groups pre-hold by requested duration (default 5s) on submission and reconcile to actual output duration upon completion.',
          },
          ...(cfg.allowDraft
            ? [
                {
                  zh: '样片模式独立计费：第一步 480p 样片按 480p 单价结算，第二步升级 1080p/4K 按目标分辨率单价结算。',
                  en: 'Draft workflow is billed per step: 480p preview at the 480p rate, and upgrade independently at the target 1080p/4k rate.',
                },
              ]
            : []),
          {
            zh: '网关不主动中断正在生成的视频任务（上游未报超时/失败前持续轮询同步，不会提前判定超时）；仅当上游返回失败、超时终态或审核拦截时同步为 failed 并自动 100% 全额退还预扣额度；轮询与下载不扣费。',
            en: 'The gateway never proactively aborts or prematurely times out in-flight video tasks; only when upstream returns a failed, timed-out, or moderated terminal status does it mark failed and automatically 100% refund pre-held balance. Polling and downloads are free.',
          },
        ]

  const endpoints: ApiEndpointSpec[] = [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: 'OSS 参考素材直传预签名（≤50MB）', en: 'OSS Reference Media Upload Presign (<=50MB)' },
      description: {
        zh: '申请单次 OSS 安全直传地址（PUT/POST），客户端直传本地参考素材获取公网 public_url 后自动填入任务参数；仅支持 file_size（上限 52,428,800 字节），顶层 JSON 直出',
        en: 'Requests a single-use OSS presigned URL (PUT/POST) so clients upload local reference media directly and pass public_url into task submission. Accepts file_size only (<= 52,428,800 bytes), top-level JSON.',
      },
    },
    {
      method: 'POST',
      path: '/v1/videos',
      compatPaths: ['/v1/video/generations'],
      purpose: { zh: '创建异步视频任务（HTTP 200）', en: 'Create Async Video Task (HTTP 200)' },
      description: {
        zh: '统一视频提交入口，返回 HTTP 200 顶层对象与 task_id；支持标准 content[] 与顶层便捷字段；支持 Idempotency-Key 幂等防重复建单；不支持取消任务',
        en: 'Unified video creation endpoint returning HTTP 200 top-level JSON with task_id. Accepts content[] or top-level fields, supports Idempotency-Key, and does not support task cancellation.',
      },
    },
    {
      method: 'GET',
      path: '/v1/videos/{task_id}',
      compatPaths: ['/v1/tasks/{task_id}', '/v1/video/generations/{task_id}'],
      purpose: { zh: '查询任务状态与产物（免余额校验）', en: 'Query Task Status & Output (Zero-Balance OK)' },
      description: {
        zh: '轮询状态机（queued / in_progress / completed / failed）、进度、video_url、artifacts、metadata 与 usage 明细',
        en: 'Polls status (queued / in_progress / completed / failed), progress, video_url, artifacts, metadata, and usage.',
      },
    },
    {
      method: 'GET',
      path: '/v1/videos/{task_id}/content',
      purpose: { zh: '下载成片视频（支持 ?index=N）', en: 'Download Video Content (?index=N)' },
      description: {
        zh: '免余额校验；支持 ?index=N（默认 0，未就绪返 409）。直链/镜像交付返 302 Found（跨源跳转严禁带本站 Authorization 头），代理交付返 200 二进制流',
        en: 'Zero-balance OK; supports ?index=N (default 0, 409 if not ready). Returns 302 Found (never forward Authorization across redirect) or 200 OK binary stream.',
      },
    },
  ]

  const taskTypeParamDesc: LocalizedText = cfg.forbidTaskType
    ? {
        zh: `本模型不支持 task_type / omni_reference_task_type（传入将返回 HTTP 400）；多模态参考请直接传 reference_video 并在提示词中用 @视频1 引用`,
        en: `Not supported on ${cfg.id} (passing it returns HTTP 400). Pass reference_video directly and reference @video1 in prompt.`,
      }
    : cfg.mapReferenceToAuto
      ? {
          zh: `参考任务模式，支持 ${cfg.allowedTaskTypes!.join(' / ')}（传入统一值 reference 将自动映射为 auto）；${cfg.allowedTaskTypes!.includes('extend') ? 'edit / extend 均须携带至少 1 条参考视频' : 'edit 须携带参考视频；不支持 extend'}`,
          en: `Task mode: ${cfg.allowedTaskTypes!.join(' / ')} (unified "reference" auto-maps to "auto"). ${cfg.allowedTaskTypes!.includes('extend') ? 'edit & extend require >=1 reference_video.' : 'edit requires reference_video; extend is unsupported.'}`,
        }
      : {
          zh: `参考任务模式，支持 ${cfg.allowedTaskTypes!.join(' / ')}；edit 与 extend 均须至少携带 1 条参考视频`,
          en: `Task mode: ${cfg.allowedTaskTypes!.join(' / ')}. Both edit and extend require at least 1 reference_video.`,
        }

  const requestParams: RequestParamSpec[] = [
    {
      name: 'model',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: { zh: `固定填写标准模型名 ${cfg.id}`, en: `Canonical model ID: ${cfg.id}` },
    },
    {
      name: 'content',
      type: 'array',
      required: cfg.promptRequired
        ? { zh: '必填（或传顶层 prompt）', en: 'Required (or top-level prompt)' }
        : { zh: '与 prompt 二选一', en: 'Required with or instead of prompt' },
      description: {
        zh: `标准多模态输入数组，支持 text、image_url（role: first_frame / last_frame / reference_image）、video_url（reference_video）、audio_url（reference_audio）${cfg.allowDraft ? '、draft_task' : ''}`,
        en: `Standard multimodal array supporting text, image_url (first_frame/last_frame/reference_image), video_url (reference_video), audio_url (reference_audio)${cfg.allowDraft ? ', and draft_task' : ''}.`,
      },
    },
    {
      name: 'prompt',
      type: 'string',
      required: cfg.promptRequired
        ? { zh: '必填（≤20,000 字符）', en: 'Required (<=20,000 chars)' }
        : { zh: '与 content 二选一', en: 'Required with or instead of content' },
      description: {
        zh: `顶层文本提示词；可用 @图1 / @视频1 / @音频1 指代对应素材${cfg.maxPromptRunes ? `（最长 ${cfg.maxPromptRunes.toLocaleString()} 字符）` : ''}`,
        en: `Top-level text prompt; reference assets with @image1 / @video1 / @audio1${cfg.maxPromptRunes ? ` (max ${cfg.maxPromptRunes.toLocaleString()} chars)` : ''}.`,
      },
    },
    {
      name: 'first_frame / last_frame',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['firstFrame', 'lastFrame', 'first_frame_url', 'last_frame_url'],
      description: {
        zh: `顶层首帧 / 尾帧公网图片 URL（各最多 1 张；传 last_frame 时必传 first_frame；不可与参考素材混传${cfg.omitRatioWithFirstLastFrame ? '；传入首尾帧时不传 ratio' : ''}）`,
        en: `Top-level first/last frame public image URLs (max 1 each; last_frame requires first_frame; cannot mix with reference assets${cfg.omitRatioWithFirstLastFrame ? '; omit ratio when passing first/last frames' : ''}).`,
      },
    },
    {
      name: 'reference_images',
      type: 'string[]',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['referenceImages', 'image_urls'],
      description: {
        zh: `顶层参考图片公网 URL 列表（最多 ${cfg.maxImages} 张${cfg.withVideoLimits ? `，含参考视频时 ≤ ${cfg.withVideoLimits.maxImages} 张` : ''}）`,
        en: `Top-level reference image URLs (max ${cfg.maxImages}${cfg.withVideoLimits ? `, <= ${cfg.withVideoLimits.maxImages} with ref video` : ''}).`,
      },
    },
    {
      name: 'reference_videos',
      type: 'string[]',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['referenceVideos', 'video_urls'],
      description: {
        zh: `顶层参考视频公网 MP4/MOV URL 列表（最多 ${cfg.maxVideos} 条${cfg.isHappyWan ? '，单段 2~45s，计入计费秒数' : '，不计入计费秒数'}）`,
        en: `Top-level reference video MP4/MOV URLs (max ${cfg.maxVideos}${cfg.isHappyWan ? ', 2-45s each, added to billable seconds' : ', duration excluded from billing'}).`,
      },
    },
    {
      name: 'reference_audios',
      type: 'string[]',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['referenceAudios', 'audio_urls'],
      description: {
        zh: `顶层参考音频公网 URL 列表（最多 ${cfg.maxAudios} 条${cfg.audioCannotBeAlone ? '；不可单独传入，须搭配图片或视频' : ''}）`,
        en: `Top-level reference audio URLs (max ${cfg.maxAudios}${cfg.audioCannotBeAlone ? '; cannot be passed alone without image/video' : ''}).`,
      },
    },
    {
      name: 'resolution',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: cfg.defaultResolution,
      aliases: ['quality'],
      description: {
        zh: `输出分辨率，本模型支持：${cfg.resolutions.join(' / ')}`,
        en: `Output resolution. Supported: ${cfg.resolutions.join(' / ')}.`,
      },
    },
    {
      name: 'duration',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: String(cfg.defaultDuration),
      aliases: ['seconds'],
      description: { zh: durationTextZh, en: durationTextEn },
    },
    {
      name: 'ratio',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '16:9',
      aliases: ['aspect_ratio'],
      description: { zh: ratioTextZh, en: ratioTextEn },
    },
    {
      name: 'task_type',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['omni_reference_task_type'],
      defaultValue: cfg.forbidTaskType ? '—' : cfg.allowedTaskTypes?.includes('auto') ? 'auto' : 'reference',
      description: taskTypeParamDesc,
    },
    {
      name: 'generate_audio',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['generateAudio'],
      description: {
        zh: '是否开启原生同步音频生成',
        en: 'Whether to generate synchronized native audio.',
      },
    },
  ]

  if (cfg.allowDraft) {
    requestParams.push(
      {
        name: 'draft',
        type: 'boolean',
        required: { zh: '可选（仅 seedance-2.5）', en: 'Optional (seedance-2.5 only)' },
        defaultValue: 'false',
        description: {
          zh: '设为 true 生成 480p 低成本预览样片（仅允许 480p 分辨率）',
          en: 'Set true to generate a low-cost 480p draft preview (480p only).',
        },
      },
      {
        name: 'draft_task_id',
        type: 'string',
        required: { zh: '可选（仅 seedance-2.5）', en: 'Optional (seedance-2.5 only)' },
        description: {
          zh: '传入已完成样片的 task_id，将其升级为 1080p 或 4k 正片（升级时禁止传 task_type / omni_reference_task_type）',
          en: 'Completed draft task_id to upgrade to 1080p or 4k final video (cannot pass task_type / omni_reference_task_type).',
        },
      }
    )
  }

  requestParams.push({
    name: 'callback_url',
    type: 'string',
    required: { zh: '可选', en: 'Optional' },
    description: {
      zh: '公网 HTTP/HTTPS 回调地址；网关校验协议合法后原样转发至上游（网关自身不主动发送 Webhook 回调，仍建议保留轮询兜底）',
      en: 'Public HTTP/HTTPS webhook URL validated and forwarded to upstream only (the gateway does not emit webhooks itself; keep polling as fallback).',
    },
  })

  // Scenarios (cURL + Python) strictly tailored to model capabilities
  const t2vRes = cfg.sampleT2VResolution ?? cfg.defaultResolution
  const t2vDur = cfg.sampleT2VDuration ?? cfg.defaultDuration
  const refDur = Math.max(cfg.minDurationWithVideo, cfg.defaultDuration)
  const refRatio = cfg.allowAdaptiveRatio ? 'adaptive' : '16:9'

  const scenarios: CodeScenarioSpec[] = [
    {
      id: 't2v',
      title: { zh: '1. 文生视频（Text-to-Video）', en: '1. Text-to-Video' },
      description: {
        zh: `使用统一顶层字段提交 ${cfg.displayName} 文生视频任务，附带 Idempotency-Key 保证幂等。`,
        en: `Submit a ${cfg.displayName} text-to-video task using unified top-level fields with Idempotency-Key.`,
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-t2v-001" \\
  -d '{
    "model": "${cfg.id}",
    "prompt": "清晨的雪山日出，金色阳光洒在云海上，镜头缓慢向前推进，电影级光影质感",
    "resolution": "${t2vRes}",
    "ratio": "16:9",
    "duration": ${t2vDur},
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) =>
        buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",
    "prompt": "清晨的雪山日出，金色阳光洒在云海上，镜头缓慢向前推进，电影级光影质感",
    "resolution": "${t2vRes}",
    "ratio": "16:9",
    "duration": ${t2vDur},
    "generate_audio": True,
}`,
          `demo-${cfg.id}-t2v-001`
        ),
      buildTypeScript: (baseUrl) =>
        buildVideoTypeScriptHelper(
          baseUrl,
          `{
      model: '${cfg.id}',
      prompt: '清晨的雪山日出，金色阳光洒在云海上，镜头缓慢向前推进，电影级光影质感',
      resolution: '${t2vRes}',
      ratio: '16:9',
      duration: ${t2vDur},
      generate_audio: true,
    }`,
          `demo-${cfg.id}-t2v-001`
        ),
    },
    {
      id: 'first-last-frame',
      title: { zh: '2. 首帧 / 首尾帧过渡（First & Last Frame）', en: '2. First & Last Frame Transition' },
      description: {
        zh: '传入首帧（first_frame）与可选尾帧（last_frame）生成平滑过渡视频；两帧均限 1 张且不可混传参考素材。',
        en: 'Generate smooth transitions from first_frame and optional last_frame (max 1 each; cannot mix with reference assets).',
      },
      notes: cfg.adaptiveRatioRequiresVideo
        ? [
            {
              zh: '首尾帧模式不含参考视频，不支持 ratio: "adaptive"，请指定最接近首帧画幅的标准比例。',
              en: 'First/last frame mode has no reference video, so ratio: "adaptive" is not allowed; specify a standard ratio.',
            },
          ]
        : cfg.omitRatioWithFirstLastFrame
          ? [
              {
                zh: '本模型传入首帧 / 首尾帧时不传 ratio（由首帧画面自动决定画幅，若传入网关会自动忽略）；首尾帧不可与参考图片/视频/音频混传。',
                en: 'Omit ratio when passing first/last frames on this model (output ratio follows the input frame; auto-stripped by gateway if sent). First/last frames cannot be mixed with reference assets.',
              },
            ]
          : undefined,
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        const ratioLine = cfg.omitRatioWithFirstLastFrame ? '' : `\n    "ratio": "16:9",`
        return `curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-flf-001" \\
  -d '{
    "model": "${cfg.id}",
    "content": [
      {
        "type": "text",
        "text": "人物从暖光客厅缓缓推门步入阳光明媚的花园，镜头平稳跟随，光影自然过渡"
      },
      {
        "type": "image_url",
        "role": "first_frame",
        "image_url": { "url": "https://your-cdn.example.com/first-frame.png" }
      },
      {
        "type": "image_url",
        "role": "last_frame",
        "image_url": { "url": "https://your-cdn.example.com/last-frame.png" }
      }
    ],
    "resolution": "${cfg.defaultResolution}",${ratioLine}
    "duration": ${cfg.defaultDuration},
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) => {
        const ratioLine = cfg.omitRatioWithFirstLastFrame ? '' : `\n    "ratio": "16:9",`
        return buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",
    "prompt": "人物从暖光客厅缓缓推门步入阳光明媚的花园，镜头平稳跟随，光影自然过渡",
    "first_frame": "https://your-cdn.example.com/first-frame.png",
    "last_frame": "https://your-cdn.example.com/last-frame.png",
    "resolution": "${cfg.defaultResolution}",${ratioLine}
    "duration": ${cfg.defaultDuration},
    "generate_audio": True,
}`,
          `demo-${cfg.id}-flf-001`
        )
      },
      buildTypeScript: (baseUrl) => {
        const ratioLine = cfg.omitRatioWithFirstLastFrame ? '' : `\n      ratio: '16:9',`
        return buildVideoTypeScriptHelper(
          baseUrl,
          `{
      model: '${cfg.id}',
      prompt: '人物从暖光客厅缓缓推门步入阳光明媚的花园，镜头平稳跟随，光影自然过渡',
      first_frame: 'https://your-cdn.example.com/first-frame.png',
      last_frame: 'https://your-cdn.example.com/last-frame.png',
      resolution: '${cfg.defaultResolution}',${ratioLine}
      duration: ${cfg.defaultDuration},
      generate_audio: true,
    }`,
          `demo-${cfg.id}-flf-001`
        )
      },
    },
    {
      id: 'reference',
      title: { zh: '3. 多模态参考生成（Reference）', en: '3. Multi-modal Reference Generation' },
      description: {
        zh: `同时参考图片、视频与音频素材；既可使用标准 content[]，也可使用统一顶层字段（reference_images / reference_videos / reference_audios）。${cfg.forbidTaskType ? '注意：本模型请勿传 task_type / omni_reference_task_type。' : ''}`,
        en: `Combine reference images, videos, and audios using either content[] or unified top-level fields.${cfg.forbidTaskType ? ' Note: omit task_type / omni_reference_task_type on this model.' : ''}`,
      },
      notes: [
        ...(cfg.minDurationWithVideo > cfg.minDuration
          ? [
              {
                zh: `${cfg.id} 携带参考视频时，duration 至少需 ${cfg.minDurationWithVideo} 秒（或传 -1 自动匹配至 ${cfg.minDurationWithVideo}~${cfg.maxDuration} 秒）。`,
                en: `${cfg.id} requires duration >= ${cfg.minDurationWithVideo}s when reference_video is provided (or -1 to auto-match).`,
              },
            ]
          : []),
        ...(cfg.billingRule === 'output_plus_input'
          ? [
              {
                zh: '本模型携带参考视频时，总计费秒数 = 输出时长 + 四舍五入(参考视频总时长)。',
                en: 'With reference videos, billable seconds = output duration + round(total reference video duration).',
              },
            ]
          : [
              {
                zh: '携带参考视频仅切换至对应分辨率的「含参考视频」单价档位，参考视频本身时长不叠加进计费秒数。',
                en: 'Reference videos select the with-video-input price tier only; their duration is never added to billable seconds.',
              },
            ]),
      ],
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        const taskTypeLine = cfg.forbidTaskType
          ? ''
          : `\n    "task_type": "reference",`
        return `curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-ref-001" \\
  -d '{
    "model": "${cfg.id}",${taskTypeLine}
    "content": [
      {
        "type": "text",
        "text": "保持@图1中的角色造型与服装，参考@视频1的运镜节奏，配合@音频1的音乐氛围在霓虹街头微笑转身"
      },
      {
        "type": "image_url",
        "role": "reference_image",
        "image_url": { "url": "https://your-cdn.example.com/character.png" }
      },
      {
        "type": "video_url",
        "role": "reference_video",
        "video_url": { "url": "https://your-cdn.example.com/camera-motion.mp4" }
      },
      {
        "type": "audio_url",
        "role": "reference_audio",
        "audio_url": { "url": "https://your-cdn.example.com/bgm.mp3" }
      }
    ],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "${refRatio}",
    "duration": ${refDur},
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) => {
        const taskTypePy = cfg.forbidTaskType ? '' : `\n    "task_type": "reference",`
        return buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",${taskTypePy}
    "prompt": "保持@图1中的角色造型与服装，参考@视频1的运镜节奏，配合@音频1的音乐氛围在霓虹街头微笑转身",
    "reference_images": ["https://your-cdn.example.com/character.png"],
    "reference_videos": ["https://your-cdn.example.com/camera-motion.mp4"],
    "reference_audios": ["https://your-cdn.example.com/bgm.mp3"],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "${refRatio}",
    "duration": ${refDur},
    "generate_audio": True,
}`,
          `demo-${cfg.id}-ref-001`
        )
      },
      buildTypeScript: (baseUrl) => {
        const taskTypeTs = cfg.forbidTaskType ? '' : `\n      task_type: 'reference',`
        return buildVideoTypeScriptHelper(
          baseUrl,
          `{
      model: '${cfg.id}',${taskTypeTs}
      prompt: '保持@图1中的角色造型与服装，参考@视频1的运镜节奏，配合@音频1的音乐氛围在霓虹街头微笑转身',
      reference_images: ['https://your-cdn.example.com/character.png'],
      reference_videos: ['https://your-cdn.example.com/camera-motion.mp4'],
      reference_audios: ['https://your-cdn.example.com/bgm.mp3'],
      resolution: '${cfg.defaultResolution}',
      ratio: '${refRatio}',
      duration: ${refDur},
      generate_audio: true,
    }`,
          `demo-${cfg.id}-ref-001`
        )
      },
    },
  ]

  if (cfg.allowedTaskTypes?.includes('edit')) {
    scenarios.push({
      id: 'edit',
      title: { zh: '4. 视频编辑（Video Edit）', en: '4. Video Editing (edit)' },
      description: {
        zh: '显式设置 task_type: "edit"（兼容 omni_reference_task_type: "edit"），在保留原视频主体动作与运镜的前提下替换服饰、场景或风格；须至少传入 1 条参考视频。',
        en: 'Set task_type: "edit" (alias omni_reference_task_type) with >=1 reference_video to restyle outfits, background, or lighting while preserving motion.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-edit-001" \\
  -d '{
    "model": "${cfg.id}",
    "task_type": "edit",
    "content": [
      {
        "type": "text",
        "text": "保持@视频1的主体动作与镜头运动，将人物外套替换为@图1中的酒红色风衣，背景改为雨夜赛博霓虹街头"
      },
      {
        "type": "video_url",
        "role": "reference_video",
        "video_url": { "url": "https://your-cdn.example.com/source-clip.mp4" }
      },
      {
        "type": "image_url",
        "role": "reference_image",
        "image_url": { "url": "https://your-cdn.example.com/red-coat.png" }
      }
    ],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "${refRatio}",
    "duration": ${cfg.defaultDuration},
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) =>
        buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",
    "task_type": "edit",
    "prompt": "保持@视频1的主体动作与镜头运动，将人物外套替换为@图1中的酒红色风衣，背景改为雨夜赛博霓虹街头",
    "reference_videos": ["https://your-cdn.example.com/source-clip.mp4"],
    "reference_images": ["https://your-cdn.example.com/red-coat.png"],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "${refRatio}",
    "duration": ${cfg.defaultDuration},
    "generate_audio": True,
}`,
          `demo-${cfg.id}-edit-001`
        ),
      buildTypeScript: (baseUrl) =>
        buildVideoTypeScriptHelper(
          baseUrl,
          `{
      model: '${cfg.id}',
      task_type: 'edit',
      prompt: '保持@视频1的主体动作与镜头运动，将人物外套替换为@图1中的酒红色风衣，背景改为雨夜赛博霓虹街头',
      reference_videos: ['https://your-cdn.example.com/source-clip.mp4'],
      reference_images: ['https://your-cdn.example.com/red-coat.png'],
      resolution: '${cfg.defaultResolution}',
      ratio: '${refRatio}',
      duration: ${cfg.defaultDuration},
      generate_audio: true,
    }`,
          `demo-${cfg.id}-edit-001`
        ),
    })
  }

  if (cfg.allowedTaskTypes?.includes('extend')) {
    scenarios.push({
      id: 'extend',
      title: { zh: '5. 视频延长（Video Extend）', en: '5. Video Extension (extend)' },
      description: {
        zh: '显式设置 task_type: "extend" 并传入源视频；duration 填写「新增续写秒数」，成片仅返回新生成的续写片段（完整长片可自行与原片拼接）。',
        en: 'Set task_type: "extend" with source reference_video. duration specifies newly appended seconds; output contains the new continuation segment.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-extend-001" \\
  -d '{
    "model": "${cfg.id}",
    "task_type": "extend",
    "content": [
      {
        "type": "text",
        "text": "自然延续@视频1的结尾动作与光线氛围，人物推开玻璃门步入露台，镜头缓缓拉远俯瞰城市夜景"
      },
      {
        "type": "video_url",
        "role": "reference_video",
        "video_url": { "url": "https://your-cdn.example.com/source-clip.mp4" }
      }
    ],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "16:9",
    "duration": 5,
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) =>
        buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",
    "task_type": "extend",
    "prompt": "自然延续@视频1的结尾动作与光线氛围，人物推开玻璃门步入露台，镜头缓缓拉远俯瞰城市夜景",
    "reference_videos": ["https://your-cdn.example.com/source-clip.mp4"],
    "resolution": "${cfg.defaultResolution}",
    "ratio": "16:9",
    "duration": 5,
    "generate_audio": True,
}`,
          `demo-${cfg.id}-extend-001`
        ),
      buildTypeScript: (baseUrl) =>
        buildVideoTypeScriptHelper(
          baseUrl,
          `{
      model: '${cfg.id}',
      task_type: 'extend',
      prompt: '自然延续@视频1的结尾动作与光线氛围，人物推开玻璃门步入露台，镜头缓缓拉远俯瞰城市夜景',
      reference_videos: ['https://your-cdn.example.com/source-clip.mp4'],
      resolution: '${cfg.defaultResolution}',
      ratio: '16:9',
      duration: 5,
      generate_audio: true,
    }`,
          `demo-${cfg.id}-extend-001`
        ),
    })
  }

  if (cfg.allowDraft) {
    scenarios.push({
      id: 'draft-upgrade',
      title: { zh: '6. 样片预览与高清升级（Draft → 1080p / 4K）', en: '6. Draft Preview & 1080p/4K Upgrade' },
      description: {
        zh: 'seedance-2.5 专属工作流：第一步传 draft: true 生成 480p 低成本样片确认效果；满意后第二步仅传 draft_task_id + resolution("1080p"/"4k") 一键升级正片（升级时禁止传 task_type）。',
        en: 'Exclusive to seedance-2.5: Step 1 creates a 480p draft (draft: true); Step 2 upgrades the completed draft_task_id to 1080p or 4k (do not pass task_type).',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# Step 1: 生成 480p 低成本样片
curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-draft-001" \\
  -d '{
    "model": "${cfg.id}",
    "prompt": "黄昏的城市天际线，航拍镜头缓慢掠过玻璃幕墙，暖金色晚霞倒映在江面",
    "draft": true,
    "resolution": "480p",
    "ratio": "16:9",
    "duration": 5,
    "generate_audio": true
  }'

# Step 2: 样片完成后，传入 draft_task_id 升级 1080p 或 4k 正片
curl --fail-with-body -X POST "${base}/v1/videos" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-${cfg.id}-upgrade-001" \\
  -d '{
    "model": "${cfg.id}",
    "draft_task_id": "task_example_draft_001",
    "resolution": "4k"
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
AUTH = {"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"}

def wait_video(task_id: str) -> dict:
    while True:
        r = requests.get(f"{BASE_URL}/v1/videos/{task_id}", headers={"Authorization": f"Bearer {API_KEY}"}, timeout=30)
        r.raise_for_status()
        data = r.json()
        if data["status"] == "completed":
            return data
        if data["status"] == "failed":
            raise RuntimeError(data.get("error"))
        time.sleep(5)

# 1) 生成 480p 样片
draft_resp = requests.post(
    f"{BASE_URL}/v1/videos",
    headers=AUTH,
    json={
        "model": "${cfg.id}",
        "prompt": "黄昏的城市天际线，航拍镜头缓慢掠过玻璃幕墙，暖金色晚霞倒映在江面",
        "draft": True,
        "resolution": "480p",
        "ratio": "16:9",
        "duration": 5,
    },
    timeout=60,
)
draft_resp.raise_for_status()
draft_task_id = draft_resp.json()["task_id"]
draft_result = wait_video(draft_task_id)
print("Draft 480p preview:", draft_result["video_url"])

# 2) 升级为 1080p 或 4k 正片（无需重复填写 prompt/素材）
upgrade_resp = requests.post(
    f"{BASE_URL}/v1/videos",
    headers=AUTH,
    json={"model": "${cfg.id}", "draft_task_id": draft_task_id, "resolution": "1080p"},
    timeout=60,
)
upgrade_resp.raise_for_status()
final_result = wait_video(upgrade_resp.json()["task_id"])
print("Final 1080p video:", final_result["video_url"])`
      },
    })
  }

  const submitResponseExample = `{
  "id": "task_0123456789abcdef01234567",
  "task_id": "task_0123456789abcdef01234567",
  "object": "video",
  "model": "${cfg.id}",
  "status": "queued",
  "progress": 0,
  "created_at": 1796671800
}`

  const queryResponseExample =
    cfg.billingRule === 'output_plus_input'
      ? `{
  "id": "task_0123456789abcdef01234567",
  "task_id": "task_0123456789abcdef01234567",
  "object": "video",
  "model": "${cfg.id}",
  "status": "completed",
  "progress": 100,
  "resolution": "${cfg.defaultResolution}",
  "ratio": "16:9",
  "duration": 5,
  "seconds": 5,
  "created_at": 1796671800,
  "completed_at": 1796671995,
  "video_url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4",
  "metadata": {
    "url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4"
  },
  "artifacts": [
    {
      "kind": "video",
      "url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4",
      "duration": 5
    }
  ],
  "usage": {
    "output_video_duration": 5,
    "input_video_duration": 5,
    "billing_seconds": 10,
    "seconds": 10,
    "video_count": 1,
    "billing_rule": "output_plus_input"
  },
  "error": null
}`
      : `{
  "id": "task_0123456789abcdef01234567",
  "task_id": "task_0123456789abcdef01234567",
  "object": "video",
  "model": "${cfg.id}",
  "status": "completed",
  "progress": 100,
  "resolution": "${cfg.defaultResolution}",
  "ratio": "16:9",
  "duration": 5,
  "seconds": 5,
  "created_at": 1796671800,
  "completed_at": 1796671940,
  "video_url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4",
  "metadata": {
    "url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4"
  },
  "artifacts": [
    {
      "kind": "video",
      "url": "https://cdn.example.com/video-jobs/task_0123456789abcdef01234567/video.mp4",
      "duration": 5
    }
  ],
  "usage": {
    "output_video_duration": 5,
    "billing_seconds": 5,
    "seconds": 5,
    "video_count": 1,
    "billing_rule": "output_only"
  },
  "error": null
}`

  const statusMachine: StatusMachineRow[] = [
    {
      status: 'queued',
      meaning: { zh: '任务已入队等待调度', en: 'Queued and waiting for scheduling' },
      action: {
        zh: '继续轮询（建议每 5~10 秒；高峰排队或长视频场景建议将客户端轮询等待放宽至 2 小时或持续轮询直至终态）',
        en: 'Keep polling every 5-10 seconds (for peak queues or long videos, allow a 2-hour client polling window or poll continuously until terminal status)',
      },
    },
    {
      status: 'in_progress',
      meaning: {
        zh: '视频生成中或正在完成结果处理与结算（95% 表示待终态结算；上游未报超时/失败前网关将持续轮询同步，不会提前判定超时）',
        en: 'Generating or finalizing output & settlement (95% means settling; gateway keeps polling without premature timeout while upstream has not reported failure or timeout)',
      },
      action: {
        zh: '继续轮询直至终态（切勿在业务侧设置过短超时提前放弃；轮询查询免余额校验）',
        en: 'Continue polling until terminal status (avoid short client timeouts; GET polling bypasses balance checks)',
      },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与计费结算全部完成', en: 'Generation and settlement completed' },
      action: { zh: '读取 video_url / artifacts 并及时保存成片', en: 'Read video_url / artifacts and download promptly' },
    },
    {
      status: 'failed',
      meaning: {
        zh: '上游返回失败或超时终态，网关同步为 failed 且预扣额度已自动 100% 全额退还',
        en: 'Upstream returned a failed or timed-out terminal status; gateway syncs failed and automatically 100% refunds pre-held balance',
      },
      action: { zh: '查看 error.code 与 error.message 修正后重试', en: 'Inspect error.code / error.message and retry' },
    },
  ]

  const troubleshooting: TroubleshootingRow[] = [
    {
      condition: { zh: 'HTTP 400 参数校验失败', en: 'HTTP 400 Validation Error' },
      cause: {
        zh: `分辨率超出 [${cfg.resolutions.join(', ')}]、时长不在 ${cfg.minDuration}~${cfg.maxDuration}s${cfg.allowAutoDuration ? '' : '（或传了不支持的 duration=-1）'}、${cfg.forbidTaskType ? '传入了本模型禁止的 task_type / omni_reference_task_type、' : ''}${!cfg.allowDraft ? '传入了不支持的 draft 参数、' : ''}仅传 last_frame 未传 first_frame、首尾帧与参考素材混传，或素材数量超限`,
        en: `Resolution outside [${cfg.resolutions.join(', ')}], duration out of ${cfg.minDuration}-${cfg.maxDuration}s${cfg.allowAutoDuration ? '' : ' (or unsupported -1)'}, ${cfg.forbidTaskType ? 'forbidden task_type / omni_reference_task_type, ' : ''}invalid frame/reference mix, or asset limit exceeded.`,
      },
      solution: {
        zh: '对照本模型规格矩阵修正参数；不要在 content[] 与顶层字段中重复传同一素材 URL',
        en: 'Fix parameters against the model spec matrix; avoid duplicating the same asset URL in both content[] and top-level fields.',
      },
    },
    {
      condition: { zh: 'HTTP 401 / 403 鉴权或权限错误', en: 'HTTP 401 / 403 Auth or Permission Error' },
      cause: {
        zh: `API Key 无效，或所属分组未启用 ${cfg.id}`,
        en: `Invalid API key, or group does not enable ${cfg.id}.`,
      },
      solution: {
        zh: '检查 API Key 所属分组是否在模型广场包含本模型，并确认 Authorization: Bearer 前缀正确',
        en: 'Verify your API key group includes this model in Model Plaza and uses Authorization: Bearer.',
      },
    },
    {
      condition: { zh: 'HTTP 400 pricing_not_configured / HTTP 402 余额不足', en: 'HTTP 400 pricing_not_configured / HTTP 402 Insufficient Balance' },
      cause: {
        zh: '所属分组未配置该模型/分辨率单价（400 pricing_not_configured），或账户可用余额低于预扣金额（402 insufficient_balance）',
        en: 'Group pricing not configured for this model/tier (400 pricing_not_configured), or balance below pre-hold amount (402 insufficient_balance).',
      },
      solution: {
        zh: '400 未配置定价请联系管理员；402 请充值余额或降低 resolution / 缩短 duration 后重试（已提交任务的 GET 查询与 /content 下载免余额校验）',
        en: 'Contact admin for 400 pricing_not_configured; top up or reduce resolution/duration for 402 (GET polling & /content stay accessible even at zero balance).',
      },
    },
    {
      condition: { zh: 'HTTP 405 task_cancel_not_supported / HTTP 409 产物未就绪', en: 'HTTP 405 task_cancel_not_supported / HTTP 409 Artifact Not Ready' },
      cause: {
        zh: '异步视频不支持取消任务（/v1/videos/* 无取消路由，Ark 兼容 DELETE 返回 405 task_cancel_not_supported）；任务未到 completed 即调用 /content 返回 409 ASYNC_MEDIA_ARTIFACT_NOT_READY',
        en: 'Async video tasks cannot be cancelled (no /v1/videos cancel route; Ark DELETE returns 405 task_cancel_not_supported). Calling /content before completed returns 409 ASYNC_MEDIA_ARTIFACT_NOT_READY.',
      },
      solution: {
        zh: '请等待任务到达 completed 后再调用 /v1/videos/{task_id}/content，跨源 302 跳转切勿携带平台 Authorization 头',
        en: 'Wait for status=completed before requesting /v1/videos/{task_id}/content; never forward Authorization across 302 redirects.',
      },
    },
    {
      condition: { zh: '任务状态 failed 或素材读取失败', en: 'Status failed or asset fetch error' },
      cause: {
        zh: '参考素材 URL 无法公网匿名访问、格式不受支持或触发内容安全审核',
        en: 'Reference URL is unreachable publicly, unsupported format, or blocked by safety moderation.',
      },
      solution: {
        zh: '推荐在提交流程中自动集成 POST /v1/media/upload-presign（≤50MB）直传 OSS 获取稳定 public_url 后提交；失败订单已自动全额退款',
        en: 'Integrate POST /v1/media/upload-presign (<=50MB) into task submission to upload to OSS and obtain a reliable public_url; failed tasks are auto-refunded.',
      },
    },
    {
      condition: {
        zh: '长视频 / 高峰排队耗时较长，或收到上游超时终态 failed',
        en: 'Long-running queue / long video or upstream timeout failed',
      },
      cause: {
        zh: '高峰排队或生成长视频（如 30~45 秒、多参考素材）本身生成耗时较长；网关不主动中断正在生成的视频任务，不会提前判定超时，仅当上游返回失败/超时终态时才同步为 failed',
        en: 'Peak-hour queues or long videos (e.g. 30-45s or heavy multi-modal references) naturally take longer; the gateway never proactively aborts or prematurely times out in-flight video tasks and transitions to failed only when upstream returns a failed or timed-out terminal status.',
      },
      solution: {
        zh: '建议下游客户端放宽业务侧轮询等待时间（例如 2 小时或持续轮询直至终态），按 5~10 秒间隔持续查询 GET /v1/videos/{task_id}；若最终收到上游返回的失败/超时终态，预扣额度已自动 100% 全额退还，可直接重新提交',
        en: 'Extend client-side polling waits (e.g. 2 hours or poll continuously until terminal status) at 5-10s intervals via GET /v1/videos/{task_id}. If upstream eventually returns a failed/timed-out terminal status, pre-held balance is 100% automatically refunded and you may safely resubmit.',
      },
    },
  ]

  const docAliases = [
    ...(cfg.upstreamAlias !== cfg.id ? [cfg.upstreamAlias] : []),
    ...(cfg.extraAliases ?? []),
  ]

  return {
    id: cfg.id,
    displayName: cfg.displayName,
    mediaType: 'video',
    platform: 'async_video',
    supportsIdempotency: true,
    aliases: docAliases.length > 0 ? docAliases : undefined,
    badge: cfg.badge,
    summary: cfg.summary,
    protocolNote: {
      zh: `全部 10 款异步视频模型遵循 100% 统一协议（POST /v1/videos 返回 HTTP 200 · GET /v1/videos/{task_id} · GET /v1/videos/{task_id}/content · POST /v1/media/upload-presign），网关自动适配不同模型底层差异，下游切换 model 字段即可无缝调用；网关不主动中断正在生成的视频任务（上游未报超时/失败前持续轮询同步，不会提前判定超时），仅当上游返回失败/超时终态时同步为 failed 并 100% 全额退还预扣额度；支持 Idempotency-Key 与 callback_url（转发上游不主动回调），不支持取消任务。${isSeedanceModel ? '若使用「Seedance-官转」系列分组，还可切换至左侧「火山官方协议」文档使用原生 /api/v3/contents/generations/tasks 接口接入（同一 API Key、定价与任务记录双协议共享）。' : ''}`,
      en: `All 10 async video models share one 100% unified protocol (POST /v1/videos HTTP 200, GET /v1/videos/{task_id}, GET /v1/videos/{task_id}/content, POST /v1/media/upload-presign); the gateway adapts model-specific differences automatically so callers can switch the model field seamlessly. The gateway never proactively aborts or prematurely times out in-flight video tasks while upstream has not reported failure or timeout—it keeps polling until a terminal status and marks failed with a 100% automatic refund only on upstream failure/timeout. Supports Idempotency-Key and upstream-forwarded callback_url; task cancellation is not supported.${isSeedanceModel ? ' If you use a "Seedance-官转" (official) group, you may also switch to the "Volcengine Official Protocol" doc in the sidebar to call the native /api/v3/contents/generations/tasks endpoints directly (sharing the same API key, pricing, and task history).' : ''}`,
    },
    resolutions: cfg.resolutions,
    defaultResolution: cfg.defaultResolution,
    durationRange: `${cfg.minDuration}~${cfg.maxDuration}s`,
    supportsAutoDuration: cfg.allowAutoDuration,
    ratios: ratioList,
    supportsAdaptiveRatio: cfg.allowAdaptiveRatio,
    adaptiveRatioRequiresVideo: cfg.adaptiveRatioRequiresVideo,
    supportsAutoRatio: cfg.allowAutoRatio,
    omitRatioWithFirstLastFrame: cfg.omitRatioWithFirstLastFrame,
    supportedModes,
    allowedTaskTypes: cfg.allowedTaskTypes,
    forbidTaskType: cfg.forbidTaskType,
    mapReferenceToAuto: cfg.mapReferenceToAuto,
    supportsDraft: cfg.allowDraft,
    assetLimits: {
      maxImages: cfg.maxImages,
      maxVideos: cfg.maxVideos,
      maxAudios: cfg.maxAudios,
      maxTotal: cfg.maxTotalRefs,
      withVideoLimits: cfg.withVideoLimits,
      audioCannotBeAlone: cfg.audioCannotBeAlone,
      notes: { zh: assetLimitZh, en: assetLimitEn },
    },
    billingRule: cfg.billingRule,
    billingTitle,
    billingFormula,
    billingDetails,
    endpoints,
    specs: [
      {
        label: { zh: '标准模型名（model）', en: 'Canonical Model ID' },
        value: { zh: `\`${cfg.id}\``, en: `\`${cfg.id}\`` },
      },
      {
        label: { zh: '支持分辨率（resolution）', en: 'Resolutions' },
        value: {
          zh: `${cfg.resolutions.map((r) => (r === cfg.defaultResolution ? `${r}（默认）` : r)).join('、')}`,
          en: `${cfg.resolutions.map((r) => (r === cfg.defaultResolution ? `${r} (default)` : r)).join(', ')}`,
        },
      },
      {
        label: { zh: '支持时长（duration）', en: 'Duration Range' },
        value: { zh: durationTextZh, en: durationTextEn },
      },
      {
        label: { zh: '支持画幅（ratio）', en: 'Aspect Ratios' },
        value: { zh: ratioTextZh, en: ratioTextEn },
      },
      {
        label: { zh: '支持模式与限制', en: 'Modes & Limits' },
        value: {
          zh: `${modeSummaryZhParts.join('、')}${unsupportedZhParts.length ? `；${unsupportedZhParts.join('，')}` : ''}`,
          en: `${modeSummaryEnParts.join(', ')}${unsupportedEnParts.length ? `; ${unsupportedEnParts.join(', ')}` : ''}`,
        },
      },
      {
        label: { zh: '参考素材上限', en: 'Reference Asset Limits' },
        value: { zh: assetLimitZh, en: assetLimitEn },
      },
      {
        label: { zh: '计费时长规则', en: 'Duration Billing Rule' },
        value: billingTitle,
      },
      {
        label: { zh: '任务超时与轮询策略', en: 'Task Timeout & Polling Policy' },
        value: {
          zh: '网关不主动中断正在生成的视频任务（上游未报超时/失败前持续轮询同步，不会提前判定超时）；仅当上游返回失败/超时终态时同步为 failed 并 100% 全额退还预扣额度；高峰排队或长视频场景建议下游放宽轮询等待时间（例如 2 小时或持续轮询直至终态）',
          en: 'Gateway never proactively aborts or prematurely times out in-flight video tasks (keeps polling until upstream reports a terminal status); marks failed with a 100% automatic refund only on upstream failure/timeout. For peak queues or long videos, extend client polling waits (e.g. 2 hours or poll continuously until terminal status).',
        },
      },
    ],
    requestParams,
    aliasNotes: [
      {
        zh: '统一协议：网关自动适配不同视频模型的底层协议差异，下游切换 model 字段即可无缝调用；支持标准 content[] 与统一顶层字段（prompt / first_frame / last_frame / reference_images / reference_videos / reference_audios / task_type）二选一，网关会自动规范化转译。',
        en: 'Unified protocol: the gateway automatically adapts underlying differences across video models so switching the model field works seamlessly. Use either standard content[] or unified top-level fields (prompt, first_frame, last_frame, reference_images/videos/audios, task_type).',
      },
      {
        zh: '切勿在 content[] 与顶层别名中重复传入同一份素材 URL，以免导致重复计数或超限。',
        en: 'Do not duplicate the same asset URL in both content[] and top-level aliases.',
      },
    ],
    scenarios,
    submitResponseExample,
    queryResponseExample,
    responseNotes: [
      {
        zh: isSeedanceModel
          ? '提交 POST /v1/videos 返回 HTTP 200 OK 顶层对象（状态枚举：queued | in_progress | completed | failed）。若使用「Seedance-官转」分组接入火山官方协议（/api/v3/contents/generations/tasks），详见左侧「火山官方协议」独立文档。'
          : '提交 POST /v1/videos 返回 HTTP 200 OK 顶层对象，查询 GET /v1/videos/{task_id} 返回顶层状态机（queued | in_progress | completed | failed）与产物地址。',
        en: isSeedanceModel
          ? 'POST /v1/videos returns HTTP 200 OK top-level JSON (status enum: queued | in_progress | completed | failed). For native /api/v3/contents/generations/tasks access on Seedance-官转 groups, see the dedicated "Volcengine Official Protocol" guide in the sidebar.'
          : 'POST /v1/videos returns HTTP 200 OK top-level JSON, and GET /v1/videos/{task_id} returns top-level status (queued | in_progress | completed | failed) and output URLs.',
      },
      {
        zh: isSeedanceModel
          ? 'usage 包含 output_video_duration、billing_seconds、seconds、video_count、billing_rule（"output_only" | "output_plus_input" | "per_token"），携带参考视频且适用时额外返回 input_video_duration；按 Token 计费或完成响应返回 Token 用量时，按需额外附带 usage.total_tokens 与 usage.completion_tokens（未完成时 video_count 为 0）。'
          : 'usage 精确包含 output_video_duration、billing_seconds、seconds、video_count、billing_rule（"output_only" | "output_plus_input"），携带参考视频且适用时额外返回 input_video_duration；未完成时 video_count 为 0。',
        en: isSeedanceModel
          ? 'usage includes output_video_duration, billing_seconds, seconds, video_count, and billing_rule ("output_only" | "output_plus_input" | "per_token"), plus optional input_video_duration when reference videos apply. When billed per token or reported on completion, usage also includes total_tokens and completion_tokens (video_count is 0 until completed).'
          : 'usage includes output_video_duration, billing_seconds, seconds, video_count, billing_rule ("output_only" | "output_plus_input"), plus optional input_video_duration; video_count is 0 until completed.',
      },
    ],
    statusMachine,
    gatewayNotices: [VIDEO_TIMEOUT_POLLING_NOTICE, ...ASYNC_COMMON_BOUNDARIES],
    troubleshooting,
  }
}

// ── 10 Video Models ──

const VIDEO_MODEL_DOCS: AsyncModelDocSpec[] = [
  buildVideoModelDoc({
    id: 'seedance-2.6-flash',
    displayName: 'Seedance 2.6 Flash',
    upstreamAlias: 'sdj-2.6-flash',
    badge: { zh: '720p/1080p · 4~30s · 极速全能', en: '720p/1080p · 4-30s · Fast' },
    summary: {
      zh: 'Seedance 2.6 Flash 极速高性价比视频生成模型，支持 720p / 1080p 两档分辨率与 4~30 秒直出，全面支持文生、首尾帧、多素材参考（reference）、视频编辑（edit）与视频延长（extend）。',
      en: 'High-speed, cost-efficient Seedance 2.6 Flash supporting 720p/1080p, 4-30s outputs, text-to-video, first/last frame, reference, edit, and extend.',
    },
    resolutions: ['720p', '1080p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 30,
    defaultDuration: 5,
    allowAutoDuration: false,
    allowAdaptiveRatio: false,
    allowAutoRatio: false,
    allowedTaskTypes: ['reference', 'edit', 'extend'],
    allowDraft: false,
    maxImages: 10,
    maxVideos: 5,
    maxAudios: 5,
    maxTotalRefs: 20,
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.6',
    displayName: 'Seedance 2.6',
    upstreamAlias: 'sdj-2.6',
    badge: { zh: '720p/1080p/4K · 4~30s · 旗舰', en: '720p/1080p/4K · 4-30s · Flagship' },
    summary: {
      zh: 'Seedance 2.6 高清旗舰视频生成模型，支持 720p / 1080p / 4K 三档分辨率、4~30 秒直出与高容量多素材参考（最多 30 图 / 10 视频 / 10 音频，总计 ≤ 50），支持 reference / edit / extend 全流程。',
      en: 'Flagship Seedance 2.6 supporting 720p/1080p/4K, 4-30s outputs, up to 50 total reference assets, and full reference/edit/extend workflows.',
    },
    resolutions: ['720p', '1080p', '4k'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 30,
    defaultDuration: 5,
    allowAutoDuration: false,
    allowAdaptiveRatio: false,
    allowAutoRatio: false,
    allowedTaskTypes: ['reference', 'edit', 'extend'],
    allowDraft: false,
    maxImages: 30,
    maxVideos: 10,
    maxAudios: 10,
    maxTotalRefs: 50,
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.5',
    displayName: 'Seedance 2.5',
    upstreamAlias: 'sdj-2.5',
    badge: { zh: '480p~4K · 4~30s · 样片升级', en: '480p-4K · 4-30s · Draft Upgrade' },
    summary: {
      zh: 'Seedance 2.5 全能稳定版，覆盖 480p / 720p / 1080p / 4K 与 4~30 秒（支持 -1 自动时长与 adaptive/auto 画幅），支持 edit / extend，且独家支持「480p 样片预演 → 一键升 1080p/4K 正片」。',
      en: 'Versatile Seedance 2.5 covering 480p-4K, 4-30s (-1 auto duration, adaptive/auto ratio), edit/extend, and exclusive 480p draft-to-1080p/4K upgrade.',
    },
    resolutions: ['480p', '720p', '1080p', '4k'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 30,
    defaultDuration: 5,
    allowAutoDuration: true,
    allowAdaptiveRatio: true,
    allowAutoRatio: true,
    allowedTaskTypes: ['auto', 'edit', 'extend'],
    mapReferenceToAuto: true,
    allowDraft: true,
    maxImages: 30,
    maxVideos: 10,
    maxAudios: 10,
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.5-flash',
    displayName: 'Seedance 2.5 Flash',
    upstreamAlias: 'sdj-2.5-flash',
    badge: { zh: '480p/720p · 4~30s · 编辑高速版', en: '480p/720p · 4-30s · Edit Fast' },
    summary: {
      zh: 'Seedance 2.5 Flash 高速版，支持 480p / 720p 与 4~30 秒（支持 -1 自动时长、adaptive/auto 画幅）以及视频编辑（edit）；不支持 extend 延长与 draft 样片模式。',
      en: 'High-speed Seedance 2.5 Flash for 480p/720p, 4-30s (-1 auto duration, adaptive/auto ratio), and video editing (edit). No extend or draft.',
    },
    resolutions: ['480p', '720p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 30,
    defaultDuration: 5,
    allowAutoDuration: true,
    allowAdaptiveRatio: true,
    allowAutoRatio: true,
    allowedTaskTypes: ['auto', 'edit'],
    mapReferenceToAuto: true,
    allowDraft: false,
    maxImages: 30,
    maxVideos: 5,
    maxAudios: 10,
    withVideoLimits: { maxImages: 10, maxVideos: 5, maxAudios: 5 },
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.0',
    displayName: 'Seedance 2.0',
    upstreamAlias: 'sdj-2.0',
    badge: { zh: '480p~4K · 4~15s · 经典高清', en: '480p-4K · 4-15s · Classic HD' },
    summary: {
      zh: 'Seedance 2.0 经典高清稳定版，支持 480p / 720p / 1080p / 4K 与 4~15 秒（支持 -1 自动时长与 adaptive/auto 画幅），支持文生、首尾帧及多素材参考（最多 9 图 / 3 视频 / 3 音频）。',
      en: 'Classic Seedance 2.0 supporting 480p-4K, 4-15s (-1 auto duration, adaptive/auto ratio), first/last frame, and up to 9 images / 3 videos / 3 audios.',
    },
    resolutions: ['480p', '720p', '1080p', '4k'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 15,
    defaultDuration: 5,
    allowAutoDuration: true,
    allowAdaptiveRatio: true,
    allowAutoRatio: true,
    forbidTaskType: true,
    allowDraft: false,
    maxImages: 9,
    maxVideos: 3,
    maxAudios: 3,
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.0-fast',
    displayName: 'Seedance 2.0 Fast',
    upstreamAlias: 'sdj-2.0-fast',
    badge: { zh: '480p/720p · 4~15s · 极速批量', en: '480p/720p · 4-15s · Fast Batch' },
    summary: {
      zh: 'Seedance 2.0 Fast 极速批量版，覆盖 480p / 720p 与 4~15 秒（支持 -1 自动时长与 adaptive/auto 画幅），适合短视频高频批量产出与分镜验证。',
      en: 'Fast batch Seedance 2.0 Fast supporting 480p/720p, 4-15s (-1 auto duration, adaptive/auto ratio), ideal for high-throughput short videos.',
    },
    resolutions: ['480p', '720p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 15,
    defaultDuration: 5,
    allowAutoDuration: true,
    allowAdaptiveRatio: true,
    allowAutoRatio: true,
    forbidTaskType: true,
    allowDraft: false,
    maxImages: 9,
    maxVideos: 3,
    maxAudios: 3,
    billingRule: 'output_only',
  }),
  buildVideoModelDoc({
    id: 'seedance-2.0-mini',
    displayName: 'Seedance 2.0 Mini',
    upstreamAlias: 'sdj-2.0-mini',
    badge: { zh: '480p/720p · 4~15s · 轻量经济', en: '480p/720p · 4-15s · Economy' },
    summary: {
      zh: 'Seedance 2.0 Mini 轻量经济版，覆盖 480p / 720p，无参考视频支持 4~15 秒、携带参考视频时需 5~15 秒（支持 -1 自动匹配至 5~15 秒），适合低成本联调与快速抽卡。',
      en: 'Lightweight economy Seedance 2.0 Mini supporting 480p/720p, 4-15s (5-15s when reference video is provided, -1 auto-match supported).',
    },
    resolutions: ['480p', '720p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 5,
    maxDuration: 15,
    defaultDuration: 5,
    allowAutoDuration: true,
    allowAdaptiveRatio: true,
    allowAutoRatio: true,
    forbidTaskType: true,
    allowDraft: false,
    maxImages: 9,
    maxVideos: 3,
    maxAudios: 3,
    billingRule: 'output_only',
    sampleT2VResolution: '480p',
    sampleT2VDuration: 4,
  }),
  buildVideoModelDoc({
    id: 'happywan',
    displayName: 'HappyWan',
    upstreamAlias: 'happywan',
    badge: { zh: '480p~1080p · 4~45s · 超长多参考', en: '480p-1080p · 4-45s · Long Ref' },
    summary: {
      zh: 'HappyWan 全能长时长视频生成模型，覆盖 480p / 720p / 1080p 与 4~45 秒单次直出，最高支持 50 图 / 10 视频 / 10 音频参考及 edit / extend；计费秒数按「输出秒数 + 四舍五入(参考视频总时长)」计算。',
      en: 'HappyWan long-duration multimodal video model supporting 480p-1080p, 4-45s, up to 50 images / 10 videos / 10 audios, edit/extend, billed as output + rounded input video seconds.',
    },
    resolutions: ['480p', '720p', '1080p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 45,
    defaultDuration: 5,
    allowAutoDuration: false,
    allowAdaptiveRatio: true,
    adaptiveRatioRequiresVideo: true,
    allowAutoRatio: false,
    allowedTaskTypes: ['auto', 'reference', 'edit', 'extend'],
    allowDraft: false,
    maxImages: 50,
    maxVideos: 10,
    maxAudios: 10,
    audioCannotBeAlone: true,
    promptRequired: true,
    maxPromptRunes: 20000,
    billingRule: 'output_plus_input',
    isHappyWan: true,
  }),
  buildVideoModelDoc({
    id: 'happywan-prime',
    displayName: 'HappyWan Prime',
    upstreamAlias: 'happywan-prime',
    badge: { zh: '480p~1080p · 4~45s · 优速旗舰', en: '480p-1080p · 4-45s · Prime' },
    summary: {
      zh: 'HappyWan Prime 优速版全能视频模型，同样支持 480p / 720p / 1080p、4~45 秒直出、50 图 / 10 视频 / 10 音频多模态参考与 edit / extend，加速生成响应；计费按「输出秒数 + 四舍五入(参考视频总时长)」。',
      en: 'HappyWan Prime accelerated tier with 480p-1080p, 4-45s outputs, 50 images / 10 videos / 10 audios, edit/extend, billed as output + rounded input video seconds.',
    },
    resolutions: ['480p', '720p', '1080p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 45,
    defaultDuration: 5,
    allowAutoDuration: false,
    allowAdaptiveRatio: true,
    adaptiveRatioRequiresVideo: true,
    allowAutoRatio: false,
    allowedTaskTypes: ['auto', 'reference', 'edit', 'extend'],
    allowDraft: false,
    maxImages: 50,
    maxVideos: 10,
    maxAudios: 10,
    audioCannotBeAlone: true,
    promptRequired: true,
    maxPromptRunes: 20000,
    billingRule: 'output_plus_input',
    isHappyWan: true,
  }),
  buildVideoModelDoc({
    id: 'muse-video-2.0',
    displayName: 'Muse Video 2.0',
    upstreamAlias: 'muse-video-2.0',
    extraAliases: ['musevideo-2.0', 'muse_video_2.0'],
    badge: { zh: '720p · 4~30s · 高容量多参考', en: '720p · 4-30s · Multi-Ref' },
    summary: {
      zh: 'Muse Video 2.0 多模态视频生成模型，严格复用统一 /v1/videos 协议（下游切换 model: "muse-video-2.0" 即可无缝调用，网关自动适配模型差异）。仅支持 720p 分辨率与 4~30 秒整数时长（不支持 -1），支持文生、首尾帧（首尾帧时不传 ratio 且与多参考互斥）与多模态参考（≤ 20 图 / ≤ 5 视频 / ≤ 5 音频，总计 ≤ 30），按输出时长计费。',
      en: 'Muse Video 2.0 multimodal video model using the unified /v1/videos protocol (switch model to "muse-video-2.0" seamlessly while the gateway adapts model differences automatically). Supports 720p only and 4-30s integer duration (no -1), text-to-video, first/last frame (omit ratio; mutually exclusive with reference assets), and up to 20 images / 5 videos / 5 audios (30 total), billed by output duration only.',
    },
    resolutions: ['720p'],
    defaultResolution: '720p',
    minDuration: 4,
    minDurationWithVideo: 4,
    maxDuration: 30,
    defaultDuration: 5,
    allowAutoDuration: false,
    ratios: MUSE_VIDEO_RATIOS,
    allowAdaptiveRatio: true,
    adaptiveRatioRequiresVideo: false,
    allowAutoRatio: false,
    omitRatioWithFirstLastFrame: true,
    forbidTaskType: true,
    allowDraft: false,
    maxImages: 20,
    maxVideos: 5,
    maxAudios: 5,
    maxTotalRefs: 30,
    billingRule: 'output_only',
  }),
]

// ── 1 Volcengine Official Protocol Doc (Seedance-官转 Exclusive · 7 Models) ──

export const SEEDANCE_VOLCENGINE_MODEL_MAPPINGS: readonly ModelMappingRow[] = [
  {
    officialModelId: 'doubao-seedance-2-6-flash-261215',
    canonicalModelId: 'seedance-2.6-flash',
    resolutions: '720p / 1080p',
    duration: '4~30s · -1',
    capabilities: {
      zh: '极速全能，支持 omni_reference_task_type（auto / reference / edit / extend）与 -1 自动时长',
      en: 'Fast all-rounder; supports omni_reference_task_type (auto / reference / edit / extend) and -1 auto duration',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-6-261215',
    canonicalModelId: 'seedance-2.6',
    resolutions: '720p / 1080p / 4k',
    duration: '4~30s · -1',
    capabilities: {
      zh: '4K 高清旗舰，支持 omni_reference_task_type（auto / reference / edit / extend）与 -1 自动时长',
      en: '4K flagship; supports omni_reference_task_type (auto / reference / edit / extend) and -1 auto duration',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-5-260628',
    canonicalModelId: 'seedance-2.5',
    resolutions: '480p / 720p / 1080p / 4k',
    duration: '4~30s',
    capabilities: {
      zh: '独家支持 draft: true（480p 草稿生成）与 content[].draft_task 升级 1080p/4k；支持 omni_reference_task_type',
      en: 'Exclusive draft: true (480p preview) + content[].draft_task upgrade to 1080p/4k; supports omni_reference_task_type',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-5-flash-261115',
    canonicalModelId: 'seedance-2.5-flash',
    resolutions: '480p / 720p',
    duration: '4~30s',
    capabilities: {
      zh: '高速高性价比版，支持文生、首尾帧与多模态参考生视频',
      en: 'Fast cost-efficient tier for text-to-video, first/last frame, and multimodal reference',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-0-260128',
    canonicalModelId: 'seedance-2.0',
    resolutions: '480p / 720p / 1080p / 4k',
    duration: '4~15s',
    capabilities: {
      zh: '经典高清版（最高 4K），支持文生、首尾帧与多模态参考生视频',
      en: 'Classic HD/4K tier for text-to-video, first/last frame, and multimodal reference',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-0-fast-260128',
    canonicalModelId: 'seedance-2.0-fast',
    resolutions: '480p / 720p',
    duration: '4~15s',
    capabilities: {
      zh: '极速批量版，适合短视频高频产出与分镜验证',
      en: 'High-throughput batch tier for short videos and rapid storyboarding',
    },
  },
  {
    officialModelId: 'doubao-seedance-2-0-mini-260615',
    canonicalModelId: 'seedance-2.0-mini',
    resolutions: '480p / 720p',
    duration: '4~15s',
    capabilities: {
      zh: '轻量经济版，适合低成本联调与快速抽卡预览',
      en: 'Lightweight economy tier ideal for low-cost prototyping and previews',
    },
  },
] as const

export const SEEDANCE_MODEL_ORDER: readonly string[] =
  SEEDANCE_VOLCENGINE_MODEL_MAPPINGS.map((row) => row.canonicalModelId)

export const VOLCENGINE_SEEDANCE_OFFICIAL_IDS: readonly string[] =
  SEEDANCE_VOLCENGINE_MODEL_MAPPINGS.map((row) => row.officialModelId)

export const VOLCENGINE_SEEDANCE_MODEL_FAMILY: readonly string[] = [
  ...SEEDANCE_MODEL_ORDER,
]

export const SEEDANCE_CANONICAL_TO_OFFICIAL_MAP: Record<string, string> = Object.fromEntries(
  SEEDANCE_VOLCENGINE_MODEL_MAPPINGS.map((row) => [row.canonicalModelId, row.officialModelId])
)

const SEEDANCE_VOLCENGINE_OFFICIAL_DOC: AsyncModelDocSpec = {
  id: 'seedance-volcengine-official',
  displayName: 'Seedance 火山官方协议',
  displayNameLocalized: {
    zh: 'Seedance 火山官方协议',
    en: 'Seedance Volcengine Official Protocol',
  },
  exportFilename: 'seedance-volcengine-official-api-docs.md',
  mediaType: 'volcengine_official',
  platform: 'async_video',
  supportsIdempotency: true,
  modelFamily: [...VOLCENGINE_SEEDANCE_MODEL_FAMILY],
  routeAliases: ['volcengine', 'volcengine-official', 'ark', 'seedance-ark', 'seedance-volcengine'],
  aliases: [
    'volcengine',
    'volcengine-official',
    'ark',
    'seedance-ark',
    'seedance-volcengine',
    '官转',
    '火山',
    '火山官方协议',
    'Seedance-官转',
    ...SEEDANCE_MODEL_ORDER,
    ...VOLCENGINE_SEEDANCE_OFFICIAL_IDS,
  ],
  badge: {
    zh: '7 款 Seedance · 仅限 Seedance-官转分组 · 双协议支持',
    en: '7 Seedance Models · Seedance-官转 Groups Only · Dual Protocol',
  },
  summary: {
    zh: '面向「Seedance-官转」系列分组的原生火山官方视频生成协议文档（/api/v3/contents/generations/tasks），完整覆盖 7 款 Seedance 模型、多模态 content[] 编排、草稿升级、分页任务列表筛选与按百万 Token 实耗结算。同一 Seedance-官转 分组同时兼容统一视频协议（/v1/videos）与本火山官方协议，共享 API Key、分组定价与任务记录，可按业务 SDK 自由切换。',
    en: 'Native Volcengine Official Video Generation Protocol (/api/v3/contents/generations/tasks) for "Seedance-官转" groups, covering all 7 Seedance models, multimodal content[] payloads, draft-to-HD upgrades, paginated task list queries, and per-million-token settlement. Seedance-官转 groups support both the unified video protocol (/v1/videos) and this official protocol with the same API key, group pricing, and task history.',
  },
  highlightBanner: {
    badge: {
      zh: '仅限 Seedance-官转系列分组 · 双协议支持',
      en: 'Seedance-官转 Groups Only · Dual-Protocol Support',
    },
    title: {
      zh: '接入前必读：生效分组范围与双协议切换说明',
      en: 'Important Scope Notice: Eligible Groups & Dual-Protocol Compatibility',
    },
    points: [
      {
        zh: '本协议仅对「Seedance-官转」系列分组起作用：使用非 Seedance-官转 分组的 API Key 调用 /api/v3/contents/generations/tasks 将返回 HTTP 400 protocol_not_supported，需改用统一视频接口 POST /v1/videos。',
        en: 'Exclusive to "Seedance-官转" groups: calling /api/v3/contents/generations/tasks with a non-Seedance-官转 group key returns HTTP 400 protocol_not_supported — switch to POST /v1/videos instead.',
      },
      {
        zh: '「Seedance-官转」系列分组同时支持两种下游接口：现有统一视频协议（/v1/videos）与本火山官方协议（/api/v3/contents/generations/tasks）完全并行可用，共享同一套 API Key、分组实时定价与异步任务记录，可按客户端或 SDK 形态自由切换。',
        en: 'Dual-protocol support on "Seedance-官转" groups: both the unified video protocol (/v1/videos) and this Volcengine official protocol (/api/v3/contents/generations/tasks) work side-by-side sharing the exact same API key, live group pricing, and task records.',
      },
    ],
  },
  protocolNote: {
    zh: '【重要】本协议仅对「Seedance-官转」系列分组起作用（非 Seedance-官转 分组调用将返回 HTTP 400 protocol_not_supported，请改用统一视频接口 /v1/videos）。「Seedance-官转」系列分组同时支持两种下游接口：统一视频协议（/v1/videos）与本火山官方协议（/api/v3/contents/generations/tasks），共享同一套 API Key、分组定价与任务记录，可按业务 SDK 自由切换。支持 Idempotency-Key 幂等防重复扣费；查询单任务、列表分页与成片下载均免余额校验；异步任务不支持取消（DELETE 固定返 HTTP 405 task_cancel_not_supported）；网关不主动中断正在生成的视频任务，失败终态自动 100% 全额退还预扣额度。',
    en: '[IMPORTANT] This protocol only works on "Seedance-官转" groups (non-Seedance-官转 groups receive HTTP 400 protocol_not_supported and must use /v1/videos). "Seedance-官转" groups simultaneously support both the unified video protocol (/v1/videos) and this Volcengine official protocol (/api/v3/contents/generations/tasks), sharing one API key, group pricing, and task history. Supports Idempotency-Key; all GET queries and /content downloads bypass balance checks; DELETE returns HTTP 405 task_cancel_not_supported; the gateway never prematurely times out in-flight tasks and automatically refunds 100% on failed terminal states.',
  },
  modelMappingTable: [...SEEDANCE_VOLCENGINE_MODEL_MAPPINGS],
  modelMappingNote: {
    zh: '模型名规范：推荐使用与模型广场、GET /v1/models 一致的标准模型 ID（如 seedance-2.6）；若下游直接复用火山方舟官方 SDK 或既有代码，也可直接传入对应 doubao-seedance-* 兼容别名（如 doubao-seedance-2-6-261215），网关自动识别并映射（原生火山 SDK 零改动迁移），响应体 model 字段均返回标准模型 ID。',
    en: 'Model ID convention: standard model IDs matching Model Plaza and GET /v1/models (e.g. seedance-2.6) are recommended. If your client reuses an official Volcengine Ark SDK or existing code, you can also pass the corresponding doubao-seedance-* compatibility alias (e.g. doubao-seedance-2-6-261215) for zero-change migration — the gateway recognizes and maps it automatically, and responses always return the standard model ID.',
  },
  resolutions: ['480p', '720p', '1080p', '4k'],
  defaultResolution: '1080p',
  durationRange: '4~30s（2.0 系列 4~15s；2.6 系列支持 -1）',
  supportsAutoDuration: true,
  ratios: ['16:9', '9:16', '1:1', '21:9', '4:3', '3:4'],
  supportsAdaptiveRatio: false,
  supportsAutoRatio: false,
  supportedModes: ['t2v', 'first_frame', 'first_last_frame', 'reference', 'edit', 'extend', 'draft'],
  allowedTaskTypes: ['auto', 'reference', 'edit', 'extend'],
  supportsDraft: true,
  assetLimits: {
    notes: {
      zh: '多模态素材通过 content[] 传入（image_url / video_url / audio_url），支持公网 HTTP/HTTPS URL（推荐先经 POST /v1/media/upload-presign 直传 OSS 获取稳定 public_url）或 asset://... 素材引用；具体素材数量上限随所选 Seedance 模型版本而定。',
      en: 'Pass multimodal assets via content[] (image_url / video_url / audio_url) using public HTTP/HTTPS URLs (recommended via POST /v1/media/upload-presign) or asset://... references; exact asset count caps follow the selected Seedance model version.',
    },
  },
  billingRule: 'per_token',
  billingTitle: {
    zh: '按百万 Token 预扣与实耗结算（支持官转分组实价同步）',
    en: 'Per-Million-Token Pre-Hold & Actual Usage Settlement',
  },
  billingFormula: {
    zh: '实付费用 = (usage.total_tokens / 1,000,000) × 对应模型分辨率单价（无/含参考视频） × 分组生效倍率',
    en: 'cost = (usage.total_tokens / 1,000,000) * model_resolution_rate_per_1m_tokens * effective_group_rate',
  },
  billingDetails: [
    {
      zh: '提交任务时网关按所选模型、分辨率、请求时长及是否携带参考视频估算 Token 进行余额预扣；任务进入 succeeded 终态后，严格按响应体 usage.total_tokens 实耗执行多退少补结算。',
      en: 'At submission, the gateway pre-holds estimated balance based on model, resolution, duration, and reference video presence; upon reaching succeeded, billing is reconciled strictly against actual usage.total_tokens.',
    },
    {
      zh: '是否携带参考视频（content[].type = "video_url"）决定命中「无参考视频」或「含参考视频」单价档位；Seedance 2.5 草稿模式（draft: true，480p）与后续 draft_task 升级（1080p/4k）分别按各自任务实耗独立结算。',
      en: 'Whether a reference video (content[].type = "video_url") is supplied selects the with-video or without-video tier rate. Seedance 2.5 draft previews (480p) and draft_task upgrades (1080p/4k) are settled independently per task.',
    },
    {
      zh: '同一「Seedance-官转」分组下，通过本火山官方协议（/api/v3/contents/generations/tasks）与统一视频协议（/v1/videos）调用共享完全一致的实时报价、生效倍率与账单记录。',
      en: 'Within the same "Seedance-官转" group, calls via /api/v3/contents/generations/tasks and /v1/videos share identical live pricing, effective multipliers, and billing records.',
    },
    {
      zh: '若分组配置为按秒计费，则按实际成片秒数结算；最终计费模式与人民币单价以上方「当前可用分组与实时价格」卡片及模型广场为准。',
      en: 'If a group is configured for per-second billing, actual output seconds apply; check the live pricing card above and Model Plaza for real-time rates.',
    },
    {
      zh: '网关不主动中断正在生成的视频任务（不会提前判定超时）；任务到达 failed（失败、超时终态或审核拦截）时，预扣额度自动 100% 全额退还；单任务查询、任务列表查询与成片直下均免余额校验。',
      en: 'The gateway never proactively aborts or prematurely times out in-flight tasks; failed terminal states (failure, timeout, moderation) trigger an automatic 100% refund. Single-task polling, task list queries, and content downloads bypass balance checks.',
    },
  ],
  endpoints: [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: 'OSS 参考素材直传预签名（可选 · ≤50MB）', en: 'OSS Reference Media Presign (Optional · <=50MB)' },
      description: {
        zh: '客户端直传本地图片/视频/音频至对象存储（OSS）获取稳定公网 public_url，单文件 ≤50 MB（52,428,800 字节），零凭证暴露，随后填入 content[] 对应 URL 字段',
        en: 'Presigns a single-use direct upload (PUT/POST, <=50 MB / 52,428,800 bytes) with zero credential exposure so clients obtain a reliable public_url for content[].',
      },
    },
    {
      method: 'POST',
      path: '/api/v3/contents/generations/tasks',
      compatPaths: ['/v3/contents/generations/tasks', '/v1/contents/generations/tasks'],
      purpose: { zh: '创建火山官方视频任务（仅限 Seedance-官转分组）', en: 'Create Volcengine Video Task (Seedance-官转 Only)' },
      description: {
        zh: '接收火山官方标准 content[] 请求体创建异步视频任务；非 Seedance-官转 分组返回 HTTP 400 protocol_not_supported；推荐附带 Idempotency-Key 防重复扣费',
        en: 'Creates an async Seedance video task using the official content[] payload. Non-Seedance-官转 groups return HTTP 400 protocol_not_supported. Pass Idempotency-Key to avoid duplicate holds.',
      },
    },
    {
      method: 'GET',
      path: '/api/v3/contents/generations/tasks/{task_id}',
      compatPaths: ['/v3/contents/generations/tasks/{task_id}', '/v1/contents/generations/tasks/{task_id}'],
      purpose: { zh: '查询单个任务状态与产物（免余额校验）', en: 'Query Task Status & Output (Zero-Balance OK)' },
      description: {
        zh: '返回状态机（queued / running / succeeded / failed）、成片 content.video_url、尾帧 content.last_frame_url 与 usage.total_tokens；查询免余额校验',
        en: 'Returns status (queued / running / succeeded / failed), content.video_url, content.last_frame_url, and usage.total_tokens. Bypasses balance checks.',
      },
    },
    {
      method: 'GET',
      path: '/api/v3/contents/generations/tasks',
      compatPaths: ['/v3/contents/generations/tasks', '/v1/contents/generations/tasks'],
      purpose: { zh: '分页筛选查询任务列表（免余额校验）', en: 'List & Filter Tasks Paginated (Zero-Balance OK)' },
      description: {
        zh: '支持 page_num、page_size、filter[Status]（queued / running / succeeded / failed）、filter[Model] 筛选当前用户视频任务，返回 {items, total, page_num, page_size}；免余额校验',
        en: 'Paginated user video task list supporting page_num, page_size, filter[Status] (queued / running / succeeded / failed), and filter[Model], returning {items, total, page_num, page_size}. Bypasses balance checks.',
      },
    },
    {
      method: 'DELETE',
      path: '/api/v3/contents/generations/tasks/{task_id}',
      compatPaths: ['/v3/contents/generations/tasks/{task_id}', '/v1/contents/generations/tasks/{task_id}'],
      purpose: { zh: '取消 / 删除任务（不支持 · 固定返 405）', en: 'Cancel / Delete Task (Unsupported · HTTP 405)' },
      description: {
        zh: '本平台异步视频任务不支持取消或删除，调用固定返回 HTTP 405 task_cancel_not_supported（不会误路由或扣费）',
        en: 'Async video tasks on this platform do not support cancellation or deletion; calling DELETE always returns HTTP 405 task_cancel_not_supported.',
      },
    },
    {
      method: 'GET',
      path: '/v1/videos/{task_id}/content',
      purpose: { zh: '兼容成片直下（302 跳转 · 免余额校验）', en: 'Direct Video Download (302 Redirect · Zero-Balance OK)' },
      description: {
        zh: '任务到达 succeeded 后可直接访问本路径 302 跳转下载成片（支持 ?index=N，未就绪返 409）；跨源跟随 Location 跳转时严禁附带平台 Authorization 头',
        en: 'Redirects (302 Found) to download the completed video once status is succeeded (supports ?index=N; 409 if not ready). Never forward platform Authorization headers across cross-origin redirects.',
      },
    },
  ],
  specs: [
    {
      label: { zh: '适用分组范围', en: 'Eligible Groups' },
      value: {
        zh: '仅对「Seedance-官转」系列分组起作用（非该系列分组调用返回 HTTP 400 protocol_not_supported，需改用 /v1/videos）',
        en: 'Only active on "Seedance-官转" groups (other groups return HTTP 400 protocol_not_supported and must use /v1/videos)',
      },
    },
    {
      label: { zh: '双协议并行能力', en: 'Dual-Protocol Support' },
      value: {
        zh: '「Seedance-官转」系列分组同时支持统一视频协议（/v1/videos）与本火山官方协议（/api/v3/contents/generations/tasks），共享 API Key、实时单价与任务记录',
        en: '"Seedance-官转" groups support both unified /v1/videos and native /api/v3/contents/generations/tasks with the same API key, pricing, and task history',
      },
    },
    {
      label: { zh: '覆盖模型数量', en: 'Covered Models' },
      value: {
        zh: '7 款标准 Seedance 模型（seedance-2.6-flash / seedance-2.6 / seedance-2.5 / seedance-2.5-flash / seedance-2.0 / seedance-2.0-fast / seedance-2.0-mini），与模型广场及 GET /v1/models 一致；同时兼容直接传入 doubao-seedance-* 火山官方 ID（原生火山 SDK 零改动迁移），响应体 model 均返回标准模型 ID',
        en: '7 standard Seedance models (seedance-2.6-flash / seedance-2.6 / seedance-2.5 / seedance-2.5-flash / seedance-2.0 / seedance-2.0-fast / seedance-2.0-mini), matching Model Plaza and GET /v1/models; also accepts official doubao-seedance-* IDs for zero-change Volcengine SDK migration; responses always return standard model IDs',
      },
    },
    {
      label: { zh: '支持画幅（ratio）', en: 'Supported Ratios' },
      value: {
        zh: '16:9、9:16、1:1、21:9、4:3、3:4（不支持 adaptive / auto）',
        en: '16:9, 9:16, 1:1, 21:9, 4:3, 3:4 (adaptive / auto are NOT supported)',
      },
    },
    {
      label: { zh: '素材输入方式', en: 'Asset Input Modes' },
      value: {
        zh: 'content[] 中图片 / 视频 / 音频均支持公网 HTTP/HTTPS URL（推荐先经 /v1/media/upload-presign 直传 OSS 获取 public_url）或 asset://... 素材引用',
        en: 'Images, videos, and audio in content[] accept public HTTP/HTTPS URLs (recommended via /v1/media/upload-presign) or asset://... references',
      },
    },
    {
      label: { zh: '状态机枚举', en: 'Status Machine' },
      value: {
        zh: 'queued（排队中）→ running（生成中）→ succeeded（已完成）/ failed（失败并自动全额退款）',
        en: 'queued -> running -> succeeded / failed (100% auto-refund on failure)',
      },
    },
    {
      label: { zh: '幂等与取消策略', en: 'Idempotency & Cancel' },
      value: {
        zh: '支持 Idempotency-Key 请求头防重复扣费；不支持取消或删除任务（DELETE 固定返 HTTP 405 task_cancel_not_supported）',
        en: 'Supports Idempotency-Key header to prevent duplicate holds; task cancellation is unsupported (DELETE returns HTTP 405 task_cancel_not_supported)',
      },
    },
    {
      label: { zh: '任务超时与轮询策略', en: 'Timeout & Polling Policy' },
      value: {
        zh: '网关不主动中断正在生成的视频任务（不会提前判定超时），仅上游返回失败/超时终态时标记 failed 并 100% 自动退费；建议客户端每 5~10s 持续轮询至终态（高峰或长视频建议放宽等待窗口如 2 小时）',
        en: 'Gateway never proactively aborts or prematurely times out in-flight tasks; marks failed with 100% automatic refund only on upstream failure/timeout. Poll every 5-10s until terminal status (allow up to 2h for peak queues or long videos).',
      },
    },
  ],
  requestParams: [
    {
      name: 'model',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '目标 Seedance 模型 ID。推荐使用与模型广场、GET /v1/models 一致的标准模型名（如 seedance-2.6）；同时兼容直接传入火山官方模型 ID（如 doubao-seedance-2-6-261215），原生火山 SDK 可零改动迁移，响应体 model 字段统一返回标准模型 ID。',
        en: 'Target Seedance model ID. Standard model IDs matching Model Plaza and GET /v1/models (e.g. seedance-2.6) are recommended; official Volcengine model IDs (e.g. doubao-seedance-2-6-261215) are also accepted for zero-change Volcengine SDK migration. Responses always return the standard model ID.',
      },
    },
    {
      name: 'content',
      type: 'array',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '火山官方多模态输入数组，每项为对象，支持：① text（{type:"text", text:"..."}）；② image_url（{type:"image_url", image_url:{url}, role:"reference_image"|"first_frame"|"last_frame"}）；③ video_url（{type:"video_url", video_url:{url}, role:"reference_video"}）；④ audio_url（{type:"audio_url", audio_url:{url}, role:"reference_audio"}）；⑤ draft_task（{type:"draft_task", draft_task:{id:"amv_..."}}，仅 seedance-2.5 升级 1080p/4k 时使用）。图片/视频/音频的 url 均支持公网 HTTP/HTTPS URL 或 asset://... 素材引用。',
        en: 'Volcengine multimodal input array supporting: (1) text ({type:"text", text}); (2) image_url ({type:"image_url", image_url:{url}, role:"reference_image"|"first_frame"|"last_frame"}); (3) video_url ({type:"video_url", video_url:{url}, role:"reference_video"}); (4) audio_url ({type:"audio_url", audio_url:{url}, role:"reference_audio"}); (5) draft_task ({type:"draft_task", draft_task:{id}}, seedance-2.5 upgrade only). Media urls accept public HTTP/HTTPS URLs or asset://... references.',
      },
    },
    {
      name: 'resolution',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '输出视频分辨率（必填）。须符合所选模型支持档位（480p / 720p / 1080p / 4k，见上方 7 款模型对照表）；传入不支持的值将返回 HTTP 400 invalid_resolution。',
        en: 'Output video resolution (required). Must match the model’s supported tiers (480p / 720p / 1080p / 4k; see model table above). Unsupported values return HTTP 400 invalid_resolution.',
      },
    },
    {
      name: 'duration',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '5',
      description: {
        zh: '生成视频时长（秒）：Seedance 2.0 系列支持 4~15s，Seedance 2.5 / 2.6 系列支持 4~30s；Seedance 2.6 与 2.6-flash 额外支持 -1（自动匹配参考素材时长）。',
        en: 'Video duration in seconds: 4-15s for Seedance 2.0 series, 4-30s for Seedance 2.5 / 2.6 series; Seedance 2.6 and 2.6-flash additionally accept -1 (auto duration).',
      },
    },
    {
      name: 'ratio',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '16:9',
      description: {
        zh: '输出画幅比例，仅允许：16:9 / 9:16 / 1:1 / 21:9 / 4:3 / 3:4。注意：本协议不支持 adaptive 与 auto。',
        en: 'Output aspect ratio: 16:9 / 9:16 / 1:1 / 21:9 / 4:3 / 3:4 only. Note: adaptive and auto are NOT supported.',
      },
    },
    {
      name: 'draft',
      type: 'boolean',
      required: { zh: '可选（仅 seedance-2.5）', en: 'Optional (seedance-2.5 only)' },
      defaultValue: 'false',
      description: {
        zh: '仅 seedance-2.5（兼容别名 doubao-seedance-2-5-260628）支持。设为 true 且 resolution 传 480p 可生成低成本草稿样片；完成后可将样片 task_id 传入 content[].draft_task 升级为 1080p 或 4k 成片。',
        en: 'Supported only on seedance-2.5 (compatible alias: doubao-seedance-2-5-260628). Set true with resolution="480p" to generate a preview draft, then pass its task_id in content[].draft_task to upgrade to 1080p or 4k.',
      },
    },
    {
      name: 'omni_reference_task_type',
      type: 'string',
      required: { zh: '可选（2.5 / 2.6 / 2.6-flash）', en: 'Optional (2.5 / 2.6 / 2.6-flash)' },
      defaultValue: 'auto',
      description: {
        zh: '仅 seedance-2.5、seedance-2.6、seedance-2.6-flash 且请求携带参考视频（video_url）时生效，可选值：auto / reference / edit / extend。',
        en: 'Effective only on seedance-2.5, seedance-2.6, and seedance-2.6-flash when a reference video (video_url) is provided. Values: auto / reference / edit / extend.',
      },
    },
    {
      name: 'generate_audio',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'true',
      description: {
        zh: '是否同步生成与画面匹配的原生环境音与音效。',
        en: 'Whether to generate synchronized native audio alongside the video.',
      },
    },
    {
      name: 'watermark',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'false',
      description: {
        zh: '是否在生成视频中叠加水印。',
        en: 'Whether to overlay a watermark on the generated video.',
      },
    },
    {
      name: 'seed',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '随机种子，传入相同整数便于固定随机性、复现构图与运镜风格。',
        en: 'Random seed integer for reproducible visual composition and motion.',
      },
    },
    {
      name: 'return_last_frame',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'false',
      description: {
        zh: '设为 true 时，任务成功后会在响应体 content.last_frame_url 中一并返回成片尾帧图片链接，便于多段连续镜头首尾衔接。',
        en: 'When true, completed responses include content.last_frame_url with the final video frame image for seamless multi-shot chaining.',
      },
    },
    {
      name: 'output_format',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'mp4',
      description: {
        zh: '输出视频封装格式（默认 mp4）。',
        en: 'Output video container format (default mp4).',
      },
    },
    {
      name: 'priority',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '任务调度优先级参数，按火山官方协议定义透传。',
        en: 'Task scheduling priority parameter passed through per official Volcengine specification.',
      },
    },
    {
      name: 'execution_expires_after',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '任务排队与执行超时阈值（单位：秒），按火山官方协议透传。',
        en: 'Task queue & execution expiry threshold in seconds, passed through per official specification.',
      },
    },
    {
      name: 'tools',
      type: 'array',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '火山官方扩展工具配置数组（按协议原样透传）。',
        en: 'Optional extension tools configuration array passed through per official specification.',
      },
    },
    {
      name: 'safety_identifier',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '业务终端用户风控 / 安全审计追踪标识（原样透传）。',
        en: 'End-user safety / moderation tracking identifier passed through to upstream.',
      },
    },
  ],
  aliasNotes: [
    {
      zh: '任务列表查询 Query 参数（GET /api/v3/contents/generations/tasks）：page_num（默认 1）、page_size（默认 10）、filter[Status]（可选 queued / running / succeeded / failed）、filter[Model]（推荐传标准模型名如 seedance-2.6，亦兼容直接传 doubao-seedance-* 火山官方 ID），响应返回 { "items": [...], "total": N, "page_num": 1, "page_size": 10 }，查询免余额校验。',
      en: 'Task list query parameters (GET /api/v3/contents/generations/tasks): page_num (default 1), page_size (default 10), filter[Status] (queued / running / succeeded / failed), filter[Model] (standard model ID such as seedance-2.6 recommended; official doubao-seedance-* IDs also accepted). Returns { "items": [...], "total": N, "page_num": 1, "page_size": 10 } with zero-balance access.',
    },
    {
      zh: '素材引用说明：content[] 中的 image_url / video_url / audio_url 既支持公网可匿名访问的 HTTP/HTTPS URL（本地文件推荐先经 POST /v1/media/upload-presign 直传 OSS 拿到 public_url），也支持直接传入 asset://... 协议素材引用。',
      en: 'Asset URLs: image_url, video_url, and audio_url entries in content[] accept either publicly reachable HTTP/HTTPS URLs (use POST /v1/media/upload-presign for local files) or asset://... asset references.',
    },
  ],
  scenarios: [
    {
      id: 'volc-t2v',
      title: { zh: '1. 文生视频（Text-to-Video）', en: '1. Text-to-Video' },
      description: {
        zh: '使用火山官方协议与标准模型 ID seedance-2.6（亦兼容直接传 doubao-seedance-2-6-261215）创建 1080p 文生视频任务，开启原生音频与尾帧返回，并附带 Idempotency-Key 防重复扣费。',
        en: 'Create a 1080p text-to-video task with standard model ID seedance-2.6 (also accepts doubao-seedance-2-6-261215), native audio, last-frame output, and Idempotency-Key.',
      },
      notes: [
        {
          zh: '请确认当前 API Key 属于「Seedance-官转」系列分组；非官转分组将返回 HTTP 400 protocol_not_supported。',
          en: 'Requires a "Seedance-官转" group API key; other groups receive HTTP 400 protocol_not_supported.',
        },
      ],
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# 创建火山官方文生视频任务（仅限 Seedance-官转分组；兼容传 doubao-seedance-2-6-261215）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-volc-t2v-001" \\
  -d '{
    "model": "seedance-2.6",
    "content": [
      {
        "type": "text",
        "text": "清晨的雪山日出，金色阳光穿透云海洒在山脊上，航拍镜头缓慢向前推进，电影级光影与细腻氛围感"
      }
    ],
    "resolution": "1080p",
    "ratio": "16:9",
    "duration": 5,
    "generate_audio": true,
    "watermark": false,
    "return_last_frame": true,
    "seed": 42
  }')
TASK_ID=$(echo "$SUBMIT" | jq -r '.id')
echo "Created task: $TASK_ID (model=$(echo "$SUBMIT" | jq -r '.model'))"

# 轮询单任务状态（queued / running / succeeded / failed；查询免余额校验）
while true; do
  POLL=$(curl --fail-with-body -sS "${base}/api/v3/contents/generations/tasks/$TASK_ID" \\
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(echo "$POLL" | jq -r '.status')
  echo "status=$STATUS progress=$(echo "$POLL" | jq -r '.progress')%"
  if [ "$STATUS" = "succeeded" ]; then
    echo "Video URL: $(echo "$POLL" | jq -r '.content.video_url')"
    echo "Last Frame: $(echo "$POLL" | jq -r '.content.last_frame_url // empty')"
    echo "Total Tokens: $(echo "$POLL" | jq -r '.usage.total_tokens')"
    break
  fi
  [ "$STATUS" = "failed" ] && { echo "$POLL"; exit 1; }
  sleep 5
done`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import uuid
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

# 1) 创建火山官方文生视频任务（仅限 Seedance-官转分组；兼容传 doubao-seedance-2-6-261215）
submit = requests.post(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedance-2.6",
        "content": [
            {
                "type": "text",
                "text": "清晨的雪山日出，金色阳光穿透云海洒在山脊上，航拍镜头缓慢向前推进，电影级光影与细腻氛围感",
            }
        ],
        "resolution": "1080p",
        "ratio": "16:9",
        "duration": 5,
        "generate_audio": True,
        "watermark": False,
        "return_last_frame": True,
        "seed": 42,
    },
    timeout=60,
)
submit.raise_for_status()
created = submit.json()
task_id = created["id"]
print("Created:", task_id, "normalized model:", created["model"])

# 2) 轮询状态（queued / running / succeeded / failed；查询免余额校验）
while True:
    poll = requests.get(
        f"{BASE_URL}/api/v3/contents/generations/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    result = poll.json()
    status = result["status"]
    print(f"status={status} progress={result.get('progress', 0)}%")
    if status == "succeeded":
        print("Video URL:", result["content"]["video_url"])
        print("Last Frame URL:", result["content"].get("last_frame_url"))
        print("Total Tokens:", (result.get("usage") or {}).get("total_tokens"))
        break
    if status == "failed":
        raise RuntimeError(result.get("error"))
    time.sleep(5)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runVolcengineT2V() {
  // 1) 创建火山官方文生视频任务（仅限 Seedance-官转分组；兼容传 doubao-seedance-2-6-261215）
  const submitRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedance-2.6',
      content: [
        {
          type: 'text',
          text: '清晨的雪山日出，金色阳光穿透云海洒在山脊上，航拍镜头缓慢向前推进，电影级光影与细腻氛围感',
        },
      ],
      resolution: '1080p',
      ratio: '16:9',
      duration: 5,
      generate_audio: true,
      watermark: false,
      return_last_frame: true,
      seed: 42,
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { id: taskId, model } = await submitRes.json()
  console.log('Created:', taskId, 'normalized model:', model)

  // 2) 轮询状态（queued / running / succeeded / failed；免余额校验）
  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const result = await pollRes.json()
    if (result.status === 'succeeded') {
      console.log('Video URL:', result.content?.video_url)
      console.log('Last Frame:', result.content?.last_frame_url)
      console.log('Total Tokens:', result.usage?.total_tokens)
      return result
    }
    if (result.status === 'failed') {
      throw new Error(result.error?.message || 'Task failed')
    }
    await new Promise((r) => setTimeout(r, 5000))
  }
}

void runVolcengineT2V()`
      },
    },
    {
      id: 'volc-oss-multimodal',
      title: { zh: '2. 本地素材直传 OSS + 多模态参考生视频', en: '2. OSS Direct Upload + Multimodal Reference' },
      description: {
        zh: '先经 POST /v1/media/upload-presign 将本地参考图与参考视频直传 OSS 拿到稳定公网 public_url（也支持直接传入 asset://... 素材引用），再通过 content[] 与 omni_reference_task_type 提交多模态参考任务（2.6 支持 duration: -1）。',
        en: 'Upload local reference image/video via POST /v1/media/upload-presign (or pass asset://... references directly) and submit a multimodal reference task with omni_reference_task_type and duration: -1 on Seedance 2.6.',
      },
      notes: [
        {
          zh: 'omni_reference_task_type 仅在 seedance-2.5 / 2.6 / 2.6-flash 且携带参考视频时生效（可选 auto / reference / edit / extend）。',
          en: 'omni_reference_task_type applies only on seedance-2.5 / 2.6 / 2.6-flash when a reference video is included (auto / reference / edit / extend).',
        },
        {
          zh: '如已有平台素材库资产，可将 image_url / video_url / audio_url 中的 url 直接替换为 asset://... 引用，无需重复上传。',
          en: 'If you already have managed asset IDs, pass asset://... directly in image_url / video_url / audio_url without re-uploading.',
        },
      ],
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# Step 1: 本地参考图直传 OSS 拿到 public_url（≤ 50 MB / 52428800 字节）
IMG_PATH="./character.png"
IMG_SIZE=$(wc -c < "$IMG_PATH" | tr -d ' ')
IMG_PRESIGN=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{\\"media_type\\":\\"image\\",\\"filename\\":\\"character.png\\",\\"content_type\\":\\"image/png\\",\\"file_size\\":\${IMG_SIZE},\\"upload_mode\\":\\"put\\"}")
curl --fail-with-body -sS -X PUT "$(echo "$IMG_PRESIGN" | jq -r '.upload_url')" \\
  -H "Content-Type: image/png" \\
  -H "Content-Length: $IMG_SIZE" \\
  --data-binary "@$IMG_PATH"
IMG_PUBLIC_URL=$(echo "$IMG_PRESIGN" | jq -r '.public_url')

# Step 2: 组装火山官方 content[] 提交多模态参考（支持公网 URL 或 asset://... 素材引用）
curl --fail-with-body -sS -X POST "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-volc-multimodal-001" \\
  -d "{
    \\"model\\": \\"seedance-2.6\\",
    \\"content\\": [
      { \\"type\\": \\"text\\", \\"text\\": \\"参考人物外观与参考视频的运镜节奏，生成霓虹雨夜街头行走画面，配环境雨声\\" },
      { \\"type\\": \\"image_url\\", \\"image_url\\": { \\"url\\": \\"\${IMG_PUBLIC_URL}\\" }, \\"role\\": \\"reference_image\\" },
      { \\"type\\": \\"video_url\\", \\"video_url\\": { \\"url\\": \\"https://cdn.example.com/refs/camera-motion.mp4\\" }, \\"role\\": \\"reference_video\\" },
      { \\"type\\": \\"audio_url\\", \\"audio_url\\": { \\"url\\": \\"asset://asset-audio-demo-001\\" }, \\"role\\": \\"reference_audio\\" }
    ],
    \\"resolution\\": \\"1080p\\",
    \\"ratio\\": \\"16:9\\",
    \\"duration\\": -1,
    \\"omni_reference_task_type\\": \\"reference\\",
    \\"generate_audio\\": true,
    \\"watermark\\": false
  }"`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import uuid
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

def upload_to_oss(file_path: str, media_type: str, content_type: str) -> str:
    size = os.path.getsize(file_path)
    presign = requests.post(
        f"{BASE_URL}/v1/media/upload-presign",
        headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
        json={
            "media_type": media_type,
            "filename": os.path.basename(file_path),
            "content_type": content_type,
            "file_size": size,
            "upload_mode": "put",
        },
        timeout=30,
    )
    presign.raise_for_status()
    info = presign.json()
    with open(file_path, "rb") as fp:
        # 直传 OSS 严禁附带平台 Authorization 请求头
        up = requests.put(info["upload_url"], headers=info["headers"], data=fp, timeout=120)
        up.raise_for_status()
    return info["public_url"]

# 1) 直传本地参考图与参考视频获取稳定 public_url
ref_img_url = upload_to_oss("./character.png", "image", "image/png")
ref_vid_url = upload_to_oss("./motion.mp4", "video", "video/mp4")

# 2) 提交多模态参考任务（同时演示 audio_url 使用 asset://... 引用与 2.6 的 duration=-1）
resp = requests.post(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedance-2.6",
        "content": [
            {"type": "text", "text": "参考人物外观与参考视频的运镜节奏，生成霓虹雨夜街头行走画面，配环境雨声"},
            {"type": "image_url", "image_url": {"url": ref_img_url}, "role": "reference_image"},
            {"type": "video_url", "video_url": {"url": ref_vid_url}, "role": "reference_video"},
            {"type": "audio_url", "audio_url": {"url": "asset://asset-audio-demo-001"}, "role": "reference_audio"},
        ],
        "resolution": "1080p",
        "ratio": "16:9",
        "duration": -1,
        "omni_reference_task_type": "reference",
        "generate_audio": True,
        "watermark": False,
    },
    timeout=60,
)
resp.raise_for_status()
print("Submitted multimodal task:", resp.json())`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'

async function uploadToOss(apiKey: string, file: File, mediaType: 'image' | 'video' | 'audio') {
  const presignRes = await fetch(\`\${BASE_URL}/v1/media/upload-presign\`, {
    method: 'POST',
    headers: { Authorization: \`Bearer \${apiKey}\`, 'Content-Type': 'application/json' },
    body: JSON.stringify({
      media_type: mediaType,
      filename: file.name,
      content_type: file.type,
      file_size: file.size,
      upload_mode: 'post',
    }),
  })
  if (!presignRes.ok) throw new Error(await presignRes.text())
  const presign = await presignRes.json()
  const form = new FormData()
  for (const [k, v] of Object.entries(presign.form_fields as Record<string, string>)) {
    form.append(k, v)
  }
  form.append('file', file)
  const up = await fetch(presign.upload_url, { method: 'POST', body: form })
  if (!up.ok) throw new Error(\`OSS upload failed: \${up.status}\`)
  return presign.public_url as string
}

export async function createMultimodalVolcTask(apiKey: string, imageFile: File, videoFile: File) {
  const [imgUrl, vidUrl] = await Promise.all([
    uploadToOss(apiKey, imageFile, 'image'),
    uploadToOss(apiKey, videoFile, 'video'),
  ])

  const res = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedance-2.6',
      content: [
        { type: 'text', text: '参考人物外观与参考视频的运镜节奏，生成霓虹雨夜街头行走画面，配环境雨声' },
        { type: 'image_url', image_url: { url: imgUrl }, role: 'reference_image' },
        { type: 'video_url', video_url: { url: vidUrl }, role: 'reference_video' },
        { type: 'audio_url', audio_url: { url: 'asset://asset-audio-demo-001' }, role: 'reference_audio' },
      ],
      resolution: '1080p',
      ratio: '16:9',
      duration: -1,
      omni_reference_task_type: 'reference',
      generate_audio: true,
      watermark: false,
    }),
  })
  if (!res.ok) throw new Error(await res.text())
  return res.json()
}`
      },
    },
    {
      id: 'volc-draft-upgrade',
      title: { zh: '3. Seedance 2.5 草稿生成与 draft_task 升级 1080p/4K', en: '3. Seedance 2.5 Draft & draft_task Upgrade' },
      description: {
        zh: '仅 seedance-2.5（兼容别名 doubao-seedance-2-5-260628）支持两阶段草稿工作流：先以 draft: true + 480p 快速低成本抽卡验证构图，满意后再通过 content[].draft_task 一键升级为 1080p 或 4k 成片。',
        en: 'Two-stage workflow exclusive to seedance-2.5 (compatible alias: doubao-seedance-2-5-260628): preview cheaply with draft: true at 480p, then upgrade the winning draft to 1080p or 4k via content[].draft_task.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# Step 1: 生成 480p 低成本草稿样片（draft: true，仅 seedance-2.5 支持）
DRAFT_SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-volc-draft-step1-001" \\
  -d '{
    "model": "seedance-2.5",
    "content": [
      { "type": "text", "text": "宇航员在红色火星沙丘上缓缓抬头望向双星日落，广角电影构图" }
    ],
    "resolution": "480p",
    "ratio": "16:9",
    "duration": 5,
    "draft": true,
    "generate_audio": true
  }')
DRAFT_TASK_ID=$(echo "$DRAFT_SUBMIT" | jq -r '.id')
echo "Draft task created: $DRAFT_TASK_ID"

# 等待草稿任务到达 succeeded 后，Step 2 通过 content[].draft_task 升级 1080p（或 4k）正片
curl --fail-with-body -sS -X POST "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-volc-draft-step2-001" \\
  -d "{
    \\"model\\": \\"seedance-2.5\\",
    \\"content\\": [
      { \\"type\\": \\"draft_task\\", \\"draft_task\\": { \\"id\\": \\"\${DRAFT_TASK_ID}\\" } }
    ],
    \\"resolution\\": \\"1080p\\"
  }"`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import uuid
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

def poll_until_done(task_id: str) -> dict:
    while True:
        r = requests.get(
            f"{BASE_URL}/api/v3/contents/generations/tasks/{task_id}",
            headers={"Authorization": f"Bearer {API_KEY}"},
            timeout=30,
        )
        r.raise_for_status()
        data = r.json()
        if data["status"] == "succeeded":
            return data
        if data["status"] == "failed":
            raise RuntimeError(data.get("error"))
        time.sleep(5)

# Step 1: 生成 480p 草稿样片
draft_resp = requests.post(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedance-2.5",
        "content": [
            {"type": "text", "text": "宇航员在红色火星沙丘上缓缓抬头望向双星日落，广角电影构图"}
        ],
        "resolution": "480p",
        "ratio": "16:9",
        "duration": 5,
        "draft": True,
        "generate_audio": True,
    },
    timeout=60,
)
draft_resp.raise_for_status()
draft_task_id = draft_resp.json()["id"]
draft_done = poll_until_done(draft_task_id)
print("Draft preview URL:", draft_done["content"]["video_url"])

# Step 2: 满意后通过 content[].draft_task 升级 4k（或 1080p）正片
upgrade_resp = requests.post(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": str(uuid.uuid4()),
    },
    json={
        "model": "seedance-2.5",
        "content": [
            {"type": "draft_task", "draft_task": {"id": draft_task_id}}
        ],
        "resolution": "4k",
    },
    timeout=60,
)
upgrade_resp.raise_for_status()
final_done = poll_until_done(upgrade_resp.json()["id"])
print("Upgraded 4K URL:", final_done["content"]["video_url"])
print("Total Tokens:", (final_done.get("usage") or {}).get("total_tokens"))`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function pollTask(taskId: string) {
  while (true) {
    const res = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    if (data.status === 'succeeded') return data
    if (data.status === 'failed') throw new Error(data.error?.message || 'Task failed')
    await new Promise((r) => setTimeout(r, 5000))
  }
}

export async function runSeedance25DraftAndUpgrade() {
  // 1) 提交 480p 草稿样片（draft: true）
  const draftRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedance-2.5',
      content: [{ type: 'text', text: '宇航员在红色火星沙丘上缓缓抬头望向双星日落，广角电影构图' }],
      resolution: '480p',
      ratio: '16:9',
      duration: 5,
      draft: true,
      generate_audio: true,
    }),
  })
  if (!draftRes.ok) throw new Error(await draftRes.text())
  const { id: draftTaskId } = await draftRes.json()
  await pollTask(draftTaskId)

  // 2) 使用 content[].draft_task 升级为 1080p 或 4k 正片
  const upgradeRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': crypto.randomUUID(),
    },
    body: JSON.stringify({
      model: 'seedance-2.5',
      content: [{ type: 'draft_task', draft_task: { id: draftTaskId } }],
      resolution: '1080p',
    }),
  })
  if (!upgradeRes.ok) throw new Error(await upgradeRes.text())
  const { id: finalTaskId } = await upgradeRes.json()
  return pollTask(finalTaskId)
}`
      },
    },
    {
      id: 'volc-poll-and-list',
      title: { zh: '4. 轮询状态、任务列表分页筛选与成片直下', en: '4. Poll Status, Paginated List & Direct Download' },
      description: {
        zh: '演示单任务轮询（GET /api/v3/contents/generations/tasks/{task_id}）、按状态/模型筛选分页列表（GET /api/v3/contents/generations/tasks）以及成片 302 直下（GET /v1/videos/{task_id}/content）；三者均免余额校验。',
        en: 'Demonstrates single-task status polling, paginated task listing with filter[Status] & filter[Model], and 302 direct video download via /v1/videos/{task_id}/content (all zero-balance accessible).',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# 1) 查询单个任务详情（免余额校验）
curl --fail-with-body -sS "${base}/api/v3/contents/generations/tasks/amv_01jxyz9876543210abcdef" \\
  -H "Authorization: Bearer $API_KEY" | jq '{id, model, status, video_url: .content.video_url, total_tokens: .usage.total_tokens}'

# 2) 分页与筛选查询当前用户视频任务列表（支持 page_num / page_size / filter[Status] / filter[Model]，免余额校验）
curl --fail-with-body -sS -G "${base}/api/v3/contents/generations/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  --data-urlencode "page_num=1" \\
  --data-urlencode "page_size=10" \\
  --data-urlencode "filter[Status]=succeeded" \\
  --data-urlencode "filter[Model]=seedance-2.6" | jq '{total, page_num, page_size, count: (.items | length)}'

# 3) 兼容成片直下（302 跳转成片下载，免余额校验；跨源跳转切勿附带平台 Authorization 头）
curl --fail-with-body -sS -L "${base}/v1/videos/amv_01jxyz9876543210abcdef/content" \\
  -H "Authorization: Bearer $API_KEY" -o "./output.mp4"`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
AUTH_HEADER = {"Authorization": f"Bearer {API_KEY}"}

# 1) 分页筛选查询当前用户的 Seedance 任务列表（免余额校验）
list_resp = requests.get(
    f"{BASE_URL}/api/v3/contents/generations/tasks",
    headers=AUTH_HEADER,
    params={
        "page_num": 1,
        "page_size": 10,
        "filter[Status]": "succeeded",
        "filter[Model]": "seedance-2.6",
    },
    timeout=30,
)
list_resp.raise_for_status()
page = list_resp.json()
print(f"total={page['total']} page={page['page_num']}/{page['page_size']}")

for item in page["items"]:
    task_id = item["id"]
    # 2) 查询单个任务详情
    detail = requests.get(
        f"{BASE_URL}/api/v3/contents/generations/tasks/{task_id}",
        headers=AUTH_HEADER,
        timeout=30,
    ).json()
    print(task_id, detail["status"], (detail.get("content") or {}).get("video_url"))

    # 3) 如需经 /v1/videos/{task_id}/content 下载（302 跳转，跨源下载时不转发 Authorization）
    redir = requests.get(
        f"{BASE_URL}/v1/videos/{task_id}/content",
        headers=AUTH_HEADER,
        allow_redirects=False,
        timeout=30,
    )
    if redir.status_code in (301, 302, 303, 307, 308):
        download_url = redir.headers["Location"]
        video_bin = requests.get(download_url, timeout=120)
        video_bin.raise_for_status()
        with open(f"./{task_id}.mp4", "wb") as fp:
            fp.write(video_bin.content)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

export async function listAndInspectVolcTasks() {
  // 1) 分页与筛选查询当前用户视频任务列表（免余额校验）
  const params = new URLSearchParams({
    page_num: '1',
    page_size: '10',
    'filter[Status]': 'succeeded',
    'filter[Model]': 'seedance-2.6',
  })
  const listRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks?\${params}\`, {
    headers: { Authorization: \`Bearer \${API_KEY}\` },
  })
  if (!listRes.ok) throw new Error(await listRes.text())
  const page = await listRes.json()
  console.log('List total:', page.total, 'items:', page.items.length)

  if (page.items.length > 0) {
    const taskId: string = page.items[0].id
    // 2) 查询单任务详情（读取 content.video_url、content.last_frame_url 与 usage.total_tokens）
    const detailRes = await fetch(\`\${BASE_URL}/api/v3/contents/generations/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!detailRes.ok) throw new Error(await detailRes.text())
    const detail = await detailRes.json()
    console.log('Video URL:', detail.content?.video_url)
    console.log('Total Tokens:', detail.usage?.total_tokens)
  }
  return page
}`
      },
    },
  ],
  submitResponseTitle: {
    zh: '创建任务响应（POST /api/v3/contents/generations/tasks）',
    en: 'Create Task Response (POST /api/v3/contents/generations/tasks)',
  },
  queryResponseTitle: {
    zh: '查询完成响应（GET /api/v3/contents/generations/tasks/{task_id}）',
    en: 'Completed Task Response (GET /api/v3/contents/generations/tasks/{task_id})',
  },
  submitResponseExample: `{
  "id": "amv_01jxyz9876543210abcdef",
  "task_id": "amv_01jxyz9876543210abcdef",
  "model": "seedance-2.6",
  "status": "queued",
  "progress": 0
}`,
  queryResponseExample: `{
  "id": "amv_01jxyz9876543210abcdef",
  "task_id": "amv_01jxyz9876543210abcdef",
  "object": "video",
  "model": "seedance-2.6",
  "status": "succeeded",
  "progress": 100,
  "resolution": "1080p",
  "ratio": "16:9",
  "duration": 5,
  "seconds": 5,
  "created_at": 1766220000,
  "updated_at": 1766220068,
  "completed_at": 1766220068,
  "content": {
    "video_url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef.mp4",
    "last_frame_url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef_last.png"
  },
  "video_url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef.mp4",
  "artifacts": [
    {
      "index": 0,
      "type": "video",
      "mime_type": "video/mp4",
      "url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef.mp4"
    }
  ],
  "usage": {
    "total_tokens": 115200,
    "completion_tokens": 115200,
    "billing_rule": "per_token",
    "video_count": 1,
    "output_video_duration": 5,
    "billing_seconds": 5,
    "seconds": 5
  },
  "error": null
}`,
  responseNotes: [
    {
      zh: '响应体 model 字段均返回标准模型 ID（如 "seedance-2.6"；若请求直接传入兼容别名 doubao-seedance-2-6-261215，网关自动映射并归一化返回 "seedance-2.6"）；同时返回 id 与 task_id 两个字段，值完全一致。',
      en: 'Responses always return the standard model ID (e.g. "seedance-2.6"; if a request passes compatibility alias "doubao-seedance-2-6-261215", the gateway maps and normalizes it to "seedance-2.6"), and return both id and task_id with the same value.',
    },
    {
      zh: '任务到达 succeeded 后，成片直链位于 content.video_url（同时在顶层 video_url 与 artifacts[0].url 冗余提供）；开启 return_last_frame: true 时额外返回 content.last_frame_url；实耗 Token 位于 usage.total_tokens 与 usage.completion_tokens（billing_rule: "per_token"）。',
      en: 'Once succeeded, read the video URL from content.video_url (also mirrored at top-level video_url and artifacts[0].url), optional content.last_frame_url when return_last_frame is true, and actual token usage from usage.total_tokens / usage.completion_tokens (billing_rule: "per_token").',
    },
  ],
  extraResponseExamples: [
    {
      title: {
        zh: '任务列表分页响应（GET /api/v3/contents/generations/tasks）',
        en: 'Paginated Task List Response (GET /api/v3/contents/generations/tasks)',
      },
      description: {
        zh: '支持 page_num、page_size、filter[Status]、filter[Model] 筛选，免余额校验',
        en: 'Supports page_num, page_size, filter[Status], and filter[Model]; zero-balance accessible',
      },
      json: `{
  "items": [
    {
      "id": "amv_01jxyz9876543210abcdef",
      "task_id": "amv_01jxyz9876543210abcdef",
      "object": "video",
      "model": "seedance-2.6",
      "status": "succeeded",
      "progress": 100,
      "resolution": "1080p",
      "ratio": "16:9",
      "duration": 5,
      "seconds": 5,
      "created_at": 1766220000,
      "updated_at": 1766220068,
      "completed_at": 1766220068,
      "content": {
        "video_url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef.mp4"
      },
      "video_url": "https://cdn.example.com/async-outputs/video/amv_01jxyz9876543210abcdef.mp4",
      "usage": {
        "total_tokens": 115200,
        "completion_tokens": 115200,
        "billing_rule": "per_token",
        "video_count": 1,
        "output_video_duration": 5
      },
      "error": null
    }
  ],
  "total": 1,
  "page_num": 1,
  "page_size": 10
}`,
    },
    {
      title: {
        zh: '非官转分组调用报错响应（HTTP 400 protocol_not_supported）',
        en: 'Non-Eligible Group Error (HTTP 400 protocol_not_supported)',
      },
      description: {
        zh: '非 Seedance-官转 分组调用火山官方协议时返回，需改用 POST /v1/videos',
        en: 'Returned when a non-Seedance-官转 group calls the Volcengine official protocol; use POST /v1/videos instead',
      },
      json: `{
  "error": {
    "type": "invalid_request_error",
    "code": "protocol_not_supported",
    "message": "volcengine official protocol is only supported on Seedance-官转 groups; please use POST /v1/videos instead"
  }
}`,
    },
  ],
  statusMachine: [
    {
      status: 'queued',
      meaning: { zh: '排队中（任务已创建并完成余额预扣）', en: 'Queued (task accepted and pre-held)' },
      action: { zh: '保持每 5~10 秒轮询 GET /api/v3/contents/generations/tasks/{task_id}', en: 'Poll GET /api/v3/contents/generations/tasks/{task_id} every 5-10s' },
    },
    {
      status: 'running',
      meaning: { zh: '生成中（正在渲染视频与音轨）', en: 'Running (rendering video and audio)' },
      action: { zh: '继续轮询直至终态；网关不提前超时，高峰或长视频建议放宽等待窗口（如 2 小时）', en: 'Keep polling until terminal state; gateway does not prematurely time out (allow up to 2h for long videos)' },
    },
    {
      status: 'succeeded',
      meaning: { zh: '已完成（已按实际 usage.total_tokens 结算）', en: 'Succeeded (settled on actual usage.total_tokens)' },
      action: { zh: '读取 content.video_url、content.last_frame_url 与 usage.total_tokens，或访问 GET /v1/videos/{task_id}/content 下载成片', en: 'Read content.video_url, content.last_frame_url, and usage.total_tokens, or download via GET /v1/videos/{task_id}/content' },
    },
    {
      status: 'failed',
      meaning: { zh: '失败（生成失败、审核拦截或超时终态，预扣额度已 100% 全额退还）', en: 'Failed (generation/moderation error or upstream timeout; pre-held balance 100% refunded)' },
      action: { zh: '读取 error.code 与 error.message 排查原因后修正参数重试', en: 'Inspect error.code and error.message, fix parameters, and resubmit' },
    },
  ],
  gatewayNotices: [
    {
      title: {
        zh: '仅限「Seedance-官转」系列分组生效（HTTP 400 protocol_not_supported）',
        en: 'Exclusive to "Seedance-官转" Groups (HTTP 400 protocol_not_supported)',
      },
      detail: {
        zh: '只有所属分组为「Seedance-官转」系列分组的 API Key 才可调用 /api/v3/contents/generations/tasks（及 /v3、/v1 兼容前缀）。其他视频分组调用将直接返回 HTTP 400 protocol_not_supported，请切换至官转分组 API Key 或改用统一视频接口 POST /v1/videos。',
        en: 'Only API keys belonging to "Seedance-官转" groups may call /api/v3/contents/generations/tasks (and its /v3 or /v1 prefix aliases). All other groups receive HTTP 400 protocol_not_supported and should switch to POST /v1/videos.',
      },
    },
    {
      title: {
        zh: '「Seedance-官转」分组双协议并存，共享 Key、定价与任务记录',
        en: 'Dual-Protocol Support on "Seedance-官转" Groups',
      },
      detail: {
        zh: '「Seedance-官转」系列分组同时支持统一视频协议（/v1/videos）与本火山官方协议（/api/v3/contents/generations/tasks），两者共用同一 API Key、完全一致的分组定价与倍率，且创建的任务均可在任务列表与控制台异步任务记录中统一查询。',
        en: '"Seedance-官转" groups support both /v1/videos and /api/v3/contents/generations/tasks simultaneously using one API key, identical group pricing/multipliers, and unified task records.',
      },
    },
    VIDEO_TIMEOUT_POLLING_NOTICE,
    {
      title: {
        zh: '幂等防重复扣费（Idempotency-Key）与不可取消策略（HTTP 405）',
        en: 'Idempotency-Key & Non-Cancellable Policy (HTTP 405)',
      },
      detail: {
        zh: '强烈建议在 POST /api/v3/contents/generations/tasks 请求头中传入唯一 Idempotency-Key，网络超时重试将原样返回既有 task_id，绝不重复预扣或建单。平台异步视频任务不支持取消或删除，调用 DELETE /api/v3/contents/generations/tasks/{task_id} 固定返回 HTTP 405 task_cancel_not_supported。',
        en: 'Pass a unique Idempotency-Key header on POST /api/v3/contents/generations/tasks so network retries return the existing task_id without duplicate holds. DELETE /api/v3/contents/generations/tasks/{task_id} always returns HTTP 405 task_cancel_not_supported.',
      },
    },
    {
      title: {
        zh: '查询 / 列表 / 成片下载免余额校验与 302 跨源跳转规范',
        en: 'Zero-Balance Polling/List/Download & 302 Redirect Rule',
      },
      detail: {
        zh: '单任务查询（GET /api/v3/contents/generations/tasks/{task_id}）、任务列表分页查询（GET /api/v3/contents/generations/tasks）及成片直下（GET /v1/videos/{task_id}/content）均免余额校验，提交后余额归零仍可正常查询与下载；/content 返回 302 Found 跳转时，客户端跨源请求目标 Location 严禁携带平台 Authorization 请求头。',
        en: 'Single-task queries, paginated task lists, and /v1/videos/{task_id}/content downloads all bypass balance checks even if your balance drops to zero. Never forward platform Authorization headers across 302 redirects.',
      },
    },
  ],
  troubleshooting: [
    {
      condition: {
        zh: 'HTTP 400 protocol_not_supported（非官转分组调用）',
        en: 'HTTP 400 protocol_not_supported (Non-Eligible Group)',
      },
      cause: {
        zh: '当前 API Key 所属分组并非「Seedance-官转」系列分组，不支持直接调用火山官方协议 /api/v3/contents/generations/tasks',
        en: 'The API key’s group is not a "Seedance-官转" group and does not support /api/v3/contents/generations/tasks.',
      },
      solution: {
        zh: '切换至「Seedance-官转」系列分组对应的 API Key，或改用所有异步视频分组通用的统一视频接口 POST /v1/videos',
        en: 'Switch to an API key bound to a "Seedance-官转" group, or call the unified endpoint POST /v1/videos.',
      },
    },
    {
      condition: {
        zh: 'HTTP 400 invalid_resolution 或参数校验失败',
        en: 'HTTP 400 invalid_resolution or Parameter Validation Error',
      },
      cause: {
        zh: '缺少必填字段 resolution 或传入了该模型不支持的分辨率；ratio 传了不支持的 adaptive / auto；duration 超出模型范围；非 seedance-2.5 传了 draft / draft_task；或非 2.5/2.6 传了 omni_reference_task_type',
        en: 'Missing/unsupported resolution, unsupported ratio (adaptive/auto), out-of-range duration, draft/draft_task on non-2.5 models, or omni_reference_task_type on unsupported models.',
      },
      solution: {
        zh: '对照上方「7 款 Seedance 模型对照表」与「核心请求参数」修正 resolution、ratio（仅 16:9/9:16/1:1/21:9/4:3/3:4）与模型专属字段',
        en: 'Check the 7-model mapping table and request parameters; pass a supported resolution and an explicit ratio (16:9, 9:16, 1:1, 21:9, 4:3, or 3:4).',
      },
    },
    {
      condition: {
        zh: 'HTTP 401 / 403 鉴权失败或分组未启用目标模型',
        en: 'HTTP 401 / 403 Auth Failure or Model Not Enabled',
      },
      cause: {
        zh: 'API Key 无效、请求头缺少 Authorization: Bearer 前缀，或所属 Seedance-官转 分组未开启目标 Seedance 模型',
        en: 'Invalid API key, missing Authorization: Bearer header, or the requested Seedance model is not enabled in your group.',
      },
      solution: {
        zh: '核对 API Key 并在「模型广场」确认所属 Seedance-官转 分组已启用目标 Seedance 模型',
        en: 'Verify your API key and confirm the model is enabled in your Seedance-官转 group in Model Plaza.',
      },
    },
    {
      condition: {
        zh: 'HTTP 400 pricing_not_configured / HTTP 402 insufficient_balance',
        en: 'HTTP 400 pricing_not_configured / HTTP 402 insufficient_balance',
      },
      cause: {
        zh: '分组尚未配置对应模型/分辨率单价（400），或账户可用余额低于预扣估算额度（402）',
        en: 'Group pricing is not configured for the model/resolution (400), or available balance is below the pre-hold estimate (402).',
      },
      solution: {
        zh: '400 请联系管理员配置分组单价；402 请充值或降低分辨率/缩短时长后重试（已提交任务的 GET 查询、列表与 /content 下载均免余额校验）',
        en: 'Contact an admin for 400; top up or lower resolution/duration for 402 (GET queries, task lists, and /content downloads remain accessible at zero balance).',
      },
    },
    {
      condition: {
        zh: 'HTTP 405 task_cancel_not_supported / HTTP 409 ASYNC_MEDIA_ARTIFACT_NOT_READY',
        en: 'HTTP 405 task_cancel_not_supported / HTTP 409 ASYNC_MEDIA_ARTIFACT_NOT_READY',
      },
      cause: {
        zh: '调用 DELETE /api/v3/contents/generations/tasks/{task_id} 尝试取消/删除任务（平台不支持取消）；或在任务尚未到达 succeeded 时提前调用 /v1/videos/{task_id}/content',
        en: 'Calling DELETE to cancel/delete an async video task (unsupported), or calling /v1/videos/{task_id}/content before status reaches succeeded.',
      },
      solution: {
        zh: '异步视频任务无需也不支持取消；请轮询等待 status 变为 succeeded 后再读取 content.video_url 或访问 /v1/videos/{task_id}/content',
        en: 'Do not issue DELETE; wait until status becomes succeeded before reading content.video_url or calling /v1/videos/{task_id}/content.',
      },
    },
    {
      condition: {
        zh: '任务状态 failed 或高峰 / 长视频轮询耗时较长',
        en: 'Status failed or Long-Running Polling',
      },
      cause: {
        zh: '参考素材 URL 不可公网访问、格式不合规、触发内容审核，或高峰期/长视频生成排队耗时较长',
        en: 'Unreachable reference media URL, invalid format, content moderation rejection, or peak-hour/long-video queue latency.',
      },
      solution: {
        zh: '本地参考素材优先经 POST /v1/media/upload-presign 直传 OSS 获取稳定 public_url（或使用合规 asset:// 引用）；网关不提前超时，请按 5~10s 持续轮询至终态，若返回 failed 预扣额度已自动 100% 全额退还',
        en: 'Upload local assets via POST /v1/media/upload-presign for reliable public_url (or use valid asset:// references). Keep polling every 5-10s until terminal state; failed tasks are 100% auto-refunded.',
      },
    },
  ],
}

// ── 1 Audio Model: seed-audio-1.5 ──

const SEED_AUDIO_DOC: AsyncModelDocSpec = {
  id: 'seed-audio-1.5',
  displayName: 'Seed Audio 1.5',
  mediaType: 'audio',
  platform: 'async_audio',
  supportsIdempotency: true,
  badge: { zh: '语音合成 · 多模态配音 · 143 官方音色', en: 'TTS · Omni-Dubbing · 143 Voices' },
  summary: {
    zh: 'Seed Audio 1.5 高自然度语音合成与多模态配音模型，支持文本朗读（text-reading，143 个官方音色）与多模态视频/图/音配音（omni-dubbing），按实际输出音频时长向上取整整秒结算。',
    en: 'Seed Audio 1.5 natural TTS and multimodal dubbing model supporting text-reading (143 official voices) and omni-dubbing, billed per ceiling integer second of actual output audio.',
  },
  protocolNote: {
    zh: '异步音频专用接口：POST /v1/audio/generations（HTTP 200 数组包络）、GET /v1/audio/tasks/{task_id}（HTTP 200 {code, data} 包络，兼容 GET /v1/tasks/{task_id} 且保留同包络）、GET /v1/audio/tasks/{task_id}/content 与 POST /v1/media/upload-presign。支持 Idempotency-Key 与 callback_url（透传上游），不支持取消任务；暂未提供公开音色列表 GET API。',
    en: 'Async audio endpoints: POST /v1/audio/generations (HTTP 200 array envelope), GET /v1/audio/tasks/{task_id} (HTTP 200 {code, data} envelope; GET /v1/tasks/{task_id} keeps the same envelope), GET /v1/audio/tasks/{task_id}/content, and POST /v1/media/upload-presign. Supports Idempotency-Key and forwarded callback_url; no task cancellation and no public voice list GET API.',
  },
  resolutions: [],
  supportedModes: ['text-reading', 'omni-dubbing'],
  assetLimits: {
    maxImages: 1,
    maxVideos: 1,
    maxAudios: 6,
    notes: {
      zh: 'text-reading 禁止传任何媒体素材；omni-dubbing 支持 image_urls ≤ 1、audio_urls ≤ 6、video_urls ≤ 1，且 image_urls 与 audio_urls / video_urls 互斥',
      en: 'text-reading forbids media inputs; omni-dubbing allows image_urls <= 1, audio_urls <= 6, video_urls <= 1, and image_urls is mutually exclusive with audio_urls/video_urls.',
    },
  },
  billingRule: 'audio_ceil_sec',
  billingTitle: { zh: '按输出音频时长向上取整整秒结算（区分无/含参考视频）', en: 'Billed per ceiling output second (without vs. with reference video)' },
  billingFormula: {
    zh: '计费秒数 = ceil(实际输出音频时长秒) × 场景档位单价（无参考视频 / 含参考视频） × 分组生效倍率',
    en: 'cost = ceil(actual_output_audio_sec) * tier_price_per_sec * effective_group_rate',
  },
  billingDetails: [
    {
      zh: '无参考视频档位：text-reading 场景，或 omni-dubbing 未传 video_urls 时命中；按输出时长向上取整整秒（如 13.06s → 14s）。',
      en: 'Without video input tier: text-reading, or omni-dubbing without video_urls. Billed by ceil(output_sec), e.g., 13.06s -> 14s.',
    },
    {
      zh: '含参考视频档位：omni-dubbing 且传入 video_urls 时命中；同样按实际输出音频时长向上取整整秒结算。',
      en: 'With video input tier: omni-dubbing with video_urls, also billed by ceil(output_sec).',
    },
    {
      zh: '提交时按文本长度预估时长预扣额度，完成后按实际输出秒数多退少补；失败或超时自动 100% 全额退款。',
      en: 'Pre-held by estimated text duration and reconciled to actual output seconds on completion; 100% refunded on failure.',
    },
    {
      zh: '生成耗时通常 30~120 秒，建议每 3~5 秒轮询一次任务状态。',
      en: 'Typical generation takes 30-120s; poll every 3-5 seconds.',
    },
  ],
  endpoints: [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: 'OSS 参考素材直传预签名（≤50MB）', en: 'OSS Reference Media Upload Presign (<=50MB)' },
      description: {
        zh: '申请单次 OSS 安全直传地址（PUT/POST），将 omni-dubbing 本地参考视频/音频/图片直传获取公网 public_url 后自动带入任务；仅支持 file_size（上限 52,428,800 字节）',
        en: 'Requests a single-use OSS presigned URL (PUT/POST) to upload omni-dubbing reference media and obtain public_url (file_size only, <= 52,428,800 bytes).',
      },
    },
    {
      method: 'POST',
      path: '/v1/audio/generations',
      purpose: { zh: '创建异步音频任务（HTTP 200）', en: 'Create Async Audio Task (HTTP 200)' },
      description: {
        zh: '提交 text-reading 或 omni-dubbing 任务，返回 HTTP 200 + {"code":200,"data":[{"status":"submitted","task_id":"task_xxx"}]}；支持 Idempotency-Key；不支持取消',
        en: 'Submits text-reading or omni-dubbing task, returning HTTP 200 + {"code":200,"data":[{"status":"submitted","task_id":"task_xxx"}]}. Supports Idempotency-Key; non-cancellable.',
      },
    },
    {
      method: 'GET',
      path: '/v1/audio/tasks/{task_id}',
      compatPaths: ['/v1/tasks/{task_id}'],
      purpose: { zh: '查询音频任务状态与产物（免余额校验）', en: 'Query Audio Task Status (Zero-Balance OK)' },
      description: {
        zh: '返回 HTTP 200 + {"code":200,"data":{...}} 包络（状态 pending / processing / completed / failed，时间戳为 data.created），完成后读取 data.result.audios[0].url 与 data.usage',
        en: 'Returns HTTP 200 + {"code":200,"data":{...}} envelope (status pending / processing / completed / failed, timestamp data.created) with data.result.audios and data.usage.',
      },
    },
    {
      method: 'GET',
      path: '/v1/audio/tasks/{task_id}/content',
      purpose: { zh: '下载成品音频（支持 ?index=N）', en: 'Download Audio File (?index=N)' },
      description: {
        zh: '免余额校验；支持 ?index=N（默认 0，未就绪返 409）。直链/镜像交付返 302 Found（跨源跳转切勿携带本站 Authorization 头），代理交付返 200 二进制流',
        en: 'Zero-balance OK; supports ?index=N (default 0, 409 if not ready). Returns 302 Found (do not forward Authorization across redirects) or 200 OK binary stream.',
      },
    },
  ],
  specs: [
    {
      label: { zh: '标准模型名（model）', en: 'Canonical Model ID' },
      value: { zh: '`seed-audio-1.5`', en: '`seed-audio-1.5`' },
    },
    {
      label: { zh: '支持场景（scenario）', en: 'Supported Scenarios' },
      value: {
        zh: '`text-reading`（文本朗读）与 `omni-dubbing`（多模态配音）',
        en: '`text-reading` (TTS) and `omni-dubbing` (multimodal dubbing)',
      },
    },
    {
      label: { zh: '网关契约请求字段（确切 8 个）', en: 'Contract Request Fields (Exact 8)' },
      value: {
        zh: '仅支持 `model`、`scenario`、`prompt`、`voice_id`、`image_urls`、`audio_urls`、`video_urls`、`callback_url`；**暂未开放语速、音量、音调、情绪、音频格式、采样率等额外控制参数**',
        en: 'Exact 8 fields: `model`, `scenario`, `prompt`, `voice_id`, `image_urls`, `audio_urls`, `video_urls`, `callback_url`. **Speed, volume, pitch, emotion, format, and sample rate parameters are not exposed.**',
      },
    },
    {
      label: { zh: '文本朗读约束（text-reading）', en: 'text-reading Constraints' },
      value: {
        zh: '`voice_id` 必填（143 个官方音色任选），`prompt` ≤ 300 字符，禁止传入 image_urls / audio_urls / video_urls',
        en: '`voice_id` required (143 official voices), `prompt` <= 300 chars, no media URLs allowed.',
      },
    },
    {
      label: { zh: '多模态配音约束（omni-dubbing）', en: 'omni-dubbing Constraints' },
      value: {
        zh: '`voice_id` 可选，`prompt` ≤ 10,000 字符；image_urls ≤ 1、audio_urls ≤ 6、video_urls ≤ 1，且 image_urls 与 audio_urls / video_urls 互斥',
        en: '`voice_id` optional, `prompt` <= 10,000 chars; image_urls <= 1, audio_urls <= 6, video_urls <= 1; image_urls mutually exclusive with audio/video.',
      },
    },
    {
      label: { zh: '官方音色目录（无公开 GET API）', en: 'Official Voice Catalog (No Public GET API)' },
      value: {
        zh: `共 ${SEED_AUDIO_VOICE_COUNT} 个官方音色；**暂未提供公开的音色列表 GET API**，请直接查阅本文档文末的 143 音色目录获取 \`voice_id\``,
        en: `${SEED_AUDIO_VOICE_COUNT} official voices. **No public voice list GET API is provided**—look up \`voice_id\` directly in the 143-voice directory below.`,
      },
    },
    {
      label: { zh: '幂等 / 回调 / 取消边界', en: 'Idempotency / Callback / Cancel' },
      value: {
        zh: '支持 `Idempotency-Key`；支持 `callback_url`（校验 http/https 后透传上游，网关不主动回调）；**不支持取消任务**',
        en: 'Supports `Idempotency-Key`; `callback_url` validated (http/https) and forwarded to upstream only; **task cancellation is not supported**.',
      },
    },
    {
      label: { zh: '计费规则', en: 'Billing Rule' },
      value: {
        zh: '按实际输出音频时长向上取整整秒结算，区分「无参考视频」与「含参考视频」两档单价',
        en: 'Billed per ceiling integer second of output audio; separate tiers for without/with reference video.',
      },
    },
  ],
  requestParams: [
    {
      name: 'model',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: { zh: '固定填 seed-audio-1.5', en: 'Must be seed-audio-1.5' },
    },
    {
      name: 'scenario',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: { zh: 'text-reading（文本朗读）或 omni-dubbing（多模态配音）', en: 'text-reading or omni-dubbing' },
    },
    {
      name: 'prompt',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '朗读文本或配音指令；text-reading 最多 300 字，omni-dubbing 最多 10,000 字',
        en: 'Speech text or dubbing instruction; <=300 chars for text-reading, <=10,000 chars for omni-dubbing.',
      },
    },
    {
      name: 'voice_id',
      type: 'string',
      required: { zh: 'text-reading 必填 / omni-dubbing 可选', en: 'Required for text-reading / Optional for omni-dubbing' },
      description: {
        zh: `官方音色 ID（共 ${SEED_AUDIO_VOICE_COUNT} 个，详见下方音色列表）`,
        en: `Official voice ID (${SEED_AUDIO_VOICE_COUNT} voices listed below).`,
      },
    },
    {
      name: 'image_urls',
      type: 'string[]',
      required: { zh: '仅 omni-dubbing 可选', en: 'Optional (omni-dubbing only)' },
      description: {
        zh: '参考图片公网 URL 列表，最多 1 张；与 audio_urls、video_urls 互斥',
        en: 'Reference image URLs (max 1); mutually exclusive with audio_urls and video_urls.',
      },
    },
    {
      name: 'audio_urls',
      type: 'string[]',
      required: { zh: '仅 omni-dubbing 可选', en: 'Optional (omni-dubbing only)' },
      description: {
        zh: '参考音频公网 URL 列表，最多 6 条；与 image_urls 互斥',
        en: 'Reference audio URLs (max 6); mutually exclusive with image_urls.',
      },
    },
    {
      name: 'video_urls',
      type: 'string[]',
      required: { zh: '仅 omni-dubbing 可选', en: 'Optional (omni-dubbing only)' },
      description: {
        zh: '参考视频公网 URL 列表，最多 1 条；与 image_urls 互斥，传入后触发「含参考视频」计费档位',
        en: 'Reference video URLs (max 1); mutually exclusive with image_urls; activates with-video-input pricing tier.',
      },
    },
    {
      name: 'callback_url',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '公网 HTTP/HTTPS 回调地址；网关校验协议合法后原样转发至上游（网关自身不主动发送 Webhook 回调，请保留轮询兜底）',
        en: 'Public HTTP/HTTPS webhook URL validated and forwarded to upstream only (the gateway does not emit webhooks itself; keep polling).',
      },
    },
  ],
  aliasNotes: [
    {
      zh: '契约边界：网关仅显式定义并支持以上确切 8 个请求字段（model / scenario / prompt / voice_id / image_urls / audio_urls / video_urls / callback_url），暂未开放语速、音量、音调、情绪、音频格式或采样率等额外控制参数。',
      en: 'Contract boundary: only the 8 fields above (model, scenario, prompt, voice_id, image_urls, audio_urls, video_urls, callback_url) are supported. Speed, volume, pitch, emotion, format, and sample rate options are not available.',
    },
    {
      zh: '音色获取：平台暂未开放公开的音色列表 GET API，请直接从本文档文末的 143 个官方音色表中检索并复制 voice_id。',
      en: 'Voices lookup: no public voice list GET API is provided; search and copy voice_id directly from the 143 official voices table below.',
    },
  ],
  scenarios: [
    {
      id: 'text-reading',
      title: { zh: '1. 文本朗读（text-reading）', en: '1. Text Reading (text-reading)' },
      description: {
        zh: '指定官方 voice_id 合成高自然度语音（支持 Idempotency-Key）；prompt 限 300 字符以内，不可传入任何参考媒体。',
        en: 'Synthesize natural speech with an official voice_id and Idempotency-Key (prompt <= 300 chars; no media URLs).',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-audio-tts-001" \\
  -d '{
    "model": "seed-audio-1.5",
    "scenario": "text-reading",
    "voice_id": "6954271730848240136",
    "prompt": "大家好，欢迎体验 Seed Audio 1.5 高自然度语音合成服务。"
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
    "Idempotency-Key": "demo-audio-tts-001",
}

resp = requests.post(
    f"{BASE_URL}/v1/audio/generations",
    headers=HEADERS,
    json={
        "model": "seed-audio-1.5",
        "scenario": "text-reading",
        "voice_id": "6954271730848240136",
        "prompt": "大家好，欢迎体验 Seed Audio 1.5 高自然度语音合成服务。",
    },
    timeout=60,
)
resp.raise_for_status()
task_id = resp.json()["data"][0]["task_id"]

while True:
    poll = requests.get(
        f"{BASE_URL}/v1/audio/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    data = poll.json()["data"]
    if data["status"] == "completed":
        print("Audio URL:", data["result"]["audios"][0]["url"])
        print("Usage:", data["usage"])
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(3)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runTextReading() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/audio/generations\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-audio-tts-001',
    },
    body: JSON.stringify({
      model: 'seed-audio-1.5',
      scenario: 'text-reading',
      voice_id: '6954271730848240136',
      prompt: '大家好，欢迎体验 Seed Audio 1.5 高自然度语音合成服务。',
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const submitJson = await submitRes.json()
  const taskId: string = submitJson.data[0].task_id

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/audio/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const { data } = await pollRes.json()
    if (data.status === 'completed') {
      console.log('Audio URL:', data.result.audios[0].url, 'Usage:', data.usage)
      return data
    }
    if (data.status === 'failed') throw new Error(data.error?.message || 'Audio task failed')
    await new Promise((r) => setTimeout(r, 3000))
  }
}

void runTextReading()`
      },
    },
    {
      id: 'omni-dubbing-video',
      title: { zh: '2. 多模态视频配音（omni-dubbing）', en: '2. Multimodal Video Dubbing (omni-dubbing)' },
      description: {
        zh: '传入 video_urls（最多 1 条，推荐通过上方 OSS 预签名一体化直传获取 public_url）并可搭配 audio_urls（最多 6 条）；触发「含参考视频」计费档位。',
        en: 'Pass video_urls (<=1; obtain public_url via integrated OSS presign upload above) with optional audio_urls (<=6); activates with-video-input billing tier.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-audio-dub-001" \\
  -d '{
    "model": "seed-audio-1.5",
    "scenario": "omni-dubbing",
    "prompt": "请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。",
    "video_urls": ["https://your-cdn.example.com/scene.mp4"]
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

resp = requests.post(
    f"{BASE_URL}/v1/audio/generations",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": "demo-audio-dub-001",
    },
    json={
        "model": "seed-audio-1.5",
        "scenario": "omni-dubbing",
        "prompt": "请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。",
        "video_urls": ["https://your-cdn.example.com/scene.mp4"],
    },
    timeout=60,
)
resp.raise_for_status()
task_id = resp.json()["data"][0]["task_id"]

while True:
    poll = requests.get(
        f"{BASE_URL}/v1/audio/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    data = poll.json()["data"]
    if data["status"] == "completed":
        print("Dubbed audio URL:", data["result"]["audios"][0]["url"])
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(4)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runOmniDubbing() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/audio/generations\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-audio-dub-001',
    },
    body: JSON.stringify({
      model: 'seed-audio-1.5',
      scenario: 'omni-dubbing',
      prompt: '请根据画面节奏配一段充满张力的悬疑旁白，并在转场处加入低沉的环境音效。',
      video_urls: ['https://your-cdn.example.com/scene.mp4'],
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const taskId: string = (await submitRes.json()).data[0].task_id

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/audio/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const { data } = await pollRes.json()
    if (data.status === 'completed') return data.result.audios[0].url
    if (data.status === 'failed') throw new Error(data.error?.message || 'Dubbing failed')
    await new Promise((r) => setTimeout(r, 4000))
  }
}

void runOmniDubbing()`
      },
    },
    {
      id: 'omni-dubbing-audio',
      title: { zh: '3. 参考音频 / 图片配音（无参考视频档）', en: '3. Audio / Image Guided Dubbing (No Video Tier)' },
      description: {
        zh: '在 omni-dubbing 中传入 audio_urls（最多 6 条，不含 video_urls）或单独传 image_urls（最多 1 张，与音视频互斥），命中「无参考视频」计费档位。',
        en: 'Use audio_urls (<=6) or standalone image_urls (<=1, mutually exclusive with audio/video) under the without-video-input tier.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-audio-ref-001" \\
  -d '{
    "model": "seed-audio-1.5",
    "scenario": "omni-dubbing",
    "voice_id": "7595864320450236969",
    "prompt": "参考音频中的播客语速与温暖氛围，录制一段 20 秒的产品发布会开场白。",
    "audio_urls": ["https://your-cdn.example.com/ref-voice.mp3"]
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

resp = requests.post(
    f"{BASE_URL}/v1/audio/generations",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": "demo-audio-ref-001",
    },
    json={
        "model": "seed-audio-1.5",
        "scenario": "omni-dubbing",
        "voice_id": "7595864320450236969",
        "prompt": "参考音频中的播客语速与温暖氛围，录制一段 20 秒的产品发布会开场白。",
        "audio_urls": ["https://your-cdn.example.com/ref-voice.mp3"],
    },
    timeout=60,
)
resp.raise_for_status()
print(resp.json())`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const res = await fetch('${base}/v1/audio/generations', {
  method: 'POST',
  headers: {
    Authorization: \`Bearer \${process.env.API_KEY!}\`,
    'Content-Type': 'application/json',
    'Idempotency-Key': 'demo-audio-ref-001',
  },
  body: JSON.stringify({
    model: 'seed-audio-1.5',
    scenario: 'omni-dubbing',
    voice_id: '7595864320450236969',
    prompt: '参考音频中的播客语速与温暖氛围，录制一段 20 秒的产品发布会开场白。',
    audio_urls: ['https://your-cdn.example.com/ref-voice.mp3'],
  }),
})
console.log(await res.json())`
      },
    },
  ],
  submitResponseExample: `{
  "code": 200,
  "data": [
    {
      "status": "submitted",
      "task_id": "task_0123456789abcdef01234567"
    }
  ]
}`,
  queryResponseExample: `{
  "code": 200,
  "data": {
    "id": "task_0123456789abcdef01234567",
    "task_id": "task_0123456789abcdef01234567",
    "model": "seed-audio-1.5",
    "scenario": "text-reading",
    "status": "completed",
    "progress": 100,
    "created": 1796291637,
    "completed_at": 1796291732,
    "result": {
      "audios": [
        {
          "url": "https://cdn.example.com/audio-jobs/task_0123456789abcdef01234567/audio.mp3",
          "duration": 13.06
        }
      ]
    },
    "usage": {
      "output_audio_duration": 13.06,
      "billing_seconds": 14,
      "seconds": 14,
      "audio_count": 1
    },
    "error": null
  }
}`,
  responseNotes: [
    {
      zh: '音频响应采用专属 {code, data} 包络：提交返回 HTTP 200 且 data 为数组（data[0].status = "submitted"、data[0].task_id）；查询返回 HTTP 200 且 data 为对象（status 为 pending / processing / completed / failed）。',
      en: 'Audio uses a dedicated {code, data} envelope: submission returns HTTP 200 with a data array (data[0].status = "submitted", data[0].task_id); polling returns HTTP 200 with a data object (pending / processing / completed / failed).',
    },
    {
      zh: '字段名提醒：创建时间字段为 data.created（而非 created_at），completed_at 仅在终态完成后出现；即使通过统一查询 GET /v1/tasks/{task_id} 查询音频任务，也仍保持 {"code":200,"data":{...}} 包络。',
      en: 'Field reminder: creation timestamp is data.created (NOT created_at), and completed_at is omitted until completion. Even GET /v1/tasks/{task_id} preserves the {"code":200,"data":{...}} envelope for audio tasks.',
    },
  ],
  extraResponseExamples: [
    {
      title: { zh: '失败响应示例', en: 'Failed Response Example' },
      json: `{
  "code": 200,
  "data": {
    "id": "task_0123456789abcdef01234567",
    "task_id": "task_0123456789abcdef01234567",
    "model": "seed-audio-1.5",
    "scenario": "text-reading",
    "status": "failed",
    "progress": 100,
    "created": 1796291637,
    "error": {
      "code": "task_failed",
      "message": "任务生成失败，预扣额度已自动退还"
    }
  }
}`,
    },
  ],
  statusMachine: [
    {
      status: 'pending',
      meaning: { zh: '排队中，等待音频推理节点受理（注：提交接口返回 data[0].status 为 submitted）', en: 'Queued and waiting for audio worker (submission returns data[0].status = "submitted")' },
      action: { zh: '继续轮询（建议每 3~5 秒）', en: 'Keep polling every 3-5 seconds' },
    },
    {
      status: 'processing',
      meaning: { zh: '音频生成中或正在完成结果处理与结算（结算期间进度保持 95%）', en: 'Synthesizing or finalizing output & settlement (progress holds at 95%)' },
      action: { zh: '继续轮询直至终态', en: 'Keep polling until terminal state' },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与计费结算均已完成', en: 'Completed and settled' },
      action: { zh: '读取 data.result.audios[0].url 或 GET /v1/audio/tasks/{task_id}/content 下载', en: 'Read data.result.audios[0].url or download via GET /v1/audio/tasks/{task_id}/content' },
    },
    {
      status: 'failed',
      meaning: { zh: '生成失败或超时，预扣额度已自动全额退还', en: 'Failed or timed out; pre-hold refunded' },
      action: { zh: '检查 data.error.message 修正后重试', en: 'Inspect data.error.message and retry' },
    },
  ],
  gatewayNotices: [
    {
      title: {
        zh: '精确 8 字段契约 & 无公开音色 GET 接口',
        en: 'Exact 8-Field Contract & No Public Voice GET API',
      },
      detail: {
        zh: '网关仅契约化支持 model / scenario / prompt / voice_id / image_urls / audio_urls / video_urls / callback_url 共 8 个请求字段，未开放语速、音量、音调、情绪、采样率等参数；且未提供公开音色列表 GET 接口，请直接从本文档 143 音色表检索 voice_id。',
        en: 'Only 8 fields (model, scenario, prompt, voice_id, image_urls, audio_urls, video_urls, callback_url) are supported—no speed/volume/pitch/emotion/sample-rate params. No public GET voices API exists; use the 143-voice table below.',
      },
    },
    ...ASYNC_COMMON_BOUNDARIES,
  ],
  troubleshooting: [
    {
      condition: { zh: 'voice_id_required / prompt_too_long', en: 'voice_id_required / prompt_too_long' },
      cause: {
        zh: 'text-reading 场景未传 voice_id，或 prompt 超出字数限制（text-reading ≤ 300 字，omni-dubbing ≤ 10,000 字）',
        en: 'Missing voice_id in text-reading, or prompt exceeds 300 chars (text-reading) / 10,000 chars (omni-dubbing).',
      },
      solution: {
        zh: '从文末 143 个官方音色表中选取合法 voice_id，并控制 prompt 字符数在上限内',
        en: 'Pick a valid voice_id from the 143 official voices table and keep prompt within limits.',
      },
    },
    {
      condition: { zh: 'media_not_allowed / conflicting_media_inputs', en: 'media_not_allowed / conflicting_media_inputs' },
      cause: {
        zh: 'text-reading 传入了参考素材，或在 omni-dubbing 中同时传入了 image_urls 与 audio_urls / video_urls',
        en: 'Media URLs passed to text-reading, or image_urls combined with audio_urls/video_urls in omni-dubbing.',
      },
      solution: {
        zh: 'text-reading 仅传文本与 voice_id；omni-dubbing 中图与音/视频互斥，请分开使用',
        en: 'Remove media URLs for text-reading; do not combine image_urls with audio_urls or video_urls.',
      },
    },
    {
      condition: { zh: 'HTTP 402 余额不足 / HTTP 400 未配置定价 / HTTP 409 产物未就绪', en: 'HTTP 402 / 400 pricing_not_configured / 409 Not Ready' },
      cause: {
        zh: '余额不足返回 402；未配单价返回 400 pricing_not_configured；任务未 completed 查 /content 返回 409 ASYNC_MEDIA_ARTIFACT_NOT_READY',
        en: '402 insufficient balance, 400 pricing_not_configured, or 409 ASYNC_MEDIA_ARTIFACT_NOT_READY if calling /content before completed.',
      },
      solution: {
        zh: '提交成功后查询与下载免余额校验；请等待 data.status == "completed" 后再下载，且跨源 302 跳转勿带平台 Authorization 头',
        en: 'Polling and downloads bypass balance checks after submission; wait for data.status == "completed" and never forward Authorization across 302 redirects.',
      },
    },
    {
      condition: { zh: '素材下载失败或超出 50MB 直传限制', en: 'Asset unreachable or >50MB direct upload' },
      cause: {
        zh: '外部参考音/视频链接需要登录鉴权或公网超时，或直传文件超过 52,428,800 字节',
        en: 'Reference URL requires authentication/timed out, or direct upload exceeded 52,428,800 bytes.',
      },
      solution: {
        zh: '使用上方一体化流程调用 POST /v1/media/upload-presign（≤50MB）直传 OSS 获取稳定 public_url 后提交',
        en: 'Use the integrated POST /v1/media/upload-presign (<=50MB) flow above to upload to OSS and pass public_url.',
      },
    },
  ],
  hasVoicesTable: true,
}

// ── 2 Async Image Models: seedream-5.5 & muse-image-2.0 ──

const SEEDREAM_IMAGE_DOC: AsyncModelDocSpec = {
  id: 'seedream-5.5',
  displayName: 'Seedream 5.5',
  mediaType: 'image',
  platform: 'async_image',
  supportsIdempotency: true,
  badge: { zh: '1K/1.5K/2K · 14图融合 · 原生图层拆解', en: '1K/1.5K/2K · 14-Img Fusion · Layers' },
  summary: {
    zh: 'Seedream 5.5 专业级异步生图与图层拆解模型，支持文生图、多图融合（最多 14 张）、自定义像素尺寸（WxH，921,600~4,624,220 px）以及原生透明图层拆解（layer_max_count: 2~30）。',
    en: 'Seedream 5.5 async image generation & native layer decomposition model supporting text-to-image, up to 14 reference images, custom WxH pixel sizes (921,600-4,624,220 px), and transparent layer splitting (2-30 layers).',
  },
  protocolNote: {
    zh: '异步图片接口：POST /v1/images/tasks（返回 HTTP 202 Accepted，兼容 /v1/images/generations、/v1/images/edits）、GET /v1/images/tasks/{task_id}（HTTP 200 顶层对象，不返回 usage）、内容下载路径为 GET /v1/images/{task_id}/content（支持 ?index=N，注意不是 /v1/images/tasks/{task_id}/content），以及 POST /v1/media/upload-presign。支持 Idempotency-Key 与透传 callback_url，不支持取消任务。',
    en: 'Async image endpoints: POST /v1/images/tasks (HTTP 202 Accepted; compat /v1/images/generations, /v1/images/edits), GET /v1/images/tasks/{task_id} (HTTP 200 top-level JSON, no usage object), GET /v1/images/{task_id}/content (?index=N — NOT /v1/images/tasks/{task_id}/content), and POST /v1/media/upload-presign. Supports Idempotency-Key and forwarded callback_url; non-cancellable.',
  },
  resolutions: ['1K', '1.5K', '2K'],
  defaultResolution: '1K',
  supportedModes: ['t2i', 'i2i', 'multi_image_fusion', 'layer_decomposition'],
  supportsLayerDecomposition: true,
  assetLimits: {
    maxImages: 14,
    notes: {
      zh: '普通图生图 / 多图融合最多 14 张公网 HTTP/HTTPS 图片 URL（不支持 Base64 / data: / 内网地址）；图层拆解模式必须恰好传 1 张参考图',
      en: 'Up to 14 public HTTP/HTTPS reference images for editing/fusion (no Base64/data: or private IPs). Layer decomposition requires exactly 1 reference image.',
    },
  },
  billingRule: 'image_tier',
  billingTitle: {
    zh: '按输入参考图张数 + 输出图像素分档 / 图层拆解按每层计费',
    en: 'Billed by input reference images + output pixel tier or per layer',
  },
  billingFormula: {
    zh: '普通生图 = (参考图张数 × 参考图单价 + Σ 每张输出图对应像素档位单价) × 分组生效倍率；图层拆解 = (参考图张数 × 参考图单价 + 实际拆出图层数 × 图层拆解单价) × 分组生效倍率（未单独配置图层拆解单价时回落至像素分档）',
    en: 'Standard: (ref_image_count * ref_price + sum(output_pixel_tier_prices)) * effective_group_rate; Layer mode: (ref_image_count * ref_price + actual_layers * layer_price) * effective_group_rate (falls back to pixel tiers if layer_price is unset)',
  },
  billingDetails: [
    {
      zh: '输出像素分档（P = 宽 × 高）：P ≤ 2,601,123 px 按 1K / 1.5K 档位计费；2,601,123 < P ≤ 4,624,220 px 按 2K 档位计费。',
      en: 'Output pixel tiers (P = W * H): P <= 2,601,123 px uses 1K/1.5K tier; 2,601,123 < P <= 4,624,220 px uses 2K tier.',
    },
    {
      zh: '图层拆解计费：开启 provider_options.layer: true 时，优先按「实际拆出图层数 × 图层拆解单价（每层/张）」计费；若分组未单独配置图层拆解单价，则回落按每层真实像素分档计费。',
      en: 'Layer decomposition billing: when provider_options.layer is true, billed as actual output layer count * layer_price (per layer/image); if layer_price is not separately configured in the group, falls back to per-layer pixel tier pricing.',
    },
    {
      zh: '输入参考图按传入张数计费，文本 Prompt 免费。',
      en: 'Input reference images are billed per image; text prompt is free.',
    },
    {
      zh: '预扣与多退少补：提交时按预期张数与分辨率预扣（图层拆解按 layer_max_count 预扣，未传默认按 8 层），完成后严格按实际返回张数 / 图层数核算，多余额度自动秒退。',
      en: 'Pre-held by requested count/resolution (or layer_max_count, default 8 for layers) and reconciled to actual returned images or layers.',
    },
    {
      zh: '任务失败自动 100% 全额退款；成品链接带有效期，请完成后及时保存。',
      en: 'Failed tasks are 100% automatically refunded. Save output images promptly.',
    },
  ],
  endpoints: [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: 'OSS 参考图片直传预签名（≤50MB）', en: 'OSS Reference Image Upload Presign (<=50MB)' },
      description: {
        zh: '申请单次 OSS 安全直传地址（PUT/POST），客户端直传本地参考图获取公网 public_url 后自动传入 reference_images；仅支持 file_size（上限 52,428,800 字节）',
        en: 'Requests a single-use OSS presigned URL (PUT/POST) to upload local reference images and obtain public_url (file_size only, <= 52,428,800 bytes).',
      },
    },
    {
      method: 'POST',
      path: '/v1/images/tasks',
      compatPaths: ['/v1/images/generations', '/v1/images/edits'],
      purpose: { zh: '提交生图 / 融合 / 图层拆解任务（HTTP 202）', en: 'Create Image / Fusion / Layer Task (HTTP 202)' },
      description: {
        zh: '异步提交任务，返回 HTTP 202 Accepted 顶层对象与 task_id；支持 Idempotency-Key 与透传 callback_url；不支持取消任务',
        en: 'Submits async image task and returns HTTP 202 Accepted top-level JSON with task_id. Supports Idempotency-Key and forwarded callback_url; non-cancellable.',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/tasks/{task_id}',
      compatPaths: ['/v1/images/generations/{task_id}', '/v1/tasks/{task_id}'],
      purpose: { zh: '查询任务状态与图片 / 图层结果（免余额校验）', en: 'Query Task Status & Results (Zero-Balance OK)' },
      description: {
        zh: '返回 HTTP 200 顶层对象（status: queued/in_progress/completed/failed，含 data / images / urls 与图层元数据；当前不返回 usage 对象）',
        en: 'Returns HTTP 200 top-level JSON (queued/in_progress/completed/failed, data/images/urls, layer metadata; does NOT return a usage object).',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/{task_id}/content',
      purpose: { zh: '下载成品图片（支持 ?index=N）', en: 'Download Output Image (?index=N)' },
      description: {
        zh: '真实下载路径为 /v1/images/{task_id}/content（切勿写成 /v1/images/tasks/{task_id}/content！），免余额校验，支持 ?index=N（默认 0，未就绪返 409）；302 跨源跳转切勿附带平台 Authorization 头',
        en: 'Exact path is /v1/images/{task_id}/content (NOT /v1/images/tasks/{task_id}/content). Zero-balance OK, supports ?index=N (default 0, 409 if not ready); never forward Authorization across 302 redirects.',
      },
    },
  ],
  specs: [
    {
      label: { zh: '标准模型名（model）', en: 'Canonical Model ID' },
      value: { zh: '`seedream-5.5`', en: '`seedream-5.5`' },
    },
    {
      label: { zh: '分辨率与像素范围', en: 'Resolution & Pixel Bounds' },
      value: {
        zh: '预设 `1K`（默认）、`1.5K`、`2K`，或自定义 `WxH`（兼容 `size`）；总像素 `921,600`～`4,624,220` px（约 960×960 至 2150×2150）',
        en: 'Presets `1K` (default), `1.5K`, `2K`, or custom `WxH` (`size` alias); total pixels `921,600` to `4,624,220` px.',
      },
    },
    {
      label: { zh: '宽高比与禁用字段', en: 'Aspect Ratio & Forbidden Fields' },
      value: {
        zh: '宽高比 `1:16`～`16:1`；**禁止传入 `ratio` / `aspect_ratio`**（指定比例请直接传 `WxH`，如 `1920x1080`、`2048x1152`）',
        en: 'Aspect ratio `1:16` to `16:1`. **`ratio` / `aspect_ratio` are forbidden** — specify `WxH` in `resolution` or `size` instead.',
      },
    },
    {
      label: { zh: '多图融合参考上限', en: 'Multi-Image Fusion Limit' },
      value: {
        zh: '最多 **14** 张公网 HTTP/HTTPS 图片 URL（不支持 Base64 / `data:` / 内网地址）',
        en: 'Up to **14** public HTTP/HTTPS image URLs (no Base64 / data: or private IPs).',
      },
    },
    {
      label: { zh: '原生图层拆解', en: 'Native Layer Decomposition' },
      value: {
        zh: '`provider_options: { "layer": true, "layer_max_count": 2~30 }`；须恰好传 **1** 张参考图，`prompt` 可省略，`n` 不可 > 1；返回不透明背景 + 多个透明 PNG 前景层与坐标',
        en: '`provider_options: { "layer": true, "layer_max_count": 2-30 }`; requires exactly 1 reference image, prompt optional, n <= 1; returns opaque bg + transparent PNG foreground layers with bounding boxes.',
      },
    },
    {
      label: { zh: '单次生成张数（n）', en: 'Output Count (n)' },
      value: {
        zh: '普通模式 `1`～`16`（默认 `1`）；图层拆解模式不可 > `1`',
        en: '`1`-`16` (default `1`) in standard mode; must not exceed `1` in layer mode.',
      },
    },
    {
      label: { zh: '响应与边界说明', en: 'Response & Policy Boundaries' },
      value: {
        zh: '提交返回 `HTTP 202 Accepted`；查询 `GET /v1/images/tasks/{task_id}` **不返回 `usage` 对象**（以账单使用记录结算为准）；支持 `Idempotency-Key` 与透传 `callback_url`；**不支持取消任务**',
        en: 'Submission returns `HTTP 202 Accepted`; `GET /v1/images/tasks/{task_id}` **does not return a `usage` object** (settled in billing usage logs). Supports `Idempotency-Key` & forwarded `callback_url`; **non-cancellable**.',
      },
    },
  ],
  requestParams: [
    {
      name: 'model',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: { zh: '固定填 seedream-5.5', en: 'Must be seedream-5.5' },
    },
    {
      name: 'prompt',
      type: 'string',
      required: { zh: '普通生图必填 / 图层拆解可选', en: 'Required (standard) / Optional (layer mode)' },
      description: {
        zh: '图片生成或编辑指令；开启 provider_options.layer: true 时可省略或填写拆分重点引导',
        en: 'Generation or edit prompt; optional when provider_options.layer is true.',
      },
    },
    {
      name: 'resolution',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '1K',
      aliases: ['size'],
      description: {
        zh: '预设 1K / 1.5K / 2K 或自定义 WxH（像素 921,600~4,624,220，宽高比 1:16~16:1）；禁止传 ratio / aspect_ratio',
        en: '1K / 1.5K / 2K or WxH (921,600-4,624,220 px, aspect 1:16-16:1). Never pass ratio/aspect_ratio.',
      },
    },
    {
      name: 'reference_images',
      type: 'string[]',
      required: { zh: '图生图/图层拆解必填', en: 'Required for editing / layers' },
      aliases: ['image', 'images', 'image_urls'],
      description: {
        zh: '公网 HTTP/HTTPS 图片 URL 数组，最多 14 张；图层拆解模式必须恰好传 1 张',
        en: 'Public HTTP/HTTPS image URLs (max 14; exactly 1 for layer decomposition).',
      },
    },
    {
      name: 'n',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '1',
      description: {
        zh: '生成张数 1~16；图层拆解模式禁止 n > 1',
        en: 'Number of images (1-16); forbidden > 1 in layer mode.',
      },
    },
    {
      name: 'provider_options.layer',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['layer'],
      defaultValue: 'false',
      description: {
        zh: '设为 true 开启原生透明图层拆解模式',
        en: 'Set true to enable native transparent layer decomposition.',
      },
    },
    {
      name: 'provider_options.layer_max_count',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      aliases: ['layer_max_count'],
      description: {
        zh: 'layer: true 时可选，整数 2~30，限制最多拆出图层总数（含背景层）；省略由模型自动决定',
        en: 'Optional integer 2-30 when layer: true, capping total output layers including background.',
      },
    },
    {
      name: 'callback_url',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '公网 HTTP/HTTPS 回调地址；网关原样转发至上游（网关自身不主动发送 Webhook 回调，请保留轮询兜底）',
        en: 'Optional public HTTP/HTTPS webhook URL forwarded verbatim to upstream (the gateway does not send webhooks itself; keep polling).',
      },
    },
  ],
  scenarios: [
    {
      id: 't2i',
      title: { zh: '1. 文生图（2K / 自定义像素 WxH）', en: '1. Text-to-Image (2K / Custom WxH)' },
      description: {
        zh: '通过 resolution 指定 1K / 1.5K / 2K 或自定义像素尺寸（如 2048x1152），附带 Idempotency-Key 提交，成功返回 HTTP 202 Accepted。',
        en: 'Specify 1K/1.5K/2K or custom WxH in resolution with Idempotency-Key; returns HTTP 202 Accepted.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-seedream-t2i-001" \\
  -d '{
    "model": "seedream-5.5",
    "prompt": "极简北欧风白瓷咖啡杯放在原木桌面上，清晨柔和自然侧光，商业产品摄影质感",
    "resolution": "2K"
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
    "Idempotency-Key": "demo-seedream-t2i-001",
}

def run_seedream(payload: dict, timeout: int = 180) -> dict:
    # 提交返回 HTTP 202 Accepted
    r = requests.post(f"{BASE_URL}/v1/images/tasks", headers=HEADERS, json=payload, timeout=60)
    r.raise_for_status()
    task_id = r.json()["task_id"]
    deadline = time.time() + timeout
    while time.time() < deadline:
        q = requests.get(
            f"{BASE_URL}/v1/images/tasks/{task_id}",
            headers={"Authorization": f"Bearer {API_KEY}"},
            timeout=30,
        )
        q.raise_for_status()
        data = q.json()
        if data["status"] == "completed":
            return data
        if data["status"] == "failed":
            raise RuntimeError(data.get("error"))
        time.sleep(2)
    raise TimeoutError(task_id)

res = run_seedream({
    "model": "seedream-5.5",
    "prompt": "极简北欧风白瓷咖啡杯放在原木桌面上，清晨柔和自然侧光，商业产品摄影质感",
    "resolution": "2K",
})
print("Generated image:", res["images"][0]["url"], res["images"][0]["size"])`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runSeedreamT2I() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-seedream-t2i-001',
    },
    body: JSON.stringify({
      model: 'seedream-5.5',
      prompt: '极简北欧风白瓷咖啡杯放在原木桌面上，清晨柔和自然侧光，商业产品摄影质感',
      resolution: '2K',
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const data = await pollRes.json()
    if (data.status === 'completed') {
      console.log('Generated image:', data.images[0].url, data.images[0].size)
      return data
    }
    if (data.status === 'failed') throw new Error(data.error?.message || 'Image task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}

void runSeedreamT2I()`
      },
    },
    {
      id: 'multi-image-fusion',
      title: { zh: '2. 图生图 / 多图融合（最多 14 张）', en: '2. Image Edit & Multi-Image Fusion (up to 14)' },
      description: {
        zh: '在 reference_images 中按顺序传入 1~14 张公网图片 URL（本地图片推荐走上方一体化 OSS 直传获取 public_url；可用 /v1/images/tasks 或 /v1/images/edits）。',
        en: 'Pass 1-14 public image URLs in reference_images (upload local files via integrated OSS presign above) via /v1/images/tasks or /v1/images/edits.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/edits" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-seedream-fusion-001" \\
  -d '{
    "model": "seedream-5.5",
    "prompt": "把图 1 中的红色咖啡杯换成祖母绿冰裂纹陶瓷质感，并融合图 2 的大理石桌面纹理，保持原有构图与光影",
    "resolution": "2048x1152",
    "reference_images": [
      "https://your-cdn.example.com/source-cup.png",
      "https://your-cdn.example.com/marble-texture.png"
    ]
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

resp = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": "demo-seedream-fusion-001",
    },
    json={
        "model": "seedream-5.5",
        "prompt": "把图 1 中的红色咖啡杯换成祖母绿冰裂纹陶瓷质感，并融合图 2 的大理石桌面纹理，保持原有构图与光影",
        "resolution": "2048x1152",
        "reference_images": [
            "https://your-cdn.example.com/source-cup.png",
            "https://your-cdn.example.com/marble-texture.png",
        ],
    },
    timeout=60,
)
resp.raise_for_status()
print("Task submitted (HTTP 202):", resp.json())`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const res = await fetch('${base}/v1/images/tasks', {
  method: 'POST',
  headers: {
    Authorization: \`Bearer \${process.env.API_KEY!}\`,
    'Content-Type': 'application/json',
    'Idempotency-Key': 'demo-seedream-fusion-001',
  },
  body: JSON.stringify({
    model: 'seedream-5.5',
    prompt: '把图 1 中的红色咖啡杯换成祖母绿冰裂纹陶瓷质感，并融合图 2 的大理石桌面纹理，保持原有构图与光影',
    resolution: '2048x1152',
    reference_images: [
      'https://your-cdn.example.com/source-cup.png',
      'https://your-cdn.example.com/marble-texture.png',
    ],
  }),
})
console.log(res.status, await res.json()) // 202`
      },
    },
    {
      id: 'layer-decomposition',
      title: { zh: '3. 原生透明图层拆解（Layer Decomposition）', en: '3. Native Layer Decomposition' },
      description: {
        zh: '传入恰好 1 张参考图并启用 provider_options.layer: true（可选 layer_max_count: 2~30），自动拆分为不透明背景层 + 多个带 Alpha 通道与画布坐标的透明前景 PNG 图层。',
        en: 'Pass exactly 1 reference image with provider_options.layer: true (optional layer_max_count: 2-30) to split into opaque background + transparent PNG layers with bounding boxes.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-seedream-layer-001" \\
  -d '{
    "model": "seedream-5.5",
    "resolution": "1K",
    "reference_images": [
      "https://your-cdn.example.com/poster.png"
    ],
    "provider_options": {
      "layer": true,
      "layer_max_count": 5
    }
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
    "Idempotency-Key": "demo-seedream-layer-001",
}

submit = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers=HEADERS,
    json={
        "model": "seedream-5.5",
        "resolution": "1K",
        "reference_images": ["https://your-cdn.example.com/poster.png"],
        "provider_options": {"layer": True, "layer_max_count": 5},
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["task_id"]

while True:
    q = requests.get(
        f"{BASE_URL}/v1/images/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    q.raise_for_status()
    data = q.json()
    if data["status"] == "completed":
        for idx, img in enumerate(data["images"]):
            layer = img.get("layer", {})
            print(idx, layer.get("z_index"), layer.get("background"), layer.get("name"), img["size"], img["url"])
        # 按图层索引下载：GET /v1/images/{task_id}/content?index=0,1,2...
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(2)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runLayerDecomposition() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-seedream-layer-001',
    },
    body: JSON.stringify({
      model: 'seedream-5.5',
      resolution: '1K',
      reference_images: ['https://your-cdn.example.com/poster.png'],
      provider_options: { layer: true, layer_max_count: 5 },
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const data = await pollRes.json()
    if (data.status === 'completed') return data.images
    if (data.status === 'failed') throw new Error(data.error?.message || 'Layer task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}

void runLayerDecomposition()`
      },
    },
  ],
  submitResponseExample: `{
  "id": "task_0123456789abcdef01234567",
  "task_id": "task_0123456789abcdef01234567",
  "object": "image.generation.task",
  "model": "seedream-5.5",
  "status": "queued",
  "progress": 0
}`,
  queryResponseExample: `{
  "id": "task_0123456789abcdef01234567",
  "task_id": "task_0123456789abcdef01234567",
  "object": "image",
  "model": "seedream-5.5",
  "status": "completed",
  "progress": 100,
  "created_at": 1796671800,
  "completed_at": 1796671835,
  "data": [
    {
      "url": "https://cdn.example.com/images/task_0123456789abcdef01234567.png",
      "size": "2048x2048"
    }
  ],
  "images": [
    {
      "url": "https://cdn.example.com/images/task_0123456789abcdef01234567.png",
      "size": "2048x2048"
    }
  ],
  "urls": [
    "https://cdn.example.com/images/task_0123456789abcdef01234567.png"
  ],
  "error": null
}`,
  responseNotes: [
    {
      zh: '提交返回 HTTP 202 Accepted（非 200）；查询 GET /v1/images/tasks/{task_id} 返回 HTTP 200 OK 顶层对象，completed_at 仅在完成后返回。',
      en: 'Submission returns HTTP 202 Accepted (not 200); GET /v1/images/tasks/{task_id} returns HTTP 200 OK top-level JSON with completed_at present only after completion.',
    },
    {
      zh: '重要说明：GET /v1/images/tasks/{task_id} 当前不返回 usage 对象，请勿依赖响应中的 usage 字段；实际扣费明细按像素分档、输入参考图张数与图层拆解数在账单使用记录中结算。',
      en: 'Important: GET /v1/images/tasks/{task_id} currently does NOT return a usage object; actual charges are settled by pixel tier, input reference images, and layer count in billing usage logs.',
    },
    {
      zh: '内容下载路径纠偏：请使用 GET /v1/images/{task_id}/content?index=N 下载成品图，后端未注册 /v1/images/tasks/{task_id}/content。',
      en: 'Content path reminder: download artifacts via GET /v1/images/{task_id}/content?index=N (NOT /v1/images/tasks/{task_id}/content).',
    },
  ],
  extraResponseExamples: [
    {
      title: { zh: '图层拆解完成响应示例', en: 'Layer Decomposition Completed Response' },
      description: {
        zh: 'images 与 data 按 z_index 从底到顶返回不透明底图与全部透明前景 PNG 图层及其画布坐标（同样不返回 usage）。',
        en: 'images and data return opaque background and transparent foreground PNG layers ordered by z_index with bounding boxes (no usage object).',
      },
      json: `{
  "id": "task_0123456789abcdef01234568",
  "task_id": "task_0123456789abcdef01234568",
  "object": "image",
  "model": "seedream-5.5",
  "status": "completed",
  "progress": 100,
  "created_at": 1796671800,
  "completed_at": 1796671848,
  "images": [
    {
      "url": "https://cdn.example.com/layers/layer-0-bg.png",
      "size": "1366x768",
      "layer": {
        "z_index": 0,
        "background": "opaque"
      }
    },
    {
      "url": "https://cdn.example.com/layers/layer-1-mug.png",
      "size": "1124x933",
      "layer": {
        "z_index": 1,
        "background": "transparent",
        "name": "Emerald green ceramic coffee mug",
        "bounding_box": {
          "absolute": [191, 138, 841, 679],
          "normalized": [140, 180, 616, 884]
        }
      }
    }
  ],
  "data": [
    {
      "url": "https://cdn.example.com/layers/layer-0-bg.png",
      "size": "1366x768",
      "layer": {
        "z_index": 0,
        "background": "opaque"
      }
    },
    {
      "url": "https://cdn.example.com/layers/layer-1-mug.png",
      "size": "1124x933",
      "layer": {
        "z_index": 1,
        "background": "transparent",
        "name": "Emerald green ceramic coffee mug",
        "bounding_box": {
          "absolute": [191, 138, 841, 679],
          "normalized": [140, 180, 616, 884]
        }
      }
    }
  ],
  "urls": [
    "https://cdn.example.com/layers/layer-0-bg.png",
    "https://cdn.example.com/layers/layer-1-mug.png"
  ],
  "error": null
}`,
    },
  ],
  layerMetadataFields: [
    {
      field: 'images[].url',
      type: 'string',
      description: { zh: '当前图层独立图片直链（前景层为透明背景 PNG）', en: 'Direct URL for this layer (transparent PNG for foregrounds)' },
    },
    {
      field: 'images[].size',
      type: 'string',
      description: {
        zh: '当前图层真实像素尺寸（WxH）；若分组未单独配置图层拆解单价，则回落按每层真实像素分档核算',
        en: 'Actual layer pixel dimensions (WxH); used as pixel-tier fallback if layer_price is not configured',
      },
    },
    {
      field: 'images[].layer.z_index',
      type: 'integer',
      description: { zh: '叠放层级，0 为最底层背景，数值越大越靠前', en: 'Stacking order; 0 is bottom background, higher values sit on top' },
    },
    {
      field: 'images[].layer.background',
      type: 'string',
      description: { zh: 'opaque（不透明底图）或 transparent（透明前景层）', en: 'opaque (background) or transparent (foreground layer)' },
    },
    {
      field: 'images[].layer.name',
      type: 'string',
      description: { zh: '模型识别的主体名称（背景层可能为空）', en: 'Detected subject label (may be omitted for background)' },
    },
    {
      field: 'images[].layer.bounding_box.absolute',
      type: 'integer[4]',
      description: { zh: '图层在原画布上的绝对像素坐标 [x1, y1, x2, y2]', en: 'Absolute pixel bounding box [x1, y1, x2, y2] on canvas' },
    },
    {
      field: 'images[].layer.bounding_box.normalized',
      type: 'integer[4]',
      description: { zh: '归一化坐标 [x1, y1, x2, y2]（范围 0~1000），便于跨分辨率贴回', en: 'Normalized coordinates [x1, y1, x2, y2] in 0-1000 range' },
    },
  ],
  statusMachine: [
    {
      status: 'queued',
      meaning: { zh: '任务已入队等待调度（提交接口返回 HTTP 202 Accepted）', en: 'Queued and waiting (submission returns HTTP 202 Accepted)' },
      action: { zh: '建议每 2~5 秒轮询一次', en: 'Poll every 2-5 seconds' },
    },
    {
      status: 'in_progress',
      meaning: { zh: '图片生成 / 图层拆解处理中', en: 'Generating image or decomposing layers' },
      action: { zh: '继续轮询直至终态', en: 'Continue polling until completion' },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与按实际像素结算全部完成（响应不返回 usage 对象）', en: 'Completed and settled (no usage object in query response)' },
      action: { zh: '读取 images[] / urls[]，或调用 GET /v1/images/{task_id}/content?index=N 下载', en: 'Read images[] / urls[] or download via GET /v1/images/{task_id}/content?index=N' },
    },
    {
      status: 'failed',
      meaning: { zh: '任务失败，预扣额度自动 100% 退还', en: 'Failed; pre-hold automatically 100% refunded' },
      action: { zh: '根据 error.code / error.message 修正后重试', en: 'Inspect error.code / error.message and retry' },
    },
  ],
  gatewayNotices: [
    {
      title: {
        zh: '下载路径与无 usage 字段说明',
        en: 'Exact /content Path & No usage Object in Query',
      },
      detail: {
        zh: '成品下载路径固定为 GET /v1/images/{task_id}/content?index=N（切勿写成 /v1/images/tasks/{task_id}/content）；查询 GET /v1/images/tasks/{task_id} 当前不返回 usage 对象，实际扣费明细按像素档位 / 参考图张数 / 图层数在账单使用记录中结算。',
        en: 'Always download via GET /v1/images/{task_id}/content?index=N (NOT /v1/images/tasks/{task_id}/content). GET /v1/images/tasks/{task_id} does not return a usage object; billing is recorded in usage logs.',
      },
    },
    ...ASYNC_COMMON_BOUNDARIES,
  ],
  troubleshooting: [
    {
      condition: { zh: 'ratio_not_supported', en: 'ratio_not_supported' },
      cause: { zh: '请求中携带了 ratio 或 aspect_ratio 字段', en: 'Request included ratio or aspect_ratio' },
      solution: {
        zh: '移除 ratio / aspect_ratio，改用 resolution: "1920x1080" 等 WxH 格式指定比例',
        en: 'Remove ratio/aspect_ratio and specify WxH in resolution (e.g. "1920x1080").',
      },
    },
    {
      condition: { zh: 'resolution_out_of_range / aspect_ratio_out_of_range', en: 'resolution_out_of_range / aspect_ratio_out_of_range' },
      cause: {
        zh: '像素总数超出 [921,600, 4,624,220] px 范围，或宽高比超出 1:16~16:1',
        en: 'Total pixels outside [921,600, 4,624,220] px or aspect ratio beyond 1:16-16:1.',
      },
      solution: {
        zh: '使用预设 1K / 1.5K / 2K，或调整 WxH 使宽×高在允许区间内（最高约 2150×2150）',
        en: 'Use 1K / 1.5K / 2K or adjust WxH within bounds.',
      },
    },
    {
      condition: { zh: 'invalid_layer_reference_images / layer_forbids_multiple_n', en: 'invalid_layer_reference_images / layer_forbids_multiple_n' },
      cause: {
        zh: '图层拆解时参考图数量不等于 1，或同时传入了 n > 1 / layer_max_count 超出 2~30',
        en: 'Layer decomposition did not receive exactly 1 reference image, passed n > 1, or layer_max_count outside 2-30.',
      },
      solution: {
        zh: '图层拆解时 reference_images 仅保留 1 张公网图片，移除 n 或设为 1，layer_max_count 控制在 2~30',
        en: 'Provide exactly 1 public reference image, keep n <= 1, and keep layer_max_count within 2-30.',
      },
    },
    {
      condition: { zh: 'HTTP 404 下载路径错误 / HTTP 409 产物未就绪', en: 'HTTP 404 Wrong Download Path / HTTP 409 Artifact Not Ready' },
      cause: {
        zh: '请求了不存在的 /v1/images/tasks/{task_id}/content 或 ?index 越界（404），或任务未 completed 前请求下载（409）',
        en: 'Called non-existent /v1/images/tasks/{task_id}/content or out-of-range ?index (404), or called /content before completed (409).',
      },
      solution: {
        zh: '确认使用 GET /v1/images/{task_id}/content?index=0，且在 status == "completed" 后调用，跨源 302 跳转切勿带平台 Authorization 头',
        en: 'Use GET /v1/images/{task_id}/content?index=0 after status == "completed"; never forward Authorization across 302 redirects.',
      },
    },
    {
      condition: { zh: 'invalid_reference_image_url', en: 'invalid_reference_image_url' },
      cause: { zh: '参考图传入了 Base64 / data: URI 或不可公网访问的内网链接', en: 'Reference image used Base64/data: URI or non-public URL' },
      solution: {
        zh: '使用上方一体化流程调用 POST /v1/media/upload-presign（≤50MB）直传 OSS 获取公网 public_url 再提交',
        en: 'Use the integrated POST /v1/media/upload-presign (<=50MB) flow above to upload to OSS and pass public_url.',
      },
    },
  ],
}

const MUSE_IMAGE_DOC: AsyncModelDocSpec = {
  id: 'muse-image-2.0',
  displayName: 'Muse Image 2.0',
  mediaType: 'image',
  platform: 'async_image',
  supportsIdempotency: true,
  aliases: ['muse-image-2', 'museimage-2.0', 'museimage-2', 'muse_image_2.0', 'muse_image_2'],
  badge: { zh: '原生 2K · 20 参考图 · 按张计费', en: 'Native 2K · 20 Ref Images · Per Image' },
  summary: {
    zh: 'Muse Image 2.0 异步图像生成与多参考图编辑模型，严格复用统一 /v1/images/tasks 异步图片协议（兼容 /v1/images/generations 与 /v1/images/edits）。原生最高 2K 级画质直出（不做超分/抠图），支持文生图与最多 20 张参考图融合编辑、7 种标准画幅、1~4 张批量生成、output_format / negative_prompt / seed 控制，按实际生成张数计费，不支持图层拆解与内置画风预设。',
    en: 'Muse Image 2.0 async image generation and multi-reference editing model using the unified /v1/images/tasks protocol (also compatible with /v1/images/generations and /v1/images/edits). Delivers native up-to-2K output directly (no upscaling/cutout), supports text-to-image and up to 20 reference images, 7 standard aspect ratios, n=1-4 batch outputs, output_format / negative_prompt / seed controls, and flat per-image billing (no layer decomposition or built-in style presets).',
  },
  protocolNote: {
    zh: '统一异步图片协议：POST /v1/images/tasks（返回 HTTP 202 Accepted，兼容 POST /v1/images/generations、POST /v1/images/edits）、GET /v1/images/tasks/{task_id}（HTTP 200 顶层对象，不返回 usage；兼容 GET /v1/tasks/{task_id}）、内容下载路径为 GET /v1/images/{task_id}/content?index=N（注意不是 /v1/images/tasks/{task_id}/content），以及 POST /v1/media/upload-presign。支持 Idempotency-Key 与透传 callback_url，不支持取消任务。',
    en: 'Unified async image protocol: POST /v1/images/tasks (HTTP 202 Accepted; compat POST /v1/images/generations, POST /v1/images/edits), GET /v1/images/tasks/{task_id} (HTTP 200 top-level JSON, no usage object; compat GET /v1/tasks/{task_id}), GET /v1/images/{task_id}/content?index=N (NOT /v1/images/tasks/{task_id}/content), and POST /v1/media/upload-presign. Supports Idempotency-Key and forwarded callback_url; non-cancellable.',
  },
  resolutions: ['2K'],
  ratios: ['1:1', '16:9', '9:16', '4:3', '3:4', '3:2', '2:3'],
  supportedModes: ['t2i', 'i2i', 'multi_image_edit', 'batch_generation'],
  supportsLayerDecomposition: false,
  assetLimits: {
    maxImages: 20,
    notes: {
      zh: '支持最多 20 张公网 HTTP/HTTPS 参考图片 URL（不支持 Base64 / data: / 内网地址）；本地参考图推荐通过上方 POST /v1/media/upload-presign 一体化直传获取 public_url',
      en: 'Up to 20 public HTTP/HTTPS reference image URLs (no Base64/data: or private IPs). Upload local files via POST /v1/media/upload-presign above to obtain public_url.',
    },
  },
  billingRule: 'image_per_image',
  billingTitle: {
    zh: '按实际生成张数计费（原生最高 2K 直出，可选参考图加价）',
    en: 'Flat Per-Image Billing (Native up to 2K, optional reference image fee)',
  },
  billingFormula: {
    zh: '实付费用 = (实际生成张数 × 按张单价 + 参考图张数 × 参考图单价) × 分组生效倍率（参考图单价默认 ¥0，即免参考图加价）',
    en: 'Effective Cost = (actual_output_images * per_image_price + ref_image_count * ref_image_price) * effective_group_rate (ref_image_price defaults to 0 / free)',
  },
  billingDetails: [
    {
      zh: '按张计费：不区分 1K/2K 像素档位，原生最高 2K 级画质直出，按实际生成图片张数乘以分组配置的按张单价（default_price）及分组生效倍率结算。',
      en: 'Flat per-image billing: no 1K/2K pixel tiers—native up-to-2K output is billed by actual generated image count multiplied by group per-image price and effective rate.',
    },
    {
      zh: '参考图单价可选（默认 0 元免费）；若分组未单独设置参考图加价，传入 1~20 张参考图不额外收费。',
      en: 'Reference image surcharge is optional and defaults to 0 (free); passing 1-20 reference images incurs no extra fee unless configured on the group.',
    },
    {
      zh: '预扣与多退少补：提交时按请求张数 n（1~4，默认 1）预扣，任务完成后按实际返回成图张数精准核算，多余额度自动秒退。',
      en: 'Pre-held by requested n (1-4, default 1) and reconciled to the actual returned image count on completion with automatic instant refund of any excess hold.',
    },
    {
      zh: '任务失败自动 100% 全额退费；成品链接带有效期，请完成后及时保存或通过 GET /v1/images/{task_id}/content?index=N 下载。',
      en: 'Failed tasks are 100% automatically refunded. Save output images promptly or download via GET /v1/images/{task_id}/content?index=N.',
    },
  ],
  endpoints: [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: 'OSS 参考图片直传预签名（≤50MB）', en: 'OSS Reference Image Upload Presign (<=50MB)' },
      description: {
        zh: '申请单次 OSS 安全直传地址（PUT/POST），客户端直传本地参考图获取公网 public_url 后自动传入 reference_images；仅支持 file_size（上限 52,428,800 字节）',
        en: 'Requests a single-use OSS presigned URL (PUT/POST) to upload local reference images and obtain public_url (file_size only, <= 52,428,800 bytes).',
      },
    },
    {
      method: 'POST',
      path: '/v1/images/tasks',
      compatPaths: ['/v1/images/generations', '/v1/images/edits'],
      purpose: { zh: '提交异步生图 / 多参考图编辑任务（HTTP 202）', en: 'Create Async Image / Multi-Ref Edit Task (HTTP 202)' },
      description: {
        zh: '异步提交 muse-image-2.0 任务，返回 HTTP 202 Accepted 顶层对象与 task_id；支持 Idempotency-Key 与透传 callback_url；不支持取消任务',
        en: 'Submits async muse-image-2.0 task and returns HTTP 202 Accepted top-level JSON with task_id. Supports Idempotency-Key and forwarded callback_url; non-cancellable.',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/tasks/{task_id}',
      compatPaths: ['/v1/images/generations/{task_id}', '/v1/tasks/{task_id}'],
      purpose: { zh: '查询任务状态与成图结果（免余额校验）', en: 'Query Task Status & Image Results (Zero-Balance OK)' },
      description: {
        zh: '返回 HTTP 200 顶层对象（status: queued/in_progress/completed/failed，含 data / images / urls；当前不返回 usage 对象）',
        en: 'Returns HTTP 200 top-level JSON (queued/in_progress/completed/failed, data/images/urls; does NOT return a usage object).',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/{task_id}/content',
      purpose: { zh: '下载成品图片（支持 ?index=N）', en: 'Download Output Image (?index=N)' },
      description: {
        zh: '真实下载路径为 /v1/images/{task_id}/content（切勿写成 /v1/images/tasks/{task_id}/content！），免余额校验，支持 ?index=0..n-1（默认 0，未就绪返 409）；302 跨源跳转切勿附带平台 Authorization 头',
        en: 'Exact path is /v1/images/{task_id}/content (NOT /v1/images/tasks/{task_id}/content). Zero-balance OK, supports ?index=0..n-1 (default 0, 409 if not ready); never forward Authorization across 302 redirects.',
      },
    },
  ],
  specs: [
    {
      label: { zh: '标准模型名（model）', en: 'Canonical Model ID' },
      value: {
        zh: '`muse-image-2.0`（传入别名 `muse-image-2` 自动归一化为 `muse-image-2.0`）',
        en: '`muse-image-2.0` (alias `muse-image-2` auto-normalizes to `muse-image-2.0`)',
      },
    },
    {
      label: { zh: '原生画质与处理范围', en: 'Native Quality & Scope' },
      value: {
        zh: '原生最高 **2K** 级画质直出；不做超分/抠图，不使用内置画风预设，不支持图层拆解（`layer`）',
        en: 'Native up-to-**2K** direct output; no upscaling/cutout, no built-in style presets, no layer decomposition (`layer`).',
      },
    },
    {
      label: { zh: '支持画幅比例（7 种）', en: 'Supported Aspect Ratios (7)' },
      value: {
        zh: '`1:1`（默认）、`16:9`、`9:16`、`4:3`、`3:4`、`3:2`、`2:3`（支持通过 `aspect_ratio`、`ratio` 或 `size` 传入）',
        en: '`1:1` (default), `16:9`, `9:16`, `4:3`, `3:4`, `3:2`, `2:3` (accepted via `aspect_ratio`, `ratio`, or `size`).',
      },
    },
    {
      label: { zh: '参考图编辑上限', en: 'Reference Image Limit' },
      value: {
        zh: '最多 **20** 张公网 HTTP/HTTPS 图片 URL（不支持 Base64 / `data:` / 内网地址）',
        en: 'Up to **20** public HTTP/HTTPS image URLs (no Base64 / data: or private IPs).',
      },
    },
    {
      label: { zh: '单次生成张数（n）', en: 'Output Count (n)' },
      value: {
        zh: '`1`～`4`（默认 `1`），生成多张时可通过 `GET /v1/images/{task_id}/content?index=0..n-1` 逐张下载',
        en: '`1`-`4` (default `1`); download each image via `GET /v1/images/{task_id}/content?index=0..n-1`.',
      },
    },
    {
      label: { zh: '输出格式与控制参数', en: 'Output Format & Controls' },
      value: {
        zh: '`output_format` 可选 `png` / `jpeg` / `webp`；支持 `negative_prompt` 与 `seed` 随机种子',
        en: 'Optional `output_format`: `png` / `jpeg` / `webp`; supports `negative_prompt` and `seed`.',
      },
    },
    {
      label: { zh: '响应与边界说明', en: 'Response & Policy Boundaries' },
      value: {
        zh: '提交返回 `HTTP 202 Accepted`；查询 `GET /v1/images/tasks/{task_id}` **不返回 `usage` 对象**（以账单使用记录按张结算为准）；支持 `Idempotency-Key` 与透传 `callback_url`；**不支持取消任务**',
        en: 'Submission returns `HTTP 202 Accepted`; `GET /v1/images/tasks/{task_id}` **does not return a `usage` object** (settled per image in billing usage logs). Supports `Idempotency-Key` & forwarded `callback_url`; **non-cancellable**.',
      },
    },
  ],
  requestParams: [
    {
      name: 'model',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '填 muse-image-2.0（兼容别名 muse-image-2）',
        en: 'Use muse-image-2.0 (alias muse-image-2 also accepted)',
      },
    },
    {
      name: 'prompt',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '图片生成或基于多张参考图的编辑描述提示词',
        en: 'Text prompt describing image generation or reference-based edits.',
      },
    },
    {
      name: 'aspect_ratio',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '1:1',
      aliases: ['ratio', 'size'],
      description: {
        zh: '输出画幅比例，仅支持 7 种标准比例：1:1、16:9、9:16、4:3、3:4、3:2、2:3',
        en: 'Output aspect ratio; 7 supported values: 1:1, 16:9, 9:16, 4:3, 3:4, 3:2, 2:3.',
      },
    },
    {
      name: 'reference_images',
      type: 'string[]',
      required: { zh: '图生图/多图编辑必填', en: 'Required for editing' },
      aliases: ['image', 'images', 'image_urls'],
      description: {
        zh: '公网 HTTP/HTTPS 图片 URL 数组，最多 20 张（本地图片请先通过 POST /v1/media/upload-presign 直传获取 public_url）',
        en: 'Public HTTP/HTTPS image URLs (up to 20; upload local files via POST /v1/media/upload-presign first).',
      },
    },
    {
      name: 'n',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '1',
      description: {
        zh: '单次生成图片张数，范围 1~4（默认 1）',
        en: 'Number of generated images per request, range 1-4 (default 1).',
      },
    },
    {
      name: 'output_format',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '输出图片编码格式，可选 png / jpeg / webp',
        en: 'Optional output image format: png, jpeg, or webp.',
      },
    },
    {
      name: 'negative_prompt',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '负向提示词，描述希望画面避免出现的元素或瑕疵',
        en: 'Negative prompt describing elements or artifacts to avoid.',
      },
    },
    {
      name: 'seed',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '随机种子整数，用于复现相近的画面构图与风格',
        en: 'Optional integer random seed for reproducible outputs.',
      },
    },
    {
      name: 'callback_url',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '公网 HTTP/HTTPS 回调地址；网关原样转发至上游（网关自身不主动发送 Webhook 回调，请保留轮询兜底）',
        en: 'Optional public HTTP/HTTPS webhook URL forwarded verbatim to upstream (the gateway does not send webhooks itself; keep polling).',
      },
    },
  ],
  aliasNotes: [
    {
      zh: '画幅字段兼容：aspect_ratio、ratio、size 三者等价，均支持 1:1 / 16:9 / 9:16 / 4:3 / 3:4 / 3:2 / 2:3 七种比例。',
      en: 'Aspect ratio aliases: aspect_ratio, ratio, and size are interchangeable for all 7 ratios (1:1, 16:9, 9:16, 4:3, 3:4, 3:2, 2:3).',
    },
    {
      zh: '能力边界：muse-image-2.0 不支持图层拆解（provider_options.layer / layer_max_count），不使用内置画风预设，原生最高 2K 级画质直出。',
      en: 'Capability boundaries: muse-image-2.0 does NOT support layer decomposition (provider_options.layer / layer_max_count) or built-in style presets; delivers native up-to-2K output directly.',
    },
  ],
  scenarios: [
    {
      id: 't2i',
      title: { zh: '1. 文生图（7 种画幅 + 格式/负向词/种子）', en: '1. Text-to-Image (7 Ratios + Format / Negative Prompt / Seed)' },
      description: {
        zh: '指定 model: "muse-image-2.0" 与 7 种标准画幅之一（如 16:9），可结合 output_format、negative_prompt、seed 提交异步生图任务，成功返回 HTTP 202 Accepted。',
        en: 'Submit async text-to-image with model "muse-image-2.0", one of the 7 aspect ratios (e.g. 16:9), and optional output_format, negative_prompt, and seed; returns HTTP 202 Accepted.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-muse-image-t2i-001" \\
  -d '{
    "model": "muse-image-2.0",
    "prompt": "雨后东京巷口的暖黄灯笼与湿润石板路倒影，电影级胶片质感，细腻自然光影",
    "aspect_ratio": "16:9",
    "n": 1,
    "output_format": "png",
    "negative_prompt": "低清晰度, 过曝, 畸形文字, 水印",
    "seed": 42
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
    "Idempotency-Key": "demo-muse-image-t2i-001",
}

def run_muse_image(payload: dict, timeout: int = 180) -> dict:
    # 提交返回 HTTP 202 Accepted
    r = requests.post(f"{BASE_URL}/v1/images/tasks", headers=HEADERS, json=payload, timeout=60)
    r.raise_for_status()
    task_id = r.json()["task_id"]
    deadline = time.time() + timeout
    while time.time() < deadline:
        q = requests.get(
            f"{BASE_URL}/v1/images/tasks/{task_id}",
            headers={"Authorization": f"Bearer {API_KEY}"},
            timeout=30,
        )
        q.raise_for_status()
        data = q.json()
        if data["status"] == "completed":
            return data
        if data["status"] == "failed":
            raise RuntimeError(data.get("error"))
        time.sleep(2)
    raise TimeoutError(task_id)

res = run_muse_image({
    "model": "muse-image-2.0",
    "prompt": "雨后东京巷口的暖黄灯笼与湿润石板路倒影，电影级胶片质感，细腻自然光影",
    "aspect_ratio": "16:9",
    "n": 1,
    "output_format": "png",
    "negative_prompt": "低清晰度, 过曝, 畸形文字, 水印",
    "seed": 42,
})
print("Generated image:", res["images"][0]["url"])`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runMuseImageT2I() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-muse-image-t2i-001',
    },
    body: JSON.stringify({
      model: 'muse-image-2.0',
      prompt: '雨后东京巷口的暖黄灯笼与湿润石板路倒影，电影级胶片质感，细腻自然光影',
      aspect_ratio: '16:9',
      n: 1,
      output_format: 'png',
      negative_prompt: '低清晰度, 过曝, 畸形文字, 水印',
      seed: 42,
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const data = await pollRes.json()
    if (data.status === 'completed') {
      console.log('Generated image:', data.images[0].url)
      return data
    }
    if (data.status === 'failed') throw new Error(data.error?.message || 'Image task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}

void runMuseImageT2I()`
      },
    },
    {
      id: 'multi-ref-edit',
      title: { zh: '2. 多参考图编辑与融合（最多 20 张）', en: '2. Multi-Reference Editing & Fusion (up to 20)' },
      description: {
        zh: '在 reference_images 中传入 1~20 张公网图片 URL（本地图片推荐走上方一体化 OSS 直传获取 public_url；可用 /v1/images/tasks 或兼容入口 /v1/images/edits）。',
        en: 'Pass 1-20 public image URLs in reference_images (upload local files via integrated OSS presign above) via /v1/images/tasks or compatible /v1/images/edits.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/edits" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-muse-image-edit-001" \\
  -d '{
    "model": "muse-image-2.0",
    "prompt": "保持图 1 人物五官与穿搭，参考图 2 的木质建筑背景与图 3 的柔和午后侧光重新合成半身人像",
    "aspect_ratio": "3:4",
    "output_format": "webp",
    "reference_images": [
      "https://your-cdn.example.com/subject-1.png",
      "https://your-cdn.example.com/scene-2.jpg",
      "https://your-cdn.example.com/lighting-3.jpg"
    ]
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

resp = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": "demo-muse-image-edit-001",
    },
    json={
        "model": "muse-image-2.0",
        "prompt": "保持图 1 人物五官与穿搭，参考图 2 的木质建筑背景与图 3 的柔和午后侧光重新合成半身人像",
        "aspect_ratio": "3:4",
        "output_format": "webp",
        "reference_images": [
            "https://your-cdn.example.com/subject-1.png",
            "https://your-cdn.example.com/scene-2.jpg",
            "https://your-cdn.example.com/lighting-3.jpg",
        ],
    },
    timeout=60,
)
resp.raise_for_status()
print("Task submitted (HTTP 202):", resp.json())`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const res = await fetch('${base}/v1/images/tasks', {
  method: 'POST',
  headers: {
    Authorization: \`Bearer \${process.env.API_KEY!}\`,
    'Content-Type': 'application/json',
    'Idempotency-Key': 'demo-muse-image-edit-001',
  },
  body: JSON.stringify({
    model: 'muse-image-2.0',
    prompt: '保持图 1 人物五官与穿搭，参考图 2 的木质建筑背景与图 3 的柔和午后侧光重新合成半身人像',
    aspect_ratio: '3:4',
    output_format: 'webp',
    reference_images: [
      'https://your-cdn.example.com/subject-1.png',
      'https://your-cdn.example.com/scene-2.jpg',
      'https://your-cdn.example.com/lighting-3.jpg',
    ],
  }),
})
console.log(res.status, await res.json()) // 202`
      },
    },
    {
      id: 'batch-generation',
      title: { zh: '3. 批量出图（n: 1~4）与按索引下载', en: '3. Batch Generation (n: 1-4) & Indexed Download' },
      description: {
        zh: '通过 n 指定一次生成 1~4 张候选图（兼容 /v1/images/generations 入口），完成后遍历 images[] 或按 ?index=0..n-1 逐张下载。',
        en: 'Generate 1-4 candidate images in one call via n (also works on /v1/images/generations), then read images[] or download each via ?index=0..n-1.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# 提交批量生成 4 张（兼容 /v1/images/generations）
SUBMIT=$(curl --fail-with-body -sS -X POST "${base}/v1/images/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -H "Idempotency-Key: demo-muse-image-batch-001" \\
  -d '{
    "model": "muse-image-2.0",
    "prompt": "极简陶瓷香薰瓶产品主图，柔和米白棚拍背景，高端静物摄影",
    "aspect_ratio": "1:1",
    "n": 4,
    "output_format": "jpeg"
  }')
TASK_ID=$(echo "$SUBMIT" | jq -r '.task_id')

# 完成后按索引下载全部 4 张（注意下载路径是 /v1/images/{task_id}/content?index=N）
for IDX in 0 1 2 3; do
  curl --fail-with-body -sS -L "${base}/v1/images/$TASK_ID/content?index=$IDX" \\
    -H "Authorization: Bearer $API_KEY" -o "./muse-out-$IDX.jpg"
done`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import os
import time
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

submit = requests.post(
    f"{BASE_URL}/v1/images/tasks",
    headers={
        "Authorization": f"Bearer {API_KEY}",
        "Content-Type": "application/json",
        "Idempotency-Key": "demo-muse-image-batch-001",
    },
    json={
        "model": "muse-image-2.0",
        "prompt": "极简陶瓷香薰瓶产品主图，柔和米白棚拍背景，高端静物摄影",
        "aspect_ratio": "1:1",
        "n": 4,
        "output_format": "jpeg",
    },
    timeout=60,
)
submit.raise_for_status()
task_id = submit.json()["task_id"]

while True:
    # 也支持统一任务查询入口 GET /v1/tasks/{task_id}
    poll = requests.get(
        f"{BASE_URL}/v1/tasks/{task_id}",
        headers={"Authorization": f"Bearer {API_KEY}"},
        timeout=30,
    )
    poll.raise_for_status()
    data = poll.json()
    if data["status"] == "completed":
        for idx, item in enumerate(data["images"]):
            print(f"Image #{idx}:", item["url"])
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(2)`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'
const API_KEY = process.env.API_KEY!

async function runMuseImageBatch() {
  const submitRes = await fetch(\`\${BASE_URL}/v1/images/tasks\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${API_KEY}\`,
      'Content-Type': 'application/json',
      'Idempotency-Key': 'demo-muse-image-batch-001',
    },
    body: JSON.stringify({
      model: 'muse-image-2.0',
      prompt: '极简陶瓷香薰瓶产品主图，柔和米白棚拍背景，高端静物摄影',
      aspect_ratio: '1:1',
      n: 4,
      output_format: 'jpeg',
    }),
  })
  if (!submitRes.ok) throw new Error(await submitRes.text())
  const { task_id: taskId } = await submitRes.json()

  while (true) {
    const pollRes = await fetch(\`\${BASE_URL}/v1/images/tasks/\${taskId}\`, {
      headers: { Authorization: \`Bearer \${API_KEY}\` },
    })
    if (!pollRes.ok) throw new Error(await pollRes.text())
    const data = await pollRes.json()
    if (data.status === 'completed') return data.urls as string[]
    if (data.status === 'failed') throw new Error(data.error?.message || 'Batch image task failed')
    await new Promise((r) => setTimeout(r, 2000))
  }
}

void runMuseImageBatch()`
      },
    },
  ],
  submitResponseExample: `{
  "id": "task_0123456789abcdef01234570",
  "task_id": "task_0123456789abcdef01234570",
  "object": "image.generation.task",
  "model": "muse-image-2.0",
  "status": "queued",
  "progress": 0
}`,
  queryResponseExample: `{
  "id": "task_0123456789abcdef01234570",
  "task_id": "task_0123456789abcdef01234570",
  "object": "image",
  "model": "muse-image-2.0",
  "status": "completed",
  "progress": 100,
  "created_at": 1796672400,
  "completed_at": 1796672422,
  "data": [
    {
      "url": "https://cdn.example.com/images/task_0123456789abcdef01234570.png",
      "size": "2048x1152"
    }
  ],
  "images": [
    {
      "url": "https://cdn.example.com/images/task_0123456789abcdef01234570.png",
      "size": "2048x1152"
    }
  ],
  "urls": [
    "https://cdn.example.com/images/task_0123456789abcdef01234570.png"
  ],
  "error": null
}`,
  responseNotes: [
    {
      zh: '提交返回 HTTP 202 Accepted（非 200）；查询 GET /v1/images/tasks/{task_id} 或 GET /v1/tasks/{task_id} 返回 HTTP 200 OK 顶层对象，completed_at 仅在完成后返回。',
      en: 'Submission returns HTTP 202 Accepted (not 200); GET /v1/images/tasks/{task_id} or GET /v1/tasks/{task_id} returns HTTP 200 OK top-level JSON with completed_at present only after completion.',
    },
    {
      zh: '重要说明：GET /v1/images/tasks/{task_id} 当前不返回 usage 对象，请勿依赖响应中的 usage 字段；实际扣费按生成张数（及可选参考图单价）在账单使用记录中结算。',
      en: 'Important: GET /v1/images/tasks/{task_id} currently does NOT return a usage object; actual charges are settled per generated image (plus optional reference image fee) in billing usage logs.',
    },
    {
      zh: '内容下载路径纠偏：请使用 GET /v1/images/{task_id}/content?index=N 下载成品图，后端未注册 /v1/images/tasks/{task_id}/content。',
      en: 'Content path reminder: download artifacts via GET /v1/images/{task_id}/content?index=N (NOT /v1/images/tasks/{task_id}/content).',
    },
  ],
  statusMachine: [
    {
      status: 'queued',
      meaning: { zh: '任务已入队等待调度（提交接口返回 HTTP 202 Accepted）', en: 'Queued and waiting (submission returns HTTP 202 Accepted)' },
      action: { zh: '建议每 2~5 秒轮询一次', en: 'Poll every 2-5 seconds' },
    },
    {
      status: 'in_progress',
      meaning: { zh: '图片生成 / 多参考图融合处理中', en: 'Generating image or fusing reference images' },
      action: { zh: '继续轮询直至终态', en: 'Continue polling until completion' },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与按张结算全部完成（响应不返回 usage 对象）', en: 'Completed and settled per image (no usage object in query response)' },
      action: { zh: '读取 images[] / urls[]，或调用 GET /v1/images/{task_id}/content?index=N 下载', en: 'Read images[] / urls[] or download via GET /v1/images/{task_id}/content?index=N' },
    },
    {
      status: 'failed',
      meaning: { zh: '任务失败，预扣额度自动 100% 退还', en: 'Failed; pre-hold automatically 100% refunded' },
      action: { zh: '根据 error.code / error.message 修正后重试', en: 'Inspect error.code / error.message and retry' },
    },
  ],
  gatewayNotices: [
    {
      title: {
        zh: '下载路径与无 usage 字段说明',
        en: 'Exact /content Path & No usage Object in Query',
      },
      detail: {
        zh: '成品下载路径固定为 GET /v1/images/{task_id}/content?index=N（切勿写成 /v1/images/tasks/{task_id}/content）；查询 GET /v1/images/tasks/{task_id} 当前不返回 usage 对象，实际扣费按生成图片张数在账单使用记录中结算。',
        en: 'Always download via GET /v1/images/{task_id}/content?index=N (NOT /v1/images/tasks/{task_id}/content). GET /v1/images/tasks/{task_id} does not return a usage object; billing is recorded per generated image in usage logs.',
      },
    },
    ...ASYNC_COMMON_BOUNDARIES,
  ],
  troubleshooting: [
    {
      condition: { zh: 'invalid_aspect_ratio', en: 'invalid_aspect_ratio' },
      cause: { zh: '传入了不在允许集合内的画幅比例', en: 'Provided aspect_ratio / ratio / size outside the 7 supported values' },
      solution: {
        zh: '仅使用 7 种标准画幅之一：1:1、16:9、9:16、4:3、3:4、3:2、2:3',
        en: 'Use only one of the 7 supported ratios: 1:1, 16:9, 9:16, 4:3, 3:4, 3:2, 2:3.',
      },
    },
    {
      condition: { zh: 'invalid_n / too_many_reference_images', en: 'invalid_n / too_many_reference_images' },
      cause: { zh: '生成张数 n 超出 1~4 范围，或 reference_images 超过 20 张', en: 'Requested n outside 1-4 or more than 20 reference_images' },
      solution: {
        zh: '将 n 调整为 1~4 的整数，参考图数量控制在 20 张以内',
        en: 'Keep n as an integer between 1 and 4, and provide at most 20 reference images.',
      },
    },
    {
      condition: { zh: 'layer_not_supported', en: 'layer_not_supported' },
      cause: { zh: '对 muse-image-2.0 传入了图层拆解参数 provider_options.layer', en: 'Passed provider_options.layer to muse-image-2.0' },
      solution: {
        zh: 'muse-image-2.0 不支持图层拆解；如需原生透明图层拆解请改用 seedream-5.5',
        en: 'muse-image-2.0 does not support layer decomposition; use seedream-5.5 for transparent layer splitting.',
      },
    },
    {
      condition: { zh: 'HTTP 404 下载路径错误 / HTTP 409 产物未就绪', en: 'HTTP 404 Wrong Download Path / HTTP 409 Artifact Not Ready' },
      cause: {
        zh: '请求了不存在的 /v1/images/tasks/{task_id}/content 或 ?index 越界（404），或任务未 completed 前请求下载（409）',
        en: 'Called non-existent /v1/images/tasks/{task_id}/content or out-of-range ?index (404), or called /content before completed (409).',
      },
      solution: {
        zh: '确认使用 GET /v1/images/{task_id}/content?index=0，且在 status == "completed" 后调用，跨源 302 跳转切勿带平台 Authorization 头',
        en: 'Use GET /v1/images/{task_id}/content?index=0 after status == "completed"; never forward Authorization across 302 redirects.',
      },
    },
    {
      condition: { zh: 'invalid_reference_image_url', en: 'invalid_reference_image_url' },
      cause: { zh: '参考图传入了 Base64 / data: URI 或不可公网访问的内网链接', en: 'Reference image used Base64/data: URI or non-public URL' },
      solution: {
        zh: '使用上方一体化流程调用 POST /v1/media/upload-presign（≤50MB）直传 OSS 获取公网 public_url 再提交',
        en: 'Use the integrated POST /v1/media/upload-presign (<=50MB) flow above to upload to OSS and pass public_url.',
      },
    },
  ],
}

// ── 1 Sync Image Family: OpenAI gpt-image ──

export const GPT_IMAGE_MODEL_FAMILY: readonly string[] = [
  'gpt-image-2.6-sunburst',
  'gpt-image-2.6-flare',
  'gpt-image-2.5-sunburst',
  'gpt-image-2.5-flare',
  'gpt-image-2',
  'gpt-image-1.5',
  'gpt-image-1',
] as const

const GPT_IMAGE_SYNC_DOC: AsyncModelDocSpec = {
  id: 'gpt-image',
  displayName: 'OpenAI GPT Image (gpt-image)',
  mediaType: 'sync_image',
  platform: 'openai',
  isSync: true,
  supportsIdempotency: false,
  modelFamily: [...GPT_IMAGE_MODEL_FAMILY],
  aliases: [
    ...GPT_IMAGE_MODEL_FAMILY,
    'gpt-image-1-mini',
    'gpt-image-1.5-2025-12-16',
    'gpt-image-2-2026-04-21',
    'gpt-image-2.5-flare-2026-09-08',
    'gpt-image-2.5-sunburst-2026-09-08',
  ],
  badge: { zh: '同步文生图 · 图生图编辑 · SSE 流式', en: 'Sync T2I · Image Edits · SSE Streaming' },
  summary: {
    zh: 'OpenAI gpt-image 系列同步图片生成与编辑接口，覆盖 gpt-image-2.6-sunburst、gpt-image-2.6-flare、gpt-image-2.5-sunburst、gpt-image-2.5-flare、gpt-image-2（默认）、gpt-image-1.5、gpt-image-1 等系列模型（实际可用模型以 GET /v1/models 与模型广场为准）。同时支持 application/json 与 multipart/form-data，并支持 SSE 增量流式出图。',
    en: 'Synchronous OpenAI gpt-image generation & editing API covering gpt-image-2.6-sunburst, gpt-image-2.6-flare, gpt-image-2.5-sunburst, gpt-image-2.5-flare, gpt-image-2 (default), gpt-image-1.5, gpt-image-1, and dated snapshots (check GET /v1/models & Model Plaza for active models). Supports both application/json and multipart/form-data plus SSE streaming.',
  },
  protocolNote: {
    zh: '同步直出接口：POST /v1/images/generations（文生图）、POST /v1/images/edits（图生图/蒙版编辑）、GET /v1/models（查询可用模型）。需使用开启图片生成权限的 OpenAI（或可路由至 OpenAI 的聚合）分组 API Key；另提供可选异步模式 POST /v1/images/generations/async 与 /v1/images/edits/async（仅站点开启图片对象存储时可用，否则返回 404）。',
    en: 'Synchronous endpoints: POST /v1/images/generations, POST /v1/images/edits, and GET /v1/models. Requires an OpenAI (or composite routing to OpenAI) group API key with image permission enabled. Optional async routes (/v1/images/generations/async, /v1/images/edits/async) require object storage to be enabled on the site (404 otherwise).',
  },
  resolutions: ['1K (≤1024)', '2K (1025~2048)', '4K (>2048)'],
  defaultResolution: 'auto (2K 预估)',
  supportedModes: ['generations', 'edits', 'mask_edit', 'stream_sse'],
  assetLimits: {
    notes: {
      zh: '同时支持 multipart/form-data（image / image[] / mask / markup，单 part 硬上限 50 MB / 52,428,800 字节）与 application/json（images / image / mask 传公网 URL 或 DataURL）；严禁传 file_id（返回 400）。/v1/images/edits 至少需要 1 张输入图。',
      en: 'Supports multipart/form-data (image / image[] / mask / markup, <= 50 MB / 52,428,800 bytes per part) and application/json (images / image / mask as public URL or DataURL). Passing file_id is strictly rejected with HTTP 400. /v1/images/edits requires at least 1 input image.',
    },
  },
  billingRule: 'sync_openai_image',
  billingTitle: {
    zh: '按 1K / 2K / 4K 出图张数计费或按 Token 分价计费（以所属分组策略为准）',
    en: 'Billed per 1K/2K/4K output image or by token pricing (per group policy)',
  },
  billingFormula: {
    zh: '1K/2K/4K 按张计费 = 实际出图张数 × 对应尺寸档位单价 × 生效倍率（若分组开启图片独立倍率则取图片独立倍率）；Token 模式 = 文本输入 + 图片输入 + 缓存读取 + 图片输出 Token 分价 × 生效倍率',
    en: 'Per-image mode = actual_image_count * tier_price(1K/2K/4K) * effective_rate (uses independent image rate if enabled); Token mode = text_in + image_in + cache_read + image_out token cost * effective_rate',
  },
  billingDetails: [
    {
      zh: '1K / 2K / 4K 尺寸分档判定：按最长边 max(宽, 高) 划分：≤ 1024 判为 1K、1025～2048 判为 2K、> 2048 判为 4K；未传 size 或传 auto 时默认按 2K 预估，完成后优先按实际输出图片尺寸结算。',
      en: '1K / 2K / 4K tiering by max(width, height): <= 1024 => 1K, 1025..2048 => 2K, > 2048 => 4K. Omitted or "auto" size defaults to 2K estimate and settles on actual output size.',
    },
    {
      zh: '按张计费模式：若分组启用按张计费或未命中 Token 定价，则按实际返回图片张数 × 对应 1K/2K/4K 单价结算（解析不到张数时保底按 1 张）。',
      en: 'Per-image billing: when image-count billing is active (or channel uses per-image pricing), billed by actual output image count * 1K/2K/4K unit price (minimum 1 image).',
    },
    {
      zh: 'Token 分价模式：若分组未强制按张计费且渠道配置为 Token 定价，则按文本输入、图片输入、缓存读取与图片输出 Token 单价分别结算。',
      en: 'Token billing: when channel uses token pricing (and group does not force per-image count billing), billed separately across text input, image input, cache read, and image output tokens.',
    },
    {
      zh: '倍率规则：若分组启用了独立图片倍率，按图片独立倍率计算；否则按分组默认倍率或您的专属倍率计算。具体实付单价（¥）见上方「当前可用分组与实时价格」。',
      en: 'Multiplier rule: uses the group’s independent image multiplier when enabled, otherwise the group/user effective multiplier. See live CNY (¥) prices above.',
    },
  ],
  endpoints: [
    {
      method: 'POST',
      path: '/v1/images/generations',
      compatPaths: ['/images/generations'],
      purpose: { zh: '同步文生图（HTTP 200）', en: 'Sync Text-to-Image (HTTP 200)' },
      description: {
        zh: '同步生成图片，同时支持 application/json 与 multipart/form-data，省略 model 默认使用 gpt-image-2；stream: true 返回 SSE 事件流',
        en: 'Synchronous image generation accepting application/json or multipart/form-data (defaults to gpt-image-2 if model omitted); supports stream: true SSE.',
      },
    },
    {
      method: 'POST',
      path: '/v1/images/edits',
      compatPaths: ['/images/edits'],
      purpose: { zh: '同步图生图 / 蒙版编辑（HTTP 200）', en: 'Sync Image Edit / Inpainting (HTTP 200)' },
      description: {
        zh: '基于 1 张或多张输入图执行编辑或局部重绘；支持 multipart/form-data（单 part ≤ 50 MB）或 JSON URL/DataURL；严禁传 file_id',
        en: 'Edits or inpaints based on >=1 input image via multipart/form-data (<= 50 MB per part) or JSON URL/DataURL; file_id is strictly rejected (400).',
      },
    },
    {
      method: 'GET',
      path: '/v1/models',
      compatPaths: ['/models', '/v1/models/{model}'],
      purpose: { zh: '查询当前可用 gpt-image-* 模型', en: 'List Available gpt-image-* Models' },
      description: {
        zh: '返回当前 API Key 分组下实际开放调用的模型清单（任意已授权的 gpt-image-* 均可在请求中直接使用）',
        en: 'Returns live model IDs enabled for your API key’s group (any authorized gpt-image-* model ID can be invoked directly).',
      },
    },
  ],
  specs: [
    {
      label: { zh: '覆盖模型系列（model）', en: 'Supported Model Family' },
      value: {
        zh: '`gpt-image-2.6-sunburst`、`gpt-image-2.6-flare`、`gpt-image-2.5-sunburst`、`gpt-image-2.5-flare`、`gpt-image-2`（省略默认）、`gpt-image-1.5`、`gpt-image-1`（另支持 `gpt-image-1-mini` 及日期快照；实际可用以 `GET /v1/models` 与模型广场为准）',
        en: '`gpt-image-2.6-sunburst`, `gpt-image-2.6-flare`, `gpt-image-2.5-sunburst`, `gpt-image-2.5-flare`, `gpt-image-2` (default when omitted), `gpt-image-1.5`, `gpt-image-1` (plus `gpt-image-1-mini` & dated snapshots; verify via `GET /v1/models` & Model Plaza).',
      },
    },
    {
      label: { zh: '请求编码格式', en: 'Request Content Types' },
      value: {
        zh: '同时支持 `application/json` 与 `multipart/form-data`（`image` / `image[]` / `mask` / `markup`，单 part 硬上限 **50 MB** / `52,428,800` 字节）',
        en: 'Both `application/json` and `multipart/form-data` (`image` / `image[]` / `mask` / `markup`, **50 MB** / `52,428,800` bytes max per part).',
      },
    },
    {
      label: { zh: 'JSON 传图规范与禁用项', en: 'JSON Image Input & Restrictions' },
      value: {
        zh: 'JSON 支持 `images` 数组、`image`、`mask`、`markup` 传入公网 URL 或 DataURL（`data:image/...;base64,...`）；**严禁传 `file_id`**（任何 `file_id` 字段均返回 HTTP 400）',
        en: 'JSON accepts `images`, `image`, `mask`, `markup` as public URL or DataURL; **`file_id` is strictly forbidden** (returns HTTP 400).',
      },
    },
    {
      label: { zh: '1K / 2K / 4K 尺寸分档', en: '1K / 2K / 4K Size Tiers' },
      value: {
        zh: '按最长边 `max(W,H)` 判定：`<=1024` → `1K`、`1025..2048` → `2K`、`>2048` → `4K`（省略或 `auto` 默认按 `2K` 预估，按实际出图尺寸结算）',
        en: 'Classified by `max(W,H)`: `<=1024` -> `1K`, `1025..2048` -> `2K`, `>2048` -> `4K` (omitted/`auto` defaults to `2K` estimate and settles on actual output).',
      },
    },
    {
      label: { zh: '流式 SSE 事件名', en: 'Streaming SSE Events' },
      value: {
        zh: '`stream: true` 返回 `text/event-stream`：文生图为 `image_generation.partial_image` / `image_generation.completed`，编辑为 `image_edit.partial_image` / `image_edit.completed`，出错为 `event: error`',
        en: '`stream: true` returns `text/event-stream`: `image_generation.partial_image` / `image_generation.completed` for generations, `image_edit.partial_image` / `image_edit.completed` for edits, and `event: error` on errors.',
      },
    },
    {
      label: { zh: '可选异步提交模式', en: 'Optional Async Mode' },
      value: {
        zh: '`POST /v1/images/generations/async`、`POST /v1/images/edits/async` → `GET /v1/images/tasks/{task_id}`（返回 `HTTP 202` 与 `imgtask_*`，禁用 `stream: true`）；**仅当站点开启图片对象存储时可用，否则返回 404**',
        en: '`POST /v1/images/generations/async` & `/edits/async` -> `GET /v1/images/tasks/{task_id}` (`HTTP 202`, `imgtask_*`, `stream: true` forbidden); **requires site image object storage enabled (404 otherwise)**.',
      },
    },
  ],
  requestParams: [
    {
      name: 'model',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'gpt-image-2',
      description: {
        zh: '目标模型名，支持任意已授权的 gpt-image-* 前缀（如 gpt-image-2.6-sunburst、gpt-image-2.6-flare、gpt-image-2.5-sunburst、gpt-image-2.5-flare、gpt-image-2、gpt-image-1.5、gpt-image-1）；省略时网关默认填充 gpt-image-2',
        en: 'Target model ID (any authorized gpt-image-* ID such as gpt-image-2.6-sunburst, gpt-image-2, gpt-image-1.5, gpt-image-1); defaults to gpt-image-2 if omitted.',
      },
    },
    {
      name: 'prompt',
      type: 'string',
      required: { zh: '必填', en: 'Required' },
      description: {
        zh: '图片生成或编辑文本描述（部分上游鉴权通道强制非空，建议始终传入清晰描述）',
        en: 'Generation or editing instruction text (required non-empty on OAuth upstream routes; always provide).',
      },
    },
    {
      name: 'n',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: '1',
      description: {
        zh: '生成图片张数（正整数，默认 1）',
        en: 'Number of images to generate (positive integer, default 1).',
      },
    },
    {
      name: 'size',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'auto',
      description: {
        zh: '目标尺寸，如 1024x1024 / 1536x1024 / 1024x1536 / 2048x2048 / auto；按 max(W,H) 映射 1K (≤1024) / 2K (1025..2048) / 4K (>2048) 档位',
        en: 'Output size such as 1024x1024, 1536x1024, 1024x1536, 2048x2048, or auto; mapped to 1K/2K/4K by max(W,H).',
      },
    },
    {
      name: 'quality',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'auto',
      description: {
        zh: '渲染质量：low / medium / high / auto',
        en: 'Image quality: low / medium / high / auto.',
      },
    },
    {
      name: 'background',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'auto',
      description: {
        zh: '背景透明度控制：transparent（透明背景，推荐搭配 png/webp）/ opaque / auto',
        en: 'Background transparency: transparent (best with png/webp), opaque, or auto.',
      },
    },
    {
      name: 'output_format',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'png',
      description: {
        zh: '输出图片格式：png / jpeg / webp / gif / svg',
        en: 'Output format: png / jpeg / webp / gif / svg.',
      },
    },
    {
      name: 'output_compression',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '有损压缩质量（整数，适用于 jpeg / webp 格式）',
        en: 'Compression level integer (applicable to jpeg / webp).',
      },
    },
    {
      name: 'moderation',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'auto',
      description: {
        zh: '内容审核严格度：low / auto',
        en: 'Content moderation strictness: low / auto.',
      },
    },
    {
      name: 'response_format',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'b64_json',
      description: {
        zh: '返回载体：b64_json（默认）或 url。网关差异：API Key 渠道直通上游 url；OAuth 渠道将 b64_json 转为 data:image/<ext>;base64,... Data URI 写入 url（非流式删除 b64_json，流式同时保留 url 与 b64_json）',
        en: 'Output format: b64_json (default) or url. Gateway behavior: API key routes return upstream url; OAuth routes convert b64_json into a data:image/<ext>;base64,... Data URI in url.',
      },
    },
    {
      name: 'stream',
      type: 'boolean',
      required: { zh: '可选', en: 'Optional' },
      defaultValue: 'false',
      description: {
        zh: '是否开启 SSE 流式增量返回（text/event-stream），事件名为 image_generation.* / image_edit.* 与 error',
        en: 'Enable SSE streaming (text/event-stream) emitting image_generation.* / image_edit.* and error events.',
      },
    },
    {
      name: 'partial_images',
      type: 'integer',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '开启 stream: true 时最多推送的中间预览图张数（整数）',
        en: 'Maximum number of partial preview images emitted when stream: true.',
      },
    },
    {
      name: 'input_fidelity',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '图生图编辑时对参考输入图细节的保真度控制',
        en: 'Fidelity level for preserving input reference image details during edits.',
      },
    },
    {
      name: 'style',
      type: 'string',
      required: { zh: '可选', en: 'Optional' },
      description: {
        zh: '风格引导参数（视具体上游模型支持）',
        en: 'Optional style guidance parameter (model-dependent).',
      },
    },
    {
      name: 'image / images / mask',
      type: 'file | string | object[]',
      required: { zh: '/v1/images/edits 必填（≥1张）', en: 'Required for /v1/images/edits (>=1 image)' },
      description: {
        zh: 'multipart/form-data 支持 image、image[] / image[0]、mask、markup（单 part ≤ 50 MB）；application/json 支持 images（URL/DataURL 字符串或 {"image_url"} / {"url"}）、image、mask。严禁传 file_id（返 400）',
        en: 'multipart/form-data accepts image, image[]/image[0], mask, markup (<= 50 MB per part); JSON accepts images/image/mask as URL or DataURL. Never pass file_id (returns 400).',
      },
    },
    {
      name: 'complexity / frame_count / frame_duration_ms / svg / markup',
      type: 'mixed',
      required: { zh: '可选（高级原生）', en: 'Optional (Advanced Native)' },
      description: {
        zh: '高级原生参数（仅 API Key 直通或原生直调通道支持），含 complexity、动图 frame_count / frame_duration_ms、矢量 svg（{"model","reasoning":{"effort"}}）及标注 markup',
        en: 'Advanced native options supported on API-key pass-through or direct native routes: complexity, frame_count, frame_duration_ms, svg ({"model","reasoning":{"effort"}}), and markup.',
      },
    },
  ],
  aliasNotes: [
    {
      zh: 'JSON 传图特别限制：请勿传 images[].file_id、image.file_id、mask.file_id 或 markup.file_id，网关会明确返回 HTTP 400 拒绝并要求改用 image_url（公网 URL 或 data:image/...;base64,...）或 multipart/form-data 上传。',
      en: 'JSON input restriction: images[].file_id, image.file_id, mask.file_id, and markup.file_id are strictly rejected with HTTP 400—use image_url (public URL / DataURL) or multipart/form-data instead.',
    },
  ],
  scenarios: [
    {
      id: 'sync-t2i',
      title: { zh: '1. 同步文生图（POST /v1/images/generations）', en: '1. Sync Text-to-Image (/v1/images/generations)' },
      description: {
        zh: '同步直出高质量图片并解码保存 b64_json；请配置充足超时（建议 300~900s）并务必检查返回 JSON 中是否包含 error 字段。',
        en: 'Generate images synchronously and decode b64_json; use a generous read timeout (300-900s) and always check the parsed JSON for an error field.',
      },
      notes: [
        {
          zh: '非流式等待期间网关可能输出前导空白保活，首次心跳会提前提交 HTTP 200，因此即使 HTTP 状态为 200 也请务必检查响应体中的 error 字段。',
          en: 'Non-streaming keepalive whitespace commits HTTP 200 early; always inspect the JSON body for an error field even on HTTP 200.',
        },
      ],
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body --max-time 600 -sS -X POST "${base}/v1/images/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "gpt-image-2.6-sunburst",
    "prompt": "极简工业设计白瓷手冲咖啡壶放在温暖胡桃木台面上，柔和清晨窗光，商业棚拍质感",
    "n": 1,
    "size": "1024x1024",
    "quality": "high",
    "output_format": "png",
    "response_format": "b64_json"
  }' | tee response.json

# 检查延迟报错并解码保存图片（非流式保活可能在 200 正文中返回 error）
jq -e '.error == null' response.json > /dev/null
jq -r '.data[0].b64_json' response.json | base64 --decode > output.png`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import base64
import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

# 注意：生图耗时较长且断连不会中止上游出图与计费，请设置充足 timeout，切勿短超时盲目重试
resp = requests.post(
    f"{BASE_URL}/v1/images/generations",
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
    json={
        "model": "gpt-image-2.6-sunburst",
        "prompt": "极简工业设计白瓷手冲咖啡壶放在温暖胡桃木台面上，柔和清晨窗光，商业棚拍质感",
        "n": 1,
        "size": "1024x1024",
        "quality": "high",
        "output_format": "png",
        "response_format": "b64_json",
    },
    timeout=600,
)
resp.raise_for_status()
payload = resp.json()

# 非流式空白心跳保活会提前提交 HTTP 200，务必检查 JSON 中的 error 字段
if payload.get("error"):
    raise RuntimeError(f"Image generation error: {payload['error']}")

img_bytes = base64.b64decode(payload["data"][0]["b64_json"])
with open("output.png", "wb") as fp:
    fp.write(img_bytes)
print("Saved output.png, usage:", payload.get("usage"))`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'

export async function generateSyncImage(apiKey: string) {
  const res = await fetch(\`\${BASE_URL}/v1/images/generations\`, {
    method: 'POST',
    headers: {
      Authorization: \`Bearer \${apiKey}\`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      model: 'gpt-image-2.6-sunburst',
      prompt: '极简工业设计白瓷手冲咖啡壶放在温暖胡桃木台面上，柔和清晨窗光，商业棚拍质感',
      n: 1,
      size: '1024x1024',
      quality: 'high',
      output_format: 'png',
      response_format: 'b64_json',
    }),
  })
  if (!res.ok) throw new Error(await res.text())
  const data = await res.json()

  // 务必检查延迟报错字段（非流式空白心跳保活可能已提前返回 HTTP 200）
  if (data.error) {
    throw new Error(data.error.message || JSON.stringify(data.error))
  }
  return {
    base64: data.data[0].b64_json as string,
    usage: data.usage,
  }
}`
      },
    },
    {
      id: 'sync-edits',
      title: { zh: '2. 同步图生图 / 蒙版编辑（POST /v1/images/edits）', en: '2. Sync Image Edit / Mask (/v1/images/edits)' },
      description: {
        zh: '支持 multipart/form-data 直传本地图片与透明蒙版（单 part ≤ 50 MB），也支持 application/json 传入公网 image_url 或 DataURL（严禁传 file_id）。',
        en: 'Edit images via multipart/form-data (<= 50 MB per part) or application/json using public image_url / DataURL (never pass file_id).',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `# 方式 A：multipart/form-data 上传本地源图与可选蒙版（单 part 硬上限 50 MB）
curl --fail-with-body --max-time 600 -sS -X POST "${base}/v1/images/edits" \\
  -H "Authorization: Bearer $API_KEY" \\
  -F "model=gpt-image-2" \\
  -F "prompt=将咖啡杯颜色改为祖母绿釉面，背景替换为极简大理石桌面" \\
  -F "size=1536x1024" \\
  -F "quality=high" \\
  -F "output_format=png" \\
  -F "image[]=@./source.png" \\
  -F "mask=@./mask.png"

# 方式 B：application/json 传入公网图片 URL（严禁传 file_id）
curl --fail-with-body --max-time 600 -sS -X POST "${base}/v1/images/edits" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "gpt-image-2",
    "prompt": "保持产品主体不变，将背景替换为柔和晨光森林木桌",
    "size": "1536x1024",
    "images": [
      { "image_url": "https://your-cdn.example.com/source.png" }
    ]
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import base64
import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

# multipart/form-data 上传本地参考图（单 part <= 50 MB）
with open("./source.png", "rb") as img_fp:
    resp = requests.post(
        f"{BASE_URL}/v1/images/edits",
        headers={"Authorization": f"Bearer {API_KEY}"},
        data={
            "model": "gpt-image-2",
            "prompt": "将咖啡杯颜色改为祖母绿釉面，背景替换为极简大理石桌面",
            "size": "1536x1024",
            "quality": "high",
            "output_format": "png",
            "input_fidelity": "high",
        },
        files=[("image[]", ("source.png", img_fp, "image/png"))],
        timeout=600,
    )
resp.raise_for_status()
payload = resp.json()
if payload.get("error"):
    raise RuntimeError(payload["error"])

with open("edited.png", "wb") as out:
    out.write(base64.b64decode(payload["data"][0]["b64_json"]))
print("Saved edited.png")`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const BASE_URL = '${base}'

export async function editSyncImageMultipart(apiKey: string, sourceFile: File, maskFile?: File) {
  const form = new FormData()
  form.append('model', 'gpt-image-2')
  form.append('prompt', '将咖啡杯颜色改为祖母绿釉面，背景替换为极简大理石桌面')
  form.append('size', '1536x1024')
  form.append('quality', 'high')
  form.append('output_format', 'png')
  form.append('image[]', sourceFile)
  if (maskFile) form.append('mask', maskFile)

  // 注意：使用 FormData 时切勿手动设置 Content-Type，由浏览器自动带 boundary
  const res = await fetch(\`\${BASE_URL}/v1/images/edits\`, {
    method: 'POST',
    headers: { Authorization: \`Bearer \${apiKey}\` },
    body: form,
  })
  if (!res.ok) throw new Error(await res.text())
  const data = await res.json()
  if (data.error) throw new Error(data.error.message || JSON.stringify(data.error))
  return data.data[0].b64_json as string
}`
      },
    },
    {
      id: 'sync-stream',
      title: { zh: '3. 流式增量出图（stream: true SSE）', en: '3. SSE Streaming (stream: true)' },
      description: {
        zh: '开启 stream: true 与 partial_images 实时接收增量预览图；事件名生成为 image_generation.partial_image / image_generation.completed，编辑为 image_edit.*，出错为 event: error。',
        en: 'Enable stream: true with partial_images to receive progressive previews via image_generation.* / image_edit.* SSE events.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -N -X POST "${base}/v1/images/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "gpt-image-2.6-flare",
    "prompt": "未来主义透明玻璃温室中的悬浮植物园，黄金时刻逆光",
    "size": "1024x1024",
    "quality": "medium",
    "output_format": "png",
    "stream": true,
    "partial_images": 2
  }'`
      },
      buildPython: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `import json
import os
import requests

BASE_URL = "${base}"
API_KEY = os.environ["API_KEY"]

with requests.post(
    f"{BASE_URL}/v1/images/generations",
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
    json={
        "model": "gpt-image-2.6-flare",
        "prompt": "未来主义透明玻璃温室中的悬浮植物园，黄金时刻逆光",
        "size": "1024x1024",
        "stream": True,
        "partial_images": 2,
    },
    stream=True,
    timeout=600,
) as resp:
    resp.raise_for_status()
    event_name = None
    for raw_line in resp.iter_lines(decode_unicode=True):
        if not raw_line:
            continue
        if raw_line.startswith("event:"):
            event_name = raw_line.split(":", 1)[1].strip()
        elif raw_line.startswith("data:"):
            data = json.loads(raw_line.split(":", 1)[1].strip())
            if event_name == "error":
                raise RuntimeError(data)
            print(event_name, "b64_len=", len(data.get("b64_json", "")))`
      },
      buildTypeScript: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `const res = await fetch('${base}/v1/images/generations', {
  method: 'POST',
  headers: {
    Authorization: \`Bearer \${process.env.API_KEY!}\`,
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    model: 'gpt-image-2.6-flare',
    prompt: '未来主义透明玻璃温室中的悬浮植物园，黄金时刻逆光',
    size: '1024x1024',
    stream: true,
    partial_images: 2,
  }),
})
if (!res.ok || !res.body) throw new Error(await res.text())

const reader = res.body.getReader()
const decoder = new TextDecoder()
let buffer = ''
while (true) {
  const { done, value } = await reader.read()
  if (done) break
  buffer += decoder.decode(value, { stream: true })
  const frames = buffer.split('\\n\\n')
  buffer = frames.pop() ?? ''
  for (const frame of frames) {
    const event = frame.match(/^event:\\s*(.+)$/m)?.[1]?.trim()
    const dataLine = frame.match(/^data:\\s*(.+)$/m)?.[1]
    if (!dataLine) continue
    const payload = JSON.parse(dataLine)
    if (event === 'error') throw new Error(JSON.stringify(payload))
    console.log(event, payload.b64_json?.length ?? 0)
  }
}`
      },
    },
  ],
  submitResponseTitle: {
    zh: '非流式响应示例（b64_json & usage）',
    en: 'Non-Streaming Response (b64_json & usage)',
  },
  queryResponseTitle: {
    zh: 'response_format: "url" 响应示例（URL / Data URI）',
    en: 'response_format: "url" Response (URL / Data URI)',
  },
  submitResponseExample: `{
  "created": 1796672100,
  "model": "gpt-image-2.6-sunburst",
  "size": "1024x1024",
  "quality": "high",
  "background": "opaque",
  "output_format": "png",
  "data": [
    {
      "b64_json": "iVBORw0KGgoAAAANSUhEUgAA...",
      "revised_prompt": "Minimalist white porcelain pour-over coffee pot on a warm walnut table in soft morning light",
      "model": "gpt-image-2.6-sunburst",
      "size": "1024x1024"
    }
  ],
  "usage": {
    "input_tokens": 38,
    "output_tokens": 4160,
    "total_tokens": 4198,
    "input_tokens_details": {
      "text_tokens": 38,
      "image_tokens": 0,
      "cached_tokens": 0
    },
    "output_tokens_details": {
      "image_tokens": 4160
    }
  }
}`,
  queryResponseExample: `{
  "created": 1796672150,
  "model": "gpt-image-2",
  "size": "1536x1024",
  "output_format": "png",
  "data": [
    {
      "url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
      "size": "1536x1024"
    }
  ],
  "usage": {
    "input_tokens": 240,
    "output_tokens": 6208,
    "total_tokens": 6448,
    "input_tokens_details": {
      "text_tokens": 40,
      "image_tokens": 200,
      "cached_tokens": 0
    },
    "output_tokens_details": {
      "image_tokens": 6208
    }
  }
}`,
  responseNotes: [
    {
      zh: 'response_format: "url" 网关差异：API Key 渠道直通上游返回的 URL；OAuth 渠道自动将 b64_json 转为 data:image/<ext>;base64,... Data URI 写入 url 字段（非流式自动移除 b64_json，流式事件中同时保留 url 与 b64_json）。',
      en: 'response_format: "url" behavior: API key routes pass through upstream URLs; OAuth routes convert b64_json into a data:image/<ext>;base64,... Data URI in url (b64_json removed in non-streaming, kept alongside url in SSE).',
    },
    {
      zh: 'usage 字段仅在上游返回 Token 统计时附带，包含 input_tokens、output_tokens、total_tokens 以及 input_tokens_details / output_tokens_details 明细。',
      en: 'usage is included when returned by upstream, containing input_tokens, output_tokens, total_tokens, and input/output_tokens_details.',
    },
  ],
  extraResponseExamples: [
    {
      title: { zh: '流式 SSE 事件示例（stream: true）', en: 'Streaming SSE Events Example (stream: true)' },
      description: {
        zh: '文生图发送 image_generation.* 事件，图生图编辑发送 image_edit.* 事件；发生错误时推送 event: error。',
        en: 'Generations emit image_generation.* events, edits emit image_edit.* events, and failures emit event: error.',
      },
      lang: 'text',
      json: `event: image_generation.partial_image
data: {"type":"image_generation.partial_image","partial_image_index":0,"b64_json":"iVBORw0KGgo..."}

event: image_generation.completed
data: {"type":"image_generation.completed","b64_json":"iVBORw0KGgo...","size":"1024x1024","output_format":"png","usage":{"input_tokens":32,"output_tokens":4160,"total_tokens":4192}}`,
    },
  ],
  statusMachine: [],
  gatewayNotices: [
    {
      title: {
        zh: '非流式空白心跳保活机制（务必检查 JSON 内 error 字段）',
        en: 'Non-Streaming Whitespace Keepalive (Always Check JSON error)',
      },
      detail: {
        zh: '服务端在长耗时生图等待期间可周期输出合法 JSON 前导空白（" \\n"）以防止反向代理空闲超时断连；首次心跳会提前提交 HTTP 200，若上游随后失败将以 {"error":{...}} JSON 返回。客户端务必检查响应体中的 error 字段。如需关闭心跳以保留原始 HTTP 错误状态码，可在请求头携带 X-Codex-Image-Turn-Id（需确保反代与客户端超时 ≥ 900 秒）。',
        en: 'During long non-streaming renders, the gateway may emit valid JSON leading whitespace (" \\n") as keepalive, which commits HTTP 200 early—subsequent failures arrive as {"error":{...}} JSON. Always check for error in the parsed body. Pass header X-Codex-Image-Turn-Id to disable keepalive and preserve raw HTTP status codes (requires >= 900s proxy timeout).',
      },
    },
    {
      title: {
        zh: '断连不中断上游出图与计费（切勿短超时盲目重试）',
        en: 'Client Disconnect Does NOT Cancel Upstream Generation or Billing',
      },
      detail: {
        zh: '网关对上游生图调用使用独立排空上下文（默认最长 900 秒），即使客户端提前超时断连，上游仍可能继续完成出图并正常计费。请将 HTTP 读取超时设为 ≥ 300~600 秒，避免盲目自动重试导致重复扣费。',
        en: 'Upstream generation runs on a detached drain context (default up to 900s). Disconnecting early does not abort upstream work or billing. Configure generous read timeouts (300-600s+) and avoid blind retries.',
      },
    },
    {
      title: {
        zh: '1K / 2K / 4K 尺寸分档判定与路由规则',
        en: '1K / 2K / 4K Size Tier Classification',
      },
      detail: {
        zh: '按最长边 max(W, H) 判定：<= 1024 归为 1K、1025..2048 归为 2K、> 2048 归为 4K；未传 size 或传 auto 时默认按 2K 预估，完成后优先按实际出图尺寸结算。若目标尺寸超出当前分组允许档位，网关将返回 HTTP 400。',
        en: 'Classified by max(W, H): <= 1024 -> 1K, 1025..2048 -> 2K, > 2048 -> 4K (omitted/"auto" defaults to 2K estimate and settles on actual output). Unsupported size tiers return HTTP 400.',
      },
    },
    {
      title: {
        zh: '严禁传 file_id & multipart 50 MB 限制',
        en: 'file_id Forbidden & 50 MB Multipart Limit',
      },
      detail: {
        zh: 'JSON 请求中任何 file_id 字段（images[].file_id / image.file_id / mask.file_id / markup.file_id）均会被网关以 HTTP 400 明确拒绝，请改用公网 image_url、DataURL 或 multipart/form-data 上传（单 part 上限 50 MB / 52,428,800 字节）。',
        en: 'Any file_id field in JSON requests is rejected with HTTP 400—pass public image_url, DataURL, or multipart/form-data (max 50 MB / 52,428,800 bytes per part).',
      },
    },
  ],
  troubleshooting: [
    {
      condition: { zh: 'HTTP 400 file_id_not_supported / 缺少输入图', en: 'HTTP 400 file_id Rejected / Missing Input Image' },
      cause: {
        zh: 'JSON 请求传入了 file_id，或调用 /v1/images/edits 未传入至少 1 张输入图，或 multipart 单 part 超过 50 MB',
        en: 'Passed file_id in JSON, called /v1/images/edits without >=1 input image, or multipart part exceeded 50 MB.',
      },
      solution: {
        zh: '将 file_id 改为公网 image_url / DataURL 或改用 multipart/form-data；压缩单张参考图至 50 MB 以内',
        en: 'Replace file_id with image_url / DataURL or multipart/form-data, and keep each part <= 50 MB.',
      },
    },
    {
      condition: { zh: 'HTTP 200 但响应 JSON 含 error 字段', en: 'HTTP 200 With JSON error Payload' },
      cause: {
        zh: '非流式空白心跳保活已提前提交 HTTP 200，随后上游审核拦截或推理超时',
        en: 'Non-streaming keepalive committed HTTP 200 before upstream moderation block or timeout occurred.',
      },
      solution: {
        zh: '解析响应 JSON 后始终先判断 payload.error；若需保留真实非 200 状态码，可传请求头 X-Codex-Image-Turn-Id（需反代超时 ≥ 900s）',
        en: 'Always check payload.error after JSON parsing; or send X-Codex-Image-Turn-Id to disable keepalive when proxy timeout >= 900s.',
      },
    },
    {
      condition: { zh: 'HTTP 403 permission_error / HTTP 404 async 端点不可用', en: 'HTTP 403 Permission Error / HTTP 404 Async Unavailable' },
      cause: {
        zh: 'API Key 所属分组不是 OpenAI/聚合分组或未开启图片生成权限（403）；或调用 /v1/images/*/async 但站点未开启对象存储（404）',
        en: 'API key group lacks OpenAI image permission (403), or /v1/images/*/async called while image object storage is disabled (404).',
      },
      solution: {
        zh: '通过 GET /v1/models 核对当前 Key 可用模型并切换至已授权分组；未开启异步存储时请直接使用同步 /v1/images/generations 与 /v1/images/edits',
        en: 'Verify models via GET /v1/models and use an authorized group; use synchronous /v1/images/generations and /v1/images/edits when async storage is not enabled.',
      },
    },
    {
      condition: { zh: '客户端超时断连后仍产生扣费', en: 'Charged After Client Timeout Disconnect' },
      cause: {
        zh: '客户端超时设置过短主动断开连接，但后端独立排空上下文仍在完成上游出图并正常结算',
        en: 'Client timed out early while the backend detached drain context completed upstream generation and settled billing.',
      },
      solution: {
        zh: '将客户端及反向代理读取超时调大至 300~900 秒，或改用 stream: true SSE 保持连接活跃，切勿盲目短超时重试',
        en: 'Increase read timeouts to 300-900s or use stream: true SSE; avoid blind short-timeout retries.',
      },
    },
  ],
}

// ── Exported Full Catalog (14 Docs: 10 Video + 1 Audio + 2 Async Image + 1 Sync Image) ──

export const ASYNC_MODEL_DOCS: readonly AsyncModelDocSpec[] = [
  ...VIDEO_MODEL_DOCS,
  SEEDANCE_VOLCENGINE_OFFICIAL_DOC,
  SEED_AUDIO_DOC,
  SEEDREAM_IMAGE_DOC,
  MUSE_IMAGE_DOC,
  GPT_IMAGE_SYNC_DOC,
] as const

export const ASYNC_MODEL_IDS: readonly string[] = ASYNC_MODEL_DOCS.map((doc) => doc.id)

const SEEDANCE_OFFICIAL_ALIAS_MAP: Record<string, string> = {
  'doubao-seedance-2-0-260128': 'seedance-2.0',
  'doubao-seedance-2-0-fast-260128': 'seedance-2.0-fast',
  'doubao-seedance-2-0-mini-260615': 'seedance-2.0-mini',
  'doubao-seedance-2-5-260628': 'seedance-2.5',
  'doubao-seedance-2-5-flash-261115': 'seedance-2.5-flash',
  'doubao-seedance-2-6-261215': 'seedance-2.6',
  'doubao-seedance-2-6-flash-261215': 'seedance-2.6-flash',
}

const SEEDANCE_CANONICAL_SET = new Set<string>(SEEDANCE_MODEL_ORDER)

const MODEL_DOC_INDEX: Record<string, AsyncModelDocSpec> = (() => {
  const index: Record<string, AsyncModelDocSpec> = {}
  // Pass 1: register canonical doc IDs first so aliases never shadow canonical IDs
  for (const doc of ASYNC_MODEL_DOCS) {
    index[doc.id.toLowerCase()] = doc
  }
  // Pass 2: register routeAliases (or aliases when routeAliases is omitted) without overriding canonical IDs or official Seedance IDs
  for (const doc of ASYNC_MODEL_DOCS) {
    const routableAliases = doc.routeAliases ?? doc.aliases ?? []
    for (const alias of routableAliases) {
      const key = alias.toLowerCase()
      if (!index[key] && !SEEDANCE_OFFICIAL_ALIAS_MAP[key]) {
        index[key] = doc
      }
    }
  }
  return index
})()

export function canonicalizeAsyncModelId(raw: string | null | undefined): string {
  const key = (raw ?? '').trim().toLowerCase()
  if (!key) return ''
  if (MODEL_DOC_INDEX[key]) return MODEL_DOC_INDEX[key].id
  if (SEEDANCE_OFFICIAL_ALIAS_MAP[key]) return SEEDANCE_OFFICIAL_ALIAS_MAP[key]
  if (key.startsWith('gpt-image-')) return GPT_IMAGE_SYNC_DOC.id
  return key
}

export function getAsyncModelDoc(modelId: string | null | undefined): AsyncModelDocSpec | undefined {
  const key = (modelId ?? '').trim().toLowerCase()
  if (!key) return undefined
  if (MODEL_DOC_INDEX[key]) return MODEL_DOC_INDEX[key]
  const canonicalSeedance = SEEDANCE_OFFICIAL_ALIAS_MAP[key]
  if (canonicalSeedance && MODEL_DOC_INDEX[canonicalSeedance]) return MODEL_DOC_INDEX[canonicalSeedance]
  if (key.startsWith('gpt-image-')) return GPT_IMAGE_SYNC_DOC
  return undefined
}

// ── Live Model Plaza Extraction (Runtime Type-Safe, Compatible Before/After Plaza Extension) ──

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}

function toFiniteNumber(value: unknown): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

function formatSyncTierLabel(interval: Record<string, unknown>): string {
  if (typeof interval.tier_label === 'string' && interval.tier_label.trim()) {
    return interval.tier_label.trim()
  }
  const minTokens = toFiniteNumber(interval.min_tokens) ?? 0
  const maxTokens = toFiniteNumber(interval.max_tokens)
  const fmt = (n: number) => {
    if (n >= 1_000_000) return `${Math.round((n / 1_000_000) * 100) / 100}M`
    if (n >= 1_000) return `${Math.round((n / 1_000) * 100) / 100}K`
    return String(n)
  }
  return maxTokens == null ? `>${fmt(minTokens)}` : `≤${fmt(maxTokens)}`
}

function parseLiveSyncImageModelPrice(
  modelName: string,
  rawPricing: unknown,
  baseEffectiveRate: number,
  imageRateIndependent: boolean,
  imageRateMultiplier: number
): LiveSyncImageModelPrice | undefined {
  if (!isRecord(rawPricing)) {
    return {
      modelName,
      billingMode: 'image',
      effectiveRate: imageRateIndependent ? imageRateMultiplier : baseEffectiveRate,
      usesIndependentImageRate: imageRateIndependent,
    }
  }

  const billingMode = typeof rawPricing.billing_mode === 'string' && rawPricing.billing_mode ? rawPricing.billing_mode : 'token'
  const usesIndependentImageRate = billingMode === 'image' && imageRateIndependent
  const effectiveRate = usesIndependentImageRate ? imageRateMultiplier : baseEffectiveRate

  const tiers: LiveSyncImageTierPrice[] = []
  if (Array.isArray(rawPricing.intervals)) {
    for (const rawIv of rawPricing.intervals) {
      if (!isRecord(rawIv)) continue
      const p = toFiniteNumber(rawIv.per_request_price)
      if (p !== undefined) {
        tiers.push({
          label: formatSyncTierLabel(rawIv),
          price: p,
        })
      }
    }
  }

  const perRequestPrice = toFiniteNumber(rawPricing.per_request_price)
  const inputPrice = toFiniteNumber(rawPricing.input_price)
  const outputPrice = toFiniteNumber(rawPricing.output_price)
  const imageInputPrice = toFiniteNumber(rawPricing.image_input_price)
  const imageOutputPrice = toFiniteNumber(rawPricing.image_output_price)
  const cacheReadPrice = toFiniteNumber(rawPricing.cache_read_price)

  return {
    modelName,
    billingMode,
    effectiveRate,
    usesIndependentImageRate,
    perRequestPrice,
    tiers: tiers.length > 0 ? tiers : undefined,
    inputPrice,
    outputPrice,
    imageInputPrice,
    imageOutputPrice,
    cacheReadPrice,
  }
}

function hasSyncImagePricingValues(item: LiveSyncImageModelPrice): boolean {
  return (
    Boolean(item.tiers && item.tiers.length > 0) ||
    item.perRequestPrice !== undefined ||
    item.inputPrice !== undefined ||
    item.outputPrice !== undefined ||
    item.imageInputPrice !== undefined ||
    item.imageOutputPrice !== undefined
  )
}

function parseLiveAsyncPricing(raw: unknown): LiveAsyncPricing | undefined {
  if (!isRecord(raw)) return undefined
  const result: LiveAsyncPricing = {}

  if (isRecord(raw.video)) {
    const v = raw.video
    const videoPricing: LiveAsyncVideoPricing = {}
    if (v.billing_mode === 'per_token' || v.billing_mode === 'per_second') {
      videoPricing.billing_mode = v.billing_mode
    }
    if (v.video_input_duration_rule === 'output_only' || v.video_input_duration_rule === 'output_plus_input') {
      videoPricing.video_input_duration_rule = v.video_input_duration_rule
    }
    const withoutSec = toFiniteNumber(v.without_video_input_price_per_sec)
    const withSec = toFiniteNumber(v.with_video_input_price_per_sec)
    if (withoutSec !== undefined) videoPricing.without_video_input_price_per_sec = withoutSec
    if (withSec !== undefined) videoPricing.with_video_input_price_per_sec = withSec

    const withoutToken = toFiniteNumber(v.without_video_input_price_per_million_tokens)
    const withToken = toFiniteNumber(v.with_video_input_price_per_million_tokens)
    if (withoutToken !== undefined) {
      videoPricing.without_video_input_price_per_million_tokens = withoutToken
    }
    if (withToken !== undefined) {
      videoPricing.with_video_input_price_per_million_tokens = withToken
    }

    if (isRecord(v.resolution_prices)) {
      const resMap: Partial<Record<'480p' | '720p' | '1080p' | '4k', LiveAsyncVideoResolutionPrice>> = {}
      for (const resKey of VIDEO_RESOLUTION_ORDER) {
        const entry = v.resolution_prices[resKey]
        if (isRecord(entry)) {
          const item: LiveAsyncVideoResolutionPrice = {}
          const wo = toFiniteNumber(entry.without_video_input_price_per_sec)
          const wi = toFiniteNumber(entry.with_video_input_price_per_sec)
          const woToken = toFiniteNumber(entry.without_video_input_price_per_million_tokens)
          const wiToken = toFiniteNumber(entry.with_video_input_price_per_million_tokens)
          if (wo !== undefined) item.without_video_input_price_per_sec = wo
          if (wi !== undefined) item.with_video_input_price_per_sec = wi
          if (woToken !== undefined) item.without_video_input_price_per_million_tokens = woToken
          if (wiToken !== undefined) item.with_video_input_price_per_million_tokens = wiToken
          if (wo !== undefined || wi !== undefined || woToken !== undefined || wiToken !== undefined) {
            resMap[resKey] = item
          }
        }
      }
      if (Object.keys(resMap).length > 0) {
        videoPricing.resolution_prices = resMap
      }
    }
    result.video = videoPricing
  }

  if (isRecord(raw.audio)) {
    const a = raw.audio
    const audioPricing: LiveAsyncAudioPricing = {}
    const wo = toFiniteNumber(a.without_video_input_price_per_sec)
    const wi = toFiniteNumber(a.with_video_input_price_per_sec)
    if (wo !== undefined) audioPricing.without_video_input_price_per_sec = wo
    if (wi !== undefined) audioPricing.with_video_input_price_per_sec = wi
    result.audio = audioPricing
  }

  if (isRecord(raw.image)) {
    const img = raw.image
    const imagePricing: LiveAsyncImagePricing = {}
    const ref = toFiniteNumber(img.reference_image_price)
    const p1k = toFiniteNumber(img.price_1k)
    const p2k = toFiniteNumber(img.price_2k)
    const layer = toFiniteNumber(img.layer_price)
    const def = toFiniteNumber(img.default_price)
    if (ref !== undefined) imagePricing.reference_image_price = ref
    if (p1k !== undefined) imagePricing.price_1k = p1k
    if (p2k !== undefined) imagePricing.price_2k = p2k
    if (layer !== undefined) imagePricing.layer_price = layer
    if (def !== undefined) imagePricing.default_price = def
    result.image = imagePricing
  }

  return result.video || result.audio || result.image ? result : undefined
}

export function extractLiveModelGroupPrices(plaza: unknown): Record<string, LiveModelGroupPrice[]> {
  const byModel: Record<string, LiveModelGroupPrice[]> = {}
  if (!isRecord(plaza) || !Array.isArray(plaza.groups)) return byModel

  const preferredVolcGroups: LiveModelGroupPrice[] = []
  const fallbackVolcGroups: LiveModelGroupPrice[] = []

  for (const rawGroup of plaza.groups) {
    if (!isRecord(rawGroup) || !Array.isArray(rawGroup.models)) continue
    const groupId = toFiniteNumber(rawGroup.id) ?? 0
    const groupName = typeof rawGroup.name === 'string' ? rawGroup.name : ''
    const groupDescription = typeof rawGroup.description === 'string' ? rawGroup.description : undefined
    const isExclusive = rawGroup.is_exclusive === true
    const groupPlatform = typeof rawGroup.platform === 'string' ? rawGroup.platform : ''
    const rateMultiplier = toFiniteNumber(rawGroup.rate_multiplier) ?? 1
    const userRateMultiplier = toFiniteNumber(rawGroup.user_rate_multiplier)
    const effectiveRate = userRateMultiplier ?? rateMultiplier
    const imageRateIndependent = rawGroup.image_rate_independent === true
    const imageRateMultiplier = toFiniteNumber(rawGroup.image_rate_multiplier) ?? 1

    const syncImageModels: LiveSyncImageModelPrice[] = []
    const volcengineModelsMap = new Map<string, LiveVolcengineSeedanceModelPrice>()

    for (const rawModel of rawGroup.models) {
      if (!isRecord(rawModel)) continue
      const rawName =
        (typeof rawModel.name === 'string' && rawModel.name.trim()) ||
        (typeof rawModel.id === 'string' && rawModel.id.trim()) ||
        ''
      if (!rawName) continue

      const modelPlatform =
        (typeof rawModel.platform === 'string' && rawModel.platform.trim()) || groupPlatform

      const doc = getAsyncModelDoc(rawName)
      if (!doc || doc.mediaType === 'volcengine_official') continue

      if (doc.mediaType === 'sync_image') {
        // Match OpenAI sync gpt-image* models only (skip async_image platform if any)
        const normalizedPlatform = modelPlatform.toLowerCase()
        if (normalizedPlatform && normalizedPlatform !== 'openai' && normalizedPlatform !== 'composite') {
          continue
        }
        const parsed = parseLiveSyncImageModelPrice(
          rawName,
          rawModel.pricing,
          effectiveRate,
          imageRateIndependent,
          imageRateMultiplier
        )
        if (parsed && !syncImageModels.some((m) => m.modelName.toLowerCase() === rawName.toLowerCase())) {
          syncImageModels.push(parsed)
        }
        continue
      }

      const asyncPricing = parseLiveAsyncPricing(rawModel.async_pricing)
      const pricingConfigured =
        typeof rawModel.pricing_configured === 'boolean'
          ? rawModel.pricing_configured
          : Boolean(asyncPricing)
      const resolutions = Array.isArray(rawModel.resolutions)
        ? rawModel.resolutions.filter((item): item is string => typeof item === 'string')
        : undefined
      const durationRange = typeof rawModel.duration_range === 'string' ? rawModel.duration_range : undefined

      const entry: LiveModelGroupPrice = {
        groupId,
        groupName,
        groupDescription,
        isExclusive,
        platform: modelPlatform || doc.platform,
        rateMultiplier,
        userRateMultiplier,
        effectiveRate,
        pricingConfigured,
        mediaType: doc.mediaType,
        asyncPricing,
        resolutions,
        durationRange,
      }

      if (!byModel[doc.id]) {
        byModel[doc.id] = []
      }
      if (!byModel[doc.id].some((existing) => existing.groupId === entry.groupId && existing.groupName === entry.groupName)) {
        byModel[doc.id].push(entry)
      }

      // Collect Seedance models under async_video groups for the Volcengine Official Protocol view
      const normalizedModelPlatform = (modelPlatform || doc.platform).toLowerCase()
      if (
        SEEDANCE_CANONICAL_SET.has(doc.id) &&
        (!normalizedModelPlatform || normalizedModelPlatform === 'async_video') &&
        !volcengineModelsMap.has(doc.id)
      ) {
        volcengineModelsMap.set(doc.id, {
          canonicalModelId: doc.id,
          officialModelId: SEEDANCE_CANONICAL_TO_OFFICIAL_MAP[doc.id] ?? doc.id,
          resolutions: resolutions?.length ? resolutions : [...doc.resolutions],
          pricingConfigured: pricingConfigured && Boolean(asyncPricing?.video),
          videoPricing: asyncPricing?.video,
        })
      }
    }

    if (volcengineModelsMap.size > 0) {
      const volcengineModels = SEEDANCE_MODEL_ORDER.map((id) => volcengineModelsMap.get(id)).filter(
        (item): item is LiveVolcengineSeedanceModelPrice => Boolean(item)
      )
      const lowerName = groupName.toLowerCase()
      const isOfficialOrTokenGroup =
        groupName.includes('官转') ||
        lowerName.includes('official') ||
        volcengineModels.some((m) => m.pricingConfigured && isLiveVideoPricingPerToken(m.videoPricing))

      const volcEntry: LiveModelGroupPrice = {
        groupId,
        groupName,
        groupDescription,
        isExclusive,
        platform: groupPlatform || 'async_video',
        rateMultiplier,
        userRateMultiplier,
        effectiveRate,
        pricingConfigured: volcengineModels.some((m) => m.pricingConfigured),
        mediaType: 'volcengine_official',
        volcengineModels,
        isVolcengineFallbackGroup: false,
      }

      const targetBucket = isOfficialOrTokenGroup ? preferredVolcGroups : fallbackVolcGroups
      if (!targetBucket.some((existing) => existing.groupId === volcEntry.groupId && existing.groupName === volcEntry.groupName)) {
        targetBucket.push(volcEntry)
      }
    }

    if (syncImageModels.length > 0) {
      syncImageModels.sort((a, b) => b.modelName.localeCompare(a.modelName))
      const syncEntry: LiveModelGroupPrice = {
        groupId,
        groupName,
        groupDescription,
        isExclusive,
        platform: groupPlatform || 'openai',
        rateMultiplier,
        userRateMultiplier,
        effectiveRate,
        imageRateIndependent,
        imageRateMultiplier,
        pricingConfigured: syncImageModels.some((item) => hasSyncImagePricingValues(item)),
        mediaType: 'sync_image',
        syncImageModels,
      }
      if (!byModel[GPT_IMAGE_SYNC_DOC.id]) {
        byModel[GPT_IMAGE_SYNC_DOC.id] = []
      }
      if (
        !byModel[GPT_IMAGE_SYNC_DOC.id].some(
          (existing) => existing.groupId === syncEntry.groupId && existing.groupName === syncEntry.groupName
        )
      ) {
        byModel[GPT_IMAGE_SYNC_DOC.id].push(syncEntry)
      }
    }
  }

  if (preferredVolcGroups.length > 0) {
    byModel[SEEDANCE_VOLCENGINE_OFFICIAL_DOC.id] = preferredVolcGroups
  } else if (fallbackVolcGroups.length > 0) {
    byModel[SEEDANCE_VOLCENGINE_OFFICIAL_DOC.id] = fallbackVolcGroups.map((g) => ({
      ...g,
      isVolcengineFallbackGroup: true,
    }))
  }

  return byModel
}

export interface VolcengineResolutionPriceLine {
  resolution: '480p' | '720p' | '1080p' | '4k'
  withoutVideo: string
  withVideo: string
}

export function buildVolcengineModelPriceLines(
  item: LiveVolcengineSeedanceModelPrice,
  effectiveRate: number,
  locale: AsyncDocLocale = 'zh'
): { perToken: boolean; configured: boolean; lines: VolcengineResolutionPriceLine[] } {
  const vp = item.videoPricing
  if (!item.pricingConfigured || !vp) {
    return { perToken: false, configured: false, lines: [] }
  }
  const perToken = isLiveVideoPricingPerToken(vp)
  const isEn = locale === 'en'
  const canonicalDoc = MODEL_DOC_INDEX[item.canonicalModelId]
  const rawRes = item.resolutions.length > 0 ? item.resolutions : (canonicalDoc?.resolutions ?? [])
  const allowed = VIDEO_RESOLUTION_ORDER.filter((r) => rawRes.includes(r))
  const suffix = perToken
    ? isEn
      ? '/ 1M Tokens'
      : '/ 百万 Tokens'
    : isEn
      ? '/ s'
      : '/ 秒'

  const lines: VolcengineResolutionPriceLine[] = allowed.map((resolution) => {
    const tier = vp.resolution_prices?.[resolution]
    if (perToken) {
      const wo =
        tier?.without_video_input_price_per_million_tokens ??
        vp.without_video_input_price_per_million_tokens
      const wi =
        tier?.with_video_input_price_per_million_tokens ??
        vp.with_video_input_price_per_million_tokens
      return {
        resolution,
        withoutVideo: wo !== undefined ? `${formatAsyncPrice(wo, effectiveRate)} ${suffix}` : '-',
        withVideo: wi !== undefined ? `${formatAsyncPrice(wi, effectiveRate)} ${suffix}` : '-',
      }
    }
    const wo = tier?.without_video_input_price_per_sec ?? vp.without_video_input_price_per_sec
    const wi = tier?.with_video_input_price_per_sec ?? vp.with_video_input_price_per_sec
    return {
      resolution,
      withoutVideo: wo !== undefined ? `${formatAsyncPrice(wo, effectiveRate)} ${suffix}` : '-',
      withVideo: wi !== undefined ? `${formatAsyncPrice(wi, effectiveRate)} ${suffix}` : '-',
    }
  })

  return { perToken, configured: true, lines }
}

export function formatSyncImageModelSummary(
  item: LiveSyncImageModelPrice,
  locale: AsyncDocLocale = 'zh'
): string {
  const isEn = locale === 'en'
  if (item.tiers && item.tiers.length > 0) {
    const unit = item.billingMode === 'image' ? (isEn ? '/img' : '/张') : isEn ? '/req' : '/次'
    return item.tiers.map((t) => `${t.label}: ${formatAsyncPrice(t.price, item.effectiveRate)}${unit}`).join(' · ')
  }
  if (item.perRequestPrice !== undefined) {
    const unit = item.billingMode === 'image' ? (isEn ? '/img' : '/张') : isEn ? '/req' : '/次'
    return `${formatAsyncPrice(item.perRequestPrice, item.effectiveRate)}${unit}`
  }
  const parts: string[] = []
  if (item.inputPrice !== undefined) {
    parts.push(`${isEn ? 'Text In' : '文本输入'} ${formatTokenMillionPrice(item.inputPrice, item.effectiveRate)}/1M`)
  }
  if (item.imageInputPrice !== undefined) {
    parts.push(`${isEn ? 'Img In' : '图片输入'} ${formatTokenMillionPrice(item.imageInputPrice, item.effectiveRate)}/1M`)
  }
  if (item.imageOutputPrice !== undefined) {
    parts.push(`${isEn ? 'Img Out' : '图片输出'} ${formatTokenMillionPrice(item.imageOutputPrice, item.effectiveRate)}/1M`)
  } else if (item.outputPrice !== undefined) {
    parts.push(`${isEn ? 'Out' : '输出'} ${formatTokenMillionPrice(item.outputPrice, item.effectiveRate)}/1M`)
  }
  if (item.cacheReadPrice !== undefined) {
    parts.push(`${isEn ? 'Cache' : '缓存读取'} ${formatTokenMillionPrice(item.cacheReadPrice, item.effectiveRate)}/1M`)
  }
  return parts.length > 0 ? parts.join(' · ') : '-'
}

// ── Markdown Generator & Browser Downloader ──

function renderLivePricingMarkdown(
  doc: AsyncModelDocSpec,
  liveGroupPrices: LiveModelGroupPrice[] | undefined,
  locale: AsyncDocLocale
): string {
  const isEn = locale === 'en'
  const lines: string[] = []
  lines.push(isEn ? '## 2. Live Group Availability & Pricing' : '## 二、当前可用分组与实时价格')
  lines.push('')

  if (!liveGroupPrices || liveGroupPrices.length === 0) {
    lines.push(
      isEn
        ? '> Real-time group pricing is managed by your workspace administrator. Check **Model Plaza** for your active groups and effective rates.'
        : '> 各分组实时单价与生效倍率以控制台「**模型广场**」展示为准（当前导出未附带在线分组价目，或当前账号尚未开启对应分组）。'
    )
    return lines.join('\n')
  }

  for (const gp of liveGroupPrices) {
    const rateLabel =
      gp.userRateMultiplier != null && gp.userRateMultiplier !== gp.rateMultiplier
        ? `${gp.effectiveRate}x (${isEn ? 'custom, default' : '专属倍率，默认'} ${gp.rateMultiplier}x)`
        : `${gp.effectiveRate}x`
    const exclusiveTag = gp.isExclusive ? (isEn ? ' · Exclusive' : ' · 专属') : ''
    lines.push(
      `### ${isEn ? 'Group' : '分组'}：\`${gp.groupName}\`（${isEn ? 'Effective Rate' : '生效倍率'}：\`${rateLabel}\`${exclusiveTag}）`
    )
    lines.push('')

    if (doc.mediaType === 'volcengine_official') {
      const models = gp.volcengineModels ?? []
      if (gp.isVolcengineFallbackGroup) {
        lines.push(
          isEn
            ? '> Note: Showing reference pricing from your visible Seedance group. Only **"Seedance-官转"** groups support this Volcengine Official Protocol; other groups must use `/v1/videos`.'
            : '> 提示：当前展示您可见的 Seedance 分组参考报价；请注意仅「**Seedance-官转**」系列分组支持本火山官方协议，其他分组请使用统一视频协议 `/v1/videos`。'
        )
        lines.push('')
      }
      if (models.length === 0) {
        lines.push(isEn ? '> No enabled Seedance models in this group yet.' : '> 该分组暂未启用 Seedance 模型或未配置单价，请联系管理员确认。')
        lines.push('')
        continue
      }
      lines.push(
        isEn
          ? '| Model (Standard ID / Compatible Official ID) | Billing Mode | Without Ref Video | With Ref Video | Rate |'
          : '| 模型（标准模型 ID / 兼容官方 ID） | 计费方式 | 无参考视频单价 | 含参考视频单价 | 生效倍率 |'
      )
      lines.push('| --- | --- | --- | --- | ---: |')
      for (const item of models) {
        const parsed = buildVolcengineModelPriceLines(item, gp.effectiveRate, locale)
        const modeLabel = !parsed.configured
          ? isEn
            ? 'Not priced'
            : '暂未配置'
          : parsed.perToken
            ? isEn
              ? 'Per 1M Tokens'
              : '按百万 Token'
            : isEn
              ? 'Per Second'
              : '按秒计费'
        const woCell =
          parsed.lines.length > 0
            ? parsed.lines.map((l) => `\`${l.resolution}\`: ${l.withoutVideo}`).join('<br>')
            : '-'
        const wiCell =
          parsed.lines.length > 0
            ? parsed.lines.map((l) => `\`${l.resolution}\`: ${l.withVideo}`).join('<br>')
            : '-'
        const modelCell = isEn
          ? `\`${item.canonicalModelId}\`<br>(compatible \`${item.officialModelId}\`)`
          : `\`${item.canonicalModelId}\`<br>（兼容 \`${item.officialModelId}\`）`
        lines.push(
          `| ${modelCell} | ${modeLabel} | ${woCell} | ${wiCell} | ${gp.effectiveRate}x |`
        )
      }
      lines.push('')
      continue
    }

    if (doc.mediaType === 'sync_image') {
      const models = gp.syncImageModels ?? []
      if (!gp.pricingConfigured || models.length === 0) {
        lines.push(isEn ? '> Pricing is not configured in this group yet.' : '> 该分组暂未配置此系列模型单价，请联系管理员确认。')
        lines.push('')
        continue
      }
      lines.push(
        isEn
          ? '| Model | Billing Mode | Effective Price (¥) | Rate |'
          : '| 模型 | 计费模式 | 实付单价（¥） | 生效倍率 |'
      )
      lines.push('| --- | --- | --- | ---: |')
      for (const item of models) {
        const modeLabel =
          item.billingMode === 'image'
            ? isEn
              ? 'Per Image'
              : '按图计费'
            : item.billingMode === 'per_request'
              ? isEn
                ? 'Per Request'
                : '按次计费'
              : isEn
                ? 'Token'
                : 'Token 计费'
        const rateText = item.usesIndependentImageRate
          ? `${item.effectiveRate}x (${isEn ? 'image rate' : '图片独立倍率'})`
          : `${item.effectiveRate}x`
        lines.push(
          `| \`${item.modelName}\` | ${modeLabel} | ${escapeMdCell(formatSyncImageModelSummary(item, locale))} | ${rateText} |`
        )
      }
      lines.push('')
      continue
    }

    if (!gp.pricingConfigured || !gp.asyncPricing) {
      lines.push(isEn ? '> Pricing is not configured in this group yet.' : '> 该分组暂未配置此模型单价，请联系管理员确认。')
      lines.push('')
      continue
    }

    if (doc.mediaType === 'video' && gp.asyncPricing.video) {
      const vp = gp.asyncPricing.video
      const perToken = isLiveVideoPricingPerToken(vp)
      const resKeys = (gp.resolutions?.length ? gp.resolutions : doc.resolutions).filter((r) =>
        ['480p', '720p', '1080p', '4k'].includes(r)
      ) as Array<'480p' | '720p' | '1080p' | '4k'>

      if (perToken) {
        lines.push(
          `- ${isEn ? 'Billing Mode' : '计费方式'}：${isEn ? 'Per Token (settled by actual usage.total_tokens, CNY / 1M Tokens)' : '按 Token 计费（按实际 usage.total_tokens 结算，人民币元 / 百万 Tokens）'}`
        )
        lines.push('')
        lines.push(
          isEn
            ? '| Resolution | Without Ref Video (¥ / 1M Tokens) | With Ref Video (¥ / 1M Tokens) |'
            : '| 分辨率 | 无参考视频（¥ / 百万 Tokens） | 含参考视频（¥ / 百万 Tokens） |'
        )
        lines.push('| --- | ---: | ---: |')
        const unitSuffix = isEn ? ' / 1M Tokens' : ' / 百万 Tokens'
        for (const r of resKeys) {
          const tier = vp.resolution_prices?.[r]
          const wo =
            tier?.without_video_input_price_per_million_tokens ??
            vp.without_video_input_price_per_million_tokens
          const wi =
            tier?.with_video_input_price_per_million_tokens ??
            vp.with_video_input_price_per_million_tokens
          const woCell =
            wo !== undefined ? `${formatAsyncPrice(wo, gp.effectiveRate)}${unitSuffix}` : '-'
          const wiCell =
            wi !== undefined ? `${formatAsyncPrice(wi, gp.effectiveRate)}${unitSuffix}` : '-'
          lines.push(`| \`${r}\` | ${woCell} | ${wiCell} |`)
        }
        lines.push('')
      } else {
        const ruleText =
          (vp.video_input_duration_rule ?? doc.billingRule) === 'output_plus_input'
            ? isEn
              ? 'Output seconds + rounded reference video seconds'
              : '输出时长 + 四舍五入(参考视频输入时长)'
            : isEn
              ? 'Actual output seconds only'
              : '仅按实际输出秒数结算'
        lines.push(`- ${isEn ? 'Billing Duration Rule' : '计费时长规则'}：${ruleText}`)
        lines.push('')
        lines.push(
          isEn
            ? '| Resolution | Without Ref Video (¥/sec) | With Ref Video (¥/sec) |'
            : '| 分辨率 | 无参考视频（¥/秒） | 含参考视频（¥/秒） |'
        )
        lines.push('| --- | ---: | ---: |')

        for (const r of resKeys) {
          const tier = vp.resolution_prices?.[r]
          const wo = tier?.without_video_input_price_per_sec ?? vp.without_video_input_price_per_sec
          const wi = tier?.with_video_input_price_per_sec ?? vp.with_video_input_price_per_sec
          lines.push(`| \`${r}\` | ${formatAsyncPrice(wo, gp.effectiveRate)} | ${formatAsyncPrice(wi, gp.effectiveRate)} |`)
        }
        lines.push('')
      }
    } else if (doc.mediaType === 'audio' && gp.asyncPricing.audio) {
      const ap = gp.asyncPricing.audio
      lines.push(
        isEn
          ? '| Tier | Effective Price (¥/sec, ceil) |'
          : '| 计费档位 | 实付单价（¥/秒，向上取整整秒） |'
      )
      lines.push('| --- | ---: |')
      lines.push(
        `| ${isEn ? 'Without Ref Video (`text-reading` / no `video_urls`)' : '无参考视频（`text-reading` / 未传 `video_urls`）'} | ${formatAsyncPrice(ap.without_video_input_price_per_sec, gp.effectiveRate)} |`
      )
      lines.push(
        `| ${isEn ? 'With Ref Video (`omni-dubbing` + `video_urls`)' : '含参考视频（`omni-dubbing` 且传 `video_urls`）'} | ${formatAsyncPrice(ap.with_video_input_price_per_sec, gp.effectiveRate)} |`
      )
      lines.push('')
    } else if (doc.mediaType === 'image' && gp.asyncPricing.image) {
      const ip = gp.asyncPricing.image
      lines.push(isEn ? '| Billing Item | Effective Unit Price (¥) |' : '| 计费项 | 实付单价（¥） |')
      lines.push('| --- | ---: |')
      if (doc.billingRule === 'image_per_image') {
        lines.push(
          `| ${isEn ? 'Per-Image Output Price (per image)' : '按张单价（每张成图）'} | ${formatAsyncPrice(ip.default_price, gp.effectiveRate)} |`
        )
        const refCell =
          ip.reference_image_price !== undefined && ip.reference_image_price > 0
            ? formatAsyncPrice(ip.reference_image_price, gp.effectiveRate)
            : isEn
              ? 'Free (¥0.00)'
              : '免费（¥0.00）'
        lines.push(
          `| ${isEn ? 'Reference Image (per input image)' : '输入参考图（每张）'} | ${refCell} |`
        )
      } else {
        lines.push(
          `| ${isEn ? 'Reference Image (per input image)' : '输入参考图（每张）'} | ${formatAsyncPrice(ip.reference_image_price, gp.effectiveRate)} |`
        )
        lines.push(
          `| ${isEn ? '1K / 1.5K Output Tier (<= 2,601,123 px)' : '1K / 1.5K 输出档位（≤ 2,601,123 px）'} | ${formatAsyncPrice(ip.price_1k, gp.effectiveRate)} |`
        )
        lines.push(
          `| ${isEn ? '2K Output Tier (<= 4,624,220 px)' : '2K 输出档位（≤ 4,624,220 px）'} | ${formatAsyncPrice(ip.price_2k, gp.effectiveRate)} |`
        )
        lines.push(
          `| ${isEn ? 'Layer Decomposition (per layer / image)' : '图层拆解（每层/张）'} | ${formatAsyncPrice(ip.layer_price, gp.effectiveRate)} |`
        )
        lines.push(
          `| ${isEn ? 'Default Output Price' : '默认输出单价'} | ${formatAsyncPrice(ip.default_price, gp.effectiveRate)} |`
        )
      }
      lines.push('')
    }
  }

  return lines.join('\n').trimEnd()
}

function renderIntegratedOssSectionMarkdown(
  doc: AsyncModelDocSpec,
  baseUrl: string,
  locale: AsyncDocLocale,
  sectionHeading?: string
): string {
  const isEn = locale === 'en'
  const presignParamRows = OSS_PRESIGN_REQUEST_PARAMS.map(
    (p) =>
      `| \`${p.name}\` | \`${p.type}\` | ${escapeMdCell(pickText(p.required, locale))} | ${p.defaultValue ? `\`${p.defaultValue}\`` : '—'} | ${escapeMdCell(pickText(p.description, locale))} |`
  )
  const mimeRows = OSS_MIME_WHITELIST.map(
    (row) =>
      `| \`${row.mediaType}\` | ${escapeMdCell(row.mimes)} | ${escapeMdCell(pickText(row.extensions, locale))} |`
  )
  const corsRows = OSS_CORS_RULES.map(
    (row) => `| \`${row.item}\` | ${escapeMdCell(pickText(row.value, locale))} |`
  )

  return [
    sectionHeading ??
      (isEn
        ? '## 3. Recommended End-to-End Flow: Auto-Upload Reference Media to OSS -> Submit Task (<= 50 MB)'
        : '## 三、一体化推荐接入流程：参考素材自动直传 OSS → 提交任务（≤ 50 MB）'),
    '',
    isEn
      ? 'When submitting a task with local reference images, videos, or audio files, integrate OSS direct upload directly inside your submission pipeline: **1) Call `POST /v1/media/upload-presign` (alias `POST /v1/uploads/presign`; no root alias without `/v1`) -> 2) Upload directly to OSS (PUT or POST) -> 3) Pass `public_url` into task creation -> 4) Poll status -> 5) Fetch output**.'
      : '当任务携带本地参考图片、视频或音频时，推荐在一次任务提交流程中自动集成 OSS 直传：**① 调用 `POST /v1/media/upload-presign`（兼容 `POST /v1/uploads/presign`，无不带 `/v1` 前缀别名）→ ② 客户端直传 OSS 拿到 `public_url` → ③ 自动带入任务参数提交生成 → ④ 轮询状态 → ⑤ 获取产物**。单文件硬上限 `52,428,800` 字节（50 MB），文件流量不经过应用服务器。',
    '',
    isEn ? '### End-to-End cURL (Auto OSS Upload -> Task Submit -> Poll)' : '### 一体化代码范例：cURL（自动直传 OSS → 提交任务 → 轮询）',
    '',
    '```bash',
    buildIntegratedUploadCurl(doc, baseUrl),
    '```',
    '',
    isEn ? '### End-to-End Python (Auto OSS Upload -> Task Submit -> Poll)' : '### 一体化代码范例：Python（自动直传 OSS → 提交任务 → 轮询）',
    '',
    '```python',
    buildIntegratedUploadPython(doc, baseUrl),
    '```',
    '',
    isEn
      ? '### End-to-End TypeScript / Browser (PUT & POST `form_fields` -> Task Submit -> Poll)'
      : '### 一体化代码范例：TypeScript / Browser（支持 PUT 与 POST `form_fields` → 提交任务 → 轮询）',
    '',
    '```typescript',
    buildIntegratedUploadTypeScript(doc, baseUrl),
    '```',
    '',
    isEn ? '### `POST /v1/media/upload-presign` Request Parameters' : '### `POST /v1/media/upload-presign` 请求参数规范',
    '',
    isEn
      ? '| Parameter | Type | Required | Default | Rules & Description |'
      : '| 字段名 | 类型 | 必填 | 默认值 | 校验规则与说明 |',
    '| --- | --- | --- | --- | --- |',
    ...presignParamRows,
    '',
    isEn ? '### Supported MIME Allowlist & Extensions' : '### MIME 白名单与允许扩展名',
    '',
    isEn
      ? '| `media_type` | Allowed `content_type` | Allowed Extensions |'
      : '| `media_type` | 允许的 `content_type` | 允许扩展名 |',
    '| --- | --- | --- |',
    ...mimeRows,
    '',
    isEn
      ? '### Presign Response (`upload_mode: "put"`, Default — Top-Level JSON, No `{code, data}`, No `expires_in`)'
      : '### 预签名响应示例：`upload_mode: "put"`（默认，顶层直出无 `{code, data}`，无 `expires_in`）',
    '',
    '```json',
    OSS_PRESIGN_RESPONSE_EXAMPLE,
    '```',
    '',
    isEn
      ? '### Presign Response (`upload_mode: "post"` — Uses `form_fields`, Append `file` Last)'
      : '### 预签名响应示例：`upload_mode: "post"`（返回 `form_fields`，提交时 `file` 必须是最后一个字段）',
    '',
    '```json',
    OSS_PRESIGN_POST_RESPONSE_EXAMPLE,
    '```',
    '',
    isEn ? '### Browser Direct-Upload Notes' : '### 浏览器直传注意事项',
    '',
    ...OSS_BROWSER_NOTES.map((n) => `- ${pickText(n, locale)}`),
    '',
    isEn ? '### Minimal OSS Bucket CORS Configuration' : '### OSS Bucket CORS 最小配置指引',
    '',
    isEn ? '| CORS Setting | Recommended Value |' : '| 配置项 | 最小推荐配置 |',
    '| --- | --- |',
    ...corsRows,
  ].join('\n')
}

export function generateModelDocMarkdown(
  doc: AsyncModelDocSpec,
  options: GenerateModelDocMarkdownOptions = {}
): string {
  const locale: AsyncDocLocale = options.locale === 'en' ? 'en' : 'zh'
  const isEn = locale === 'en'
  const baseUrl = normalizeBaseUrl(options.baseUrl)
  const sections: string[] = []
  let secNo = 1
  const zhNum = ['一', '二', '三', '四', '五', '六', '七', '八', '九', '十', '十一']
  const heading = (zhTitle: string, enTitle: string) => {
    const idx = secNo++
    return isEn ? `## ${idx}. ${enTitle}` : `## ${zhNum[idx - 1] ?? idx}、${zhTitle}`
  }

  // Header
  const resolvedDisplayName = doc.displayNameLocalized
    ? pickText(doc.displayNameLocalized, locale)
    : doc.displayName
  const docTitleSuffix =
    doc.mediaType === 'volcengine_official'
      ? isEn
        ? 'API Documentation'
        : '接口文档'
      : isEn
        ? 'API Documentation'
        : doc.isSync
          ? '同步接口文档'
          : '异步接口文档'
  sections.push(
    [
      `# ${resolvedDisplayName} (\`${doc.id}\`) ${docTitleSuffix}`,
      '',
      pickText(doc.summary, locale),
      '',
      ...(doc.highlightBanner
        ? [
            `> **${pickText(doc.highlightBanner.badge, locale)} — ${pickText(doc.highlightBanner.title, locale)}**`,
            '>',
            ...doc.highlightBanner.points.map((pt, idx) => `> ${idx + 1}. ${pickText(pt, locale)}`),
            '',
          ]
        : []),
      `- **${isEn ? (doc.mediaType === 'volcengine_official' ? 'Document ID' : 'Canonical Model ID') : doc.mediaType === 'volcengine_official' ? '文档标识' : '标准模型 ID'}**：\`${doc.id}\``,
      ...(doc.modelFamily?.length
        ? [
            doc.mediaType === 'volcengine_official'
              ? isEn
                ? `- **Standard Model IDs (7)**: ${doc.modelFamily.map((m) => `\`${m}\``).join(', ')} (actual availability subject to \`GET /v1/models\` & Model Plaza; also accepts official Volcengine model IDs \`doubao-seedance-*\` for zero-change Volcengine SDK migration)`
                : `- **覆盖标准模型 ID（7 款）**：${doc.modelFamily.map((m) => `\`${m}\``).join('、')}（实际可用以 \`GET /v1/models\` 与模型广场为准；兼容直接传入火山官方模型 ID \`doubao-seedance-*\` 以便原生火山 SDK 零改动迁移）`
              : `- **${isEn ? 'Built-in Model Family' : '覆盖模型系列'}**：${doc.modelFamily.map((m) => `\`${m}\``).join('、')}（${isEn ? 'actual availability subject to `GET /v1/models` & Model Plaza' : '实际可用以 `GET /v1/models` 与模型广场为准'}）`,
          ]
        : []),
      `- **${isEn ? 'Base URL' : '服务地址（Base URL）'}**：\`${baseUrl}\``,
      `- **${isEn ? 'Authentication' : '鉴权请求头'}**：\`Authorization: Bearer $API_KEY\``,
      ...(doc.supportsIdempotency
        ? [
            `- **${isEn ? 'Idempotency Header (Recommended)' : '幂等请求头（推荐）'}**：\`Idempotency-Key: <unique-key>\``,
          ]
        : []),
      '',
      `> ${pickText(doc.protocolNote, locale)}`,
    ].join('\n')
  )

  // 1. Endpoints
  const endpointRows = doc.endpoints.map((ep) => {
    const fullPath = `${ep.method} ${baseUrl}${ep.path}`
    const compat = ep.compatPaths?.length ? ep.compatPaths.map((p) => `\`${p}\``).join('、') : '—'
    return `| ${escapeMdCell(pickText(ep.purpose, locale))} | \`${fullPath}\` | ${compat} | ${escapeMdCell(pickText(ep.description, locale))} |`
  })
  sections.push(
    [
      heading('接口概览', 'API Endpoints'),
      '',
      isEn
        ? '| Purpose | Recommended Endpoint | Compatible Endpoints | Description |'
        : '| 用途 | 推荐接口 | 兼容入口 | 说明 |',
      '| --- | --- | --- | --- |',
      ...endpointRows,
    ].join('\n')
  )

  // 2. Live Group Pricing (advance secNo to stay aligned)
  secNo++
  sections.push(renderLivePricingMarkdown(doc, options.liveGroupPrices, locale))

  // Optional 7-Model Mapping Table (e.g. Seedance Volcengine Official Protocol)
  if (doc.modelMappingTable?.length) {
    const mappingRows = doc.modelMappingTable.map(
      (row) =>
        `| \`${row.canonicalModelId}\` | \`${row.officialModelId}\` | ${escapeMdCell(row.resolutions)} | ${escapeMdCell(row.duration)} | ${escapeMdCell(pickText(row.capabilities, locale))} |`
    )
    sections.push(
      [
        heading('覆盖 7 款 Seedance 模型对照表', 'Supported Seedance Models (7 Models)'),
        '',
        isEn
          ? '| Standard Model ID (Recommended) | Compatible Volcengine Official ID (Alias) | Resolutions | Duration | Capabilities |'
          : '| 标准模型 ID（推荐） | 兼容火山官方 ID（别名） | 支持分辨率 | 时长范围 | 核心能力与专属参数 |',
        '| --- | --- | --- | --- | --- |',
        ...mappingRows,
        ...(doc.modelMappingNote ? ['', `> ${pickText(doc.modelMappingNote, locale)}`] : []),
      ].join('\n')
    )
  }

  // Integrated OSS Direct Upload Workflow (async docs only)
  if (!doc.isSync) {
    const ossHeading = heading(
      '一体化推荐接入流程：参考素材自动直传 OSS → 提交任务（≤ 50 MB）',
      'Recommended End-to-End Flow: Auto-Upload Reference Media to OSS -> Submit Task (<= 50 MB)'
    )
    sections.push(renderIntegratedOssSectionMarkdown(doc, baseUrl, locale, ossHeading))
  }

  // Model Specs & Billing
  const specRows = doc.specs.map(
    (row) => `| ${escapeMdCell(pickText(row.label, locale))} | ${escapeMdCell(pickText(row.value, locale))} |`
  )
  sections.push(
    [
      heading('模型规格矩阵与计费规则', 'Model Specifications & Billing Rules'),
      '',
      isEn ? '| Specification | Details |' : '| 规格项 | 说明 |',
      '| --- | --- |',
      ...specRows,
      '',
      `### ${pickText(doc.billingTitle, locale)}`,
      '',
      '```text',
      pickText(doc.billingFormula, locale),
      '```',
      '',
      ...doc.billingDetails.map((item) => `- ${pickText(item, locale)}`),
    ].join('\n')
  )

  // Request Parameters
  const paramRows = doc.requestParams.map((p) => {
    const aliasText = p.aliases?.length ? ` (${isEn ? 'aliases' : '别名'}: ${p.aliases.map((a) => `\`${a}\``).join(', ')})` : ''
    return `| \`${p.name}\` | \`${p.type}\` | ${escapeMdCell(pickText(p.required, locale))} | ${p.defaultValue ? `\`${p.defaultValue}\`` : '—'} | ${escapeMdCell(pickText(p.description, locale))}${aliasText} |`
  })
  sections.push(
    [
      heading('核心请求参数', 'Request Parameters'),
      '',
      isEn
        ? '| Parameter | Type | Required | Default | Description |'
        : '| 参数 | 类型 | 必填 | 默认值 | 说明 |',
      '| --- | --- | --- | --- | --- |',
      ...paramRows,
      ...(doc.aliasNotes?.length
        ? ['', ...doc.aliasNotes.map((n) => `> ${pickText(n, locale)}`)]
        : []),
    ].join('\n')
  )

  // Scenarios (cURL + Python + TypeScript)
  const scenarioBlocks = doc.scenarios.map((sc) => {
    const noteLines = sc.notes?.length
      ? ['', ...sc.notes.map((n) => `> ${pickText(n, locale)}`)]
      : []
    const parts = [
      `### ${pickText(sc.title, locale)}`,
      '',
      pickText(sc.description, locale),
      ...noteLines,
      '',
      '#### cURL',
      '',
      '```bash',
      sc.buildCurl(baseUrl),
      '```',
      '',
      '#### Python',
      '',
      '```python',
      sc.buildPython(baseUrl),
      '```',
    ]
    if (sc.buildTypeScript) {
      parts.push('', '#### TypeScript', '', '```typescript', sc.buildTypeScript(baseUrl), '```')
    }
    return parts.join('\n')
  })
  sections.push(
    [
      heading('多场景代码示例（cURL / Python / TypeScript）', 'Code Examples (cURL / Python / TypeScript)'),
      '',
      ...scenarioBlocks,
    ].join('\n\n')
  )

  // Responses & Layer Metadata & Status Machine
  const submitRespHeading = doc.submitResponseTitle
    ? pickText(doc.submitResponseTitle, locale)
    : isEn
      ? 'Task Submission Response'
      : '创建任务响应示例'
  const queryRespHeading = doc.queryResponseTitle
    ? pickText(doc.queryResponseTitle, locale)
    : isEn
      ? 'Task Query Completed Response'
      : '查询任务完成响应示例'

  const responseParts: string[] = [
    heading(
      doc.statusMachine.length > 0 ? '响应示例与状态机' : '响应示例',
      doc.statusMachine.length > 0 ? 'Response Examples & Status Machine' : 'Response Examples'
    ),
    '',
    `### ${submitRespHeading}`,
    '',
    '```json',
    doc.submitResponseExample,
    '```',
    '',
    `### ${queryRespHeading}`,
    '',
    '```json',
    doc.queryResponseExample,
    '```',
  ]

  if (doc.responseNotes?.length) {
    responseParts.push('', ...doc.responseNotes.map((n) => `> ${pickText(n, locale)}`))
  }

  for (const extra of doc.extraResponseExamples ?? []) {
    responseParts.push('', `### ${pickText(extra.title, locale)}`)
    if (extra.description) {
      responseParts.push('', pickText(extra.description, locale))
    }
    responseParts.push('', `\`\`\`${extra.lang ?? 'json'}`, extra.json, '```')
  }

  if (doc.layerMetadataFields?.length) {
    responseParts.push(
      '',
      isEn ? '### Layer Metadata Fields' : '### 图层元数据字段说明',
      '',
      isEn ? '| Field | Type | Description |' : '| 字段 | 类型 | 说明 |',
      '| --- | --- | --- |',
      ...doc.layerMetadataFields.map(
        (f) => `| \`${f.field}\` | \`${f.type}\` | ${escapeMdCell(pickText(f.description, locale))} |`
      )
    )
  }

  if (doc.statusMachine.length > 0) {
    responseParts.push(
      '',
      isEn ? '### Task Status Machine' : '### 状态机说明',
      '',
      isEn ? '| Status | Meaning | Recommended Action |' : '| 状态 | 含义 | 处理建议 |',
      '| --- | --- | --- |',
      ...doc.statusMachine.map(
        (s) =>
          `| \`${s.status}\` | ${escapeMdCell(pickText(s.meaning, locale))} | ${escapeMdCell(pickText(s.action, locale))} |`
      )
    )
  }
  sections.push(responseParts.join('\n'))

  // Unified Task Query & Gateway Boundaries / Notices
  if (doc.gatewayNotices?.length) {
    const isVolc = doc.mediaType === 'volcengine_official'
    const noticeLines: string[] = [
      heading(
        doc.isSync || isVolc ? '网关特有注意事项与行为边界' : '统一任务查询 GET /v1/tasks/{task_id} 与公共边界',
        doc.isSync || isVolc
          ? 'Gateway Notes & Behavioral Boundaries'
          : 'Unified Task Query (GET /v1/tasks/{task_id}) & Common Boundaries'
      ),
      '',
    ]

    if (!doc.isSync && !isVolc) {
      noticeLines.push(
        isEn
          ? '| Media Type | Native Endpoint | Response Envelope | Status Enum | `usage` Field |'
          : '| 任务类型 | 复用原生接口 | 响应包络格式 | 状态枚举 | `usage` 字段说明 |',
        '| --- | --- | --- | --- | --- |',
        ...UNIFIED_TASK_ENVELOPE_ROWS.map(
          (row) =>
            `| ${escapeMdCell(pickText(row.mediaType, locale))} | \`${row.nativeEndpoint}\` | ${escapeMdCell(pickText(row.envelope, locale))} | \`${row.statusValues}\` | ${escapeMdCell(pickText(row.usageNote, locale))} |`
        ),
        ''
      )
    }

    for (const notice of doc.gatewayNotices) {
      noticeLines.push(`- **${pickText(notice.title, locale)}**：${pickText(notice.detail, locale)}`)
    }
    sections.push(noticeLines.join('\n'))
  }

  // Troubleshooting
  sections.push(
    [
      heading('常见错误与排查', 'Common Errors & Troubleshooting'),
      '',
      isEn ? '| Error / Condition | Common Cause | Resolution |' : '| 错误码 / 场景 | 常见原因 | 处理方式 |',
      '| --- | --- | --- |',
      ...doc.troubleshooting.map(
        (tr) =>
          `| ${escapeMdCell(pickText(tr.condition, locale))} | ${escapeMdCell(pickText(tr.cause, locale))} | ${escapeMdCell(pickText(tr.solution, locale))} |`
      ),
    ].join('\n')
  )

  // Full 143 Voices Table for seed-audio-1.5
  if (doc.hasVoicesTable) {
    const voiceRows = SEED_AUDIO_VOICES.map(
      (v) =>
        `| ${escapeMdCell(v.name)} | \`${v.voice_id}\` | ${escapeMdCell(v.gender)} | ${escapeMdCell(v.age)} | ${escapeMdCell(v.language)} | ${escapeMdCell(v.style)} |`
    )
    sections.push(
      [
        heading(
          `官方可用音色列表（共 ${SEED_AUDIO_VOICE_COUNT} 个）`,
          `Official Voice List (${SEED_AUDIO_VOICE_COUNT} Voices)`
        ),
        '',
        isEn
          ? '> No public voice list GET API is provided; copy `voice_id` directly from the table below.'
          : '> 平台暂未提供公开的音色列表 GET 接口，请直接从下表检索并复制 `voice_id`。',
        '',
        isEn
          ? '| Voice Name | `voice_id` | Gender | Age | Language | Style |'
          : '| 音色名称 | `voice_id` | 性别 | 年龄 | 语言 | 风格 |',
        '| --- | --- | --- | --- | --- | --- |',
        ...voiceRows,
      ].join('\n')
    )
  }

  return `${sections.join('\n\n---\n\n')}\n`
}

export function downloadModelDocMarkdown(
  doc: AsyncModelDocSpec,
  options: GenerateModelDocMarkdownOptions = {}
): { filename: string; markdown: string } {
  const markdown = generateModelDocMarkdown(doc, options)
  const filename = doc.exportFilename ?? `${doc.id}-api-doc.md`

  const blob = new Blob([markdown], { type: 'text/markdown;charset=utf-8' })
  const objectUrl = URL.createObjectURL(blob)
  try {
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = filename
    link.style.display = 'none'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  } finally {
    URL.revokeObjectURL(objectUrl)
  }

  return { filename, markdown }
}
