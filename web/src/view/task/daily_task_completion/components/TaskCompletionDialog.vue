<script setup>
  import { ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { createDailyTaskCompletion } from '@/api/task/daily_task_completion'
  import { listUncompletedActiveTaskList } from '@/api/task/daily_task'

  defineOptions({ name: 'TaskCompletionDialog' })
  const emits = defineEmits(['refresh'])

  const formData = ref([])
  const finishDate = ref(new Date())
  const showDialog = ref(false)
  const loading = ref(false)
  const submitting = ref(false)
  let requestSeq = 0

  const disabledDate = (time) => {
    return time.getTime() > Date.now()
  }

  const formatDateKey = (date) => {
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  }

  const fetchUncompletedTasks = async () => {
    const seq = ++requestSeq
    loading.value = true
    formData.value = []
    try {
      const { code, data } = await listUncompletedActiveTaskList({
        finishDate: formatDateKey(finishDate.value)
      })
      if (seq !== requestSeq) return
      const tasks = code === 0 && Array.isArray(data) ? data : []
      formData.value = tasks.map(
        ({ id, name, unit, minValue, maxValue }) => ({
          taskId: id,
          countValue: minValue,
          remark: '',

          name,
          unit,
          minValue,
          maxValue
        })
      )
    } catch {
      if (seq === requestSeq) {
        formData.value = []
      }
    } finally {
      if (seq === requestSeq) {
        loading.value = false
      }
    }
  }

  const openDialog = async () => {
    finishDate.value = new Date()
    showDialog.value = true
    await fetchUncompletedTasks()
  }
  const closeDialog = () => {
    requestSeq++
    loading.value = false
    showDialog.value = false
  }

  const handleSubmit = async () => {
    if (submitting.value) return
    if (!formData.value.length) {
      ElMessage.warning('该日期没有需要提交的任务完成情况')
      return
    }
    submitting.value = true
    try {
      const { code } = await createDailyTaskCompletion(
        formData.value.map((task) => ({
          ...task,
          finishDate: finishDate.value
        }))
      )
      if (code === 0) {
        ElMessage.success('批量新增任务完成情况成功')
        emits('refresh')
        closeDialog()
      }
    } finally {
      submitting.value = false
    }
  }
  const handleRemove = (index) => {
    formData.value.splice(index, 1)
  }

  defineExpose({ openDialog })
</script>

<template>
  <el-dialog
    v-model="showDialog"
    title="批量新增任务完成情况"
    :close-on-click-modal="false"
  >
    <el-form :model="formData">
      <div style="display: flex; justify-content: center">
        <el-form-item>
          <el-date-picker
            v-model="finishDate"
            type="date"
            placeholder="请选择完成日期"
            :clearable="false"
            :disabled-date="disabledDate"
            @change="fetchUncompletedTasks"
          />
        </el-form-item>
      </div>
      <el-table
        v-loading="loading"
        :data="formData"
        border
        :empty-text="loading ? '加载中...' : '该日期没有待填写的启用任务'"
      >
        <el-table-column label="任务名称" align="center" prop="name" />

        <el-table-column label="计量单位" align="center" prop="unit" width="100">
          <template #default="{ row }">
            {{ row.unit || '-' }}
          </template>
        </el-table-column>

        <el-table-column label="完成说明" align="center" prop="remark">
          <template #default="{ row }">
            <el-input
              v-model="row.remark"
              placeholder="请输入任务完成说明"
              type="textarea"
              maxlength="250"
              show-word-limit
            />
          </template>
        </el-table-column>

        <el-table-column
          label="计数值"
          align="center"
          prop="countValue"
          width="180"
        >
          <template #default="{ row }">
            <el-input-number
              v-model="row.countValue"
              :min="row.minValue"
              :max="row.maxValue"
              :precision="0"
              placeholder="计数值"
            />
          </template>
        </el-table-column>

        <el-table-column label="操作" align="center" width="80">
          <template #default="{ $index }">
            <el-button
              type="danger"
              icon="delete"
              @click="handleRemove($index)"
            />
          </template>
        </el-table-column>
      </el-table>
    </el-form>

    <template #footer>
      <el-button @click="closeDialog">取消</el-button>
      <el-button
        type="primary"
        :loading="submitting"
        :disabled="loading || !formData.length"
        @click="handleSubmit"
      >
        保存
      </el-button>
    </template>
  </el-dialog>
</template>
