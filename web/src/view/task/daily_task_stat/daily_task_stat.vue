<script setup>
  import {
    computed,
    nextTick,
    onActivated,
    onBeforeUnmount,
    onMounted,
    ref
  } from 'vue'
  import { getDailyTaskStatList } from '@/api/task/daily_task_completion'
  import { TASK_MIN_YEAR } from '@/constants/miser'
  import TaskStatCard from './components/TaskStatCard.vue'
  import {
    addDays,
    addMonths,
    getPeriodRange,
    normalizeAnchor,
    parseDateKey,
    startOfDay,
    startOfWeek
  } from './utils'

  defineOptions({ name: 'DailyTaskStat' })

  // === 常量 ===
  const PAGE_SIZE = 5
  const MODE_OPTIONS = [
    { value: 'week', label: '周' },
    { value: 'month', label: '月' },
    { value: 'year', label: '年' }
  ]

  const today = startOfDay(new Date())
  const minDate = new Date(TASK_MIN_YEAR, 0, 1)

  // === 周期状态 ===
  const mode = ref('week')
  const anchor = ref(normalizeAnchor(mode.value, today))
  const period = computed(() => getPeriodRange(mode.value, anchor.value))
  const canPrev = computed(() => period.value.start > minDate)
  const canNext = computed(() => period.value.end < today)
  const isCurrentPeriod = computed(
    () => period.value.start <= today && today <= period.value.end
  )

  // === 列表状态 ===
  const list = ref([])
  // 首屏渲染即显示加载态，避免闪现空状态
  const loading = ref(true)
  const noMore = ref(false)
  const page = ref(1)
  const sentinelRef = ref()

  // 请求序号用于丢弃切换周期后返回的旧响应
  let requestSeq = 0
  let scrollTarget = null
  let scrollTicking = false

  const doLoad = async (force = false) => {
    if ((!force && loading.value) || noMore.value) {
      return
    }

    const seq = requestSeq
    loading.value = true

    try {
      const { code, data } = await getDailyTaskStatList({
        page: page.value,
        pageSize: PAGE_SIZE,
        startDate: period.value.startDate,
        endDate: period.value.endDate
      })

      if (seq !== requestSeq) {
        return
      }

      if (code === 0 && data && Array.isArray(data.list)) {
        list.value.push(...data.list)
        if (data.list.length >= PAGE_SIZE) {
          page.value += 1
        } else {
          noMore.value = true
        }
      } else {
        noMore.value = true
      }
    } catch {
      if (seq === requestSeq) {
        noMore.value = true
      }
    } finally {
      if (seq === requestSeq) {
        loading.value = false
      }
      nextTick(checkMore)
    }
  }

  const resetList = () => {
    requestSeq += 1
    loading.value = false
    page.value = 1
    noMore.value = false
    list.value = []
    scrollTarget?.scrollTo({ top: 0 })
    doLoad()
  }

  // === 周期切换 ===
  const switchMode = (nextMode) => {
    if (nextMode === mode.value) {
      return
    }
    const wasCurrent = isCurrentPeriod.value
    mode.value = nextMode
    anchor.value = normalizeAnchor(nextMode, wasCurrent ? today : anchor.value)
    resetList()
  }

  const shiftPeriod = (delta) => {
    if ((delta < 0 && !canPrev.value) || (delta > 0 && !canNext.value)) {
      return
    }

    const start = period.value.start
    if (mode.value === 'week') {
      anchor.value = addDays(start, delta * 7)
    } else if (mode.value === 'month') {
      anchor.value = addMonths(start, delta)
    } else {
      anchor.value = new Date(start.getFullYear() + delta, 0, 1)
    }
    resetList()
  }

  const goToday = () => {
    if (isCurrentPeriod.value) {
      return
    }
    anchor.value = normalizeAnchor(mode.value, today)
    resetList()
  }

  // 从年/月图表下钻到所在周
  const drillToWeek = (dateKey) => {
    const date = parseDateKey(dateKey)
    if (Number.isNaN(date.getTime())) {
      return
    }
    mode.value = 'week'
    anchor.value = startOfWeek(date)
    resetList()
  }

  // === 无限滚动 ===
  const checkMore = () => {
    if (loading.value || noMore.value || !sentinelRef.value) {
      return
    }
    const bottom =
      !scrollTarget || scrollTarget === window
        ? window.innerHeight
        : scrollTarget.getBoundingClientRect().bottom
    if (sentinelRef.value.getBoundingClientRect().top <= bottom + 240) {
      doLoad()
    }
  }

  const handleScroll = () => {
    if (scrollTicking) {
      return
    }
    scrollTicking = true
    window.requestAnimationFrame(() => {
      scrollTicking = false
      checkMore()
    })
  }

  onMounted(() => {
    scrollTarget = sentinelRef.value?.closest('.overflow-auto') || window
    scrollTarget.addEventListener('scroll', handleScroll, { passive: true })
    doLoad(true)
  })

  onActivated(() => {
    nextTick(checkMore)
  })

  onBeforeUnmount(() => {
    scrollTarget?.removeEventListener('scroll', handleScroll)
    scrollTarget = null
  })
