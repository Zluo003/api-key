import { describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import PlazaModelPricingTable from '../PlazaModelPricingTable.vue'
import type { PlazaModel } from '@/api/modelPlaza'

const { copyToClipboard } = vi.hoisted(() => ({
  copyToClipboard: vi.fn().mockResolvedValue(true)
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

function tokenModel(overrides: Partial<PlazaModel> = {}): PlazaModel {
  return {
    name: 'claude-sonnet',
    platform: 'anthropic',
    pricing: {
      billing_mode: 'token',
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_read_price: 3e-7,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: []
    },
    official_pricing: {
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_write_1h_price: 6e-6,
      cache_read_price: 3e-7
    },
    ...overrides
  }
}

function mountTable(
  models: PlazaModel[],
  rateMultiplier: number,
  userRateMultiplier?: number | null,
  extraProps?: {
    imageRateIndependent?: boolean
    imageRateMultiplier?: number | null
    videoRateIndependent?: boolean
    videoRateMultiplier?: number | null
    peakWindow?: string
    peakRateMultiplier?: number | null
  }
) {
  return mount(PlazaModelPricingTable, {
    props: { models, rateMultiplier, userRateMultiplier: userRateMultiplier ?? null, ...extraProps },
    global: {
      stubs: {
        RouterLink: RouterLinkStub
      }
    }
  })
}

describe('PlazaModelPricingTable', () => {
  it('copies the exact model ID from the clicked pricing row', async () => {
    const model = tokenModel({
      name: 'provider/Model-v2',
      time_pricing: {
        timezone: 'Asia/Shanghai',
        periods: [{ start_time: '09:00', end_time: '12:00', multiplier: 0.5 }]
      }
    })
    const wrapper = mountTable([tokenModel(), model], 1)
    const rows = wrapper.findAll('tbody tr').filter(row => row.text().includes(model.name))
    expect(rows).toHaveLength(2)

    for (const row of rows) {
      const button = row.get('button[aria-label="modelPlaza.table.copyModelId"]')
      await button.trigger('click')
    }

    expect(copyToClipboard.mock.calls).toEqual([[model.name], [model.name]])
    wrapper.unmount()
  })

  it.each([false, true])('shows independent 12h prices without a 1h label (intervals=%s)', (intervals) => {
    const model = tokenModel({ name: 'gpt-6-luna', platform: 'openai' })
    model.pricing!.cache_write_price = null
    model.pricing!.cache_write_12h_price = 2e-6
    model.pricing!.cache_read_price = null
    model.official_pricing = { input_price: 1e-6, output_price: 5e-6, cache_write_price: null, cache_write_12h_price: 4e-6, cache_read_price: null }
    if (intervals) {
      model.pricing!.intervals = [{ min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_write_12h_price: 2e-6, cache_read_price: null, per_request_price: null }]
      model.official_pricing.intervals = [{ min_tokens: 0, max_tokens: null, input_price: 1e-6, output_price: 5e-6, cache_write_price: null, cache_write_12h_price: 4e-6, cache_read_price: null, per_request_price: null }]
    }
    const wrapper = mountTable([model], 0.5)
    try {
      expect(wrapper.text()).toContain('(12h ¥1.00)')
      expect(wrapper.text()).not.toContain('(12h ¥4.00)')
      expect(wrapper.text()).not.toContain('(1h')
      expect(wrapper.text()).not.toContain('$')
    } finally {
      wrapper.unmount()
    }
  })

  it.each([
    { enabled: true, multiplier: 1, userRate: 0.05, expected: 1 },
    { enabled: true, multiplier: 0.5, userRate: null, expected: 0.5 },
    { enabled: true, multiplier: 0, userRate: 0.05, expected: 0 },
    { enabled: true, multiplier: -1, userRate: null, expected: 0 },
    { enabled: false, multiplier: 1, userRate: 0.05, expected: 0.05 },
    { enabled: false, multiplier: 1, userRate: null, expected: 0.15 }
  ])('uses the video billing multiplier $expected when independent=$enabled', (tc) => {
    const model = tokenModel({ name: 'video-test', official_pricing: null })
    model.pricing!.billing_mode = 'video'
    model.pricing!.per_request_price = 2
    const wrapper = mountTable([model], 0.15, tc.userRate, {
      imageRateIndependent: true,
      imageRateMultiplier: 9,
      videoRateIndependent: tc.enabled,
      videoRateMultiplier: tc.multiplier
    })
    try {
      expect(wrapper.text()).toContain(`¥${(2 * tc.expected).toFixed(2)}`)
      const rateCell = wrapper.findAll('tbody tr td').at(-1)!
      if (tc.enabled) expect(rateCell.text()).toBe(`${tc.expected}x`)
      else expect(rateCell.text()).toContain(`${tc.expected}x`)
    } finally {
      wrapper.unmount()
    }
  })

  it('applies video independent rates to resolution tiers', () => {
    const model = tokenModel({ name: 'video-tier-test', official_pricing: null })
    model.pricing!.billing_mode = 'video'
    model.pricing!.intervals = [{
      min_tokens: 0, max_tokens: null, tier_label: '720p',
      input_price: null, output_price: null, cache_write_price: null,
      cache_read_price: null, per_request_price: 2
    }]
    const wrapper = mountTable([model], 0.15, 0.05, {
      videoRateIndependent: true, videoRateMultiplier: 0.5
    })
    expect(wrapper.text()).toContain('720p')
    expect(wrapper.text()).toContain('¥1.00')
    wrapper.unmount()
  })

  it('倍率为 1 时展示渠道单价原值(¥/1M),价格保底 2 位小数', () => {
    const wrapper = mountTable([tokenModel()], 1)
    const text = wrapper.text()
    expect(text).toContain('¥3.00')
    expect(text).toContain('¥15.00')
    // 缓存写 / 读(超过 2 位小数原样保留)
    expect(text).toContain('¥3.75')
    expect(text).toContain('¥0.30')
    // 倍率列
    expect(text).toContain('1x')
  })

  it('shows all configured reasoning multipliers in level order', () => {
    const model = tokenModel()
    model.pricing!.reasoning_effort_multipliers = { max: 3, none: 0.5, high: 1.5 }
    const wrapper = mountTable([model], 1)

    const badges = wrapper.findAll('[data-reasoning-effort]')
    expect(badges.map(badge => badge.attributes('data-reasoning-effort'))).toEqual(['none', 'high', 'max'])
    expect(badges.every(badge => badge.attributes('title') === 'modelPlaza.table.reasoningMultiplierHint')).toBe(true)
    expect(wrapper.text()).toContain('modelPlaza.table.reasoningMultiplierBadge')
  })

  it('does not show automatic reasoning charges for an unconfigured Fable model', () => {
    const wrapper = mountTable([tokenModel({ name: 'claude-fable-5-1' })], 1)
    expect(wrapper.find('[data-reasoning-effort]').exists()).toBe(false)
  })

  it('omits invalid or unsupported multipliers from display', () => {
    const model = tokenModel()
    model.pricing!.reasoning_effort_multipliers = { max: 0, high: Infinity, unknown: 2, low: 1 }
    const wrapper = mountTable([model], 1)
    expect(wrapper.findAll('[data-reasoning-effort]').map(badge => badge.attributes('data-reasoning-effort'))).toEqual(['low'])
  })

  it('倍率 ≠ 1 时仅展示折后实付价(¥)，不再展示官方价列', () => {
    const wrapper = mountTable([tokenModel()], 0.5)
    const text = wrapper.text()
    // 实付 = 3 × 0.5 / 15 × 0.5
    expect(text).toContain('¥1.50')
    expect(text).toContain('¥7.50')
    // 官方价列已彻底移除
    expect(text).not.toContain('¥3.00')
    expect(text).not.toContain('¥15.00')
    expect(text).not.toContain('modelPlaza.table.officialPrice')
    expect(text).not.toContain('$')
    expect(text).toContain('0.5x')
  })

  it('用户专属倍率覆盖分组倍率,并划线展示原倍率', () => {
    const wrapper = mountTable([tokenModel()], 1, 0.8)
    const text = wrapper.text()
    // 实付按 0.8:3 × 0.8 = 2.4
    expect(text).toContain('¥2.40')
    expect(text).toContain('¥12.00')
    // 倍率列:原倍率划线 + 专属倍率
    const struck = wrapper.find('td .line-through')
    expect(struck.exists()).toBe(true)
    expect(struck.text()).toBe('1x')
    expect(text).toContain('0.8x')
  })

  it('模型按官方输出价从高到低排序,无官方价的排最后', () => {
    const expensive = tokenModel({
      name: 'model-expensive',
      official_pricing: {
        input_price: 1e-5,
        output_price: 7.5e-5,
        cache_write_price: null,
        cache_write_1h_price: null,
        cache_read_price: null
      }
    })
    const cheap = tokenModel({
      name: 'model-cheap',
      official_pricing: {
        input_price: 1e-6,
        output_price: 5e-6,
        cache_write_price: null,
        cache_write_1h_price: null,
        cache_read_price: null
      }
    })
    const noOfficial = tokenModel({ name: 'model-no-official', official_pricing: null })

    const wrapper = mountTable([cheap, noOfficial, expensive], 1)
    const names = wrapper.findAll('tbody tr').map((tr) => tr.find('td').text())
    expect(names).toEqual(['model-expensive', 'model-cheap', 'model-no-official'])
  })

  it('官方输出价相同时按模型名降序(新版本号在前)', () => {
    const older = tokenModel({ name: 'gpt-5.5' })
    const newer = tokenModel({ name: 'gpt-5.6-sol' })

    const wrapper = mountTable([older, newer], 1)
    const names = wrapper.findAll('tbody tr').map((tr) => tr.find('td').text())
    expect(names).toEqual(['gpt-5.6-sol', 'gpt-5.5'])
  })

  it('按图片/按次计费的模型沉到末尾,不与 token 模型按官方价混排', () => {
    // 官方输出价 $10,介于下面两个 token 模型之间,但因计费模式不同应排最后
    const image = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.002,
        intervals: []
      },
      official_pricing: {
        input_price: 5e-6,
        output_price: 1e-5,
        cache_write_price: null,
        cache_write_1h_price: null,
        cache_read_price: 1.25e-6
      }
    })
    const pricier = tokenModel({
      name: 'gpt-5.6-terra',
      official_pricing: {
        input_price: 2.5e-6,
        output_price: 1.5e-5,
        cache_write_price: null,
        cache_write_1h_price: null,
        cache_read_price: null
      }
    })
    const cheaper = tokenModel({
      name: 'gpt-5.6-luna',
      official_pricing: {
        input_price: 1e-6,
        output_price: 6e-6,
        cache_write_price: null,
        cache_write_1h_price: null,
        cache_read_price: null
      }
    })

    const wrapper = mountTable([pricier, image, cheaper], 1)
    const names = wrapper.findAll('tbody tr').map((tr) => tr.find('td').text())
    expect(names[0]).toBe('gpt-5.6-terra')
    expect(names[1]).toBe('gpt-5.6-luna')
    // 首列含「按图片计费」徽章文本,只断言模型名
    expect(names[2]).toContain('gpt-image-2')
  })

  it('两级表头:仅展示模型、实付售价(输入/输出/缓存)与折扣倍率共 5 列，彻底移除官方价格列', () => {
    const wrapper = mountTable([tokenModel()], 1)
    const text = wrapper.text()
    expect(text).toContain('modelPlaza.table.paidPrice')
    expect(text).toContain('modelPlaza.table.unitPerMillion')
    expect(text).not.toContain('modelPlaza.table.officialPrice')
    expect(text).not.toContain('$')
    // token 行:模型 + 实付 3 列 + 倍率 = 5 列
    expect(wrapper.findAll('tbody td')).toHaveLength(5)
  })

  it('即使后端返回 official_pricing（含 1h 缓存价），表格也不渲染官方价格列', () => {
    const withOfficial = mountTable([tokenModel()], 1)
    expect(withOfficial.text()).not.toContain('¥6.00')
    expect(withOfficial.text()).not.toContain('(1h')
    expect(withOfficial.text()).not.toContain('modelPlaza.table.officialPrice')
    expect(withOfficial.findAll('tbody td')).toHaveLength(5)
  })

  it('实付价分别展示自定义 5m 与 1h 缓存写入价', () => {
    const model = tokenModel()
    model.pricing!.cache_write_1h_price = 7e-6

    const wrapper = mountTable([model], 1)
    expect(wrapper.text()).toContain('¥3.75')
    expect(wrapper.text()).toContain('¥7.00')
    expect(wrapper.text()).toContain('(1h')
  })

  it('per_request 模型按单次价 × 倍率展示(¥)，不展示官方价列', () => {
    const model = tokenModel({
      name: 'search-tool',
      pricing: {
        billing_mode: 'per_request',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.04,
        intervals: []
      },
      official_pricing: null
    })
    const wrapper = mountTable([model], 0.5)
    const text = wrapper.text()
    // 0.04 × 0.5 = 0.02,scale=1
    expect(text).toContain('¥0.02')
    expect(text).toContain('modelPlaza.table.perRequest')
    // 单位后缀跟在价格后(按次 → / 次)
    expect(text).toContain('modelPlaza.table.perUnitRequest')
    expect(text).not.toContain('modelPlaza.table.officialPrice')
    expect(text).not.toContain('$')
  })

  it('token 模型阶梯定价内联进输入/输出列,按倍率折算', () => {
    const model = tokenModel({
      pricing: {
        billing_mode: 'token',
        input_price: 3e-6,
        output_price: 1.5e-5,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [
          {
            min_tokens: 0,
            max_tokens: 200000,
            tier_label: '',
            input_price: 3e-6,
            output_price: 1.5e-5,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: null
          },
          {
            min_tokens: 200000,
            max_tokens: null,
            tier_label: '',
            input_price: 6e-6,
            output_price: 3e-5,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: null
          }
        ]
      }
    })
    const wrapper = mountTable([model], 0.5)
    const text = wrapper.text()
    // 区间标签按 token 数生成
    expect(text).toContain('≤200K')
    expect(text).toContain('>200K')
    // 折后:输入 1.5 / 3,输出 7.5 / 15
    expect(text).toContain('¥1.50')
    expect(text).toContain('¥7.50')
    expect(text).toContain('¥15.00')
  })

  it('仅配置区间倍率时按基础价格展示 input/output/cache 各档价格', () => {
    const model = tokenModel({
      pricing: {
        billing_mode: 'token',
        input_price: 10e-6,
        output_price: 50e-6,
        cache_write_price: 12.5e-6,
        cache_write_1h_price: 12.5e-6,
        cache_read_price: 2e-6,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [{
          min_tokens: 272000,
          max_tokens: null,
          tier_label: '>272K',
          input_price: null,
          output_price: null,
          cache_write_price: null,
          cache_write_1h_price: null,
          cache_read_price: null,
          input_multiplier: 2,
          output_multiplier: 1.5,
          cache_write_multiplier: 2,
          cache_read_multiplier: 2,
          per_request_price: null
        }]
      },
      official_pricing: null
    })

    const text = mountTable([model], 1).text()
    expect(text).toContain('¥20.00')
    expect(text).toContain('¥75.00')
    expect(text).toContain('¥25.00')
    expect(text).toContain('¥4.00')
    model.pricing!.intervals.unshift({
      ...model.pricing!.intervals[0], min_tokens: 0, max_tokens: 272000,
      tier_label: '<=272K', cache_write_multiplier: null, cache_read_multiplier: null
    })
    const cells = mountTable([model], 1).findAll('tbody td')
    expect(cells[3].text()).toContain('¥12.50')
    expect(cells[3].text()).toContain('¥2.00')
    expect(cells[3].text()).toContain('¥25.00')
    expect(cells[3].text()).toContain('¥4.00')
  })

  it('生图独立倍率开启时,按图价格 × 独立倍率,不乘分组倍率;倍率列展示独立倍率', () => {
    const model = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '1K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.02
          }
        ]
      },
      official_pricing: null
    })
    const wrapper = mountTable([model], 0.1, null, {
      imageRateIndependent: true,
      imageRateMultiplier: 1
    })
    const text = wrapper.text()
    // 0.02 × 1(独立倍率),而非 0.02 × 0.1
    expect(text).toContain('¥0.02')
    expect(text).not.toContain('¥0.002')
    // 倍率列展示独立倍率 1x,而非分组倍率 0.1x
    const rateCell = wrapper.findAll('tbody tr td').at(-1)!
    expect(rateCell.text()).toBe('1x')
  })

  it('生图独立倍率关闭时,按图价格仍乘分组/专属生效倍率', () => {
    const model = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.2,
        intervals: []
      },
      official_pricing: null
    })
    const wrapper = mountTable([model], 0.1, null, { imageRateIndependent: false })
    const text = wrapper.text()
    expect(text).toContain('¥0.02')
    const rateCell = wrapper.findAll('tbody tr td').at(-1)!
    expect(rateCell.text()).toBe('0.1x')
  })

  it('按图模型主行展示阶梯芯片,不把 image_output_price(每 token)当按次价', () => {
    const model = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        // 每 token 图片输出价:不应被当作按次单价展示
        image_output_price: 3e-5,
        per_request_price: null,
        intervals: [
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '1K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.01
          },
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '2K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.02
          }
        ]
      },
      official_pricing: null
    })
    const wrapper = mountTable([model], 0.1)
    const text = wrapper.text()
    expect(text).toContain('modelPlaza.table.perImage')
    // 芯片:1K ¥0.001 / 2K ¥0.002,单位后缀内嵌(按图 → / 张)
    expect(text).toContain('1K')
    expect(text).toContain('¥0.001')
    expect(text).toContain('2K')
    expect(text).toContain('¥0.002')
    expect(text).toContain('modelPlaza.table.perUnitImage')
    // 旧 bug:image_output_price × 0.1 = 0.000003 被当按次价
    expect(text).not.toContain('¥0.000003')
  })

  it('纯同步生图分组使用专用 3 列表格：表头显示 ¥ / 张，无 / 1M token、无输入/输出/缓存、无官方价格', () => {
    const img1 = tokenModel({
      name: 'gpt-image-1.5',
      platform: 'openai',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '1K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.04
          },
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '2K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.08
          },
          {
            min_tokens: 0,
            max_tokens: null,
            tier_label: '4K',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            per_request_price: 0.16
          }
        ]
      }
    })
    const img2 = tokenModel({
      name: 'gemini-image-flash',
      platform: 'gemini',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.1,
        intervals: []
      }
    })
    const wrapper = mountTable([img1, img2], 0.5)
    expect(wrapper.find('[data-testid="plaza-sync-image-table"]').exists()).toBe(true)
    const headerText = wrapper.find('thead').text()
    expect(headerText).toContain('modelPlaza.table.paidPrice')
    expect(headerText).toContain('modelPlaza.table.unitPerImage')
    expect(headerText).not.toContain('modelPlaza.table.unitPerMillion')
    expect(headerText).not.toContain('modelPlaza.table.input')
    expect(headerText).not.toContain('modelPlaza.table.output')
    expect(headerText).not.toContain('modelPlaza.table.cache')
    expect(headerText).not.toContain('modelPlaza.table.officialPrice')

    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0].findAll('td')).toHaveLength(3)
    expect(wrapper.text()).toContain('¥0.02')
    expect(wrapper.text()).toContain('¥0.04')
    expect(wrapper.text()).toContain('¥0.08')
    expect(wrapper.text()).toContain('¥0.05')
    expect(wrapper.text()).not.toContain('$')
    wrapper.unmount()
  })

  it('Composite 分组中相同模型名按具体平台分别展示徽章', () => {
    const anthropic = tokenModel({ name: 'shared-model', platform: 'anthropic' })
    const openai = tokenModel({ name: 'shared-model', platform: 'openai' })
    const wrapper = mount(PlazaModelPricingTable, {
      props: {
        models: [anthropic, openai],
        platform: 'composite',
        rateMultiplier: 1
      },
      global: {
        stubs: {
          RouterLink: RouterLinkStub
        }
      }
    })

    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows.map((row) => row.find('td').text())).toEqual([
      'shared-modelAnthropic',
      'shared-modelOpenAI'
    ])
    expect(wrapper.text()).toContain('Anthropic')
    expect(wrapper.text()).toContain('OpenAI')
  })
})

