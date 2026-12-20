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
  'seedance-2.6-flash': ['720p', '1080p'],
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
  if (pricing.without_video_input_price_per_sec !== undefined) {
    cloned.without_video_input_price_per_sec = pricing.without_video_input_price_per_sec
  }
  if (pricing.with_video_input_price_per_sec !== undefined) {
    cloned.with_video_input_price_per_sec = pricing.with_video_input_price_per_sec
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

function sanitizeImagePricing(raw: AsyncImagePricing | undefined): AsyncImagePricing | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const refVal = parseOptionalNonNegativeNumber(raw.reference_image_price)
  const price1k = parseOptionalNonNegativeNumber(raw.price_1k)
  const price2k = parseOptionalNonNegativeNumber(raw.price_2k)
  const layerVal = parseOptionalNonNegativeNumber(raw.layer_price)
  const defaultVal = parseOptionalNonNegativeNumber(raw.default_price)
  const result: AsyncImagePricing = {}
  if (refVal !== undefined) {
    result.reference_image_price = refVal
  }
  if (price1k !== undefined) {
    result.price_1k = price1k
  }
  if (price2k !== undefined) {
    result.price_2k = price2k
  }
  if (layerVal !== undefined) {
    result.layer_price = layerVal
  }
  if (defaultVal !== undefined) {
    result.default_price = defaultVal
  }
  return Object.keys(result).length > 0 ? result : undefined
}

function sanitizeModelPriceMap<T>(
  rawMap: Record<string, T> | undefined,
  sanitizer: (entry: T | undefined) => T | undefined
): Record<string, T> {
  const result: Record<string, T> = {}
  if (!rawMap || typeof rawMap !== 'object') return result

  // 先处理别名键（如 sdj-2.6），再处理标准键（如 seedance-2.6），确保标准键优先
  const entries = Object.entries(rawMap)
  const ordered = [
    ...entries.filter(([name]) => canonicalizeAsyncModelName(name) !== name.trim()),
    ...entries.filter(([name]) => canonicalizeAsyncModelName(name) === name.trim())
  ]

  for (const [modelName, modelPricing] of ordered) {
    const canonical = canonicalizeAsyncModelName(modelName)
    if (!canonical) continue
    const sanitized = sanitizer(modelPricing)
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
    const videoModelPrices = sanitizeModelPriceMap(raw?.video_model_prices, sanitizeVideoPricing)
    return {
      ...(legacyVideoPricing ? { video_pricing: legacyVideoPricing } : {}),
      ...(Object.keys(videoModelPrices).length > 0 ? { video_model_prices: videoModelPrices } : {})
    }
  }

  if (platform === 'async_audio') {
    const legacyAudioPricing = sanitizeAudioPricing(raw?.audio_pricing)
    const audioModelPrices = sanitizeModelPriceMap(raw?.audio_model_prices, sanitizeAudioPricing)
    return {
      ...(legacyAudioPricing ? { audio_pricing: legacyAudioPricing } : {}),
      ...(Object.keys(audioModelPrices).length > 0 ? { audio_model_prices: audioModelPrices } : {})
    }
  }

  const legacyImagePricing = sanitizeImagePricing(raw?.image_pricing)
  const imageModelPrices = sanitizeModelPriceMap(raw?.image_model_prices, sanitizeImagePricing)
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
    !isValidOptionalNonNegativeValue(pricing.with_video_input_price_per_sec)
  ) {
    return false
  }
  if (pricing.resolution_prices) {
    for (const res of ASYNC_VIDEO_RESOLUTIONS) {
      const tier = pricing.resolution_prices[res]
      if (!tier) continue
      if (
        !isValidOptionalNonNegativeValue(tier.without_video_input_price_per_sec) ||
        !isValidOptionalNonNegativeValue(tier.with_video_input_price_per_sec)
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
