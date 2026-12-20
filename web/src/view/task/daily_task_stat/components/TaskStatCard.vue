<script setup>
  import { computed } from 'vue'
  import TaskChart from './TaskChart.vue'
  import { buildDailyMap, formatDateKey, getPeriodDays } from '../utils'

  defineOptions({ name: 'TaskStatCard' })

  const props = defineProps({
    task: { type: Object, required: true },
    completions: { type: Array, default: () => [] },
    mode: { type: String, required: true },
    period: { type: Object, required: true },
    today: { type: Date, required: true }
  })
  defineEmits(['select-date'])

  const dailyMap = computed(() => buildDailyMap(props.completions))

  const stats = computed(() => {
    const todayKey = formatDateKey(props.today)
    let elapsed = 0
    let doneDays = 0
    let total = 0

    getPeriodDays(props.period).forEach((day) => {
      const dateKey = formatDateKey(day)
      if (dateKey > todayKey) {
        return
      }
      elapsed += 1
      const count = dailyMap.value.get(dateKey)?.count ?? 0
      if (count > 0) {
        doneDays += 1
        total += count
      }
    })

    return {
      doneDays,
      total,
      rate: elapsed > 0 ? Math.round((doneDays / elapsed) * 100) : 0
    }
  })

  const unit = computed(() => props.task.unit || '')

  const ariaLabel = computed(() => {
    const { doneDays, total, rate } = stats.value
    return `${props.task.name}，${props.period.label}，打卡 ${doneDays} 天，累计计数 ${total}${unit.value}，完成率 ${rate}%`
  })
</script>

<template>
  <article class="task-card">
    <header class="task-card-header">
      <div class="task-meta">
        <h3 class="task-name">{{ task.name }}</h3>
        <p v-if="task.description" class="task-desc">{{ task.description }}</p>
      </div>

      <div class="task-metrics">
        <div class="metric">
          <span class="metric-value">{{ stats.doneDays }}</span>
          <span class="metric-label">打卡天数</span>
        </div>
        <div class="metric">
          <span class="metric-value">{{ stats.total }}{{ unit }}</span>
          <span class="metric-label">累计计数</span>
        </div>
        <div class="metric">
          <span class="metric-value">{{ stats.rate }}%</span>
          <span class="metric-label">完成率</span>
        </div>
      </div>
    </header>

    <p v-if="mode === 'year'" class="chart-hint">左右滑动查看全年</p>

    <div class="task-card-chart" role="img" :aria-label="ariaLabel">
      <task-chart
        :task="task"
        :daily-map="dailyMap"
        :mode="mode"
        :period="period"
        :today="today"
        @select-date="$emit('select-date', $event)"
      />
    </div>
  </article>
</template>

<style scoped lang="scss">
  .task-card {
    min-width: 0;
    padding: 16px 16px 8px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 16px;
    background: var(--el-bg-color-overlay);
    box-shadow: 0 4px 14px rgba(0, 0, 0, 0.05);
    transition:
      transform 0.2s ease,
      box-shadow 0.2s ease;

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 8px 22px rgba(0, 0, 0, 0.08);
    }
  }

  .task-card-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 4px;
  }

  .task-meta {
    min-width: 0;
    flex: 1 1 200px;
  }

  .task-name {
    margin: 0;
    font-size: 16px;
    font-weight: 600;
    line-height: 1.4;
    color: var(--el-text-color-primary);
  }

  .task-desc {
    margin: 2px 0 0;
    overflow: hidden;
    font-size: 12px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .task-metrics {
    display: flex;
    gap: 24px;
    flex-shrink: 0;
  }

  .metric {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    line-height: 1.2;
  }

  .metric-value {
    font-size: 18px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    font-variant-numeric: tabular-nums;
  }

  .metric-label {
    margin-top: 2px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
  }

  .chart-hint {
    display: none;
    margin: 6px 0 0;
    font-size: 11px;
    line-height: 1.4;
    color: var(--el-text-color-secondary);
  }

  .task-card-chart {
    width: 100%;
  }

  @media (max-width: 640px) {
    .chart-hint {
      display: block;
    }

    .task-card-chart {
      overflow-x: auto;
    }
  }

  @media (max-width: 640px) {
    .task-card {
      padding: 14px 12px 6px;
    }

    .task-card-header {
      gap: 8px;
    }

    .task-meta {
      flex-basis: 100%;
    }

    .task-metrics {
      width: 100%;
      gap: 0;
    }

    .metric {
      flex: 1;
      align-items: flex-start;
    }

    .metric-value {
      font-size: 16px;
    }
  }
</style>
