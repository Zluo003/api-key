import {
  asyncAudioModels,
  asyncImageModels,
  asyncVideoModels,
  canonicalizeAsyncModelName
} from '@/composables/useModelWhitelist'
import type {
  AsyncAudioPricing,
  AsyncGroupPricingConfig,
  AsyncImagePricing,
  AsyncMediaPlatform,
  AsyncVideoBillingMode,
  AsyncVideoInputDurationRule,
  AsyncVideoPricing,
  AsyncVideoResolution,
  AsyncVideoResolutionPricing
} from '@/types'

export const ASYNC_VIDEO_RESOLUTIONS: readonly AsyncVideoResolution[] = [
  '480p',
  '720p',
  '1080p',
  '4k'
] as const

export const ASYNC_VIDEO_MODEL_RESOLUTIONS: Record<string, readonly AsyncVideoResolution[]> = {
  'seedance-2.6': ['720p', '1080p', '4k'],
  'seedance-2.6-flash': ['480p', '720p', '1080p'],
  'seedance-2.5': ['480p', '720p', '1080p', '4k'],
  'seedance-2.5-flash': ['480p', '720p'],
  'seedance-2.0': ['480p', '720p', '1080p', '4k'],
  'seedance-2.0-fast': ['480p', '720p'],
  'seedance-2.0-mini': ['480p', '720p'],
  happywan: ['480p', '720p', '1080p'],
  'happywan-prime': ['480p', '720p', '1080p'],
  'muse-video-2.0': ['720p']
}

export const SEEDANCE_26_VIDEO_PRICING_PRESET: AsyncVideoPricing = {
  without_video_input_price_per_sec: 0.338,
  with_video_input_price_per_sec: 0.494,
  video_input_duration_rule: 'output_only',
  resolution_prices: {
    '720p': { without_video_input_price_per_sec: 0.338, with_video_input_price_per_sec: 0.494 },
    '1080p': { without_video_input_price_per_sec: 1.235, with_video_input_price_per_sec: 2.47 },
    '4k': { without_video_input_price_per_sec: 1.95, with_video_input_price_per_sec: 3.9 }
  }
}

export const SEEDANCE_26_FLASH_VIDEO_PRICING_PRESET: AsyncVideoPricing = {
  without_video_input_price_per_sec: 0.078,
  with_video_input_price_per_sec: 0.156,
  video_input_duration_rule: 'output_only',
  resolution_prices: {
    '720p': { without_video_input_price_per_sec: 0.078, with_video_input_price_per_sec: 0.156 },
    '1080p': { without_video_input_price_per_sec: 0.351, with_video_input_price_per_sec: 0.689 }
  }
}

export const MUSE_VIDEO_20_VIDEO_PRICING_PRESET: AsyncVideoPricing = {
  without_video_input_price_per_sec: 0.07,
  with_video_input_price_per_sec: 0.07,
  video_input_duration_rule: 'output_only',
  resolution_prices: {
    '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 }
  }
}

export const MUSE_IMAGE_20_IMAGE_PRICING_PRESET: AsyncImagePricing = {
  default_price: 0.03,
  reference_image_price: 0
}

export type AsyncImageModelPricingMode = 'pixel_tier' | 'flat_per_image'

export function isFlatPerImageModel(model: string): boolean {
  return canonicalizeAsyncModelName(model).toLowerCase() === 'muse-image-2.0'
}

export function getImageModelPricingMode(model: string): AsyncImageModelPricingMode {
  return isFlatPerImageModel(model) ? 'flat_per_image' : 'pixel_tier'
}

export function getImageModelReferencePreset(
  model: string
): { key: 'museImage20'; pricing: AsyncImagePricing } | null {
  const canonical = canonicalizeAsyncModelName(model).toLowerCase()
  if (canonical === 'muse-image-2.0') {
    return {
      key: 'museImage20',
      pricing: { ...MUSE_IMAGE_20_IMAGE_PRICING_PRESET }
    }
  }
  return null
}

/**
 * 7 款 Seedance 模型官方按百万 Token 原价表（人民币元 / 百万 Tokens：无参考视频 / 含参考视频）。
 */
