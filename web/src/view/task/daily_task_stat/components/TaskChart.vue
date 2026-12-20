<script setup>
  import {
    computed,
    nextTick,
    onBeforeUnmount,
    onMounted,
    ref,
    watch
  } from 'vue'
  import * as echarts from 'echarts'
  import { useAppStore } from '@/pinia'
  import {
    escapeHtml,
    formatDateKey,
    formatMonthDay,
    formatShortDate,
    formatWeekday,
    getPeriodDays,
    parseDateKey
  } from '../utils'

  defineOptions({ name: 'TaskChart' })

  const props = defineProps({
    task: { type: Object, required: true },
    dailyMap: { type: Map, default: () => new Map() },
    mode: { type: String, required: true },
    period: { type: Object, required: true },
    today: { type: Date, required: true }
  })
  const emits = defineEmits(['select-date'])

  const appStore = useAppStore()
  const isDark = computed(() => appStore.isDark)
  const unit = computed(() => props.task.unit || '')
  const reduceMotion =
    typeof window !== 'undefined' &&
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

  // ==== 主题 ====
  const theme = computed(() => getTheme(isDark.value))
  const chartHeight = computed(() => {
    if (props.mode === 'year') {
      return 190
    }
    if (props.mode === 'month') {
      return 240
    }
    return 220
  })

  function getTheme(dark) {
    if (dark) {
      return {
        text: '#e2e8f0',
        secondary: '#cbd5e1',
        muted: '#94a3b8',
        grid: '#334155',
        axis: '#475569',
        series: '#00ccc6',
        seriesHover: '#5eead4',
        areaTop: 'rgba(0, 204, 198, 0.28)',
        areaBottom: 'rgba(0, 204, 198, 0.02)',
        reference: '#64748b',
        tooltipBg: '#1e293b',
        tooltipBorder: '#334155',
        cardSurface: '#283345',
        emptyCell: '#2b3a50',
        heatRamp: ['#134e4a', '#0f766e', '#009e9a', '#00ccc6', '#7fe3df']
      }
    }

    return {
      text: '#303133',
      secondary: '#606266',
      muted: '#909399',
      grid: '#ebeef5',
      axis: '#dcdfe6',
      series: '#009e9a',
      seriesHover: '#00b8b3',
      areaTop: 'rgba(0, 204, 198, 0.18)',
      areaBottom: 'rgba(0, 204, 198, 0.01)',
      reference: '#c0c4cc',
      tooltipBg: '#ffffff',
      tooltipBorder: '#ebeef5',
      cardSurface: '#ffffff',
      emptyCell: '#f5f7fa',
      heatRamp: ['#e0f9f8', '#a6eeeb', '#00ccc6', '#009e9a', '#006865']
    }
  }

  const tooltipTheme = computed(() => ({
    backgroundColor: theme.value.tooltipBg,
    borderColor: theme.value.tooltipBorder,
    borderWidth: 1,
    padding: [8, 10],
    confine: true,
    textStyle: { color: theme.value.text, fontSize: 12 },
    extraCssText: 'border-radius:10px;box-shadow:0 6px 18px rgba(0,0,0,0.12);'
  }))

  const tooltipHtml = (title, valueText, remark, hint) => {
    const t = theme.value
    const remarkHtml = remark
      ? `<div style="margin-top:2px;color:${t.muted};max-width:220px;white-space:normal;word-break:break-word;">${escapeHtml(
          remark
        ).replace(/\n/g, '<br/>')}</div>`
      : ''
    const hintHtml = hint
      ? `<div style="margin-top:4px;color:${t.muted};font-size:11px;">${hint}</div>`
      : ''
    return `<div style="font-size:12px;font-weight:600;color:${t.text};">${escapeHtml(
      title
    )}</div><div style="margin-top:2px;font-size:12px;color:${t.text};">${valueText}</div>${remarkHtml}${hintHtml}`
  }

  const formatAvg = (value) => {
    return value >= 10 ? String(Math.round(value)) : value.toFixed(1)
  }

  // ==== 图表实例 ====
  const chartRef = ref()
  let chartInstance = null
  let resizeObserver = null

  const initChart = () => {
    if (!chartRef.value) {
      return
    }
    disposeChart()
    chartInstance = echarts.init(chartRef.value)
    chartInstance.on('click', handleChartClick)
  }

  const disposeChart = () => {
    if (!chartInstance) {
      return
    }
    chartInstance.dispose()
    chartInstance = null
  }

  const renderChart = () => {
    if (!chartInstance) {
      return
    }

    let option
    switch (props.mode) {
      case 'year':
        option = buildYearOption()
        break
      case 'week':
        option = buildWeekOption()
        break
      default:
        option = buildMonthOption()
        break
    }

    chartInstance.clear()
    chartInstance.setOption(option, true)
  }

  const handleChartClick = (params) => {
    if (props.mode === 'year') {
      const dateKey = params?.value?.[0]
      if (dateKey) {
        emits('select-date', dateKey)
      }
    }
    if (props.mode === 'month') {
      const dateKey = params?.data?.dateKey
      if (dateKey) {
        emits('select-date', dateKey)
      }
    }
  }

  // ==== 周视图：柱状图 ====
  function buildWeekOption() {
    const t = theme.value
    const days = getPeriodDays(props.period)
    const todayKey = formatDateKey(props.today)
    const hasValue = days.some((day) => {
      return (props.dailyMap.get(formatDateKey(day))?.count ?? 0) > 0
    })

    const data = days.map((day) => {
      const dateKey = formatDateKey(day)
      const entry = props.dailyMap.get(dateKey)
      const isFuture = dateKey > todayKey
      return {
        value: isFuture && !entry ? null : (entry?.count ?? 0),
        dateKey,
        dateLabel: `${formatMonthDay(day)} ${formatWeekday(day)}`,
        remark: entry?.remark || ''
      }
    })

    const yAxis = {
      type: 'value',
      min: 0,
      minInterval: 1,
      splitNumber: 4,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: t.muted, fontSize: 10 },
      splitLine: { lineStyle: { color: t.grid, width: 1, type: 'solid' } }
    }
    if (!hasValue) {
      yAxis.max = 1
    }

    return {
      animation: !reduceMotion,
      animationDuration: 400,
      grid: { top: 26, right: 12, bottom: 4, left: 8, containLabel: true },
      tooltip: {
        trigger: 'item',
        ...tooltipTheme.value,
        formatter: ({ data: item }) => {
          if (!item) {
            return ''
          }
          let valueText = '未打卡'
          if (item.value == null) {
            valueText = '未到日期'
          } else if (item.value > 0) {
            valueText = `计数 ${item.value}${unit.value}`
          }
          return tooltipHtml(item.dateLabel, valueText, item.remark)
        }
      },
      xAxis: {
        type: 'category',
        data: days.map((day) => {
          return `${formatWeekday(day)}\n${formatShortDate(day)}`
        }),
        axisLine: { lineStyle: { color: t.axis } },
        axisTick: { show: false },
        axisLabel: { color: t.muted, fontSize: 11, lineHeight: 16, interval: 0 }
      },
      yAxis,
      series: [
        {
          type: 'bar',
          data,
          barMaxWidth: 24,
          barCategoryGap: '46%',
          itemStyle: { color: t.series, borderRadius: [4, 4, 0, 0] },
          emphasis: { itemStyle: { color: t.seriesHover } },
          label: {
            show: true,
            position: 'top',
            color: t.secondary,
            fontSize: 11,
            formatter: ({ value }) => (value > 0 ? value : '')
          }
        }
      ]
    }
  }

  // ==== 月视图：折线图 ====
  function buildMonthOption() {
    const t = theme.value
    const days = getPeriodDays(props.period)
    const todayKey = formatDateKey(props.today)
    const elapsedDays = days.filter((day) => formatDateKey(day) <= todayKey)
    const total = elapsedDays.reduce((sum, day) => {
      return sum + (props.dailyMap.get(formatDateKey(day))?.count ?? 0)
    }, 0)
    const average = elapsedDays.length ? total / elapsedDays.length : 0
    const hasValue = days.some((day) => {
      return (props.dailyMap.get(formatDateKey(day))?.count ?? 0) > 0
    })

    const data = days.map((day) => {
      const dateKey = formatDateKey(day)
      const entry = props.dailyMap.get(dateKey)
      const isFuture = dateKey > todayKey
      return {
        value: isFuture && !entry ? null : (entry?.count ?? 0),
        dateKey,
        dateLabel: `${formatMonthDay(day)} ${formatWeekday(day)}`,
        remark: entry?.remark || ''
      }
    })

    const yAxis = {
      type: 'value',
      min: 0,
      minInterval: 1,
      splitNumber: 4,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: t.muted, fontSize: 10 },
      splitLine: { lineStyle: { color: t.grid, width: 1, type: 'solid' } }
    }
    if (!hasValue) {
      yAxis.max = 1
    }

    return {
      animation: !reduceMotion,
      animationDuration: 400,
      grid: { top: 22, right: 16, bottom: 4, left: 8, containLabel: true },
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'line',
          lineStyle: { color: t.reference, width: 1 }
        },
        ...tooltipTheme.value,
        formatter: (params) => {
          const item = Array.isArray(params) ? params[0]?.data : params?.data
          if (!item) {
            return ''
          }
          let valueText = '未打卡'
          if (item.value == null) {
            valueText = '未到日期'
          } else if (item.value > 0) {
            valueText = `计数 ${item.value}${unit.value}`
          }
          return tooltipHtml(
            item.dateLabel,
            valueText,
            item.remark,
            item.value == null ? '' : '点击查看该周'
          )
        }
      },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: days.map((day) => String(day.getDate())),
        axisLine: { lineStyle: { color: t.axis } },
        axisTick: { show: false },
        axisLabel: {
          color: t.muted,
          fontSize: 10,
          interval: (index) => index === 0 || index % 5 === 0
        }
      },
      yAxis,
      series: [
        {
          type: 'line',
          data,
          smooth: false,
          showSymbol: elapsedDays.length <= 7,
          symbol: 'circle',
          symbolSize: 8,
          connectNulls: false,
          triggerLineEvent: true,
          cursor: 'pointer',
          lineStyle: {
            color: t.series,
            width: 2,
            cap: 'round',
            join: 'round'
          },
          itemStyle: {
            color: t.series,
            borderColor: t.cardSurface,
            borderWidth: 2
          },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: t.areaTop },
              { offset: 1, color: t.areaBottom }
            ])
          },
          markLine:
            average > 0
              ? {
                  silent: true,
                  symbol: 'none',
                  animation: false,
                  lineStyle: {
                    color: t.reference,
                    type: 'dashed',
                    width: 1
                  },
                  label: {
                    position: 'insideEndTop',
                    color: t.muted,
                    fontSize: 10,
                    formatter: `日均 ${formatAvg(average)}`
                  },
                  data: [{ yAxis: average }]
                }
              : undefined
        }
      ]
    }
  }

  // ==== 年视图：日历热力图 ====
  function buildYearOption() {
    const t = theme.value
    const days = getPeriodDays(props.period)
    const year = props.period.start.getFullYear()
    const rawMin = Number(props.task.minValue) || 1
    const rawMax = Number(props.task.maxValue) || 1
    const maxValue = Math.max(rawMax, rawMin, 1)
    const minValue = Math.max(0, Math.min(rawMin, maxValue - 1))

    const data = []
    days.forEach((day) => {
      const dateKey = formatDateKey(day)
      const entry = props.dailyMap.get(dateKey)
      if (!entry || entry.count <= 0) {
        return
      }
      data.push({
        value: [dateKey, Math.min(entry.count, maxValue)],
        count: entry.count,
        remark: entry.remark
      })
    })

    return {
      animation: !reduceMotion,
      animationDuration: 400,
      tooltip: {
        ...tooltipTheme.value,
        formatter: ({ value, data: item }) => {
          if (!item || !Array.isArray(value)) {
            return ''
          }
          const date = parseDateKey(value[0])
          return tooltipHtml(
            `${formatMonthDay(date)} ${formatWeekday(date)}`,
            `计数 ${item.count}${unit.value}`,
            item.remark,
            '点击查看该周'
          )
        }
      },
      visualMap: {
        type: 'continuous',
        min: minValue,
        max: maxValue,
        calculable: false,
        orient: 'horizontal',
        left: 24,
        top: 0,
        // visualMap 横向布局时 itemWidth 为厚度、itemHeight 为长度
        itemWidth: 8,
        itemHeight: 110,
        precision: 0,
        text: [String(maxValue), String(minValue)],
        textStyle: { color: t.muted, fontSize: 10 },
        inRange: { color: t.heatRamp }
      },
      calendar: {
        top: 40,
        left: 24,
        right: 12,
        cellSize: ['auto', 16],
        range: String(year),
        itemStyle: {
          color: t.emptyCell,
          borderWidth: 1,
          borderColor: t.cardSurface,
          borderRadius: 2
        },
        splitLine: { show: false },
        dayLabel: {
          firstDay: 1,
          nameMap: 'ZH',
          color: t.muted,
          fontSize: 10,
          margin: 6
        },
        monthLabel: {
          nameMap: 'ZH',
          color: t.muted,
          fontSize: 10,
          margin: 6
        },
        yearLabel: { show: false }
      },
      series: [
        {
          type: 'heatmap',
          coordinateSystem: 'calendar',
          data,
          cursor: 'pointer',
          itemStyle: {
            borderRadius: 2,
            borderWidth: 1,
            borderColor: t.cardSurface
          },
          emphasis: {
            itemStyle: {
              borderColor: t.text,
              borderWidth: 1
            }
          }
        }
      ]
    }
  }

  // ==== 生命周期 ====
  const handleResize = () => {
    chartInstance?.resize()
  }

  watch(
    [
      () => props.mode,
      () => props.dailyMap,
      () => props.task,
      () => props.period,
      isDark
    ],
    async () => {
      await nextTick()
      chartInstance?.resize()
      renderChart()
    }
  )

  onMounted(() => {
    initChart()
    renderChart()

    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(handleResize)
      resizeObserver.observe(chartRef.value)
    } else {
      window.addEventListener('resize', handleResize)
    }
  })

  onBeforeUnmount(() => {
    resizeObserver?.disconnect()
    resizeObserver = null
    window.removeEventListener('resize', handleResize)
    disposeChart()
  })
</script>

<template>
  <div
    ref="chartRef"
    class="task-chart"
    :class="{ 'task-chart--year': mode === 'year' }"
    :style="{ height: `${chartHeight}px` }"
  />
</template>

<style scoped lang="scss">
  .task-chart {
    width: 100%;
  }

  @media (max-width: 640px) {
    // 手机端全年格子上限过窄，横向滚动保持可读性
    .task-chart--year {
      min-width: 640px;
    }
  }
</style>