describe('PlazaModelPricingTable 长上下文阶梯', () => {
  function ladderIntervals() {
    return [
      {
        min_tokens: 0,
        max_tokens: 272000,
        tier_label: '≤272K',
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        per_request_price: null
      },
      {
        min_tokens: 272000,
        max_tokens: null,
        tier_label: '>272K',
        input_price: 1e-5,
        output_price: 4.5e-5,
        cache_write_price: 1.25e-5,
        cache_read_price: 1e-6,
        per_request_price: null
      }
    ]
  }

  function ladderModel(overrides: Partial<PlazaModel> = {}): PlazaModel {
    return tokenModel({
      name: 'gpt-5.6-sol',
      platform: 'openai',
      pricing: {
        billing_mode: 'token',
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: ladderIntervals()
      },
      official_pricing: {
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        intervals: ladderIntervals()
      },
      long_context_basis: 'whole_request',
      ...overrides
    })
  }

  it('实付缓存列按档分行并乘倍率,每档一行与输入/输出列对齐;档位标签只在输入列', () => {
    const wrapper = mountTable([ladderModel()], 0.5)
    const cells = wrapper.findAll('tbody td')
    const cacheCell = cells[3]
    const rows = cacheCell.findAll('.leading-5')
    expect(rows).toHaveLength(2)
    // 写 6.25 × 0.5 / 读 0.5 × 0.5;高档 12.5 × 0.5 / 1 × 0.5
    expect(rows[0].text()).toContain('modelPlaza.table.cacheWriteShort')
    expect(rows[0].text()).toContain('¥3.125')
    expect(rows[0].text()).toContain('¥0.25')
    expect(rows[1].text()).toContain('¥6.25')
    expect(rows[1].text()).toContain('¥0.50')
    // 输入列带标签,输出/缓存列只按行对齐不重复标签
    expect(cells[1].text()).toContain('≤272K')
    expect(cells[1].text()).toContain('>272K')
    expect(cells[2].text()).not.toContain('272K')
    expect(cacheCell.text()).not.toContain('272K')
    expect(cells[1].findAll('.leading-5')).toHaveLength(2)
    expect(cells[2].findAll('.leading-5')).toHaveLength(2)
  })

  it('长上下文阶梯模型不渲染官方价格列，仅保留 5 列且全部售价以 ¥ 展示', () => {
    const wrapper = mountTable([ladderModel()], 0.5)
    const cells = wrapper.findAll('tbody td')
    expect(cells).toHaveLength(5)
    expect(wrapper.text()).not.toContain('modelPlaza.table.officialPrice')
    expect(wrapper.text()).not.toContain('¥30.00')
    expect(wrapper.text()).not.toContain('¥45.00')
    expect(wrapper.text()).not.toContain('$')
    expect(cells[4].text()).toContain('0.5x')
  })

  it('整单计价的档位标签带 tooltip;边际计价在模型名旁加徽章并换用边际说明', () => {
    const whole = mountTable([ladderModel()], 1)
    const wholeLabels = whole.findAll('tbody td span[title="modelPlaza.table.tierHint"]')
    expect(wholeLabels.length).toBeGreaterThan(0)
    expect(whole.text()).not.toContain('modelPlaza.table.marginalBadge')

    const marginal = mountTable([ladderModel({ long_context_basis: 'marginal' })], 1)
    const marginalLabels = marginal.findAll('tbody td span[title="modelPlaza.table.tierHintMarginal"]')
    expect(marginalLabels.length).toBeGreaterThan(0)
    expect(marginal.findAll('tbody td')[0].text()).toContain('modelPlaza.table.marginalBadge')
  })

  it('无标签的多档按区间生成统一形态(≤上限 / >下限),并按下限升序展示', () => {
    const model = ladderModel({
      pricing: {
        ...ladderModel().pricing!,
        // 故意乱序:展示必须按上下文从低到高
        intervals: [
          { ...ladderIntervals()[1], min_tokens: 1000000, tier_label: '' },
          { ...ladderIntervals()[0], min_tokens: 100000, max_tokens: 200000, tier_label: '' },
          { ...ladderIntervals()[0], max_tokens: 100000, tier_label: '' },
          { ...ladderIntervals()[1], min_tokens: 200000, max_tokens: 1000000, tier_label: '' }
        ]
      }
    })
    const rows = mountTable([model], 1).findAll('tbody td')[1].findAll('.leading-5')
    expect(rows.map((r) => r.text().split(/\s+/)[0])).toEqual(['≤100K', '≤200K', '≤1M', '>1M'])
  })

  it('实付无阶梯时缓存列保持写入/读取两行，且不展示官方 1h 价格', () => {
    const wrapper = mountTable([tokenModel()], 1)
    const cells = wrapper.findAll('tbody td')
    expect(cells).toHaveLength(5)
    expect(cells[3].text()).toContain('modelPlaza.table.cacheWrite')
    expect(cells[3].text()).toContain('modelPlaza.table.cacheRead')
    expect(cells[3].findAll('.leading-5')).toHaveLength(0)
    expect(wrapper.text()).not.toContain('(1h')
  })
})