</script>

<template>
  <div class="daily-task-stat">
    <div class="stat-toolbar">
      <el-radio-group
        :model-value="mode"
        class="mode-switch"
        @change="switchMode"
      >
        <el-radio-button
          v-for="option in MODE_OPTIONS"
          :key="option.value"
          :value="option.value"
        >
          {{ option.label }}
        </el-radio-button>
      </el-radio-group>

      <div class="period-nav">
        <el-button
          circle
          icon="ArrowLeftBold"
          :disabled="!canPrev"
          aria-label="上一周期"
          @click="shiftPeriod(-1)"
        />
        <span class="period-label">{{ period.label }}</span>
        <el-button
          circle
          icon="ArrowRightBold"
          :disabled="!canNext"
          aria-label="下一周期"
          @click="shiftPeriod(1)"
        />
        <el-button
          class="today-btn"
          link
          type="primary"
          :disabled="isCurrentPeriod"
          @click="goToday"
        >
          回到今天
        </el-button>
      </div>
    </div>

    <div v-if="loading && !list.length" class="state-text">加载中...</div>

    <el-empty
      v-else-if="!list.length"
      description="本期暂无启用中的任务"
      :image-size="80"
    />

    <div v-else class="task-list">
      <task-stat-card
        v-for="item in list"
        :key="item.task.id"
        :task="item.task"
        :completions="item.completions"
        :mode="mode"
        :period="period"
        :today="today"
        @select-date="drillToWeek"
      />

      <div v-if="loading || noMore" class="state-text">
        {{ loading ? '加载中...' : '没有更多了' }}
      </div>
    </div>

    <div ref="sentinelRef" class="sentinel" aria-hidden="true" />
  </div>
</template>

<style lang="scss" scoped>
  .daily-task-stat {
    max-width: 1080px;
    margin: 0 auto;
    margin-top: 12px;
    padding: 0 4px 24px;
  }

  .stat-toolbar {
    position: sticky;
    top: 0;
    z-index: 10;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 12px;
    margin-bottom: 12px;
    padding: 12px 16px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 16px;
    background: var(--el-bg-color-overlay);
    box-shadow: 0 4px 14px rgba(0, 0, 0, 0.05);
  }

  .mode-switch {
    :deep(.el-radio-button__inner) {
      min-width: 56px;
      padding: 8px 18px;
      font-weight: 500;
    }
  }

  .period-nav {
    display: flex;
    align-items: center;
    gap: 8px;

    .period-label {
      min-width: 168px;
      font-size: 15px;
      font-weight: 600;
      color: var(--el-text-color-primary);
      text-align: center;
      white-space: nowrap;
      font-variant-numeric: tabular-nums;
    }
  }

  .today-btn {
    min-width: 64px;
  }

  .task-list {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }

  .state-text {
    padding: 12px 0;
    font-size: 13px;
    color: var(--el-text-color-secondary);
    text-align: center;
  }

  .sentinel {
    height: 1px;
  }

  @media (max-width: 640px) {
    .daily-task-stat {
      padding-bottom: 16px;
    }

    .stat-toolbar {
      gap: 8px;
      padding: 10px 12px;
      border-radius: 14px;
    }

    .mode-switch {
      :deep(.el-radio-button__inner) {
        min-width: 46px;
        padding: 7px 14px;
      }
    }

    .period-nav .period-label {
      min-width: 150px;
      font-size: 14px;
    }
  }
</style>