export const SEEDANCE_OFFICIAL_TOKEN_PRICING_PRESETS: Record<string, AsyncVideoPricing> = {
  'seedance-2.0': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 46,
    with_video_input_price_per_million_tokens: 28,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 46,
        with_video_input_price_per_million_tokens: 28
      }
    }
  },
  'seedance-2.0-fast': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 37,
    with_video_input_price_per_million_tokens: 22,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 37,
        with_video_input_price_per_million_tokens: 22
      }
    }
  },
  'seedance-2.0-mini': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 23,
    with_video_input_price_per_million_tokens: 14,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 23,
        with_video_input_price_per_million_tokens: 14
      }
    }
  },
  'seedance-2.5': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 70,
    with_video_input_price_per_million_tokens: 42,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 70,
        with_video_input_price_per_million_tokens: 42
      },
      '4k': {
        without_video_input_price_per_million_tokens: 31,
        with_video_input_price_per_million_tokens: 19
      }
    }
  },
  'seedance-2.5-flash': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 46,
    with_video_input_price_per_million_tokens: 28,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 46,
        with_video_input_price_per_million_tokens: 28
      }
    }
  },
  'seedance-2.6': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 70,
    with_video_input_price_per_million_tokens: 42,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 70,
        with_video_input_price_per_million_tokens: 42
      },
      '1080p': {
        without_video_input_price_per_million_tokens: 77,
        with_video_input_price_per_million_tokens: 46
      },
      '4k': {
        without_video_input_price_per_million_tokens: 31,
        with_video_input_price_per_million_tokens: 19
      }
    }
  },
  'seedance-2.6-flash': {
    billing_mode: 'per_token',
    without_video_input_price_per_million_tokens: 28,
    with_video_input_price_per_million_tokens: 17,
    resolution_prices: {
      '720p': {
        without_video_input_price_per_million_tokens: 28,
        with_video_input_price_per_million_tokens: 17
      },
      '1080p': {
        without_video_input_price_per_million_tokens: 25,
        with_video_input_price_per_million_tokens: 15
      }
    }
  }
}

export function normalizeVideoBillingMode(mode?: string | null): AsyncVideoBillingMode {
  return (mode ?? '').trim().toLowerCase() === 'per_token' ? 'per_token' : 'per_second'
}

export function resolveVideoBillingMode(pricing?: AsyncVideoPricing | null): AsyncVideoBillingMode {
  if (!pricing || typeof pricing !== 'object') return 'per_second'
  if (pricing.billing_mode === 'per_token') return 'per_token'
  if (pricing.billing_mode === 'per_second') return 'per_second'
  const hasSecPrice =
    parseOptionalNonNegativeNumber(pricing.without_video_input_price_per_sec) !== undefined ||
    parseOptionalNonNegativeNumber(pricing.with_video_input_price_per_sec) !== undefined ||
    ASYNC_VIDEO_RESOLUTIONS.some((res) => {
      const tier = pricing.resolution_prices?.[res]
      return (
        parseOptionalNonNegativeNumber(tier?.without_video_input_price_per_sec) !== undefined ||
        parseOptionalNonNegativeNumber(tier?.with_video_input_price_per_sec) !== undefined
      )
    })
  const hasTokenPrice =
    parseOptionalNonNegativeNumber(pricing.without_video_input_price_per_million_tokens) !==
      undefined ||
    parseOptionalNonNegativeNumber(pricing.with_video_input_price_per_million_tokens) !==
      undefined ||
    ASYNC_VIDEO_RESOLUTIONS.some((res) => {
      const tier = pricing.resolution_prices?.[res]
      return (
        parseOptionalNonNegativeNumber(tier?.without_video_input_price_per_million_tokens) !==
          undefined ||
        parseOptionalNonNegativeNumber(tier?.with_video_input_price_per_million_tokens) !==
          undefined
      )
    })
  if (!hasSecPrice && hasTokenPrice) {
    return 'per_token'
  }
  return 'per_second'
}

export function getVideoModelTokenPricingPreset(model: string): AsyncVideoPricing | null {
  const canonical = canonicalizeAsyncModelName(model).toLowerCase()
  const preset = SEEDANCE_OFFICIAL_TOKEN_PRICING_PRESETS[canonical]
  return preset ? cloneVideoPricing(preset) : null
}

export function getAsyncPresetModels(platform: AsyncMediaPlatform): readonly string[] {
  switch (platform) {
    case 'async_video':
      return asyncVideoModels
    case 'async_audio':
      return asyncAudioModels
    case 'async_image':
      return asyncImageModels
  }
}