describe('PlazaModelPricingTable 分时计价', () => {
  function timePricedModel() {
    return tokenModel({
      name: 'deepseek-chat',
      platform: 'deepseek',
      time_pricing: {
        timezone: 'Asia/Shanghai',
        periods: [
          { start_time: '00:30', end_time: '08:30:00', multiplier: 0.5 },
          { start_time: '18:00', end_time: '22:00', multiplier: 1.2 }
        ]
      }
    })
  }

  it('有分时倍率的模型展开为标准行 + 每时段一行,时段行价格按倍率折算且倍率列显示生效倍率', () => {
    const wrapper = mountTable([timePricedModel()], 0.8)
    const trs = wrapper.findAll('tbody tr')
    expect(trs).toHaveLength(3)

    // 标准行:输入 3 × 0.8
    const baseCells = trs[0].findAll('td')
    expect(baseCells).toHaveLength(5)
    expect(baseCells[0].text()).toBe('deepseek-chat')
    expect(baseCells[1].text()).toContain('¥2.40')
    expect(baseCells[4].text()).toContain('0.8x')

    // 夜间时段行:输入 3 × 0.8 × 0.5,倍率 0.4x,标注时段不含时区
    const nightCells = trs[1].findAll('td')
    expect(nightCells).toHaveLength(5)
    expect(nightCells[0].text()).toContain('deepseek-chat')
    expect(nightCells[0].text()).toContain('00:30–08:30')
    expect(nightCells[0].text()).not.toContain('Asia/Shanghai')
    // 时区只放在 tooltip 里(i18n mock 不做插值,这里只断言挂了说明)
    expect(nightCells[0].find('[title="modelPlaza.table.timePricingRowHint"]').exists()).toBe(true)
    expect(nightCells[1].text()).toContain('¥1.20')
    expect(nightCells[2].text()).toContain('¥6.00')
    expect(nightCells[3].text()).toContain('¥1.50')
    expect(nightCells[4].text()).toContain('0.4x')
    expect(trs[1].text()).not.toContain('¥3.00')

    // 晚高峰行:3 × 0.8 × 1.2 = 2.88,倍率 0.96x
    const peakCells = trs[2].findAll('td')
    expect(peakCells).toHaveLength(5)
    expect(peakCells[0].text()).toContain('18:00–22:00')
    expect(peakCells[1].text()).toContain('¥2.88')
    expect(peakCells[4].text()).toContain('0.96x')
  })

  it('仅工作日生效时时段行带工作日前缀,tooltip 换用周末回落文案', () => {
    const model = timePricedModel()
    model.time_pricing!.weekdays_only = true
    const wrapper = mountTable([model], 1)
    const trs = wrapper.findAll('tbody tr')
    expect(trs).toHaveLength(3)

    const nightCells = trs[1].findAll('td')
    expect(nightCells[0].text()).toContain('modelPlaza.table.timePricingWeekdays')
    expect(nightCells[0].text()).toContain('00:30–08:30')
    expect(nightCells[0].find('[title="modelPlaza.table.timePricingRowHintWeekdays"]').exists()).toBe(true)
    expect(nightCells[0].find('[title="modelPlaza.table.timePricingRowHint"]').exists()).toBe(false)
  })

  it('每日生效(无 weekdays_only)不渲染工作日前缀', () => {
    const wrapper = mountTable([timePricedModel()], 1)
    expect(wrapper.find('tbody').text()).not.toContain('modelPlaza.table.timePricingWeekdays')
    expect(wrapper.find('[title="modelPlaza.table.timePricingRowHint"]').exists()).toBe(true)
  })

  it('分组启用高峰倍率时时段行 tooltip 追加高峰披露,价格与倍率列保持不含高峰的口径', () => {
    const wrapper = mountTable([timePricedModel()], 0.8, null, {
      peakWindow: '14:00-18:00 ×1.5 (UTC+08:00)',
      peakRateMultiplier: 1.5
    })
    const nightCells = wrapper.findAll('tbody tr')[1].findAll('td')
    const title = nightCells[0].find('[title*="modelPlaza.table.timePricingRowHint"]').attributes('title')
    expect(title).toContain('modelPlaza.table.timePricingRowHintPeak')
    // 行内数字仍是 基础倍率 × 时段倍率(0.8 × 0.5),高峰只进披露不进价格
    expect(nightCells[1].text()).toContain('¥1.20')
    expect(nightCells[4].text()).toContain('0.4x')
  })

  it('分组未启用高峰(peakWindow 缺省)时 tooltip 不含高峰披露', () => {
    const wrapper = mountTable([timePricedModel()], 1)
    const badge = wrapper.find('[title*="modelPlaza.table.timePricingRowHint"]')
    expect(badge.attributes('title')).not.toContain('modelPlaza.table.timePricingRowHintPeak')
  })

  it('无分时倍率时只有一行,不渲染时段标注', () => {
    const wrapper = mountTable([tokenModel()], 1)
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.find('[title*="modelPlaza.table.timePricingRowHint"]').exists()).toBe(false)
  })
})

