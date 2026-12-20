/**
 * 用户侧 11 款异步多模态模型独立接口文档数据源与 Markdown 生成 / 下载引擎。
 *
 * 覆盖模型（统一标准公开名）：
 * - 异步视频（9）：seedance-2.6-flash, seedance-2.6, seedance-2.5, seedance-2.5-flash,
 *                  seedance-2.0, seedance-2.0-fast, seedance-2.0-mini, happywan, happywan-prime
 * - 异步音频（1）：seed-audio-1.5（关联全部 143 个官方音色）
 * - 异步图片（1）：seedream-5.5（含像素分档与原生图层拆解）
 */

import { SEED_AUDIO_VOICES, SEED_AUDIO_VOICE_COUNT } from './seedAudioVoices'
import { formatScaled } from '@/utils/pricing'

export type AsyncDocLocale = 'zh' | 'en'
export type AsyncMediaType = 'video' | 'audio' | 'image'
export type AsyncPlatform = 'async_video' | 'async_audio' | 'async_image'
export type AsyncBillingRule = 'output_only' | 'output_plus_input' | 'audio_ceil_sec' | 'image_tier'

export interface LocalizedText {
  zh: string
  en: string
}

export interface ApiEndpointSpec {
  method: 'POST' | 'GET'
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
}