export function getVideoModelSupportedResolutions(
  model: string,
  backendResolutions?: readonly AsyncVideoResolution[] | null
): AsyncVideoResolution[] {
  if (Array.isArray(backendResolutions) && backendResolutions.length > 0) {
    const allowed = new Set(backendResolutions)
    const ordered = ASYNC_VIDEO_RESOLUTIONS.filter((res) => allowed.has(res))
    if (ordered.length > 0) {
      return ordered
    }
  }
  const canonical = canonicalizeAsyncModelName(model)
  const spec = ASYNC_VIDEO_MODEL_RESOLUTIONS[canonical]
  return spec ? [...spec] : [...ASYNC_VIDEO_RESOLUTIONS]
}

export function getDefaultVideoDurationRule(
  model: string,
  backendRule?: AsyncVideoInputDurationRule | null
): AsyncVideoInputDurationRule {
  if (backendRule === 'output_plus_input' || backendRule === 'output_only') {
    return backendRule
  }
  const canonical = canonicalizeAsyncModelName(model).toLowerCase()
  if (canonical === 'happywan' || canonical === 'happywan-prime') {
    return 'output_plus_input'
  }
  return 'output_only'
}

export function getVideoModelReferencePreset(
  model: string
): { key: 'seedance26' | 'seedance26Flash' | 'museVideo20'; pricing: AsyncVideoPricing } | null {
  const canonical = canonicalizeAsyncModelName(model).toLowerCase()
  if (canonical === 'seedance-2.6') {
    return {
      key: 'seedance26',
      pricing: cloneVideoPricing(SEEDANCE_26_VIDEO_PRICING_PRESET)
    }
  }
  if (canonical === 'seedance-2.6-flash') {
    return {
      key: 'seedance26Flash',
      pricing: cloneVideoPricing(SEEDANCE_26_FLASH_VIDEO_PRICING_PRESET)
    }
  }
  if (canonical === 'muse-video-2.0') {
    return {
      key: 'museVideo20',
      pricing: cloneVideoPricing(MUSE_VIDEO_20_VIDEO_PRICING_PRESET)
    }
  }
  return null
}

/**
 * 新建异步分组时不再默认填充整组统一全局价，避免不同模型共用同一价格导致亏钱。
 */
export function createDefaultAsyncGroupPricingConfig(
  _platform: AsyncMediaPlatform
): AsyncGroupPricingConfig {
  return {}
}

export function cloneVideoPricing(pricing: AsyncVideoPricing): AsyncVideoPricing {
  const cloned: AsyncVideoPricing = {}
  if (pricing.billing_mode !== undefined) {
    cloned.billing_mode = pricing.billing_mode
  }
  if (pricing.without_video_input_price_per_sec !== undefined) {
    cloned.without_video_input_price_per_sec = pricing.without_video_input_price_per_sec
  }
  if (pricing.with_video_input_price_per_sec !== undefined) {
    cloned.with_video_input_price_per_sec = pricing.with_video_input_price_per_sec
  }
  if (pricing.without_video_input_price_per_million_tokens !== undefined) {
    cloned.without_video_input_price_per_million_tokens =
      pricing.without_video_input_price_per_million_tokens
  }
  if (pricing.with_video_input_price_per_million_tokens !== undefined) {
    cloned.with_video_input_price_per_million_tokens =
      pricing.with_video_input_price_per_million_tokens
  }
  if (pricing.video_input_duration_rule !== undefined) {
    cloned.video_input_duration_rule = pricing.video_input_duration_rule
  }
  if (pricing.resolution_prices) {
    const resPrices: Partial<Record<AsyncVideoResolution, AsyncVideoResolutionPricing>> = {}
    for (const res of ASYNC_VIDEO_RESOLUTIONS) {
      const tier = pricing.resolution_prices[res]
      if (!tier) continue
      const entry: AsyncVideoResolutionPricing = {}
      if (tier.without_video_input_price_per_sec !== undefined) {
        entry.without_video_input_price_per_sec = tier.without_video_input_price_per_sec
      }
      if (tier.with_video_input_price_per_sec !== undefined) {
        entry.with_video_input_price_per_sec = tier.with_video_input_price_per_sec
      }
      if (tier.without_video_input_price_per_million_tokens !== undefined) {
        entry.without_video_input_price_per_million_tokens =
          tier.without_video_input_price_per_million_tokens
      }
      if (tier.with_video_input_price_per_million_tokens !== undefined) {
        entry.with_video_input_price_per_million_tokens =
          tier.with_video_input_price_per_million_tokens
      }
      if (Object.keys(entry).length > 0) {
        resPrices[res] = entry
      }
    }
    if (Object.keys(resPrices).length > 0) {
      cloned.resolution_prices = resPrices
    }
  }
  return cloned
}