describe('PlazaModelPricingTable 异步多模态定价与文档跳转', () => {
  function mountAsyncTable(
    models: PlazaModel[],
    rateMultiplier: number,
    userRateMultiplier: number | null = null,
    extraProps: {
      platform?: string
      imageRateIndependent?: boolean
      imageRateMultiplier?: number | null
      videoRateIndependent?: boolean
      videoRateMultiplier?: number | null
    } = {}
  ) {
    return mount(PlazaModelPricingTable, {
      props: {
        models,
        rateMultiplier,
        userRateMultiplier,
        ...extraProps
      },
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          Icon: true
        }
      }
    })
  }

  it('异步视频：按分辨率展示无/含参考视频每秒单价、时长范围、计费时长规则与文档链接（不展示账号数），并乘以生效倍率', () => {
    const seedance: PlazaModel = {
      name: 'seedance-2.6',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p', '1080p', '4k'],
      duration_range: '4~30s',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_only',
          without_video_input_price_per_sec: 0.2,
          with_video_input_price_per_sec: 0.3,
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.1, with_video_input_price_per_sec: 0.15 },
            '1080p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.3 },
            '4k': { without_video_input_price_per_sec: 0.5 }
          }
        }
      }
    }
    const happywan: PlazaModel = {
      name: 'happywan',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p', '1080p'],
      duration_range: '4~15s',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_plus_input',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.08, with_video_input_price_per_sec: 0.12 },
            '1080p': { without_video_input_price_per_sec: 0.16, with_video_input_price_per_sec: 0.24 }
          }
        }
      }
    }

    // 专属倍率 0.5 覆盖分组倍率 1，且忽略 videoRateIndependent（异步分组统一走 effectiveRate）
    const wrapper = mountAsyncTable([happywan, seedance], 1, 0.5, {
      platform: 'async_video',
      videoRateIndependent: true,
      videoRateMultiplier: 9
    })

    expect(wrapper.find('[data-testid="plaza-async-table"]').exists()).toBe(true)
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    // 目录顺序：seedance-2.6 在 happywan 之前
    expect(rows[0].attributes('data-async-model')).toBe('seedance-2.6')
    expect(rows[1].attributes('data-async-model')).toBe('happywan')

    // seedance-2.6 分辨率、时长、计费规则（不展示账号数）
    const sRow = rows[0]
    expect(sRow.findAll('[data-testid="async-resolution-badge"]').map((n) => n.text())).toEqual([
      '720p',
      '1080p',
      '4k'
    ])
    expect(sRow.get('[data-testid="async-duration-range"]').text()).toContain('4~30s')
    expect(sRow.get('[data-testid="async-duration-rule"]').text()).toBe(
      'modelPlaza.table.durationRuleOutputOnly'
    )
    expect(sRow.find('[data-testid="async-account-count"]').exists()).toBe(false)
    expect(sRow.text()).not.toContain('modelPlaza.table.accountCountBadge')

    // 分辨率单价 × 0.5（4k 含视频输入回落到基础价 0.3 × 0.5 = ¥0.15）
    expect(sRow.get('[data-video-resolution="720p"]').text()).toContain('¥0.05')
    expect(sRow.get('[data-video-resolution="720p"]').text()).toContain('¥0.075')
    expect(sRow.get('[data-video-resolution="1080p"]').text()).toContain('¥0.10')
    expect(sRow.get('[data-video-resolution="1080p"]').text()).toContain('¥0.15')
    expect(sRow.get('[data-video-resolution="4k"]').text()).toContain('¥0.25')
    expect(sRow.get('[data-video-resolution="4k"]').text()).toContain('¥0.15')

    // 原倍率划线 + 专属倍率展示
    expect(sRow.get('.line-through').text()).toBe('1x')
    expect(sRow.text()).toContain('0.5x')

    // happywan 使用 output_plus_input 规则
    const hRow = rows[1]
    expect(hRow.get('[data-testid="async-duration-rule"]').text()).toBe(
      'modelPlaza.table.durationRuleOutputPlusInput'
    )
    expect(hRow.get('[data-video-resolution="720p"]').text()).toContain('¥0.04')
    expect(hRow.get('[data-video-resolution="720p"]').text()).toContain('¥0.06')

    // 接口文档跳转链接
    const docLinks = wrapper.findAllComponents(RouterLinkStub)
    expect(docLinks.map((link) => link.props('to'))).toEqual([
      '/api-docs/seedance-2.6',
      '/api-docs/happywan'
    ])
    wrapper.unmount()
  })

  it('异步视频未配置价格时展示暂未定价提示', () => {
    const unpriced: PlazaModel = {
      name: 'seedance-2.0-mini',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['480p', '720p'],
      duration_range: '4~12s',
      has_doc: true,
      pricing_configured: false
    }

    const wrapper = mountAsyncTable([unpriced], 1, null, { platform: 'async_video' })
    expect(wrapper.get('[data-testid="async-not-priced"]').text()).toBe(
      'modelPlaza.table.asyncNotPriced'
    )
    expect(wrapper.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/seedance-2.0-mini')
    wrapper.unmount()
  })

  it('异步音频：展示无/含参考视频每秒单价、向上取整提示与文档链接', () => {
    const audio: PlazaModel = {
      name: 'seed-audio-1.5',
      platform: 'async_audio',
      pricing: null,
      official_pricing: null,
      media_type: 'audio',
      billing_mode: 'async_audio',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        audio: {
          without_video_input_price_per_sec: 0.02,
          with_video_input_price_per_sec: 0.04
        }
      }
    }

    const wrapper = mountAsyncTable([audio], 1.5, null, { platform: 'async_audio' })
    expect(wrapper.find('[data-testid="plaza-async-table"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('modelPlaza.table.audioCeilHint')
    expect(wrapper.text()).toContain('modelPlaza.table.withoutRefVideo')
    expect(wrapper.text()).toContain('modelPlaza.table.withRefVideo')
    // 0.02 × 1.5 = ¥0.03, 0.04 × 1.5 = ¥0.06
    expect(wrapper.text()).toContain('¥0.03')
    expect(wrapper.text()).toContain('¥0.06')
    expect(wrapper.text()).toContain('1.5x')
    expect(wrapper.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/seed-audio-1.5')
    wrapper.unmount()
  })

  it('异步图片：展示参考图/1K/2K/默认单价与图层拆解单价（含 0 元显式免费档），乘生效倍率且未配图层拆解时省略不占位', () => {
    const imageWithoutLayer: PlazaModel = {
      name: 'seedream-5.5',
      platform: 'async_image',
      pricing: null,
      official_pricing: null,
      media_type: 'image',
      billing_mode: 'async_image',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        image: {
          reference_image_price: 0,
          price_1k: 0.04,
          price_2k: 0.08,
          default_price: 0.06
        }
      }
    }

    const wrapperNoLayer = mountAsyncTable([imageWithoutLayer], 0.5, null, {
      platform: 'async_image',
      imageRateIndependent: true,
      imageRateMultiplier: 9
    })
    expect(wrapperNoLayer.find('[data-testid="plaza-async-table"]').exists()).toBe(true)
    expect(wrapperNoLayer.get('[data-image-tier="reference"]').text()).toContain('¥0.00')
    expect(wrapperNoLayer.get('[data-image-tier="1k"]').text()).toContain('¥0.02')
    expect(wrapperNoLayer.get('[data-image-tier="2k"]').text()).toContain('¥0.04')
    expect(wrapperNoLayer.get('[data-image-tier="default"]').text()).toContain('¥0.03')
    // 未配置 layer_price 时省略不占位
    expect(wrapperNoLayer.find('[data-image-tier="layer"]').exists()).toBe(false)
    expect(wrapperNoLayer.text()).toContain('0.5x')
    expect(wrapperNoLayer.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/seedream-5.5')
    wrapperNoLayer.unmount()

    // 配置了 layer_price（乘 effectiveRate=0.5 折算）时展示「图层拆解：¥0.03 / 层」
    const imageWithLayer: PlazaModel = {
      ...imageWithoutLayer,
      async_pricing: {
        image: {
          reference_image_price: 0,
          price_1k: 0.04,
          price_2k: 0.08,
          layer_price: 0.06,
          default_price: 0.05
        }
      }
    }
    const wrapperWithLayer = mountAsyncTable([imageWithLayer], 0.5, null, {
      platform: 'async_image'
    })
    const layerCell = wrapperWithLayer.get('[data-image-tier="layer"]')
    expect(layerCell.text()).toContain('modelPlaza.table.imageLayerPrice')
    expect(layerCell.text()).toContain('¥0.03')
    expect(layerCell.text()).toContain('modelPlaza.table.perUnitLayer')
    wrapperWithLayer.unmount()

    // 仅配置 layer_price: 0 也算已定价（不展示暂未定价）
    const imageOnlyFreeLayer: PlazaModel = {
      ...imageWithoutLayer,
      pricing_configured: undefined,
      async_pricing: {
        image: {
          layer_price: 0
        }
      }
    }
    const wrapperFreeLayer = mountAsyncTable([imageOnlyFreeLayer], 1.2, null, {
      platform: 'async_image'
    })
    expect(wrapperFreeLayer.find('[data-testid="async-not-priced"]').exists()).toBe(false)
    expect(wrapperFreeLayer.get('[data-image-tier="layer"]').text()).toContain('¥0.00')
    expect(wrapperFreeLayer.get('[data-image-tier="layer"]').text()).toContain('modelPlaza.table.perUnitLayer')
    wrapperFreeLayer.unmount()
  })

  it('混合 Composite 分组同时兼容标准 token 模型与异步模型渲染', () => {
    const llm = tokenModel({ name: 'claude-sonnet', platform: 'anthropic' })
    const video: PlazaModel = {
      name: 'seedance-2.6-flash',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p'],
      duration_range: '4~15s',
      pricing_configured: true,
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.1 }
          }
        }
      }
    }

    const wrapper = mountAsyncTable([video, llm], 0.8, null, { platform: 'composite' })
    // 混合分组沿用标准 5 列表格（移除官方价格列）
    expect(wrapper.find('[data-testid="plaza-async-table"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="plaza-standard-table"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('modelPlaza.table.officialPrice')
    expect(wrapper.text()).not.toContain('$')
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    // token 行 5 列（模型 + 输入/输出/缓存 + 倍率）；异步行 3 个 td（模型 + colspan=3 实付 + 倍率）对齐 5 列
    expect(rows[0].findAll('td')).toHaveLength(5)
    expect(rows[1].findAll('td')).toHaveLength(3)
    // token 模型在前，异步模型在后
    expect(rows[0].text()).toContain('claude-sonnet')
    expect(rows[0].text()).toContain('¥2.40')
    expect(rows[1].text()).toContain('seedance-2.6-flash')
    expect(rows[1].text()).toContain('4~15s')
    expect(rows[1].text()).toContain('¥0.08')
    // 即使后端未传 has_doc，12 款内置异步模型仍提供文档跳转
    expect(rows[1].findComponent(RouterLinkStub).props('to')).toBe('/api-docs/seedance-2.6-flash')
    wrapper.unmount()
  })

  it('异步视频：支持 muse-video-2.0 目录排序、仅 720p、4~30s、output_only 计费、自动文档链接且不泄露账号数', () => {
    const happywanPrime: PlazaModel = {
      name: 'happywan-prime',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['480p', '720p', '1080p'],
      duration_range: '4~45s',
      pricing_configured: true,
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_plus_input',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.1, with_video_input_price_per_sec: 0.15 }
          }
        }
      }
    }
    const muse: PlazaModel = {
      name: 'muse-video-2.0',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p'],
      duration_range: '4~30s',
      pricing_configured: true,
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 }
          }
        }
      }
    }

    const wrapper = mountAsyncTable([muse, happywanPrime], 1, null, { platform: 'async_video' })
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0].attributes('data-async-model')).toBe('happywan-prime')
    expect(rows[1].attributes('data-async-model')).toBe('muse-video-2.0')

    const museRow = rows[1]
    expect(museRow.findAll('[data-testid="async-resolution-badge"]').map((n) => n.text())).toEqual(['720p'])
    expect(museRow.get('[data-testid="async-duration-range"]').text()).toContain('4~30s')
    expect(museRow.get('[data-testid="async-duration-rule"]').text()).toBe('modelPlaza.table.durationRuleOutputOnly')
    expect(museRow.get('[data-video-resolution="720p"]').text()).toContain('¥0.07')
    expect(museRow.find('[data-testid="async-account-count"]').exists()).toBe(false)
    expect(museRow.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/muse-video-2.0')
    wrapper.unmount()
  })

  it('异步视频按 Token 计费：表头展示 ¥/百万 Tokens，规则徽章展示按 Token 计费，分辨率单价折算倍率且绝不显示 / 秒或泄露适配器名', () => {
    const seedance26: PlazaModel = {
      name: 'seedance-2.6',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p', '1080p', '4k'],
      duration_range: '4~30s',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        video: {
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
        }
      }
    }

    const wrapper = mountAsyncTable([seedance26], 1, 0.5, { platform: 'async_video' })
    expect(wrapper.find('[data-testid="plaza-async-table"]').exists()).toBe(true)

    // 表头单位为 ¥/百万 Tokens，绝不是 ¥/秒
    const headerText = wrapper.find('thead').text()
    expect(headerText).toContain('modelPlaza.table.unitPerMillionTokens')
    expect(headerText).not.toContain('modelPlaza.table.unitPerSecond')

    // 规则徽章为「按 Token 计费」，不展示按秒时长规则
    expect(wrapper.get('[data-testid="async-billing-mode-per-token"]').text()).toBe(
      'modelPlaza.table.billingRulePerToken'
    )
    expect(wrapper.find('[data-testid="async-duration-rule"]').exists()).toBe(false)

    // 折后单价（× 0.5）：720p ¥35.00 / ¥21.00；1080p ¥38.50 / ¥23.00；4k ¥15.50 / ¥9.50，均带 perMillionTokens 后缀
    const row720 = wrapper.get('[data-video-resolution="720p"]').text()
    expect(row720).toContain('¥35.00')
    expect(row720).toContain('¥21.00')
    expect(row720).toContain('modelPlaza.table.perMillionTokens')
    expect(row720).not.toContain('modelPlaza.table.perSecond')

    const row1080 = wrapper.get('[data-video-resolution="1080p"]').text()
    expect(row1080).toContain('¥38.50')
    expect(row1080).toContain('¥23.00')

    const row4k = wrapper.get('[data-video-resolution="4k"]').text()
    expect(row4k).toContain('¥15.50')
    expect(row4k).toContain('¥9.50')

    // 绝不向用户端暴露任何上游适配器名称
    expect(wrapper.text().toLowerCase()).not.toContain('newtoken')
    expect(wrapper.text().toLowerCase()).not.toContain('maitoken')
    wrapper.unmount()
  })

  it('同分组混排按 Token 与按秒视频模型时：表头不误标单一种单位，每行精准渲染各自单位与规则', () => {
    const tokenVideo: PlazaModel = {
      name: 'seedance-2.5',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['480p', '720p', '4k'],
      pricing_configured: true,
      async_pricing: {
        video: {
          billing_mode: 'per_token',
          without_video_input_price_per_million_tokens: 70,
          with_video_input_price_per_million_tokens: 42,
          resolution_prices: {
            '4k': {
              without_video_input_price_per_million_tokens: 31,
              with_video_input_price_per_million_tokens: 19
            }
          }
        }
      }
    }
    const secVideo: PlazaModel = {
      name: 'happywan',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      billing_mode: 'async_video',
      resolutions: ['720p'],
      pricing_configured: true,
      async_pricing: {
        video: {
          billing_mode: 'per_second',
          video_input_duration_rule: 'output_plus_input',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.4 }
          }
        }
      }
    }

    const wrapper = mountAsyncTable([tokenVideo, secVideo], 1, null, { platform: 'async_video' })
    const headerText = wrapper.find('thead').text()
    expect(headerText).not.toContain('modelPlaza.table.unitPerSecond')
    expect(headerText).not.toContain('modelPlaza.table.unitPerMillionTokens')

    const rows = wrapper.findAll('tbody tr')
    // seedance-2.5: 480p 回落默认 ¥70.00 / ¥42.00；4k 使用覆盖 ¥31.00 / ¥19.00
    expect(rows[0].get('[data-testid="async-billing-mode-per-token"]').text()).toBe(
      'modelPlaza.table.billingRulePerToken'
    )
    expect(rows[0].get('[data-video-resolution="480p"]').text()).toContain('¥70.00')
    expect(rows[0].get('[data-video-resolution="480p"]').text()).toContain('modelPlaza.table.perMillionTokens')
    expect(rows[0].get('[data-video-resolution="4k"]').text()).toContain('¥31.00')

    // happywan 保持按秒计费
    expect(rows[1].get('[data-testid="async-duration-rule"]').text()).toBe(
      'modelPlaza.table.durationRuleOutputPlusInput'
    )
    expect(rows[1].get('[data-video-resolution="720p"]').text()).toContain('¥0.20')
    expect(rows[1].get('[data-video-resolution="720p"]').text()).toContain('modelPlaza.table.perSecond')
    wrapper.unmount()
  })

  it('异步图片：muse-image-2.0 按张展示单价与参考图（免费或加价），不显示 1K/2K/图层拆解空档，自动文档链接且不泄露适配器或账号数', () => {
    const seedream: PlazaModel = {
      name: 'seedream-5.5',
      platform: 'async_image',
      pricing: null,
      official_pricing: null,
      media_type: 'image',
      billing_mode: 'async_image',
      has_doc: true,
      pricing_configured: true,
      async_pricing: {
        image: {
          reference_image_price: 0.01,
          price_1k: 0.04,
          price_2k: 0.08,
          default_price: 0.05
        }
      }
    }
    const museImage: PlazaModel = {
      name: 'muse-image-2.0',
      platform: 'async_image',
      pricing: null,
      official_pricing: null,
      media_type: 'image',
      billing_mode: 'async_image',
      pricing_configured: true,
      async_pricing: {
        image: {
          default_price: 0.03,
          reference_image_price: 0
        }
      }
    }

    const wrapper = mountAsyncTable([museImage, seedream], 1, null, { platform: 'async_image' })
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    // 目录顺序：seedream-5.5 (12) 在前，muse-image-2.0 (13) 在后
    expect(rows[0].attributes('data-async-model')).toBe('seedream-5.5')
    expect(rows[1].attributes('data-async-model')).toBe('muse-image-2.0')

    const museRow = rows[1]
    expect(museRow.get('[data-testid="async-image-billing-hint"]').text()).toBe(
      'modelPlaza.table.imagePerImageHint'
    )
    expect(museRow.get('[data-image-tier="default"]').text()).toContain('modelPlaza.table.imagePerImagePrice')
    expect(museRow.get('[data-image-tier="default"]').text()).toContain('¥0.03')
    expect(museRow.get('[data-image-tier="reference"]').text()).toContain('modelPlaza.table.imageReferenceFree')
    expect(museRow.find('[data-image-tier="1k"]').exists()).toBe(false)
    expect(museRow.find('[data-image-tier="2k"]').exists()).toBe(false)
    expect(museRow.find('[data-image-tier="layer"]').exists()).toBe(false)
    // 即使后端未传 has_doc，内置目录仍自动带文档跳转
    expect(museRow.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/muse-image-2.0')
    expect(wrapper.find('[data-testid="async-account-count"]').exists()).toBe(false)
    expect(wrapper.text().toLowerCase()).not.toContain('oairegbox')
    expect(wrapper.text().toLowerCase()).not.toContain('maitoken')
    wrapper.unmount()

    // 参考图配置非 0 加价且带 0.5x 专属倍率时按倍率折算展示
    const museWithRefFee: PlazaModel = {
      ...museImage,
      async_pricing: {
        image: {
          default_price: 0.06,
          reference_image_price: 0.02
        }
      }
    }
    const feeWrapper = mountAsyncTable([museWithRefFee], 1, 0.5, { platform: 'async_image' })
    expect(feeWrapper.get('[data-image-tier="default"]').text()).toContain('¥0.03')
    expect(feeWrapper.get('[data-image-tier="reference"]').text()).toContain('¥0.01')
    expect(feeWrapper.find('[data-image-tier="1k"]').exists()).toBe(false)
    expect(feeWrapper.find('[data-image-tier="2k"]').exists()).toBe(false)
    expect(feeWrapper.find('[data-image-tier="layer"]').exists()).toBe(false)
    feeWrapper.unmount()
  })
})