export interface LayerFieldDocRow {
  field: string
  type: string
  description: LocalizedText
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

export interface AsyncModelDocSpec {
  id: string
  displayName: string
  mediaType: AsyncMediaType
  platform: AsyncPlatform
  aliases?: string[]
  badge: LocalizedText
  summary: LocalizedText
  protocolNote: LocalizedText
  resolutions: string[]
  defaultResolution?: string
  durationRange?: string
  supportsAutoDuration?: boolean
  ratios?: string[]
  supportsAdaptiveRatio?: boolean
  adaptiveRatioRequiresVideo?: boolean
  supportsAutoRatio?: boolean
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
  submitResponseExample: string
  queryResponseExample: string
  extraResponseExamples?: ExtraResponseExample[]
  layerMetadataFields?: LayerFieldDocRow[]
  statusMachine: StatusMachineRow[]
  troubleshooting: TroubleshootingRow[]
  hasVoicesTable?: boolean
}

// ── Live Model Plaza Pricing Types (local safe mirrors for independent compilation) ──

export interface LiveAsyncVideoResolutionPrice {
  without_video_input_price_per_sec?: number
  with_video_input_price_per_sec?: number
}

export interface LiveAsyncVideoPricing {
  video_input_duration_rule?: 'output_only' | 'output_plus_input'
  without_video_input_price_per_sec?: number
  with_video_input_price_per_sec?: number
  resolution_prices?: Partial<Record<'480p' | '720p' | '1080p' | '4k', LiveAsyncVideoResolutionPrice>>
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

export interface LiveModelGroupPrice {
  groupId: number
  groupName: string
  groupDescription?: string
  isExclusive?: boolean
  platform: string
  rateMultiplier: number
  userRateMultiplier?: number
  effectiveRate: number
  pricingConfigured: boolean
  mediaType: AsyncMediaType
  asyncPricing?: LiveAsyncPricing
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
const STANDARD_VIDEO_RATIOS = ['21:9', '16:9', '4:3', '1:1', '3:4', '9:16']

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

function escapeMdCell(value: string): string {
  return value.replace(/\|/g, '\\|').replace(/\r?\n/g, '<br>')
}

// ── Shared Reference Media Direct Upload Snippets (≤ 50 MB) ──

export const OSS_PRESIGN_RESPONSE_EXAMPLE = `{
  "upload_id": "upl_01j9example0001",
  "method": "PUT",
  "upload_url": "https://upload.example.com/uploads/20261220/upl_01j9example0001.mp4?signature=...",
  "headers": {
    "Content-Type": "video/mp4"
  },
  "public_url": "https://cdn.example.com/uploads/20261220/upl_01j9example0001.mp4",
  "media_type": "video",
  "max_size_bytes": 52428800,
  "expires_at": "2026-12-20T06:00:00Z"
}`

function sampleFileForMediaType(mediaType: AsyncMediaType): {
  presignMediaType: string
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
      return {
        presignMediaType: 'image',
        filename: 'reference.png',
        contentType: 'image/png',
        sizeBytes: 2097152,
      }
    default:
      return {
        presignMediaType: 'video',
        filename: 'reference.mp4',
        contentType: 'video/mp4',
        sizeBytes: 12582912,
      }
  }
}

export function buildOssPresignCurl(baseUrl: string, mediaType: AsyncMediaType): string {
  const base = normalizeBaseUrl(baseUrl)
  const sample = sampleFileForMediaType(mediaType)
  return `# Step 1: 申请单次安全直传地址（单文件硬上限 ≤ 50 MB，不经过应用服务器）
PRESIGN_JSON=$(curl --fail-with-body -sS -X POST "${base}/v1/media/upload-presign" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "media_type": "${sample.presignMediaType}",
    "filename": "${sample.filename}",
    "content_type": "${sample.contentType}",
    "file_size": ${sample.sizeBytes},
    "upload_mode": "put"
  }')

UPLOAD_URL=$(echo "$PRESIGN_JSON" | jq -r '.upload_url')
PUBLIC_URL=$(echo "$PRESIGN_JSON" | jq -r '.public_url')

# Step 2: 客户端直接将文件 PUT 至预签名直传地址（不要附加平台 Authorization 头）
curl --fail-with-body -X PUT "$UPLOAD_URL" \\
  -H "Content-Type: ${sample.contentType}" \\
  --upload-file "./${sample.filename}"

# Step 3: 将返回的 PUBLIC_URL 传入异步任务请求参数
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
assert FILE_SIZE <= 50 * 1024 * 1024, "Single file must be <= 50 MB"

# 1) 申请单次安全直传地址（单文件 ≤ 50 MB，不经过应用服务器）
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

# 2) 客户端直接上传至对象存储（仅携带响应返回的 headers，严禁附加平台 API Key）
with open(FILE_PATH, "rb") as fp:
    put_resp = requests.put(
        info["upload_url"],
        headers=info.get("headers") or {"Content-Type": "${sample.contentType}"},
        data=fp,
        timeout=120,
    )
    put_resp.raise_for_status()

public_url = info["public_url"]
print("Uploaded asset URL:", public_url)`
}

// ── Video Model Factory (Unified Downstream Video Protocol) ──

interface VideoModelConfig {
  id: string
  displayName: string
  upstreamAlias: string
  badge: LocalizedText
  summary: LocalizedText
  resolutions: string[]
  defaultResolution: string
  minDuration: number
  minDurationWithVideo: number
  maxDuration: number
  defaultDuration: number
  allowAutoDuration: boolean
  allowAdaptiveRatio: boolean
  adaptiveRatioRequiresVideo?: boolean
  allowAutoRatio: boolean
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

# 2) 轮询任务状态（建议每 5~10 秒）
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

function buildVideoModelDoc(cfg: VideoModelConfig): AsyncModelDocSpec {
  const supportedModes: string[] = ['t2v', 'first_frame', 'first_last_frame', 'reference']
  if (cfg.allowedTaskTypes?.includes('edit')) supportedModes.push('edit')
  if (cfg.allowedTaskTypes?.includes('extend')) supportedModes.push('extend')
  if (cfg.allowDraft) supportedModes.push('draft')

  const ratioList = [...STANDARD_VIDEO_RATIOS]
  if (cfg.allowAdaptiveRatio) ratioList.push('adaptive')
  if (cfg.allowAutoRatio) ratioList.push('auto')

  const durationTextZh =
    cfg.minDurationWithVideo > cfg.minDuration
      ? `${cfg.minDuration}～${cfg.maxDuration} 秒整数（携带参考视频时需 ${cfg.minDurationWithVideo}～${cfg.maxDuration} 秒），默认 ${cfg.defaultDuration} 秒${cfg.allowAutoDuration ? '；携带参考视频时支持 -1 自动匹配时长' : '；不支持 -1'}`
      : `${cfg.minDuration}～${cfg.maxDuration} 秒整数，步长 1 秒，默认 ${cfg.defaultDuration} 秒${cfg.allowAutoDuration ? '；携带参考视频时支持 -1 自动匹配时长' : '；不支持 -1'}`

  const durationTextEn =
    cfg.minDurationWithVideo > cfg.minDuration
      ? `${cfg.minDuration}-${cfg.maxDuration}s integer (${cfg.minDurationWithVideo}-${cfg.maxDuration}s with reference video), default ${cfg.defaultDuration}s${cfg.allowAutoDuration ? '; supports -1 to auto-match first reference video duration' : '; does not support -1'}`
      : `${cfg.minDuration}-${cfg.maxDuration}s integer (1s step), default ${cfg.defaultDuration}s${cfg.allowAutoDuration ? '; supports -1 to auto-match first reference video duration' : '; does not support -1'}`

  const ratioTextZh = cfg.allowAdaptiveRatio
    ? cfg.adaptiveRatioRequiresVideo
      ? `${STANDARD_VIDEO_RATIOS.join('、')}，以及 adaptive（仅携带参考视频时可用，不支持 auto）`
      : `${STANDARD_VIDEO_RATIOS.join('、')}，以及 adaptive / auto（自动匹配参考素材画幅）`
    : `${STANDARD_VIDEO_RATIOS.join('、')}（默认 ${cfg.defaultResolution ? '16:9' : '16:9'}；不支持 adaptive / auto）`

  const ratioTextEn = cfg.allowAdaptiveRatio
    ? cfg.adaptiveRatioRequiresVideo
      ? `${STANDARD_VIDEO_RATIOS.join(', ')}, plus adaptive (only when reference_video is provided; auto not supported)`
      : `${STANDARD_VIDEO_RATIOS.join(', ')}, plus adaptive / auto (auto-match input media aspect ratio)`
    : `${STANDARD_VIDEO_RATIOS.join(', ')} (default 16:9; adaptive / auto not supported)`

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
            zh: '任务失败或审核拦截自动 100% 全额退还预扣额度；轮询查询与下载成片不产生额外费用。',
            en: 'Failed tasks are 100% automatically refunded. Polling status and downloading outputs incur no extra charges.',
          },
        ]
      : [
          {
            zh: '是否携带参考视频决定命中的单价档位（无参考视频 / 含参考视频），但参考视频本身时长绝不叠加进计费秒数。',
            en: 'Including reference videos selects the with-video-input tier rate, while reference video duration is never added to billable seconds.',
          },
          {
            zh: '提交时按请求 duration（默认 5 秒）预扣额度，完成后严格按实际成片秒数多退少补。',
            en: 'Pre-held by requested duration (default 5s) on submission and reconciled to actual output duration upon completion.',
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
            zh: '任务失败或超时自动 100% 全额退还预扣额度；轮询与下载不扣费。',
            en: 'Failed or timed-out tasks are 100% automatically refunded. Polling and downloads are free.',
          },
        ]