export function parseOptionalNonNegativeNumber(value: unknown): number | undefined {
  if (value === null || value === undefined || value === '') return undefined
  const num = Number(value)
  return Number.isFinite(num) && num >= 0 ? num : undefined
}

export function isValidOptionalNonNegativeValue(value: unknown): boolean {
  if (value === null || value === undefined || value === '') return true
  const num = Number(value)
  return Number.isFinite(num) && num >= 0
}

function sanitizeVideoPricing(raw: AsyncVideoPricing | undefined): AsyncVideoPricing | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const mode = resolveVideoBillingMode(raw)

  if (mode === 'per_token') {
    const withoutToken = parseOptionalNonNegativeNumber(
      raw.without_video_input_price_per_million_tokens
    )
    const withToken = parseOptionalNonNegativeNumber(raw.with_video_input_price_per_million_tokens)

    const serializedResolutions: Partial<
      Record<AsyncVideoResolution, AsyncVideoResolutionPricing>
    > = {}
    if (raw.resolution_prices && typeof raw.resolution_prices === 'object') {
      for (const res of ASYNC_VIDEO_RESOLUTIONS) {
        const entry = raw.resolution_prices[res]
        if (!entry) continue
        const resWithout = parseOptionalNonNegativeNumber(
          entry.without_video_input_price_per_million_tokens
        )
        const resWith = parseOptionalNonNegativeNumber(
          entry.with_video_input_price_per_million_tokens
        )
        if (resWithout !== undefined || resWith !== undefined) {
          const resEntry: AsyncVideoResolutionPricing = {}
          if (resWithout !== undefined) {
            resEntry.without_video_input_price_per_million_tokens = resWithout
          }
          if (resWith !== undefined) {
            resEntry.with_video_input_price_per_million_tokens = resWith
          }
          serializedResolutions[res] = resEntry
        }
      }
    }

    const hasAnyTokenPrice =
      withoutToken !== undefined ||
      withToken !== undefined ||
      Object.keys(serializedResolutions).length > 0
    if (!hasAnyTokenPrice) {
      return undefined
    }

    const result: AsyncVideoPricing = {
      billing_mode: 'per_token'
    }
    if (withoutToken !== undefined) {
      result.without_video_input_price_per_million_tokens = withoutToken
    }
    if (withToken !== undefined) {
      result.with_video_input_price_per_million_tokens = withToken
    }
    if (Object.keys(serializedResolutions).length > 0) {
      result.resolution_prices = serializedResolutions
    }
    return result
  }

  const withoutVal = parseOptionalNonNegativeNumber(raw.without_video_input_price_per_sec)
  const withVal = parseOptionalNonNegativeNumber(raw.with_video_input_price_per_sec)
  const rule: AsyncVideoInputDurationRule | undefined =
    raw.video_input_duration_rule === 'output_plus_input'
      ? 'output_plus_input'
      : raw.video_input_duration_rule === 'output_only'
        ? 'output_only'
        : undefined

  const serializedResolutions: Partial<
    Record<AsyncVideoResolution, AsyncVideoResolutionPricing>
  > = {}
  if (raw.resolution_prices && typeof raw.resolution_prices === 'object') {
    for (const res of ASYNC_VIDEO_RESOLUTIONS) {
      const entry = raw.resolution_prices[res]
      if (!entry) continue
      const resWithout = parseOptionalNonNegativeNumber(entry.without_video_input_price_per_sec)
      const resWith = parseOptionalNonNegativeNumber(entry.with_video_input_price_per_sec)
      if (resWithout !== undefined || resWith !== undefined) {
        const resEntry: AsyncVideoResolutionPricing = {}
        if (resWithout !== undefined) resEntry.without_video_input_price_per_sec = resWithout
        if (resWith !== undefined) resEntry.with_video_input_price_per_sec = resWith
        serializedResolutions[res] = resEntry
      }
    }
  }

  const hasAnyPrice =
    withoutVal !== undefined ||
    withVal !== undefined ||
    Object.keys(serializedResolutions).length > 0
  if (!hasAnyPrice) {
    return undefined
  }

  const result: AsyncVideoPricing = {}
  if (withoutVal !== undefined) {
    result.without_video_input_price_per_sec = withoutVal
  }
  if (withVal !== undefined) {
    result.with_video_input_price_per_sec = withVal
  }
  if (rule !== undefined) {
    result.video_input_duration_rule = rule
  }
  if (Object.keys(serializedResolutions).length > 0) {
    result.resolution_prices = serializedResolutions
  }
  return result
}

