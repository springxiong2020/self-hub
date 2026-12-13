// 任务统计页的日期与数据工具

const WEEKDAY_LABELS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

export const pad2 = (value) => String(value).padStart(2, '0')

export const startOfDay = (date) => {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate())
}

export const formatDateKey = (date) => {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`
}

export const parseDateKey = (key) => {
  const [year, month, day] = String(key).split('-').map(Number)
  return new Date(year, month - 1, day)
}

export const addDays = (date, days) => {
  const next = new Date(date)
  next.setDate(next.getDate() + days)
  return next
}

export const addMonths = (date, months) => {
  const next = new Date(date)
  next.setDate(1)
  next.setMonth(next.getMonth() + months)
  return next
}

// 以周一为一周的第一天
export const startOfWeek = (date) => {
  const day = date.getDay()
  const diff = day === 0 ? -6 : 1 - day
  return addDays(startOfDay(date), diff)
}

export const normalizeAnchor = (mode, date) => {
  if (mode === 'week') {
    return startOfWeek(date)
  }
  if (mode === 'month') {
    return new Date(date.getFullYear(), date.getMonth(), 1)
  }
  return new Date(date.getFullYear(), 0, 1)
}

const formatPeriodLabel = (mode, start, end) => {
  if (mode === 'year') {
    return `${start.getFullYear()}年`
  }
  if (mode === 'month') {
    return `${start.getFullYear()}年${start.getMonth() + 1}月`
  }
  const sameYear = start.getFullYear() === end.getFullYear()
  const startText = `${start.getFullYear()}.${pad2(start.getMonth() + 1)}.${pad2(start.getDate())}`
  const endText = `${sameYear ? '' : `${end.getFullYear()}.`}${pad2(end.getMonth() + 1)}.${pad2(end.getDate())}`
  return `${startText} - ${endText}`
}

// 返回指定模式的周期范围，startDate/endDate 用于请求后端
export const getPeriodRange = (mode, anchor) => {
  const year = anchor.getFullYear()
  const month = anchor.getMonth()
  let start
  let end

  if (mode === 'week') {
    start = startOfWeek(anchor)
    end = addDays(start, 6)
  } else if (mode === 'month') {
    start = new Date(year, month, 1)
    end = new Date(year, month + 1, 0)
  } else {
    start = new Date(year, 0, 1)
    end = new Date(year, 11, 31)
  }

  return {
    mode,
    start,
    end,
    startDate: formatDateKey(start),
    endDate: formatDateKey(end),
    label: formatPeriodLabel(mode, start, end)
  }
}

export const getPeriodDays = ({ start, end }) => {
  const days = []
  for (let cur = new Date(start); cur <= end; cur = addDays(cur, 1)) {
    days.push(cur)
  }
  return days
}

export const formatMonthDay = (date) => {
  return `${date.getMonth() + 1}月${date.getDate()}日`
}

export const formatWeekday = (date) => WEEKDAY_LABELS[date.getDay()]

export const formatShortDate = (date) => {
  return `${pad2(date.getMonth() + 1)}.${pad2(date.getDate())}`
}

// 同一天的多条记录合并为一条，便于图表按天展示
export const buildDailyMap = (completions = []) => {
  const map = new Map()

  completions.forEach((item) => {
    const dateKey = item?.finishDate
    if (!dateKey) {
      return
    }

    const count = Number(item.countValue) || 0
    const remark = item.remark || ''
    const current = map.get(dateKey)

    if (current) {
      current.count += count
      if (remark) {
        current.remarks.push(remark)
      }
    } else {
      map.set(dateKey, { count, remarks: remark ? [remark] : [] })
    }
  })

  map.forEach((entry) => {
    entry.remark = entry.remarks.join('；')
    delete entry.remarks
  })

  return map
}

export const escapeHtml = (value) => {
  const escapes = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;'
  }
  return String(value ?? '').replace(/[&<>"']/g, (char) => escapes[char])
}