  const endpoints: ApiEndpointSpec[] = [
    {
      method: 'POST',
      path: '/v1/media/upload-presign',
      compatPaths: ['/v1/uploads/presign'],
      purpose: { zh: '参考素材安全直传（可选，≤50MB）', en: 'Reference Media Direct Upload Presign (Optional, <=50MB)' },
      description: {
        zh: '申请单次安全直传地址，将参考素材直接上传至对象存储获取公网 public_url，不经过应用服务器，单文件 ≤ 50 MB',
        en: 'Requests a single-use presigned direct upload URL to upload reference media directly to object storage and obtain public_url (no app-server relay, <= 50 MB per file).',
      },
    },
    {
      method: 'POST',
      path: '/v1/videos',
      compatPaths: ['/v1/video/generations', '/api/v3/contents/generations/tasks'],
      purpose: { zh: '创建异步视频任务', en: 'Create Async Video Task' },
      description: {
        zh: '统一视频提交入口，支持标准 content[] 与顶层便捷字段，返回统一 task_id；推荐附带 Idempotency-Key 防重复建单',
        en: 'Unified video task creation endpoint accepting standard content[] or top-level convenience fields. Supports Idempotency-Key.',
      },
    },
    {
      method: 'GET',
      path: '/v1/videos/{task_id}',
      compatPaths: ['/v1/tasks/{task_id}', '/v1/video/generations/{task_id}', '/api/v3/contents/generations/tasks/{task_id}'],
      purpose: { zh: '查询任务状态与产物', en: 'Query Task Status & Output' },
      description: {
        zh: '轮询统一状态机（queued / in_progress / completed / failed）、进度、video_url、artifacts 与 usage 计费明细',
        en: 'Polls unified status machine (queued / in_progress / completed / failed), progress, video_url, artifacts, and usage breakdown.',
      },
    },
    {
      method: 'GET',
      path: '/v1/videos/{task_id}/content',
      purpose: { zh: '下载成片视频', en: 'Download Video Content' },
      description: {
        zh: '鉴权后直接流式返回或 302 跳转至 MP4 成片（跳转至外部 CDN 时请勿附带平台 Authorization 头）',
        en: 'Streams or 302-redirects to the final MP4 output (do not forward Authorization header to third-party CDN redirects).',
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
        zh: '顶层首帧 / 尾帧公网图片 URL（各最多 1 张；传 last_frame 时必传 first_frame；不可与参考素材混传）',
        en: 'Top-level first/last frame public image URLs (max 1 each; last_frame requires first_frame; cannot mix with reference assets).',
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
      zh: '任务到达终态（completed / failed）后接收推送通知的公网 HTTP/HTTPS Webhook 地址',
      en: 'Public HTTP/HTTPS webhook URL notified upon terminal status (completed / failed).',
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
        : undefined,
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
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
    "resolution": "${cfg.defaultResolution}",
    "ratio": "16:9",
    "duration": ${cfg.defaultDuration},
    "generate_audio": true
  }'`
      },
      buildPython: (baseUrl) =>
        buildVideoPythonHelper(
          baseUrl,
          `{
    "model": "${cfg.id}",
    "prompt": "人物从暖光客厅缓缓推门步入阳光明媚的花园，镜头平稳跟随，光影自然过渡",
    "first_frame": "https://your-cdn.example.com/first-frame.png",
    "last_frame": "https://your-cdn.example.com/last-frame.png",
    "resolution": "${cfg.defaultResolution}",
    "ratio": "16:9",
    "duration": ${cfg.defaultDuration},
    "generate_audio": True,
}`,
          `demo-${cfg.id}-flf-001`
        ),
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
  "id": "task_vid_01j9example001",
  "task_id": "task_vid_01j9example001",
  "object": "video",
  "model": "${cfg.id}",
  "status": "queued",
  "progress": 0,
  "created_at": 1796671800
}`

  const queryResponseExample =
    cfg.billingRule === 'output_plus_input'
      ? `{
  "id": "task_vid_01j9example001",
  "task_id": "task_vid_01j9example001",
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
  "video_url": "https://cdn.example.com/video-jobs/task_vid_01j9example001/video.mp4",
  "artifacts": [
    {
      "kind": "video",
      "url": "https://cdn.example.com/video-jobs/task_vid_01j9example001/video.mp4",
      "duration": 5
    }
  ],
  "usage": {
    "output_video_duration": 5,
    "input_video_duration": 5,
    "billing_seconds": 10,
    "billing_rule": "output_plus_input",
    "seconds": 10,
    "video_count": 1
  },
  "error": null
}`
      : `{
  "id": "task_vid_01j9example001",
  "task_id": "task_vid_01j9example001",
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
  "video_url": "https://cdn.example.com/video-jobs/task_vid_01j9example001/video.mp4",
  "artifacts": [
    {
      "kind": "video",
      "url": "https://cdn.example.com/video-jobs/task_vid_01j9example001/video.mp4",
      "duration": 5
    }
  ],
  "usage": {
    "output_video_duration": 5,
    "billing_seconds": 5,
    "billing_rule": "output_only",
    "seconds": 5,
    "video_count": 1
  },
  "error": null
}`

  const statusMachine: StatusMachineRow[] = [
    {
      status: 'queued',
      meaning: { zh: '任务已入队等待调度', en: 'Queued and waiting for scheduling' },
      action: { zh: '继续轮询（建议每 5~10 秒）', en: 'Keep polling every 5-10 seconds' },
    },
    {
      status: 'in_progress',
      meaning: { zh: '视频生成中或正在完成结果处理与结算（95% 表示待终态结算）', en: 'Generating or finalizing output & settlement (95% means settling)' },
      action: { zh: '继续轮询直至终态', en: 'Continue polling until terminal status' },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与计费结算全部完成', en: 'Generation and settlement completed' },
      action: { zh: '读取 video_url / artifacts 并及时保存成片', en: 'Read video_url / artifacts and download promptly' },
    },
    {
      status: 'failed',
      meaning: { zh: '任务失败，预扣额度已自动 100% 全额退还', en: 'Task failed; pre-held balance automatically 100% refunded' },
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
      condition: { zh: 'HTTP 402 余额不足', en: 'HTTP 402 Insufficient Balance' },
      cause: {
        zh: '账户可用余额低于本次预扣金额（请求时长 × 对应档位单价 × 分组倍率）',
        en: 'Account balance is lower than the required pre-hold amount.',
      },
      solution: {
        zh: '充值余额，或降低 resolution / 缩短 duration 后重新提交',
        en: 'Top up balance, or reduce resolution / duration and retry.',
      },
    },
    {
      condition: { zh: '任务状态 failed 或素材读取失败', en: 'Status failed or asset fetch error' },
      cause: {
        zh: '参考素材 URL 无法公网匿名访问、格式不受支持或触发内容安全审核',
        en: 'Reference URL is unreachable publicly, unsupported format, or blocked by safety moderation.',
      },
      solution: {
        zh: '推荐先调用 POST /v1/media/upload-presign（≤50MB）直传至对象存储获取稳定公网 public_url 后重试；失败订单已自动全额退款',
        en: 'Use POST /v1/media/upload-presign (<=50MB) to get a reliable public_url and retry; failed tasks are auto-refunded.',
      },
    },
  ]

  return {
    id: cfg.id,
    displayName: cfg.displayName,
    mediaType: 'video',
    platform: 'async_video',
    aliases: cfg.upstreamAlias !== cfg.id ? [cfg.upstreamAlias] : undefined,
    badge: cfg.badge,
    summary: cfg.summary,
    protocolNote: {
      zh: '全部 9 款异步视频模型对外遵循 100% 统一视频接口协议（POST /v1/videos · GET /v1/videos/{task_id} · GET /v1/videos/{task_id}/content · POST /v1/media/upload-presign），只需切换 model 字段即可无缝迁移。',
      en: 'All 9 async video models share the 100% unified downstream video protocol (POST /v1/videos, GET /v1/videos/{task_id}, GET /v1/videos/{task_id}/content, POST /v1/media/upload-presign). Switch models simply by changing the model field.',
    },
    resolutions: cfg.resolutions,
    defaultResolution: cfg.defaultResolution,
    durationRange: `${cfg.minDuration}~${cfg.maxDuration}s`,
    supportsAutoDuration: cfg.allowAutoDuration,
    ratios: ratioList,
    supportsAdaptiveRatio: cfg.allowAdaptiveRatio,
    adaptiveRatioRequiresVideo: cfg.adaptiveRatioRequiresVideo,
    supportsAutoRatio: cfg.allowAutoRatio,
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
    ],
    requestParams,
    aliasNotes: [
      {
        zh: '支持标准 content[] 与统一顶层字段（prompt / first_frame / last_frame / reference_images / reference_videos / reference_audios / task_type）二选一，网关会自动规范化转译。',
        en: 'Use either standard content[] or unified top-level fields (prompt, first_frame, last_frame, reference_images/videos/audios, task_type); the gateway normalizes them cleanly.',
      },
      {
        zh: '切勿在 content[] 与顶层别名中重复传入同一份素材 URL，以免导致重复计数或超限。',
        en: 'Do not duplicate the same asset URL in both content[] and top-level aliases.',
      },
    ],
    scenarios,
    submitResponseExample,
    queryResponseExample,
    statusMachine,
    troubleshooting,
  }
}

// ── 9 Video Models ──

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
]

// ── 1 Audio Model: seed-audio-1.5 ──

const SEED_AUDIO_DOC: AsyncModelDocSpec = {
  id: 'seed-audio-1.5',
  displayName: 'Seed Audio 1.5',
  mediaType: 'audio',
  platform: 'async_audio',
  badge: { zh: '语音合成 · 多模态配音 · 143 官方音色', en: 'TTS · Omni-Dubbing · 143 Voices' },
  summary: {
    zh: 'Seed Audio 1.5 高自然度语音合成与多模态配音模型，支持文本朗读（text-reading，143 个官方音色）与多模态视频/图/音配音（omni-dubbing），按实际输出音频时长向上取整整秒结算。',
    en: 'Seed Audio 1.5 natural TTS and multimodal dubbing model supporting text-reading (143 official voices) and omni-dubbing, billed per ceiling integer second of actual output audio.',
  },
  protocolNote: {
    zh: '异步音频专用接口（POST /v1/audio/generations · GET /v1/audio/tasks/{task_id} · GET /v1/audio/tasks/{task_id}/content），同时兼容 GET /v1/tasks/{task_id} 统一查询与 POST /v1/media/upload-presign 素材直传。',
    en: 'Async audio endpoints (POST /v1/audio/generations, GET /v1/audio/tasks/{task_id}, GET /v1/audio/tasks/{task_id}/content), compatible with GET /v1/tasks/{task_id} and POST /v1/media/upload-presign.',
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
      purpose: { zh: '参考素材安全直传（可选，≤50MB）', en: 'Reference Media Direct Upload Presign (Optional, <=50MB)' },
      description: {
        zh: '申请单次安全直传地址，将 omni-dubbing 参考视频/音频/图片直接上传至对象存储获取公网 URL，不经过应用服务器，单文件 ≤ 50 MB',
        en: 'Requests a single-use presigned URL to upload omni-dubbing reference media directly to object storage (no app-server relay, <= 50 MB per file).',
      },
    },
    {
      method: 'POST',
      path: '/v1/audio/generations',
      purpose: { zh: '创建异步音频任务', en: 'Create Async Audio Task' },
      description: {
        zh: '提交 text-reading 或 omni-dubbing 任务，返回 data[0].task_id',
        en: 'Submits text-reading or omni-dubbing generation job and returns data[0].task_id.',
      },
    },
    {
      method: 'GET',
      path: '/v1/audio/tasks/{task_id}',
      compatPaths: ['/v1/tasks/{task_id}'],
      purpose: { zh: '查询音频任务状态与产物', en: 'Query Audio Task Status & Result' },
      description: {
        zh: '轮询任务状态（pending / processing / completed / failed），完成后从 data.result.audios[0].url 获取音频直链',
        en: 'Polls task status (pending / processing / completed / failed) and retrieves audio URLs and usage upon completion.',
      },
    },
    {
      method: 'GET',
      path: '/v1/audio/tasks/{task_id}/content',
      purpose: { zh: '下载成品音频', en: 'Download Audio File' },
      description: {
        zh: '鉴权后直接流式返回或 302 跳转至成品音频直链',
        en: 'Streams or 302-redirects to the final generated audio file.',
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
      label: { zh: '官方音色数量', en: 'Official Voice Library' },
      value: { zh: `共 ${SEED_AUDIO_VOICE_COUNT} 个官方音色（文末含完整可检索音色表）`, en: `${SEED_AUDIO_VOICE_COUNT} official voices (full searchable table included below)` },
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
        zh: '任务终态（completed / failed）回调地址（须为公网 HTTP/HTTPS 地址）',
        en: 'Public HTTP/HTTPS webhook callback URL for terminal task status.',
      },
    },
  ],
  scenarios: [
    {
      id: 'text-reading',
      title: { zh: '1. 文本朗读（text-reading）', en: '1. Text Reading (text-reading)' },
      description: {
        zh: '指定官方 voice_id 合成高自然度语音；prompt 限 300 字符以内，不可传入任何参考媒体。',
        en: 'Synthesize natural speech with an official voice_id (prompt <= 300 chars; no media URLs).',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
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
HEADERS = {"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"}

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
    },
    {
      id: 'omni-dubbing-video',
      title: { zh: '2. 多模态视频配音（omni-dubbing）', en: '2. Multimodal Video Dubbing (omni-dubbing)' },
      description: {
        zh: '传入 video_urls（最多 1 条）并可搭配 audio_urls（最多 6 条），由模型结合画面节奏自动配音与配乐；触发「含参考视频」计费档位。',
        en: 'Pass video_urls (<=1) and optional audio_urls (<=6) for synchronized narration and SFX; activates with-video-input billing tier.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/audio/generations" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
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
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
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
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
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
    },
  ],
  submitResponseExample: `{
  "code": 200,
  "data": [
    {
      "status": "submitted",
      "task_id": "task_aud_01j9example001"
    }
  ]
}`,
  queryResponseExample: `{
  "code": 200,
  "data": {
    "id": "task_aud_01j9example001",
    "task_id": "task_aud_01j9example001",
    "model": "seed-audio-1.5",
    "scenario": "text-reading",
    "status": "completed",
    "progress": 100,
    "created": 1796291637,
    "completed_at": 1796291732,
    "result": {
      "audios": [
        {
          "url": "https://cdn.example.com/audio-jobs/task_aud_01j9example001/audio.mp3",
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
  extraResponseExamples: [
    {
      title: { zh: '失败响应示例', en: 'Failed Response Example' },
      json: `{
  "code": 200,
  "data": {
    "id": "task_aud_01j9example001",
    "task_id": "task_aud_01j9example001",
    "model": "seed-audio-1.5",
    "scenario": "text-reading",
    "status": "failed",
    "progress": 100,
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
      meaning: { zh: '排队中，等待音频推理节点受理', en: 'Queued and waiting for audio worker' },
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
      action: { zh: '读取 data.result.audios[0].url 播放或下载', en: 'Read data.result.audios[0].url' },
    },
    {
      status: 'failed',
      meaning: { zh: '生成失败或超时，预扣额度已自动全额退还', en: 'Failed or timed out; pre-hold refunded' },
      action: { zh: '检查 data.error.message 修正后重试', en: 'Inspect data.error.message and retry' },
    },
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
      condition: { zh: '素材下载失败或超出 50MB 直传限制', en: 'Asset unreachable or >50MB direct upload' },
      cause: {
        zh: '外部参考音/视频链接需要登录鉴权或公网超时',
        en: 'Reference URL requires authentication or timed out publicly.',
      },
      solution: {
        zh: '使用 POST /v1/media/upload-presign（≤50MB）直传至对象存储获取稳定 public_url 后重试',
        en: 'Upload via POST /v1/media/upload-presign (<=50MB) to get a public URL and retry.',
      },
    },
  ],
  hasVoicesTable: true,
}

// ── 1 Image Model: seedream-5.5 ──

const SEEDREAM_IMAGE_DOC: AsyncModelDocSpec = {
  id: 'seedream-5.5',
  displayName: 'Seedream 5.5',
  mediaType: 'image',
  platform: 'async_image',
  badge: { zh: '1K/1.5K/2K · 14图融合 · 原生图层拆解', en: '1K/1.5K/2K · 14-Img Fusion · Layers' },
  summary: {
    zh: 'Seedream 5.5 专业级异步生图与图层拆解模型，支持文生图、多图融合（最多 14 张）、自定义像素尺寸（WxH，921,600~4,624,220 px）以及原生透明图层拆解（layer_max_count: 2~30）。',
    en: 'Seedream 5.5 async image generation & native layer decomposition model supporting text-to-image, up to 14 reference images, custom WxH pixel sizes (921,600-4,624,220 px), and transparent layer splitting (2-30 layers).',
  },
  protocolNote: {
    zh: '异步图片接口：POST /v1/images/tasks（兼容 /v1/images/generations、/v1/images/edits，返回 HTTP 202）、GET /v1/images/tasks/{task_id}（兼容 /v1/images/generations/{task_id}、/v1/tasks/{task_id}）、GET /v1/images/{task_id}/content 与 POST /v1/media/upload-presign。',
    en: 'Async image endpoints: POST /v1/images/tasks (compat: /v1/images/generations, /v1/images/edits, HTTP 202), GET /v1/images/tasks/{task_id}, GET /v1/images/{task_id}/content, and POST /v1/media/upload-presign.',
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
      purpose: { zh: '参考图片安全直传（可选，≤50MB）', en: 'Reference Image Direct Upload Presign (Optional, <=50MB)' },
      description: {
        zh: '申请单次安全直传地址，将本地参考图片直接上传至对象存储获取公网 public_url，不经过应用服务器，单文件 ≤ 50 MB',
        en: 'Requests a single-use presigned URL to upload local reference images directly to object storage (no app-server relay, <= 50 MB) and obtain a public_url.',
      },
    },
    {
      method: 'POST',
      path: '/v1/images/tasks',
      compatPaths: ['/v1/images/generations', '/v1/images/edits'],
      purpose: { zh: '提交生图 / 融合 / 图层拆解任务', en: 'Create Image / Fusion / Layer Task' },
      description: {
        zh: '异步提交任务，返回 HTTP 202 与任务 ID（task_...）',
        en: 'Submits async image task and returns HTTP 202 with task_id.',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/tasks/{task_id}',
      compatPaths: ['/v1/images/generations/{task_id}', '/v1/tasks/{task_id}'],
      purpose: { zh: '查询任务状态与图片 / 图层结果', en: 'Query Task Status & Images/Layers' },
      description: {
        zh: '返回状态、data / images / urls 及图层元数据（z_index / background / name / bounding_box）',
        en: 'Returns status, data/images/urls, and layer metadata (z_index, background, name, bounding_box).',
      },
    },
    {
      method: 'GET',
      path: '/v1/images/{task_id}/content',
      purpose: { zh: '下载成品图片（支持 ?index=N）', en: 'Download Output Image (?index=N)' },
      description: {
        zh: '鉴权后返回或 302 跳转至第 N 张成品图（默认 index=0；跳转至外部文件地址时请勿附带平台 Authorization 头）',
        en: 'Streams or 302-redirects to artifact #N (default index=0; do not forward Authorization header to external download redirects).',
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
  ],
  scenarios: [
    {
      id: 't2i',
      title: { zh: '1. 文生图（2K / 自定义像素 WxH）', en: '1. Text-to-Image (2K / Custom WxH)' },
      description: {
        zh: '通过 resolution 指定 1K / 1.5K / 2K 或自定义像素尺寸（如 2048x1152），提交成功返回 HTTP 202。',
        en: 'Specify 1K/1.5K/2K or custom WxH pixel dimensions in resolution; returns HTTP 202.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/tasks" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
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
HEADERS = {"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"}

def run_seedream(payload: dict, timeout: int = 180) -> dict:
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
    },
    {
      id: 'multi-image-fusion',
      title: { zh: '2. 图生图 / 多图融合（最多 14 张）', en: '2. Image Edit & Multi-Image Fusion (up to 14)' },
      description: {
        zh: '在 reference_images 中按顺序传入 1~14 张公网图片 URL（可用 /v1/images/tasks 或 /v1/images/edits），在 prompt 中按序号描述编辑与融合要求。',
        en: 'Pass 1-14 public image URLs in reference_images via /v1/images/tasks or /v1/images/edits and reference them by order in prompt.',
      },
      buildCurl: (baseUrl) => {
        const base = normalizeBaseUrl(baseUrl)
        return `curl --fail-with-body -X POST "${base}/v1/images/edits" \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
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
    headers={"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"},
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
print("Task submitted:", resp.json())`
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
HEADERS = {"Authorization": f"Bearer {API_KEY}", "Content-Type": "application/json"}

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
        for img in data["images"]:
            layer = img.get("layer", {})
            print(layer.get("z_index"), layer.get("background"), layer.get("name"), img["size"], img["url"])
        break
    if data["status"] == "failed":
        raise RuntimeError(data.get("error"))
    time.sleep(2)`
      },
    },
  ],
  submitResponseExample: `{
  "id": "task_img_01j9example001",
  "task_id": "task_img_01j9example001",
  "object": "image.generation.task",
  "model": "seedream-5.5",
  "status": "queued",
  "progress": 0
}`,
  queryResponseExample: `{
  "id": "task_img_01j9example001",
  "task_id": "task_img_01j9example001",
  "object": "image",
  "model": "seedream-5.5",
  "status": "completed",
  "progress": 100,
  "error": null,
  "data": [
    {
      "url": "https://cdn.example.com/images/task_img_01j9example001.png",
      "size": "2048x2048"
    }
  ],
  "images": [
    {
      "url": "https://cdn.example.com/images/task_img_01j9example001.png",
      "size": "2048x2048"
    }
  ],
  "urls": [
    "https://cdn.example.com/images/task_img_01j9example001.png"
  ]
}`,
  extraResponseExamples: [
    {
      title: { zh: '图层拆解完成响应示例', en: 'Layer Decomposition Completed Response' },
      description: {
        zh: 'images 数组按 z_index 从底到顶返回不透明底图与全部透明前景 PNG 图层及其画布坐标。',
        en: 'images array returns opaque background and transparent foreground PNG layers ordered by z_index with bounding boxes.',
      },
      json: `{
  "id": "task_layer_01j9example001",
  "task_id": "task_layer_01j9example001",
  "object": "image",
  "model": "seedream-5.5",
  "status": "completed",
  "progress": 100,
  "error": null,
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
  ]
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
      meaning: { zh: '任务已入队等待调度', en: 'Queued and waiting' },
      action: { zh: '建议每 2~5 秒轮询一次', en: 'Poll every 2-5 seconds' },
    },
    {
      status: 'in_progress',
      meaning: { zh: '图片生成 / 图层拆解处理中', en: 'Generating image or decomposing layers' },
      action: { zh: '继续轮询直至终态', en: 'Continue polling until completion' },
    },
    {
      status: 'completed',
      meaning: { zh: '生成与按实际像素结算全部完成', en: 'Completed and pixel-tier settled' },
      action: { zh: '读取 images[] / urls[] 及时下载保存', en: 'Read images[] / urls[] and download promptly' },
    },
    {
      status: 'failed',
      meaning: { zh: '任务失败，预扣额度自动 100% 退还', en: 'Failed; pre-hold automatically 100% refunded' },
      action: { zh: '根据 error.code / error.message 修正后重试', en: 'Inspect error.code / error.message and retry' },
    },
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
      condition: { zh: 'invalid_reference_image_url', en: 'invalid_reference_image_url' },
      cause: { zh: '参考图传入了 Base64 / data: URI 或不可公网访问的内网链接', en: 'Reference image used Base64/data: URI or non-public URL' },
      solution: {
        zh: '先通过 POST /v1/media/upload-presign（≤50MB）直传至对象存储获取公网 public_url 再传入',
        en: 'Upload via POST /v1/media/upload-presign (<=50MB) to obtain a public HTTPS URL.',
      },
    },
  ],
}

// ── Exported Full Catalog (11 Models) ──

export const ASYNC_MODEL_DOCS: readonly AsyncModelDocSpec[] = [
  ...VIDEO_MODEL_DOCS,
  SEED_AUDIO_DOC,
  SEEDREAM_IMAGE_DOC,
] as const

export const ASYNC_MODEL_IDS: readonly string[] = ASYNC_MODEL_DOCS.map((doc) => doc.id)

const MODEL_DOC_INDEX: Record<string, AsyncModelDocSpec> = (() => {
  const index: Record<string, AsyncModelDocSpec> = {}
  for (const doc of ASYNC_MODEL_DOCS) {
    index[doc.id.toLowerCase()] = doc
    for (const alias of doc.aliases ?? []) {
      index[alias.toLowerCase()] = doc
    }
  }
  return index
})()

export function canonicalizeAsyncModelId(raw: string | null | undefined): string {
  const key = (raw ?? '').trim().toLowerCase()
  if (!key) return ''
  return MODEL_DOC_INDEX[key]?.id ?? key
}

export function getAsyncModelDoc(modelId: string | null | undefined): AsyncModelDocSpec | undefined {
  const key = (modelId ?? '').trim().toLowerCase()
  if (!key) return undefined
  return MODEL_DOC_INDEX[key]
}

// ── Live Model Plaza Extraction (Runtime Type-Safe, Compatible Before/After Plaza Extension) ──

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}

function toFiniteNumber(value: unknown): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

function parseLiveAsyncPricing(raw: unknown): LiveAsyncPricing | undefined {
  if (!isRecord(raw)) return undefined
  const result: LiveAsyncPricing = {}

  if (isRecord(raw.video)) {
    const v = raw.video
    const videoPricing: LiveAsyncVideoPricing = {}
    if (v.video_input_duration_rule === 'output_only' || v.video_input_duration_rule === 'output_plus_input') {
      videoPricing.video_input_duration_rule = v.video_input_duration_rule
    }
    const withoutSec = toFiniteNumber(v.without_video_input_price_per_sec)
    const withSec = toFiniteNumber(v.with_video_input_price_per_sec)
    if (withoutSec !== undefined) videoPricing.without_video_input_price_per_sec = withoutSec
    if (withSec !== undefined) videoPricing.with_video_input_price_per_sec = withSec

    if (isRecord(v.resolution_prices)) {
      const resMap: Partial<Record<'480p' | '720p' | '1080p' | '4k', LiveAsyncVideoResolutionPrice>> = {}
      for (const resKey of VIDEO_RESOLUTION_ORDER) {
        const entry = v.resolution_prices[resKey]
        if (isRecord(entry)) {
          const item: LiveAsyncVideoResolutionPrice = {}
          const wo = toFiniteNumber(entry.without_video_input_price_per_sec)
          const wi = toFiniteNumber(entry.with_video_input_price_per_sec)
          if (wo !== undefined) item.without_video_input_price_per_sec = wo
          if (wi !== undefined) item.with_video_input_price_per_sec = wi
          if (wo !== undefined || wi !== undefined) {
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

    for (const rawModel of rawGroup.models) {
      if (!isRecord(rawModel)) continue
      const rawName =
        (typeof rawModel.name === 'string' && rawModel.name.trim()) ||
        (typeof rawModel.id === 'string' && rawModel.id.trim()) ||
        ''
      if (!rawName) continue

      const doc = getAsyncModelDoc(rawName)
      if (!doc) continue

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
        platform: (typeof rawModel.platform === 'string' && rawModel.platform) || groupPlatform || doc.platform,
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
    }
  }

  return byModel
}

// ── Markdown Generator & Browser Downloader ──

function renderLivePricingMarkdown(
  doc: AsyncModelDocSpec,
  liveGroupPrices: LiveModelGroupPrice[] | undefined,
  locale: AsyncDocLocale
): string {
  const isEn = locale === 'en'
  const lines: string[] = []
  lines.push(isEn ? '## Live Group Availability & Pricing' : '## 二、当前可用分组与实时价格')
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

    if (!gp.pricingConfigured || !gp.asyncPricing) {
      lines.push(isEn ? '> Pricing is not configured in this group yet.' : '> 该分组暂未配置此模型单价，请联系管理员确认。')
      lines.push('')
      continue
    }

    if (doc.mediaType === 'video' && gp.asyncPricing.video) {
      const vp = gp.asyncPricing.video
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
      const resKeys = (gp.resolutions?.length ? gp.resolutions : doc.resolutions).filter((r) =>
        ['480p', '720p', '1080p', '4k'].includes(r)
      ) as Array<'480p' | '720p' | '1080p' | '4k'>

      for (const r of resKeys) {
        const tier = vp.resolution_prices?.[r]
        const wo = tier?.without_video_input_price_per_sec ?? vp.without_video_input_price_per_sec
        const wi = tier?.with_video_input_price_per_sec ?? vp.with_video_input_price_per_sec
        lines.push(`| \`${r}\` | ${formatAsyncPrice(wo, gp.effectiveRate)} | ${formatAsyncPrice(wi, gp.effectiveRate)} |`)
      }
      lines.push('')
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
      lines.push('')
    }
  }

  return lines.join('\n').trimEnd()
}

export function generateModelDocMarkdown(
  doc: AsyncModelDocSpec,
  options: GenerateModelDocMarkdownOptions = {}
): string {
  const locale: AsyncDocLocale = options.locale === 'en' ? 'en' : 'zh'
  const isEn = locale === 'en'
  const baseUrl = normalizeBaseUrl(options.baseUrl)
  const sections: string[] = []

  // Header
  sections.push(
    [
      `# ${doc.displayName} (\`${doc.id}\`) ${isEn ? 'API Documentation' : '异步接口文档'}`,
      '',
      pickText(doc.summary, locale),
      '',
      `- **${isEn ? 'Canonical Model ID' : '标准模型 ID'}**：\`${doc.id}\``,
      `- **${isEn ? 'Base URL' : '服务地址（Base URL）'}**：\`${baseUrl}\``,
      `- **${isEn ? 'Authentication' : '鉴权请求头'}**：\`Authorization: Bearer $API_KEY\``,
      ...(doc.mediaType === 'video'
        ? [
            `- **${isEn ? 'Idempotency Header (Recommended)' : '幂等请求头（推荐）'}**：\`Idempotency-Key: <unique-key>\``,
          ]
        : []),
      '',
      `> ${pickText(doc.protocolNote, locale)}`,
    ].join('\n')
  )

  // Endpoints
  const endpointRows = doc.endpoints.map((ep) => {
    const fullPath = `${ep.method} ${baseUrl}${ep.path}`
    const compat = ep.compatPaths?.length ? ep.compatPaths.map((p) => `\`${p}\``).join('、') : '—'
    return `| ${escapeMdCell(pickText(ep.purpose, locale))} | \`${fullPath}\` | ${compat} | ${escapeMdCell(pickText(ep.description, locale))} |`
  })
  sections.push(
    [
      isEn ? '## 1. Unified API Endpoints' : '## 一、接口概览',
      '',
      isEn
        ? '| Purpose | Recommended Endpoint | Compatible Endpoints | Description |'
        : '| 用途 | 推荐接口 | 兼容入口 | 说明 |',
      '| --- | --- | --- | --- |',
      ...endpointRows,
    ].join('\n')
  )

  // Live Group Pricing
  sections.push(renderLivePricingMarkdown(doc, options.liveGroupPrices, locale))

  // Reference Media Direct Upload (<= 50MB)
  sections.push(
    [
      isEn
        ? '## 3. Reference Media Direct Upload (Optional, <= 50 MB)'
        : '## 三、参考素材安全直传（可选，≤ 50 MB）',
      '',
      isEn
        ? 'When reference images, videos, or audio files are stored locally or behind private networks, call `POST /v1/media/upload-presign` (alias `/v1/uploads/presign`) to request a single-use presigned direct upload URL. Upload reference media directly to object storage to obtain a public URL without passing through the application server (hard single-file size limit: **50 MB**), then pass the returned `public_url` into your async generation request.'
        : '若参考图片、视频或音频位于本地或内网，可先调用 `POST /v1/media/upload-presign`（兼容 `/v1/uploads/presign`）申请单次安全直传地址，将参考素材直接上传至对象存储获取公网 URL，不经过应用服务器，单文件 **≤ 50 MB**；上传完成后将返回的 `public_url` 传入异步生成任务即可。',
      '',
      isEn ? '### Presign Response Example' : '### 预签名响应示例',
      '',
      '```json',
      OSS_PRESIGN_RESPONSE_EXAMPLE,
      '```',
      '',
      '### cURL',
      '',
      '```bash',
      buildOssPresignCurl(baseUrl, doc.mediaType),
      '```',
      '',
      '### Python',
      '',
      '```python',
      buildOssPresignPython(baseUrl, doc.mediaType),
      '```',
    ].join('\n')
  )

  // Model Specs & Billing
  const specRows = doc.specs.map(
    (row) => `| ${escapeMdCell(pickText(row.label, locale))} | ${escapeMdCell(pickText(row.value, locale))} |`
  )
  sections.push(
    [
      isEn ? '## 4. Model Specifications & Billing Rules' : '## 四、模型规格矩阵与计费规则',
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
      isEn ? '## 5. Request Parameters' : '## 五、核心请求参数',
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

  // Scenarios (cURL + Python)
  const scenarioBlocks = doc.scenarios.map((sc) => {
    const noteLines = sc.notes?.length
      ? ['', ...sc.notes.map((n) => `> ${pickText(n, locale)}`)]
      : []
    return [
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
    ].join('\n')
  })
  sections.push(
    [
      isEn ? '## 6. Code Examples (cURL & Python)' : '## 六、多场景代码示例（cURL / Python）',
      '',
      ...scenarioBlocks,
    ].join('\n\n')
  )

  // Responses & Layer Metadata
  const responseParts: string[] = [
    isEn ? '## 7. Response Examples & Status Machine' : '## 七、响应示例与状态机',
    '',
    isEn ? '### Task Submission Response' : '### 创建任务响应示例',
    '',
    '```json',
    doc.submitResponseExample,
    '```',
    '',
    isEn ? '### Task Query Completed Response' : '### 查询任务完成响应示例',
    '',
    '```json',
    doc.queryResponseExample,
    '```',
  ]

  for (const extra of doc.extraResponseExamples ?? []) {
    responseParts.push('', `### ${pickText(extra.title, locale)}`)
    if (extra.description) {
      responseParts.push('', pickText(extra.description, locale))
    }
    responseParts.push('', '```json', extra.json, '```')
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

  responseParts.push(
    '',
    isEn ? '### Task Status Machine' : '### 统一状态机说明',
    '',
    isEn ? '| Status | Meaning | Recommended Action |' : '| 状态 | 含义 | 处理建议 |',
    '| --- | --- | --- |',
    ...doc.statusMachine.map(
      (s) =>
        `| \`${s.status}\` | ${escapeMdCell(pickText(s.meaning, locale))} | ${escapeMdCell(pickText(s.action, locale))} |`
    )
  )
  sections.push(responseParts.join('\n'))

  // Troubleshooting
  sections.push(
    [
      isEn ? '## 8. Common Errors & Troubleshooting' : '## 八、常见错误与排查',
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
        isEn
          ? `## 9. Official Voice List (${SEED_AUDIO_VOICE_COUNT} Voices)`
          : `## 九、官方可用音色列表（共 ${SEED_AUDIO_VOICE_COUNT} 个）`,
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
  const filename = `${doc.id}-api-doc.md`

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