function sanitizeAudioPricing(raw: AsyncAudioPricing | undefined): AsyncAudioPricing | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const withoutVal = parseOptionalNonNegativeNumber(raw.without_video_input_price_per_sec)
  const withVal = parseOptionalNonNegativeNumber(raw.with_video_input_price_per_sec)
  const result: AsyncAudioPricing = {}
  if (withoutVal !== undefined) {
    result.without_video_input_price_per_sec = withoutVal
  }
  if (withVal !== undefined) {
    result.with_video_input_price_per_sec = withVal
  }
  return Object.keys(result).length > 0 ? result : undefined
}

function sanitizeImagePricing(
  raw: AsyncImagePricing | undefined,
  flatPerImage = false
): AsyncImagePricing | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const refVal = parseOptionalNonNegativeNumber(raw.reference_image_price)
  const defaultVal = parseOptionalNonNegativeNumber(raw.default_price)
  const result: AsyncImagePricing = {}
  if (refVal !== undefined) {
    result.reference_image_price = refVal
  }
  if (!flatPerImage) {
    const price1k = parseOptionalNonNegativeNumber(raw.price_1k)
    const price2k = parseOptionalNonNegativeNumber(raw.price_2k)
    const layerVal = parseOptionalNonNegativeNumber(raw.layer_price)
    if (price1k !== undefined) {
      result.price_1k = price1k
    }
    if (price2k !== undefined) {
      result.price_2k = price2k
    }
    if (layerVal !== undefined) {
      result.layer_price = layerVal
    }
  }
  if (defaultVal !== undefined) {
    result.default_price = defaultVal
  }
  return Object.keys(result).length > 0 ? result : undefined
}

function sanitizeModelPriceMap<T>(
  rawMap: Record<string, T> | undefined,
  sanitizer: (entry: T | undefined, canonicalModel: string) => T | undefined
): Record<string, T> {
  const result: Record<string, T> = {}
  if (!rawMap || typeof rawMap !== 'object') return result

  // 先处理别名键（如 sdj-2.6、muse-image-2），再处理标准键（如 seedance-2.6、muse-image-2.0），确保标准键优先
  const entries = Object.entries(rawMap)
  const ordered = [
    ...entries.filter(([name]) => canonicalizeAsyncModelName(name) !== name.trim()),
    ...entries.filter(([name]) => canonicalizeAsyncModelName(name) === name.trim())
  ]

  for (const [modelName, modelPricing] of ordered) {
    const canonical = canonicalizeAsyncModelName(modelName)
    if (!canonical) continue
    const sanitized = sanitizer(modelPricing, canonical)
    if (sanitized) {
      result[canonical] = sanitized
    }
  }
  return result
}

