<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts/core'
import { graphic } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent, VisualMapComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import type { ForecastPoint } from '../api/types'

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, VisualMapComponent, CanvasRenderer])

const props = withDefaults(
  defineProps<{
    points: ForecastPoint[]
    timezone: string
    locale: string
    labelPv: string
    labelLoad: string
    labelPvActual?: string
    labelLoadActual?: string
    actualPv?: Array<number | null>
    actualLoad?: Array<number | null>
    /** Import price per point, in the site's currency per kWh. */
    price?: Array<number | null>
    labelPrice?: string
    priceUnit?: string
    height?: number
  }>(),
  {
    height: 260,
    labelPvActual: '',
    labelLoadActual: '',
    actualPv: () => [],
    actualLoad: () => [],
    price: () => [],
    labelPrice: '',
    priceUnit: '',
  },
)

const el = ref<HTMLDivElement | null>(null)
let chart: ReturnType<typeof echarts.init> | null = null
let observer: ResizeObserver | null = null
let themeObserver: MutationObserver | null = null

function css(name: string, fallback: string): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback
}

function label(iso: string): string {
  return new Intl.DateTimeFormat(props.locale, {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
    timeZone: props.timezone,
  }).format(new Date(iso))
}

// A square swatch matching the round-rectangle ECharts would draw, drawn inside
// the wider legend icon box so the price icon can hold two full-height dots.
function swatchIcon(color: string): string {
  const svg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 8">' +
    `<rect x="0" y="0" width="8" height="8" rx="2" fill="${color}"/>` +
    '</svg>'
  return `image://data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}

// The price line uses a colour scale rather than one colour, so its legend
// swatch shows the two ends of that scale: green (cheap) then orange
// (expensive). Each dot is 8 px tall, the same height as the PV and load
// swatches; the box is wider so the two dots sit side by side without shrinking.
function twoDotIcon(green: string, orange: string): string {
  const svg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 8">' +
    `<circle cx="4.5" cy="4" r="4" fill="${green}"/>` +
    `<circle cx="13.5" cy="4" r="4" fill="${orange}"/>` +
    '</svg>'
  return `image://data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}

function render(): void {
  if (!chart || props.points.length === 0) return
  const labels = props.points.map((p) => label(p.start))
  const pv = props.points.map((p) => Math.round((p.pv_w / 1000) * 100) / 100)
  const load = props.points.map((p) => Math.round((p.load_w / 1000) * 100) / 100)
  const measuredPv = props.actualPv
  const measuredLoad = props.actualLoad
  const hasMeasuredPv = measuredPv.some((value) => value !== null && value !== undefined)
  const hasMeasuredLoad = measuredLoad.some((value) => value !== null && value !== undefined)
  const text = css('--aipt-muted', '#9a9aa2')
  const border = css('--aipt-border', 'rgba(255,255,255,.08)')
  const surface = css('--aipt-surface', '#141416')
  const warm = css('--aipt-solar-warm', '#ffd166')
  const blue = css('--aipt-blue', '#0a84ff')
  const orange = css('--aipt-orange', '#ea7a1c')
  const green = css('--aipt-green', '#16a34a')

  const price = props.price
  const hasPrice = price.some((value) => value !== null && value !== undefined)
  const priceValues = price.filter((value): value is number => value !== null && value !== undefined)
  const priceMin = priceValues.length ? Math.min(...priceValues) : 0
  const priceMax = priceValues.length ? Math.max(...priceValues) : 1

  const fmt = (value: number | null | undefined) =>
    value === null || value === undefined ? '—' : `${value.toFixed(2)} kW`

  const series: Record<string, unknown>[] = [
    {
      name: props.labelPv,
      type: 'line',
      smooth: 0.25,
      symbol: 'none',
      data: pv,
      // Forecast, so dashed; the measured line below is solid.
      lineStyle: { width: 2, color: warm, type: 'dashed' },
      itemStyle: { color: warm },
      areaStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(255,209,102,0.22)' },
          { offset: 1, color: 'rgba(255,209,102,0.02)' },
        ]),
      },
    },
    {
      name: props.labelLoad,
      type: 'line',
      smooth: 0.25,
      symbol: 'none',
      data: load,
      // Forecast load is an estimate, so it is drawn dashed.
      lineStyle: { width: 2, color: blue, type: 'dashed' },
      itemStyle: { color: blue },
    },
  ]

  if (hasMeasuredPv) {
    series.push({
      // Same name as the forecast series: one legend entry per colour.
      name: props.labelPv,
      type: 'line',
      smooth: 0.2,
      symbol: 'none',
      connectNulls: false,
      data: measuredPv,
      // Same colour as the forecast, distinguished by being solid.
      lineStyle: { width: 2.4, color: warm },
      itemStyle: { color: warm },
    })
  }
  if (hasMeasuredLoad) {
    series.push({
      // Same name as the forecast series: one legend entry per colour.
      name: props.labelLoad,
      type: 'line',
      smooth: 0.2,
      symbol: 'none',
      connectNulls: false,
      data: measuredLoad,
      lineStyle: { width: 2.2, color: blue },
      itemStyle: { color: blue },
    })
  }

  const priceSeriesIndex = series.length
  if (hasPrice) {
    series.push({
      name: props.labelPrice || 'Price',
      type: 'line',
      // Day-ahead prices are constant within a block, so a step line shows the
      // real shape instead of implying a linear change between blocks.
      step: 'middle',
      symbol: 'none',
      connectNulls: false,
      data: price,
      yAxisIndex: 1,
      // The colour comes from the visual map below, matching the price charts:
      // green when cheap, orange when expensive.
      lineStyle: { width: 2 },
    })
  }

  chart.setOption(
    {
      animation: false,
      grid: { left: 4, right: 12, top: hasPrice ? 52 : 36, bottom: 4, containLabel: true },
      legend: {
        top: 0,
        right: 0,
        icon: 'roundRect',
        itemWidth: 18,
        itemHeight: 8,
        textStyle: { color: text, fontSize: 10 },
        // One entry per measure. The solid measured line and the dashed forecast
        // share a colour, so a separate measured entry adds nothing. The price
        // swatch shows both ends of its green-to-orange scale.
        data: [
          { name: props.labelPv, icon: swatchIcon(warm) },
          { name: props.labelLoad, icon: swatchIcon(blue) },
          ...(hasPrice
            ? [{ name: props.labelPrice || 'Price', icon: twoDotIcon(green, orange) }]
            : []),
        ],
      },
      visualMap: hasPrice
        ? {
            show: false,
            dimension: 1,
            min: priceMin,
            max: priceMax,
            inRange: { color: [green, '#e6c84b', orange] },
            seriesIndex: priceSeriesIndex,
          }
        : undefined,
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'line', lineStyle: { color: text, type: 'dashed', width: 1.5, opacity: 0.6 } },
        backgroundColor: surface,
        borderColor: border,
        textStyle: { color: text, fontSize: 12 },
        formatter: (params: unknown) => {
          const list = params as Array<{ dataIndex: number }>
          if (!list.length) return ''
          const i = list[0].dataIndex
          const lines = [
            labels[i],
            `${props.labelPv}: <strong>${fmt(pv[i])}</strong>`,
            `${props.labelLoad}: <strong>${fmt(load[i])}</strong>`,
          ]
          if (hasMeasuredPv) {
            lines.push(`${props.labelPvActual || props.labelPv}: <strong>${fmt(measuredPv[i])}</strong>`)
          }
          if (hasMeasuredLoad) {
            lines.push(`${props.labelLoadActual || props.labelLoad}: <strong>${fmt(measuredLoad[i])}</strong>`)
          }
          if (hasPrice) {
            const value = price[i]
            const shown = value === null || value === undefined
              ? '—'
              : `${value.toFixed(2)} ${props.priceUnit}`.trim()
            lines.push(`${props.labelPrice}: <strong>${shown}</strong>`)
          }
          return lines.join('<br/>')
        },
      },
      xAxis: {
        type: 'category',
        data: labels,
        boundaryGap: false,
        axisTick: { show: false },
        axisLine: { lineStyle: { color: border } },
        axisLabel: { color: text, fontSize: 10, interval: 'auto', hideOverlap: true },
      },
      yAxis: hasPrice
        ? [
            {
              type: 'value',
              name: 'kW',
              nameTextStyle: { color: text, fontSize: 10 },
              axisLabel: { color: text, fontSize: 10, formatter: (v: number) => v.toFixed(1) },
              splitLine: { lineStyle: { color: border, type: 'dashed' } },
            },
            {
              type: 'value',
              name: props.priceUnit,
              position: 'right',
              scale: true,
              nameTextStyle: { color: orange, fontSize: 10 },
              axisLabel: { color: orange, fontSize: 10, formatter: (v: number) => v.toFixed(2) },
              splitLine: { show: false },
            },
          ]
        : {
            type: 'value',
            name: 'kW',
            nameTextStyle: { color: text, fontSize: 10 },
            axisLabel: { color: text, fontSize: 10, formatter: (v: number) => v.toFixed(1) },
            splitLine: { lineStyle: { color: border, type: 'dashed' } },
          },
      series,
    },
    true,
  )
}

onMounted(() => {
  if (!el.value) return
  chart = echarts.init(el.value)
  render()
  observer = new ResizeObserver(() => chart?.resize())
  observer.observe(el.value)
  themeObserver = new MutationObserver(() => render())
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['data-bs-theme'],
  })
})

onBeforeUnmount(() => {
  observer?.disconnect()
  themeObserver?.disconnect()
  chart?.dispose()
  chart = null
})

watch(
  () => [props.points, props.actualPv, props.actualLoad, props.price],
  () => render(),
  { deep: true },
)
</script>

<template>
  <div ref="el" class="forecast-chart" :style="{ height: `${height}px` }" role="img" :aria-label="`${labelPv} / ${labelLoad}`"></div>
</template>

<style scoped>
.forecast-chart {
  width: 100%;
}
</style>