export function sanitizeAsyncGroupPricingConfig(
  platform: AsyncMediaPlatform,
  raw: AsyncGroupPricingConfig | null | undefined
): AsyncGroupPricingConfig {
  if (platform === 'async_video') {
    const legacyVideoPricing = sanitizeVideoPricing(raw?.video_pricing)
    const videoModelPrices = sanitizeModelPriceMap(raw?.video_model_prices, (entry) =>
      sanitizeVideoPricing(entry)
    )
    return {
      ...(legacyVideoPricing ? { video_pricing: legacyVideoPricing } : {}),
      ...(Object.keys(videoModelPrices).length > 0 ? { video_model_prices: videoModelPrices } : {})
    }
  }

  if (platform === 'async_audio') {
    const legacyAudioPricing = sanitizeAudioPricing(raw?.audio_pricing)
    const audioModelPrices = sanitizeModelPriceMap(raw?.audio_model_prices, (entry) =>
      sanitizeAudioPricing(entry)
    )
    return {
      ...(legacyAudioPricing ? { audio_pricing: legacyAudioPricing } : {}),
      ...(Object.keys(audioModelPrices).length > 0 ? { audio_model_prices: audioModelPrices } : {})
    }
  }

  const legacyImagePricing = sanitizeImagePricing(raw?.image_pricing)
  const imageModelPrices = sanitizeModelPriceMap(raw?.image_model_prices, (entry, canonical) =>
    sanitizeImagePricing(entry, isFlatPerImageModel(canonical))
  )
  return {
    ...(legacyImagePricing ? { image_pricing: legacyImagePricing } : {}),
    ...(Object.keys(imageModelPrices).length > 0 ? { image_model_prices: imageModelPrices } : {})
  }
}

export function hydrateAsyncGroupPricingConfig(
  platform: AsyncMediaPlatform,
  raw: AsyncGroupPricingConfig | null | undefined
): AsyncGroupPricingConfig {
  if (!raw || typeof raw !== 'object') {
    return createDefaultAsyncGroupPricingConfig(platform)
  }
  return sanitizeAsyncGroupPricingConfig(platform, raw)
}

function validateVideoPricingValues(pricing: AsyncVideoPricing | undefined): boolean {
  if (!pricing) return true
  if (
    !isValidOptionalNonNegativeValue(pricing.without_video_input_price_per_sec) ||
    !isValidOptionalNonNegativeValue(pricing.with_video_input_price_per_sec) ||
    !isValidOptionalNonNegativeValue(pricing.without_video_input_price_per_million_tokens) ||
    !isValidOptionalNonNegativeValue(pricing.with_video_input_price_per_million_tokens)
  ) {
    return false
  }
  if (pricing.resolution_prices) {
    for (const res of ASYNC_VIDEO_RESOLUTIONS) {
      const tier = pricing.resolution_prices[res]
      if (!tier) continue
      if (
        !isValidOptionalNonNegativeValue(tier.without_video_input_price_per_sec) ||
        !isValidOptionalNonNegativeValue(tier.with_video_input_price_per_sec) ||
        !isValidOptionalNonNegativeValue(tier.without_video_input_price_per_million_tokens) ||
        !isValidOptionalNonNegativeValue(tier.with_video_input_price_per_million_tokens)
      ) {
        return false
      }
    }
  }
  return true
}

function validateAudioPricingValues(pricing: AsyncAudioPricing | undefined): boolean {
  if (!pricing) return true
  return (
    isValidOptionalNonNegativeValue(pricing.without_video_input_price_per_sec) &&
    isValidOptionalNonNegativeValue(pricing.with_video_input_price_per_sec)
  )
}

function validateImagePricingValues(pricing: AsyncImagePricing | undefined): boolean {
  if (!pricing) return true
  return (
    isValidOptionalNonNegativeValue(pricing.reference_image_price) &&
    isValidOptionalNonNegativeValue(pricing.price_1k) &&
    isValidOptionalNonNegativeValue(pricing.price_2k) &&
    isValidOptionalNonNegativeValue(pricing.layer_price) &&
    isValidOptionalNonNegativeValue(pricing.default_price)
  )
}

export function validateAsyncGroupPricingConfig(
  platform: AsyncMediaPlatform,
  config: AsyncGroupPricingConfig | null | undefined
): boolean {
  if (!config) return true
  if (platform === 'async_video') {
    if (!validateVideoPricingValues(config.video_pricing)) return false
    if (config.video_model_prices) {
      for (const entry of Object.values(config.video_model_prices)) {
        if (!validateVideoPricingValues(entry)) return false
      }
    }
    return true
  }
  if (platform === 'async_audio') {
    if (!validateAudioPricingValues(config.audio_pricing)) return false
    if (config.audio_model_prices) {
      for (const entry of Object.values(config.audio_model_prices)) {
        if (!validateAudioPricingValues(entry)) return false
      }
    }
    return true
  }
  if (!validateImagePricingValues(config.image_pricing)) return false
  if (config.image_model_prices) {
    for (const entry of Object.values(config.image_model_prices)) {
      if (!validateImagePricingValues(entry)) return false
    }
  }
  return true
}
